package music

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func cachedImages(t *testing.T) (*ImageCache, *atomic.Int64) {
	t.Helper()
	cache := NewImageCache(t.TempDir(), 1<<20)
	clock := &atomic.Int64{}
	clock.Store(time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC).Unix())
	cache.now = func() time.Time { return time.Unix(clock.Load(), 0) }
	was := Images
	Images = cache
	t.Cleanup(func() { Images = was })
	return cache, clock
}
func imageBytes(t *testing.T, n int, shade uint8) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, n, n))
	for y := range n {
		for x := range n {
			img.SetRGBA(x, y, color.RGBA{uint8(x) ^ shade, uint8(y), shade, 255})
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}
func loadImage(t *testing.T, u string, px int) ImageResult {
	t.Helper()
	r, e := RequestImage(u, px).Load()
	if e != nil {
		t.Fatal(e)
	}
	return r
}

// A new cache instance reuses downloaded covers and derived thumbnails without
// the network, including content shared by two otherwise unrelated URLs.
func TestImageCacheRestartAndContentDedup(t *testing.T) {
	c, _ := cachedImages(t)
	data := imageBytes(t, 64, 40)
	thumb := imageBytes(t, 16, 40)
	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { requests.Add(1); w.Write(data) }))
	defer srv.Close()
	a := RequestImage(srv.URL+"/a?signature=keep", 64)
	first := loadImage(t, srv.URL+"/a?signature=keep", 64)
	a.KeepVariant(first, 16, thumb)
	loadImage(t, srv.URL+"/b", 64)
	blobs, _ := filepath.Glob(filepath.Join(c.dir, "*.blob"))
	if len(blobs) != 2 {
		t.Fatalf("%d blobs for one source and one thumbnail", len(blobs))
	}
	Images = NewImageCache(c.dir, 1<<20)
	Images.now = c.now
	second := loadImage(t, srv.URL+"/a?signature=keep", 64)
	b, ok := RequestImage(srv.URL+"/a?signature=keep", 64).Variant(second, 16)
	if !ok || !bytes.Equal(b, thumb) || requests.Load() != 2 {
		t.Fatalf("restart fetched or lost thumbnail: requests=%d variant=%v", requests.Load(), ok)
	}
	for _, p := range mustGlob(t, c.dir, "*.json") {
		b, _ := os.ReadFile(p)
		if strings.Contains(string(b), "signature=keep") {
			t.Fatal("saved signed URL in metadata")
		}
	}
}
func mustGlob(t *testing.T, dir, pattern string) []string {
	t.Helper()
	v, e := filepath.Glob(filepath.Join(dir, pattern))
	if e != nil {
		t.Fatal(e)
	}
	return v
}

// Concurrent consumers of an identical representation share one transfer;
// unrelated variants and the system cover use the same disk-backed entry.
func TestImageCacheCoalescesConcurrentFetches(t *testing.T) {
	cachedImages(t)
	data := imageBytes(t, 24, 2)
	var count atomic.Int32
	entered := make(chan struct{})
	release := make(chan struct{})
	var once sync.Once
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count.Add(1)
		once.Do(func() { close(entered) })
		<-release
		w.Write(data)
	}))
	defer srv.Close()
	var wg sync.WaitGroup
	errs := make(chan error, 12)
	for range 12 {
		wg.Go(func() {
			r, e := RequestImage(srv.URL, 96).Load()
			if e == nil && !bytes.Equal(r.Data, data) {
				e = os.ErrInvalid
			}
			errs <- e
		})
	}
	<-entered
	close(release)
	wg.Wait()
	close(errs)
	for e := range errs {
		if e != nil {
			t.Fatal(e)
		}
	}
	if count.Load() != 1 {
		t.Fatalf("%d duplicate transfers", count.Load())
	}
	if b, e := Fetch(srv.URL); e != nil || !bytes.Equal(b, data) || count.Load() != 1 {
		t.Fatal("shared Fetch path missed cache")
	}
}

// A known size-template family may reuse a sufficiently large fresh picture;
// small thumbnails never supply a larger cover, and signatures stay distinct.
func TestImageCacheReusesLargerFamilyOnly(t *testing.T) {
	cachedImages(t)
	var count atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count.Add(1)
		size := 32
		if r.URL.Query().Get("size") == "128" {
			size = 128
		}
		w.Write(imageBytes(t, size, 20))
	}))
	defer srv.Close()
	family := srv.URL + "/cover?size={size}&signature=a"
	large := loadImage(t, family, 128)
	small := loadImage(t, family, 32)
	if !bytes.Equal(large.Data, small.Data) || count.Load() != 1 {
		t.Fatal("larger family response was downloaded again")
	}
	other := srv.URL + "/cover?size={size}&signature=b"
	loadImage(t, other, 32)
	loadImage(t, other, 128)
	if count.Load() != 3 {
		t.Fatalf("small or other signed response was reused: %d requests", count.Load())
	}
}

