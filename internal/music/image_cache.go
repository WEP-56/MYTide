package music

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	_ "golang.org/x/image/webp"
)

// Images is installed before views or player workers start. A nil cache keeps
// the ordinary fetch path, including in tests and without a cache directory.
var Images *ImageCache

// ImageRequest snapshots the headers once: a token changing during a fetch
// must not put one account's response under another account's cache key.
// Neither headers nor URLs (which can contain signed tokens) are saved on disk.
type ImageRequest struct {
	url, key, family, scope string
	size                    int
	headers                 http.Header
	parsed                  *url.URL
	cache                   *ImageCache
	generation              uint64
}

// ImageResult is compressed image data with the next time the view should
// check it. An expired public response may paint first and validate in the
// background; private, no-cache and must-revalidate responses may not.
type ImageResult struct {
	Data                       []byte
	CheckAt                    time.Time
	Stale, AllowStale, NoStore bool
	digest                     string
	entryKey                   string
	cache                      *ImageCache
	generation                 uint64
}

// RequestImage retains a size template as the family identity. Only this
// explicit relationship permits a larger server thumbnail to supply a smaller
// one; arbitrary query parameters, signatures and image versions stay intact.
func RequestImage(raw string, px int) ImageRequest {
	if px <= 0 {
		px = placeholderSize
	}
	u := SizedImage(raw, px)
	h := make(http.Header)
	h.Set("User-Agent", Agent)
	parsed, _ := url.Parse(u)
	if parsed != nil && ImageHeaders != nil {
		for k, v := range ImageHeaders(parsed) {
			h.Set(k, v)
		}
	}
	keys := make([]string, 0, len(h))
	for k := range h {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	var identity strings.Builder
	for _, k := range keys {
		identity.WriteString(k)
		identity.WriteByte(0)
		for _, v := range h[k] {
			identity.WriteString(v)
			identity.WriteByte(0)
		}
	}
	scope := imageHash([]byte(identity.String()))
	r := ImageRequest{url: u, key: imageHash([]byte(u + "\x00" + scope)), family: imageHash([]byte(raw + "\x00" + scope)), scope: scope, size: px, headers: h, parsed: parsed, cache: Images}
	if r.cache != nil {
		r.generation = r.cache.generation.Load()
	}
	return r
}

// MemoryKey extends the existing sized key only where necessary, so local
// files and public, uncached requests keep their existing identities.
func (r ImageRequest) MemoryKey(key string) string {
	if len(r.headers) > 1 || r.headers.Get("User-Agent") != Agent {
		key += "@" + r.scope
	}

	return key
}

// Current rejects a completion from before Clear or a cache-limit change.
func (r ImageRequest) Current() bool {
	return r.cache == nil || r.generation == r.cache.generation.Load()
}

// Load returns a fresh response, or an eligible stale response immediately.
// Call Refresh for Stale results to validate without blanking the old cover.
func (r ImageRequest) Load() (ImageResult, error)    { return r.load(true) }
func (r ImageRequest) Refresh() (ImageResult, error) { return r.load(false) }
func (r ImageRequest) load(stale bool) (ImageResult, error) {
	if path, ok := PathOf(r.url); ok {
		b, e := os.ReadFile(path)
		return ImageResult{Data: b, CheckAt: time.Now().Add(24 * time.Hour), AllowStale: true, digest: imageHash(b)}, e
	}
	if r.cache != nil {
		return r.cache.load(r, stale)
	}
	return r.network(nil)
}

func imageHash(b []byte) string { s := sha256.Sum256(b); return hex.EncodeToString(s[:]) }
func validImageKey(s string) bool {
	if len(s) != 64 {
		return false
	}
	_, e := hex.DecodeString(s)
	return e == nil
}

// imageEntry references a content-addressed blob. Different URLs and derived
// sizes with identical bytes take one blob; request identities remain separate.
type imageEntry struct {
	Key          string    `json:"key"`
	Family       string    `json:"family,omitempty"`
	Blob         string    `json:"blob"`
	Size         int       `json:"size,omitempty"`
	Pixels       int       `json:"pixels,omitempty"`
	Bytes        int64     `json:"bytes"`
	Until        time.Time `json:"until"`
	Used         time.Time `json:"used"`
	AllowStale   bool      `json:"allowStale"`
	ETag         string    `json:"etag,omitempty"`
	Modified     string    `json:"modified,omitempty"`
	CacheControl string    `json:"cacheControl,omitempty"`
	Expires      string    `json:"expires,omitempty"`
	Parent       string    `json:"parent,omitempty"`
	// saved is the last persisted access time; hits update memory immediately,
	// but at most one metadata write per minute, rather than per frame or hit.
	saved     time.Time
	metaBytes int64
}
type imageFlight struct {
	done   chan struct{}
	result ImageResult
	err    error
}

// ImageCache keeps bounded, compressed remote artwork and derived thumbnails.
// All its disk methods run on workers. No network or decode runs under mu;
// the UI only reads the atomic generation when constructing request identities.
type ImageCache struct {
	dir        string
	mu         sync.Mutex
	limit      int64
	ready      bool
	entries    map[string]*imageEntry
	families   map[string]map[string]*imageEntry
	flights    map[string]*imageFlight
	generation atomic.Uint64
	now        func() time.Time
}

func NewImageCache(dir string, limit int64) *ImageCache {
	return &ImageCache{dir: dir, limit: max(0, limit), entries: map[string]*imageEntry{}, families: map[string]map[string]*imageEntry{}, flights: map[string]*imageFlight{}, now: time.Now}
}

func (c *ImageCache) initLocked() {
	if c.ready {
		return
	}
	c.ready = true
	files, err := os.ReadDir(c.dir)
	if err != nil {
		return
	}
	for _, f := range files {
		if f.IsDir() {
			continue
		}
		name := f.Name()
		if strings.HasSuffix(name, ".part") {
			_ = os.Remove(filepath.Join(c.dir, name))
			continue
		}
		key, ok := strings.CutSuffix(name, ".json")
		if !ok || !validImageKey(key) {
			continue
		}
		b, e := os.ReadFile(filepath.Join(c.dir, name))
		var entry imageEntry
		if e != nil || json.Unmarshal(b, &entry) != nil || entry.Key != key || !validImageKey(entry.Blob) || entry.Bytes <= 0 {
			_ = os.Remove(filepath.Join(c.dir, name))
			continue
		}
		st, e := os.Stat(c.blobPath(entry.Blob))
		if e != nil || st.Size() != entry.Bytes {
			_ = os.Remove(filepath.Join(c.dir, name))
			continue
		}
		entry.metaBytes = int64(len(b))
		entry.saved = entry.Used
		c.putLocked(&entry)
	}
	c.pruneLocked()
	used := map[string]bool{}
	for _, e := range c.entries {
		used[e.Blob] = true
	}
	for _, f := range files {
		key, ok := strings.CutSuffix(f.Name(), ".blob")
		if ok && validImageKey(key) && !used[key] {
			_ = os.Remove(c.blobPath(key))
		}
	}
}
func (c *ImageCache) blobPath(key string) string { return filepath.Join(c.dir, key+".blob") }
func (c *ImageCache) metaPath(key string) string { return filepath.Join(c.dir, key+".json") }

func (c *ImageCache) load(r ImageRequest, stale bool) (ImageResult, error) {
	c.mu.Lock()
	c.initLocked()
	now := c.now()
	var old *imageEntry
	if c.limit > 0 && r.Current() {
		old = c.entries[r.key]
		// Prefer the exact size, then the smallest fresh larger thumbnail in the
		// same explicit family. Never use a smaller picture for a large cover.
		if old == nil || !now.Before(old.Until) {
			for _, e := range c.families[r.family] {
				if r.size > 0 && e.Family == r.family && e.Size >= r.size && e.Pixels >= r.size && now.Before(e.Until) && (old == nil || !now.Before(old.Until) || e.Size < old.Size) {
					old = e
				}
			}
		}
		if old != nil && (now.Before(old.Until) || stale && old.AllowStale) {
			if b, ok := c.readLocked(old); ok {
				res := c.result(r, old, b)
				res.Stale = !now.Before(old.Until)
				c.mu.Unlock()
				return res, nil
			}
			old = nil
		}
		// Validators name a representation at one exact URL, not a different
		// resolution chosen from the same family.
		if old != nil && old.Key != r.key {
			old = nil
		}
	}
	flightKey := fmt.Sprintf("%s/%d", r.key, r.generation)
	if f := c.flights[flightKey]; f != nil {
		c.mu.Unlock()
		<-f.done
		return f.result, f.err
	}
	f := &imageFlight{done: make(chan struct{})}
	c.flights[flightKey] = f
	if old != nil {
		snapshot := *old
		old = &snapshot
	}
	c.mu.Unlock()
	res, err := r.network(old)
	if err != nil && old != nil && old.AllowStale {
		c.mu.Lock()
		if e := c.entries[r.key]; e != nil && e.Blob == old.Blob && r.Current() {
			if b, ok := c.readLocked(e); ok {
				res = c.result(r, e, b)
				res.Stale = false
				res.CheckAt = c.now().Add(time.Minute)
				err = nil
			}
		}
		c.mu.Unlock()
	}
	c.mu.Lock()
	f.result, f.err = res, err
	delete(c.flights, flightKey)
	close(f.done)
	c.mu.Unlock()
	return res, err
}
func (c *ImageCache) result(r ImageRequest, e *imageEntry, b []byte) ImageResult {
	return ImageResult{Data: b, CheckAt: e.Until, AllowStale: e.AllowStale, digest: e.Blob, entryKey: e.Key, cache: c, generation: r.generation}
}
func (c *ImageCache) readLocked(e *imageEntry) ([]byte, bool) {
	b, err := os.ReadFile(c.blobPath(e.Blob))
	if err != nil || imageHash(b) != e.Blob {
		c.dropLocked(e.Key)
		return nil, false
	}
	e.Used = c.now()
	if e.Used.Sub(e.saved) >= time.Minute {
		c.saveMetaLocked(e)
	}
	return b, true
}

// LoadWallpaper fetches the source representation for a desktop wallpaper.
// Windows requires a local file and may cache it, so only public artwork with
// policy that permits ordinary persistence can leave the application.
// Use no thumbnail cache/disk writes on this path until policy is known.
func (r ImageRequest) LoadWallpaper(ctx context.Context) (ImageResult, error) {
	if r.private() {
		return ImageResult{}, errors.New("authenticated artwork is not a desktop picture")
	}
	if path, ok := PathOf(r.url); ok {
		if !filepath.IsAbs(path) || strings.HasPrefix(path, `\\`) || strings.HasPrefix(path, "//") {
			return ImageResult{}, errors.New("network path is not a local picture")
		}
		if st, err := os.Stat(path); err != nil || !st.Mode().IsRegular() || st.Size() <= 0 || st.Size() > maxFetch {
			return ImageResult{}, errors.New("not a bounded artwork file")
		}
		file, err := os.Open(path)
		if err != nil {
			return ImageResult{}, err
		}
		defer file.Close()
		st, err := file.Stat()
		if err != nil || !st.Mode().IsRegular() || st.Size() > maxFetch {
			return ImageResult{}, errors.New("not a bounded artwork file")
		}
		b, err := io.ReadAll(io.LimitReader(file, maxFetch+1))
		if err != nil || len(b) > maxFetch {
			return ImageResult{}, errors.New("cannot read artwork file")
		}
		return ImageResult{Data: b, AllowStale: true, CheckAt: time.Now().Add(10 * time.Minute)}, nil
	}
	// A normal cover view may already have fetched the same original URL.
	// Only an exact, untransformed, fresh public representation can pass;
	// never use a cached thumbnail or a stale policy decision for Windows.
	if c := r.cache; c != nil && r.Current() {
		c.mu.Lock()
		c.initLocked()
		if e := c.entries[r.key]; e != nil && e.Parent == "" && e.AllowStale && c.now().Before(e.Until) {
			if data, ok := c.readLocked(e); ok {
				res := c.result(r, e, data)
				c.mu.Unlock()
				return res, nil
			}
		}
		c.mu.Unlock()
	}
	r.cache = nil
	result, err := r.networkContext(ctx, nil)
	if err == nil && (!result.AllowStale || result.NoStore) {
		return ImageResult{}, errors.New("source policy does not allow desktop artwork")
	}
	return result, err
}

func (r ImageRequest) network(old *imageEntry) (ImageResult, error) {
	return r.networkContext(context.Background(), old)
}

func (r ImageRequest) networkContext(ctx context.Context, old *imageEntry) (ImageResult, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", r.url, nil)
	if err != nil {
		return ImageResult{}, err
	}
	req.Header = r.headers.Clone()
	if old != nil {
		if old.ETag != "" {
			req.Header.Set("If-None-Match", old.ETag)
		}
		if old.Modified != "" {
			req.Header.Set("If-Modified-Since", old.Modified)
		}
	}
	extra := map[string]string{}
	for k, v := range r.headers {
		extra[k] = strings.Join(v, ", ")
	}
	response, err := HeadersStay(fetchClient, req.URL.Hostname(), extra).Do(req)
	if err != nil {
		return ImageResult{}, err
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusUnauthorized || response.StatusCode == http.StatusForbidden || response.StatusCode == http.StatusNotFound || response.StatusCode == http.StatusGone {
		if r.cache != nil {
			r.cache.forget(r, "")
		}
		return ImageResult{}, &imageHTTPError{response.Status, response.StatusCode}
	}
	now := time.Now()
	if r.cache != nil {
		now = r.cache.now()
	}
	h := response.Header
	if response.StatusCode == http.StatusNotModified && old != nil && r.cache != nil {
		r.cache.mu.Lock()
		entry := r.cache.entries[r.key]
		if entry != nil && entry.Blob == old.Blob && r.Current() {
			if b, ok := r.cache.readLocked(entry); ok {
				// Missing 304 fields preserve the stored freshness policy, including
				// no-cache and max-age, rather than silently extending it to a day.
				policy := h.Clone()
				if policy.Get("Cache-Control") == "" {
					policy.Set("Cache-Control", entry.CacheControl)
				}
				if policy.Get("Expires") == "" {
					policy.Set("Expires", entry.Expires)
				}
				until, allow, noStore := imagePolicy(policy, now, r.private())
				e := *entry
				e.Until, e.AllowStale = until, allow
				e.CacheControl, e.Expires = strings.Join(policy.Values("Cache-Control"), ","), policy.Get("Expires")
				if v := h.Get("ETag"); v != "" {
					e.ETag = v
				}
				if v := h.Get("Last-Modified"); v != "" {
					e.Modified = v
				}
				result := r.cache.result(r, &e, b)
				result.NoStore = noStore
				if noStore {
					r.cache.forgetLocked(r.key)
				} else {
					r.cache.putLocked(&e)
					r.cache.saveMetaLocked(&e)
				}
				r.cache.mu.Unlock()
				return result, nil
			}
		}
		r.cache.mu.Unlock()
		// A cache clear/corrupt file during validation requires a full response.
		return r.network(nil)
	}
	if response.StatusCode != http.StatusOK {
		return ImageResult{}, &imageHTTPError{response.Status, response.StatusCode}
	}
	b, err := io.ReadAll(io.LimitReader(response.Body, maxFetch+1))
	if err != nil {
		return ImageResult{}, err
	}
	if len(b) > maxFetch {
		return ImageResult{}, fmt.Errorf("image exceeds %d bytes", maxFetch)
	}
	until, allow, noStore := imagePolicy(h, now, r.private())
	result := ImageResult{Data: b, CheckAt: until, AllowStale: allow, NoStore: noStore, digest: imageHash(b), entryKey: r.key, cache: r.cache, generation: r.generation}
	if r.cache != nil {
		// Header validation avoids storing HTML errors as covers. The drawing
		// layer reports a later decode failure through Forget as well.
		cfg, _, err := image.DecodeConfig(bytes.NewReader(b))
		if err != nil {
			return ImageResult{}, err
		}
		e := &imageEntry{Key: r.key, Family: r.family, Blob: result.digest, Size: r.size, Pixels: max(cfg.Width, cfg.Height), Bytes: int64(len(b)), Until: until, Used: now, AllowStale: allow, ETag: h.Get("ETag"), Modified: h.Get("Last-Modified"), CacheControl: strings.Join(h.Values("Cache-Control"), ","), Expires: h.Get("Expires")}
		r.cache.mu.Lock()
		if noStore {
			if r.Current() {
				r.cache.forgetLocked(r.key)
			}
		} else {
			r.cache.keepLocked(r.generation, e, b)
		}
		r.cache.mu.Unlock()
	}
	return result, nil
}

// imagePolicy uses response freshness, or a day for ordinary immutable-looking
// artwork without explicit policy. Private/no-cache/must-revalidate data never
// takes the stale-while-checking or stale-on-error path. No-store and Vary:* are
// never written to disk. Credentials themselves are not metadata.
func imagePolicy(h http.Header, now time.Time, private bool) (time.Time, bool, bool) {
	lifetime := 24 * time.Hour
	allow := !private
	noStore := false
	maxAgeSet := false
	for _, part := range strings.Split(strings.Join(h.Values("Cache-Control"), ","), ",") {
		key, val, _ := strings.Cut(strings.TrimSpace(strings.ToLower(part)), "=")
		switch key {
		case "no-store":
			noStore = true
		case "no-cache":
			lifetime = 0
			allow = false
			maxAgeSet = true
		case "must-revalidate", "private":
			allow = false
		case "max-age":
			if n, e := strconv.ParseInt(strings.Trim(val, "\""), 10, 64); e == nil && !maxAgeSet {
				lifetime = time.Duration(max(0, min(n, int64(365*24*3600)))) * time.Second
				maxAgeSet = true
			}
		}
	}
	// no-cache applies regardless of directive ordering.
	for _, part := range strings.Split(strings.Join(h.Values("Cache-Control"), ","), ",") {
		if strings.TrimSpace(strings.ToLower(strings.SplitN(part, "=", 2)[0])) == "no-cache" {
			lifetime = 0
		}
	}
	// Expires gives an absolute end: measure its lifetime from Date before
	// subtracting age, so an older response does not lose that age twice.
	date, dateErr := http.ParseTime(h.Get("Date"))
	if !maxAgeSet {
		if expires, e := http.ParseTime(h.Get("Expires")); e == nil {
			base := now
			if dateErr == nil {
				base = date
			}
			lifetime = max(0, expires.Sub(base))
		}
	}
	age := time.Duration(0)
	if n, e := strconv.ParseInt(h.Get("Age"), 10, 64); e == nil {
		age = time.Duration(max(0, min(n, int64(365*24*3600)))) * time.Second
	}
	if dateErr == nil {
		age = max(age, max(0, now.Sub(date)))
	}
	for _, v := range strings.Split(strings.Join(h.Values("Vary"), ","), ",") {
		if strings.TrimSpace(v) == "*" {
			noStore = true
		}
	}
	return now.Add(max(0, lifetime-age)), allow && !noStore, noStore
}

// Variant reuses the encoded display-size copy, keyed by raw content and size.
// It is checked only after Load has decided whether the source is reusable.
func (r ImageRequest) Variant(result ImageResult, px int) ([]byte, bool) {
	if r.cache == nil || result.cache != r.cache || result.digest == "" || result.generation != r.generation || result.NoStore || px <= 0 {
		return nil, false
	}
	key := imageHash([]byte("variant-v1\x00" + r.scope + "\x00" + result.digest + fmt.Sprint("/", px)))
	c := r.cache
	c.mu.Lock()
	defer c.mu.Unlock()
	c.initLocked()
	if c.limit <= 0 || !r.Current() {
		return nil, false
	}
	if e := c.entries[key]; e != nil {
		return c.readLocked(e)
	}
	return nil, false
}
func (r ImageRequest) KeepVariant(result ImageResult, px int, b []byte) {
	if r.cache == nil || result.cache != r.cache || result.digest == "" || result.generation != r.generation || result.NoStore || px <= 0 || bytes.Equal(b, result.Data) {
		return
	}
	key := imageHash([]byte("variant-v1\x00" + r.scope + "\x00" + result.digest + fmt.Sprint("/", px)))
	e := &imageEntry{Key: key, Blob: imageHash(b), Bytes: int64(len(b)), Parent: result.digest, Until: result.CheckAt, Used: r.cache.now()}
	c := r.cache
	c.mu.Lock()
	defer c.mu.Unlock()
	c.keepLocked(r.generation, e, b)
}

// Forget removes a representation that failed the full image decoder, but not
// a newer response another worker may already have installed.
func (r ImageRequest) Forget(result ImageResult) {
	if r.cache != nil {
		if result.entryKey != "" {
			r.key = result.entryKey
		}
		r.cache.forget(r, result.digest)
	}
}
func (c *ImageCache) forget(r ImageRequest, digest string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.initLocked()
	if e := c.entries[r.key]; e != nil && r.Current() && (digest == "" || e.Blob == digest) {
		c.forgetLocked(e.Key)
	}
}
func (c *ImageCache) keepLocked(generation uint64, e *imageEntry, b []byte) {
	c.initLocked()
	if generation != c.generation.Load() || c.limit <= 0 || int64(len(b)) > c.limit/4 {
		return
	}
	if os.MkdirAll(c.dir, 0o700) != nil {
		return
	}
	if old, err := os.ReadFile(c.blobPath(e.Blob)); err != nil || imageHash(old) != e.Blob {
		if atomicImageWrite(c.blobPath(e.Blob), b) != nil {
			return
		}
	}
	if !c.saveMetaLocked(e) {
		c.removeBlobIfUnusedLocked(e.Blob)
		return
	}
	previous := c.entries[e.Key]
	c.putLocked(e)
	if previous != nil && previous.Blob != e.Blob {
		c.removeBlobIfUnusedLocked(previous.Blob)
	}
	c.pruneLocked()
}
func (c *ImageCache) saveMetaLocked(e *imageEntry) bool {
	b, err := json.Marshal(e)
	if err != nil {
		return false
	}
	if atomicImageWrite(c.metaPath(e.Key), b) != nil {
		return false
	}
	e.saved = e.Used
	e.metaBytes = int64(len(b))
	return true
}
func atomicImageWrite(path string, b []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), "image-*.part")
	if err != nil {
		return err
	}
	name := f.Name()
	defer os.Remove(name)
	if _, err = f.Write(b); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(name, path)
}
func (c *ImageCache) putLocked(e *imageEntry) {
	if old := c.entries[e.Key]; old != nil && old.Family != "" {
		delete(c.families[old.Family], e.Key)
		if len(c.families[old.Family]) == 0 {
			delete(c.families, old.Family)
		}
	}
	c.entries[e.Key] = e
	if e.Family != "" {
		if c.families[e.Family] == nil {
			c.families[e.Family] = map[string]*imageEntry{}
		}
		c.families[e.Family][e.Key] = e
	}
}
func (c *ImageCache) dropMetaLocked(key string) {
	if old := c.entries[key]; old != nil && old.Family != "" {
		delete(c.families[old.Family], key)
		if len(c.families[old.Family]) == 0 {
			delete(c.families, old.Family)
		}
	}
	delete(c.entries, key)
	_ = os.Remove(c.metaPath(key))
}
func (c *ImageCache) removeBlobIfUnusedLocked(blob string) {
	for _, e := range c.entries {
		if e.Blob == blob {
			return
		}
	}
	_ = os.Remove(c.blobPath(blob))
}
func (c *ImageCache) dropLocked(key string) {
	old := c.entries[key]
	c.dropMetaLocked(key)
	if old != nil {
		c.removeBlobIfUnusedLocked(old.Blob)
	}
}
func (c *ImageCache) forgetLocked(key string) {
	old := c.entries[key]
	c.dropLocked(key)
	if old != nil {
		for k, e := range c.entries {
			if e.Parent == old.Blob {
				c.dropLocked(k)
			}
		}
	}
}
func (c *ImageCache) sizeLocked() int64 {
	var n int64
	seen := map[string]bool{}
	for _, e := range c.entries {
		n += e.metaBytes
		if !seen[e.Blob] {
			seen[e.Blob] = true
			n += e.Bytes
		}
	}
	return n
}
func (c *ImageCache) pruneLocked() {
	total := c.sizeLocked()
	if total <= c.limit {
		return
	}
	refs := map[string]int{}
	entries := make([]*imageEntry, 0, len(c.entries))
	for _, e := range c.entries {
		entries = append(entries, e)
		refs[e.Blob]++
	}
	slices.SortFunc(entries, func(a, b *imageEntry) int { return a.Used.Compare(b.Used) })
	for _, e := range entries {
		if total <= c.limit*3/4 {
			break
		}
		c.dropMetaLocked(e.Key)
		total -= e.metaBytes
		refs[e.Blob]--
		if refs[e.Blob] == 0 {
			total -= e.Bytes
			_ = os.Remove(c.blobPath(e.Blob))
		}
	}
}
func (c *ImageCache) Size() int64 {
	if c == nil {
		return 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.initLocked()
	return c.sizeLocked()
}
func (c *ImageCache) SetLimit(limit int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.generation.Add(1)
	c.initLocked()
	c.limit = max(0, limit)
	c.pruneLocked()
}

// Clear invalidates in-flight writes before unlinking entries. A download
// started before the click may still finish for its caller, but cannot refill
// the just-cleared disk cache or be joined by a new-generation request.
func (c *ImageCache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.generation.Add(1)
	c.initLocked()
	blobs := map[string]bool{}
	for key, e := range c.entries {
		blobs[e.Blob] = true
		c.dropMetaLocked(key)
	}
	for blob := range blobs {
		_ = os.Remove(c.blobPath(blob))
	}
}

// SourceKey merges loads of the exact response, including requests made by
// different consumers and local display sizes, with their captured auth scope.
func (r ImageRequest) SourceKey() string { return r.FlightKey(r.MemoryKey(r.url)) }

// FlightKey separates work started before and after a clear without blanking
// rendered covers that the memory cache still holds.
func (r ImageRequest) FlightKey(key string) string {
	if r.cache != nil {
		return fmt.Sprintf("%s@%d", key, r.generation)
	}
	return key
}
func (r ImageResult) Fingerprint() string { return r.digest }

func (r ImageRequest) private() bool {
	u, err := url.Parse(r.url)
	return len(r.headers) > 1 || r.headers.Get("User-Agent") != Agent || err == nil && u.User != nil
}

type imageHTTPError struct {
	status string
	code   int
}

func (e *imageHTTPError) Error() string { return e.status }

// ImageErrorAllowsStale also applies to decoded covers already held in RAM:
// a transient failure may keep them visible, but a revoked or deleted image
// must not survive just because its previous bytes are still decoded.
func ImageErrorAllowsStale(err error) bool {
	var status *imageHTTPError
	if !errors.As(err, &status) {
		return true
	}
	switch status.code {
	case http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusGone:
		return false
	}
	return true
}

// HeadersCurrent permits a view to reuse its parsed request while the plugin
// still supplies the same credentials. It deliberately checks the live header
// provider, so an account change cannot return another account's RAM bitmap.
func (r ImageRequest) HeadersCurrent() bool {
	if r.cache != Images || !r.Current() {
		return false
	}
	var live map[string]string
	if ImageHeaders != nil && r.parsed != nil {
		live = ImageHeaders(r.parsed)
	}
	count := 1 // the default User-Agent
	userAgent := Agent
	for k, v := range live {
		if r.headers.Get(k) != v {
			return false
		}
		if strings.EqualFold(k, "User-Agent") {
			userAgent = v
		} else {
			count++
		}
	}
	return len(r.headers) == count && r.headers.Get("User-Agent") == userAgent
}
