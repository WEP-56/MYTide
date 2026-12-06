package app

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"net/url"
	"runtime"
	"sync/atomic"
	"testing"
	"time"

	"mygo-music/internal/music"
)

func imageDiskForTest(t *testing.T) (string, *music.ImageCache) {
	t.Helper()
	dir := t.TempDir()
	cache := music.NewImageCache(dir, 4<<20)
	previous := music.Images
	music.Images = cache
	t.Cleanup(func() { music.Images = previous })
	return dir, cache
}
func diskCover(t *testing.T, shade uint8) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 800, 800))
	for y := range 800 {
		for x := range 800 {
			img.SetRGBA(x, y, color.RGBA{shade, uint8(x), uint8(y), 255})
		}
	}
	var b bytes.Buffer
	if e := png.Encode(&b, img); e != nil {
		t.Fatal(e)
	}
	return b.Bytes()
}
func artPosts() (*artCache, chan func()) {
	posts := make(chan func(), 16)
	return newArtCache(func(f func()) { posts <- f }), posts
}

// Covers loaded in a new application cache reuse both their source and resized
// compressed thumbnail; a larger view still gets enough source pixels.
func TestArtworkDiskRestartAcrossViews(t *testing.T) {
	dir, _ := imageDiskForTest(t)
	data := diskCover(t, 80)
	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { requests.Add(1); w.Write(data) }))
	defer srv.Close()
	c, posts := artPosts()
	key := sized(srv.URL, 96)
	c.get(key, false)
	runPost(t, posts)
	first := c.get(key, false)
	if first == nil || first.failed {
		t.Fatal("initial thumbnail did not load")
	}
	request := music.RequestImage(srv.URL, 96)
	result, e := request.Load()
	if e != nil {
		t.Fatal(e)
	}
	small, ok := request.Variant(result, 96)
	if !ok || coverPixels(small) != 96*96 {
		t.Fatal("did not persist resized thumbnail")
	}
	music.Images = music.NewImageCache(dir, 4<<20)
	reopened, posts := artPosts()
	reopened.get(key, false)
	runPost(t, posts)
	if second := reopened.get(key, false); second == nil || second.failed {
		t.Fatal("reopened cover did not load")
	}
	reopened.get(sized(srv.URL, 600), true)
	runPost(t, posts)
	big := reopened.get(sized(srv.URL, 600), true)
	if big == nil || big.backdrop == nil {
		t.Fatal("playing cover did not load from shared source")
	}
	w, _ := big.bmp.Size()
	if w < 600 {
		t.Fatal("small thumbnail supplied playing cover")
	}
	if requests.Load() != 1 {
		t.Fatalf("different views and restart fetched %d times", requests.Load())
	}
}

// Revalidating an unchanged picture keeps the existing bitmap; a changed
// response updates it after displaying the old public cover during the fetch.
func TestArtworkDiskRefreshUpdatesWithoutBlanking(t *testing.T) {
	imageDiskForTest(t)
	one, two := diskCover(t, 20), diskCover(t, 200)
	var version, requests atomic.Int32
	version.Store(1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		w.Header().Set("Cache-Control", "max-age=0")
		if version.Load() == 1 && r.Header.Get("If-None-Match") == "\"one\"" {
			w.WriteHeader(304)
			return
		}
		if version.Load() == 1 {
			w.Header().Set("ETag", "\"one\"")
			w.Write(one)
		} else {
			w.Header().Set("ETag", "\"two\"")
			w.Write(two)
		}
	}))
	defer srv.Close()
	c, posts := artPosts()
	now := time.Now()
	c.now = func() time.Time { return now }
	key := sized(srv.URL, 96)
	c.get(key, false)
	runPost(t, posts)
	first := c.get(key, false)
	size := c.size
	now = now.Add(2 * time.Minute)
	if got := c.get(key, false); got != first {
		t.Fatal("blanked old public cover during validation")
	}
	runPost(t, posts)
	if current := c.get(key, false); current != first || c.size != size {
		t.Fatal("304 decoded/replaced bitmap or double-counted cache size")
	}
	version.Store(2)
	now = now.Add(2 * time.Minute)
	if c.get(key, false) != first {
		t.Fatal("blanked old image before new data arrived")
	}
	runPost(t, posts)
	if current := c.get(key, false); current == nil || current.bmp == first.bmp || current.digest == first.digest {
		t.Fatal("updated cover stayed hidden behind RAM cache")
	}
	if requests.Load() != 3 {
		t.Fatalf("unexpected refresh requests: %d", requests.Load())
	}
}

// A token change changes the in-memory identity too, so a fresh RAM hit for
// one account cannot bypass the disk cache's credential isolation.
func TestArtworkDiskMemoryAuthIsolation(t *testing.T) {
	imageDiskForTest(t)
	one, two := diskCover(t, 1), diskCover(t, 2)
	token := "first"
	previous := music.ImageHeaders
	music.ImageHeaders = func(_ *url.URL) map[string]string { return map[string]string{"Cookie": token} }
	t.Cleanup(func() { music.ImageHeaders = previous })
	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.Header.Get("Cookie") == "first" {
			w.Write(one)
		} else {
			w.Write(two)
		}
	}))
	defer srv.Close()
	c, posts := artPosts()
	key := sized(srv.URL, 96)
	c.get(key, false)
	runPost(t, posts)
	first := c.get(key, false)
	token = "second"
	if c.get(key, false) != nil {
		t.Fatal("new account displayed old account's RAM entry")
	}
	runPost(t, posts)
	second := c.get(key, false)
	if second == nil || second.bmp == first.bmp || requests.Load() != 2 {
		t.Fatal("account pictures were not separated")
	}
}