// Revalidation retains the previous max-age even when a 304 omits policy,
// returns stale public data promptly, and replaces bytes when the ETag changes.
func TestImageCacheRevalidatesAndRefreshes(t *testing.T) {
	c, clock := cachedImages(t)
	var count, version atomic.Int32
	version.Store(1)
	data1, data2 := imageBytes(t, 24, 1), imageBytes(t, 24, 2)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count.Add(1)
		if r.Header.Get("If-None-Match") == "\"one\"" && version.Load() == 1 {
			w.WriteHeader(304)
			return
		}
		w.Header().Set("Cache-Control", "max-age=60")
		w.Header().Set("ETag", "\"one\"")
		if version.Load() == 2 {
			w.Header().Set("ETag", "\"two\"")
			w.Write(data2)
		} else {
			w.Write(data1)
		}
	}))
	defer srv.Close()
	loadImage(t, srv.URL, 24)
	clock.Add(61)
	stale := loadImage(t, srv.URL, 24)
	if !stale.Stale || count.Load() != 1 {
		t.Fatal("stale public data did not return without a transfer")
	}
	r, e := RequestImage(srv.URL, 24).Refresh()
	if e != nil || !bytes.Equal(r.Data, data1) {
		t.Fatal("304 lost image", e)
	}
	if !r.CheckAt.Equal(c.now().Add(time.Minute)) {
		t.Fatalf("304 extended max-age incorrectly: %v", r.CheckAt)
	}
	clock.Add(61)
	version.Store(2)
	r, e = RequestImage(srv.URL, 24).Refresh()
	if e != nil || !bytes.Equal(r.Data, data2) || count.Load() != 3 {
		t.Fatal("updated representation was not loaded", e)
	}
}

// Private contexts never share RAM keys, disk entries or stale fallback;
// captured headers cannot change underneath a request when an account changes.
func TestImageCacheIsolatesCredentials(t *testing.T) {
	c, clock := cachedImages(t)
	token := "account-A-secret"
	var count atomic.Int32
	useImageHeaders(t, func(_ *url.URL) map[string]string { return map[string]string{"Cookie": token} })
	data1, data2 := imageBytes(t, 24, 1), imageBytes(t, 24, 2)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count.Add(1)
		w.Header().Set("Cache-Control", "max-age=60")
		switch r.Header.Get("Cookie") {
		case "account-A-secret":
			w.Write(data1)
		case "account-B-secret":
			w.Write(data2)
		default:
			w.WriteHeader(403)
		}
	}))
	defer srv.Close()
	a := RequestImage(srv.URL, 24)
	token = "account-B-secret"
	b := RequestImage(srv.URL, 24)
	ar, e := a.Load()
	if e != nil || !bytes.Equal(ar.Data, data1) {
		t.Fatal("request headers were not snapshotted", e)
	}
	br, e := b.Load()
	if e != nil || !bytes.Equal(br.Data, data2) || a.MemoryKey("cover") == b.MemoryKey("cover") {
		t.Fatal("accounts shared image", e)
	}
	clock.Add(61)
	token = "invalid"
	bad := RequestImage(srv.URL, 24)
	if _, e := bad.Load(); e == nil {
		t.Fatal("private image fell back after forbidden")
	}
	if count.Load() != 3 {
		t.Fatal("unexpected auth transfer count")
	}
	for _, p := range mustGlob(t, c.dir, "*.json") {
		v, _ := os.ReadFile(p)
		if bytes.Contains(v, []byte("secret")) {
			t.Fatal("saved credentials in metadata")
		}
	}
}

// no-store, Vary:* and no-cache keep their HTTP meaning across repeated loads;
// authentication failure removes a previously permitted representation.
func TestImageCacheResponsePolicies(t *testing.T) {
	for _, policy := range []string{"no-store", "no-cache", "vary-star", "must-revalidate, max-age=0", "private, max-age=0"} {
		t.Run(policy, func(t *testing.T) {
			c, _ := cachedImages(t)
			data := imageBytes(t, 24, 3)
			var count atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				count.Add(1)
				if policy == "vary-star" {
					w.Header().Set("Vary", "*")
				} else {
					w.Header().Set("Cache-Control", policy)
				}
				w.Write(data)
			}))
			defer srv.Close()
			first := loadImage(t, srv.URL, 24)
			second := loadImage(t, srv.URL, 24)
			if second.Stale || count.Load() != 2 {
				t.Fatalf("reused %s response", policy)
			}
			if policy == "no-store" || policy == "vary-star" {
				RequestImage(srv.URL, 24).KeepVariant(first, 16, imageBytes(t, 16, 4))
				if c.Size() != 0 || len(mustGlob(t, c.dir, "*.blob")) != 0 {
					t.Fatal("persisted no-store image")
				}
			}
		})
	}
}

// Public stale data survives temporary outages; must-revalidate and private
// data do not. A permanent denial also removes bytes already held on disk.
func TestImageCacheStaleFailureRules(t *testing.T) {
	for _, strict := range []bool{false, true} {
		t.Run(fmt.Sprint(strict), func(t *testing.T) {
			c, clock := cachedImages(t)
			data := imageBytes(t, 24, 4)
			var status atomic.Int32
			status.Store(200)
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				p := "max-age=1"
				if strict {
					p += ", must-revalidate"
				}
				w.Header().Set("Cache-Control", p)
				w.WriteHeader(int(status.Load()))
				if status.Load() == 200 {
					w.Write(data)
				}
			}))
			defer srv.Close()
			loadImage(t, srv.URL, 24)
			clock.Add(2)
			status.Store(503)
			r, e := RequestImage(srv.URL, 24).Refresh()
			if strict && e == nil || !strict && (e != nil || !bytes.Equal(r.Data, data)) {
				t.Fatalf("wrong stale failure policy: %v", e)
			}
			status.Store(403)
			if _, e := RequestImage(srv.URL, 24).Refresh(); e == nil {
				t.Fatal("served stale after 403")
			}
			if c.Size() != 0 || len(mustGlob(t, c.dir, "*.blob")) != 0 {
				t.Fatal("denied image remained on disk")
			}
		})
	}
}

// A clear does not wait for a network response and cannot be undone by its
// completion; a new request does not join the pre-clear generation's flight.
func TestImageCacheClearDuringTransfer(t *testing.T) {
	c, _ := cachedImages(t)
	first, second := imageBytes(t, 24, 1), imageBytes(t, 24, 2)
	entered, release := make(chan struct{}), make(chan struct{})
	var count atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if count.Add(1) == 1 {
			close(entered)
			<-release
			w.Write(first)
		} else {
			w.Write(second)
		}
	}))
	defer srv.Close()
	old := RequestImage(srv.URL, 24)
	done := make(chan ImageResult, 1)
	go func() { r, _ := old.Load(); done <- r }()
	<-entered
	c.Clear()
	fresh := loadImage(t, srv.URL, 24)
	if !bytes.Equal(fresh.Data, second) {
		t.Fatal("joined old generation")
	}
	close(release)
	stale := <-done
	old.KeepVariant(stale, 16, imageBytes(t, 16, 3))
	if old.Current() {
		t.Fatal("old completion is current after clear")
	}
	if !bytes.Equal(loadImage(t, srv.URL, 24).Data, second) || count.Load() != 2 {
		t.Fatal("old transfer overwrote cleared cache")
	}
	c.Clear()
	if c.Size() != 0 || len(mustGlob(t, c.dir, "*.blob")) != 0 {
		t.Fatal("clear left cached bytes")
	}
}

// Corruption, crash leftovers and an unusable directory recover through the
// network instead of poisoning future loads or failing an otherwise valid cover.
func TestImageCacheDiskRecovery(t *testing.T) {
	c, _ := cachedImages(t)
	data := imageBytes(t, 24, 8)
	var count atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { count.Add(1); w.Write(data) }))
	defer srv.Close()
	r := loadImage(t, srv.URL, 24)
	if err := os.WriteFile(c.blobPath(r.digest), []byte("broken"), 0600); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(loadImage(t, srv.URL, 24).Data, data) || count.Load() != 2 {
		t.Fatal("corrupt cache was not repaired")
	}
	os.WriteFile(filepath.Join(c.dir, "crash.part"), []byte("partial"), 0600)
	os.WriteFile(c.metaPath(strings.Repeat("a", 64)), []byte("bad json"), 0600)
	Images = NewImageCache(c.dir, 1<<20)
	Images.now = c.now
	loadImage(t, srv.URL, 24)
	if count.Load() != 2 || len(mustGlob(t, c.dir, "*.part")) != 0 {
		t.Fatal("restart did not clean crash leftovers")
	}
	blocked := filepath.Join(t.TempDir(), "not-a-directory")
	os.WriteFile(blocked, []byte("file"), 0600)
	Images = NewImageCache(blocked, 1<<20)
	if !bytes.Equal(loadImage(t, srv.URL, 24).Data, data) {
		t.Fatal("disk error blocked image")
	}
}