// A pre-clear completion cannot overwrite a new-generation image, while
// clearing only the disk leaves already displayed memory covers visible.
func TestArtworkDiskClearIgnoresOldCompletion(t *testing.T) {
	_, cache := imageDiskForTest(t)
	one, two := diskCover(t, 10), diskCover(t, 20)
	entered, release := make(chan struct{}), make(chan struct{})
	var count atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if count.Add(1) == 1 {
			close(entered)
			<-release
			w.Write(one)
		} else {
			w.Write(two)
		}
	}))
	defer srv.Close()
	c, posts := artPosts()
	key := sized(srv.URL, 96)
	c.get(key, false)
	<-entered
	cache.Clear()
	c.get(key, false)
	runPost(t, posts)
	fresh := c.get(key, false)
	close(release)
	runPost(t, posts)
	if fresh == nil || c.get(key, false) != fresh {
		t.Fatal("old completion replaced the post-clear cover")
	}
	cache.Clear()
	if c.get(key, false) != fresh {
		t.Fatal("disk clear blanked displayed cover")
	}
	if cache.Size() != 0 {
		t.Fatal("clear was undone")
	}
}

// A no-store cover is retained by its visible bitmap, not by a strong cache
// reference to compressed bytes; GC of the artwork wrapper cannot trigger a
// second download every frame while the bitmap is still in the scene.
func TestArtworkNoStoreRetainsOnlyDisplayedBitmap(t *testing.T) {
	_, disk := imageDiskForTest(t)
	data := diskCover(t, 40)
	var count atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count.Add(1)
		w.Header().Set("Cache-Control", "no-store")
		w.Write(data)
	}))
	defer srv.Close()
	c, posts := artPosts()
	key := sized(srv.URL, 96)
	c.get(key, false)
	runPost(t, posts)
	art := c.get(key, false)
	if art == nil {
		t.Fatal("no-store cover did not load")
	}
	bmp := art.bmp
	art = nil
	runtime.GC()
	if current := c.get(key, false); current == nil || current.bmp != bmp {
		t.Fatal("visible no-store bitmap was fetched again")
	}
	runtime.KeepAlive(bmp)
	if c.art[key].bmp != nil || disk.Size() != 0 || count.Load() != 1 {
		t.Fatal("no-store body persisted beyond its visible bitmap")
	}
}

// Rapid limit changes and a clear keep their action order instead of racing
// background jobs that could leave the wrong limit or remove newer downloads.
func TestArtworkDiskSettingsActionOrder(t *testing.T) {
	_, cache := imageDiskForTest(t)
	data := diskCover(t, 80)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write(data) }))
	defer srv.Close()
	posts := make(chan func(), 8)
	a := newTestApp()
	a.imageCache = cache
	a.postFn = func(f func()) { posts <- f }
	a.settings.ArtworkCacheMB = 0
	a.applyImageCacheLimit()
	a.settings.ArtworkCacheMB = 512
	a.applyImageCacheLimit()
	a.clearImageCache()

	// Off must finish before enabling the cache; hold its UI completion to
	// make the intermediate state deterministic without timing assumptions.
	var done func()
	select {
	case done = <-posts:
	case <-time.After(5 * time.Second):
		t.Fatal("limit change did not finish")
	}
	if _, e := music.RequestImage(srv.URL, 96).Load(); e != nil {
		t.Fatal(e)
	}
	if cache.Size() != 0 {
		t.Fatal("cache was enabled before the earlier Off action finished")
	}
	done()
	select {
	case done = <-posts:
	case <-time.After(5 * time.Second):
		t.Fatal("enabling cache did not finish")
	}
	if _, e := music.RequestImage(srv.URL, 96).Load(); e != nil {
		t.Fatal(e)
	}
	if cache.Size() == 0 {
		t.Fatal("later capacity choice did not take effect")
	}
	done() // the queued clear can now start
	runPost(t, posts)
	if cache.Size() != 0 || a.imageCacheUsed != 0 {
		t.Fatal("last clear action did not remove the stored artwork")
	}
}

// A public cover can remain visible through a temporary outage, but a later
// 403 must revoke its decoded RAM copy as well as the on-disk representation.
func TestArtworkDiskRevokedCover(t *testing.T) {
	_, cache := imageDiskForTest(t)
	data := diskCover(t, 32)
	var status atomic.Int32
	status.Store(200)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "max-age=0")
		w.WriteHeader(int(status.Load()))
		if status.Load() == 200 {
			w.Write(data)
		}
	}))
	defer srv.Close()
	c, posts := artPosts()
	now := time.Now()
	c.now = func() time.Time { return now }
	key := sized(srv.URL, 96)
	c.get(key, false)
	runPost(t, posts)
	first := c.get(key, false)
	if first == nil || first.failed {
		t.Fatal("initial cover did not load")
	}
	status.Store(503)
	now = now.Add(2 * time.Minute)
	c.get(key, false)
	runPost(t, posts)
	if c.get(key, false) != first {
		t.Fatal("temporary outage discarded decoded cover")
	}
	status.Store(403)
	now = now.Add(2 * time.Minute)
	c.get(key, false)
	runPost(t, posts)
	if got := c.get(key, false); got == nil || !got.failed || got.bmp != nil {
		t.Fatal("revoked image survived in memory")
	}
	if cache.Size() != 0 {
		t.Fatal("revoked image survived on disk")
	}
}