// A bounded cache drops the least recently used records, counts shared blobs
// once and honours Off without affecting the normal network path.
func TestImageCacheLimitAndLRU(t *testing.T) {
	c, clock := cachedImages(t)
	data := imageBytes(t, 24, 9)
	var count atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { count.Add(1); w.Write(data) }))
	defer srv.Close()
	for _, key := range []string{"a", "b", "c", "d", "e"} {
		clock.Add(1)
		loadImage(t, srv.URL+"/"+key, 24)
	}
	clock.Add(1)
	loadImage(t, srv.URL+"/a", 24)
	limit := c.Size() - 1
	c.SetLimit(limit)
	if c.Size() > limit {
		t.Fatal("cache exceeded new limit")
	}
	before := count.Load()
	loadImage(t, srv.URL+"/a", 24)
	if count.Load() != before {
		t.Fatal("evicted recently used picture")
	}
	loadImage(t, srv.URL+"/b", 24)
	if count.Load() == before {
		t.Fatal("kept the oldest entry")
	}
	c.SetLimit(0)
	loadImage(t, srv.URL+"/a", 24)
	loadImage(t, srv.URL+"/a", 24)
	if c.Size() != 0 || len(mustGlob(t, c.dir, "*.blob")) != 0 {
		t.Fatal("Off retained disk data")
	}
}

// Freshness accounts for Age and Date and never changes query identities or
// turns a later no-store/no-cache directive into a cacheable representation.
func TestImagePolicy(t *testing.T) {
	now := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	h := http.Header{"Cache-Control": {"max-age=60"}, "Age": {"30"}, "Date": {now.Add(-40 * time.Second).Format(http.TimeFormat)}}
	until, allow, noStore := imagePolicy(h, now, false)
	if until != now.Add(20*time.Second) || !allow || noStore {
		t.Fatal("incorrect response age")
	}
	expires := http.Header{"Date": {now.Add(-40 * time.Second).Format(http.TimeFormat)}, "Expires": {now.Add(20 * time.Second).Format(http.TimeFormat)}}
	if until, _, _ := imagePolicy(expires, now, false); until != now.Add(20*time.Second) {
		t.Fatal("Expires subtracted the response age twice")
	}
	h.Add("Cache-Control", "no-store, no-cache")
	until, allow, noStore = imagePolicy(h, now, false)
	if until != now || allow || !noStore {
		t.Fatal("ignored secondary cache directives")
	}
}

// Local covers stay ordinary file reads: remote thumbnail identities must not
// let two local files share an empty content key or write them into disk cache.
func TestImageCacheLeavesLocalFilesAlone(t *testing.T) {
	c, _ := cachedImages(t)
	for i := range 2 {
		path := filepath.Join(t.TempDir(), "cover.png")
		data := imageBytes(t, 64, uint8(i))
		if e := os.WriteFile(path, data, 0600); e != nil {
			t.Fatal(e)
		}
		req := RequestImage(FileURL(path), 16)
		result, e := req.Load()
		if e != nil || !bytes.Equal(result.Data, data) {
			t.Fatal("file load changed", e)
		}
		req.KeepVariant(result, 16, imageBytes(t, 16, uint8(i)))
		if _, ok := req.Variant(result, 16); ok {
			t.Fatal("local files entered remote thumbnail store")
		}
	}
	if c.Size() != 0 {
		t.Fatal("local artwork occupied remote disk cache")
	}
}

// A no-store update removes a formerly cached original and its thumbnails,
// rather than leaving a previous private representation on disk.
func TestImageCacheNoStoreRemovesPreviousVariants(t *testing.T) {
	c, clock := cachedImages(t)
	data := imageBytes(t, 64, 12)
	var private atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if private.Load() {
			w.Header().Set("Cache-Control", "no-store")
		} else {
			w.Header().Set("Cache-Control", "max-age=1")
		}
		w.Write(data)
	}))
	defer srv.Close()
	req := RequestImage(srv.URL, 64)
	result := loadImage(t, srv.URL, 64)
	req.KeepVariant(result, 16, imageBytes(t, 16, 12))
	clock.Add(2)
	private.Store(true)
	fresh, e := req.Refresh()
	if e != nil || !fresh.NoStore {
		t.Fatal("no-store update failed", e)
	}
	if c.Size() != 0 || len(mustGlob(t, c.dir, "*.blob")) != 0 {
		t.Fatal("old original or thumbnail survived no-store update")
	}
}
