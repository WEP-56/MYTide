package app

import (
	"context"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

func saveWallpaperFixture(t *testing.T, path string, w, h int) color.RGBA {
	t.Helper()
	im := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			if (x+y)%2 == 0 {
				im.SetRGBA(x, y, color.RGBA{238, 41, 61, 255})
			} else {
				im.SetRGBA(x, y, color.RGBA{20, 201, 188, 255})
			}
		}
	}
	saveFrame(t, filepath.Dir(path), filepath.Base(path), im)
	return im.RGBAAt(w-1, h-1)
}

func TestWallpaperRenderFallbackAndArtwork(t *testing.T) {
	fallback := wallpaperFallback(1920, 1080)
	if fallback.Bounds().Size() != image.Pt(1920, 1080) || fallback.RGBAAt(1919, 1079).A != 255 {
		t.Fatal("missing opaque fallback")
	}
	path := filepath.Join(t.TempDir(), "picked.png")
	pixel := saveWallpaperFixture(t, path, 1600, 1101)
	job := wallpaperFrameJob{w: 1920, h: 1080, src: wallpaperSource{local: path}, ctx: context.Background()}
	rendered, remote, _ := renderWallpaperFrame(job)
	if remote || rendered.Bounds().Size() != image.Pt(1600, 1101) ||
		rendered.RGBAAt(1599, 1100) != pixel || rendered.RGBAAt(1598, 1100) == pixel {
		t.Fatal("original dimensions, edge color or high-frequency detail changed")
	}
	oversize := wallpaperFallback(99999, 99999)
	if b := oversize.Bounds().Size(); b.X*b.Y > 2710000 || b.X != b.Y {
		t.Fatal("oversize fallback not bounded")
	}
	if dir := os.Getenv("MM_FRAMES"); dir != "" {
		saveFrame(t, dir, "wallpaper-background.png", fallback)
		saveFrame(t, dir, "wallpaper-background-custom.png", rendered)
	}
}

func TestWallpaperRendererCoalescesAndCloses(t *testing.T) {
	entered := make(chan image.Rectangle, 1)
	exit := make(chan struct{})
	defer close(exit)
	r := newWallpaperRenderer(nil, func(_ string, im *image.RGBA, _ error, current func() bool) {
		entered <- im.Bounds()
		<-exit
	})
	defer r.Close()
	r.Update(wallpaperSource{}, wallpaperSource{}, 63, 19)
	select {
	case imageBounds := <-entered:
		if imageBounds.Size() != image.Pt(63, 19) {
			t.Fatal(imageBounds)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("renderer stuck")
	}
	for i := range 35 {
		r.Update(wallpaperSource{}, wallpaperSource{}, 80+i, 30)
	}
	r.Lock()
	if r.current.job.w != 114 || len(r.wake) != 1 {
		t.Error("latest render not coalesced")
	}
	r.Unlock()
	// Simulates Win32 Stop being called while the worker's callback waits for
	// UI thread work. A join would deadlock.
	stopped := make(chan struct{})
	go func() { r.Close(); close(stopped) }()
	select {
	case <-stopped:
	case <-time.After(3 * time.Second):
		t.Fatal("Close blocked on present")
	}
	r.Update(wallpaperSource{}, wallpaperSource{}, 300, 500)
	r.Lock()
	if !r.closed || r.current != nil {
		t.Error("renderer accepted work after Close")
	}
	r.Unlock()
}

func TestWallpaperRendererDropsStagedOlderPicture(t *testing.T) {
	type message struct {
		current func() bool
		size    image.Point
	}
	done := make(chan message, 4)
	r := newWallpaperRenderer(nil, func(_ string, img *image.RGBA, _ error, current func() bool) {
		done <- message{current, img.Bounds().Size()}
	})
	defer r.Close()
	next := func() message {
		t.Helper()
		select {
		case m := <-done:
			return m
		case <-time.After(2 * time.Second):
			t.Fatal("picture did not render")
			return message{}
		}
	}
	r.Update(wallpaperSource{}, wallpaperSource{}, 20, 30)
	initial := next()
	if !initial.current() {
		t.Fatal("fresh frame already invalid")
	}
	path := filepath.Join(t.TempDir(), "custom.png")
	saveWallpaperFixture(t, path, 160, 60)
	r.Update(wallpaperSource{local: path}, wallpaperSource{}, 20, 30)
	current := next()
	if initial.current() || !current.current() || current.size != image.Pt(160, 60) {
		t.Fatal("old frame can override custom")
	}
	r.Update(wallpaperSource{}, wallpaperSource{}, 120, 70)
	fallback := next()
	if current.current() || !fallback.current() || fallback.size != image.Pt(120, 70) {
		t.Fatal("custom frame remains valid after returning to album mode")
	}
}

func TestWallpaperLookaheadPromotesPreparedOriginal(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "album.png")
	saveWallpaperFixture(t, file, 450, 300)
	art, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var requests atomic.Int32
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		time.Sleep(180 * time.Millisecond)
		_, _ = w.Write(art)
	}))
	defer origin.Close()
	signals := make(chan string, 4)
	prepared := make(chan string, 4)
	stage := func(ctx context.Context, im *image.RGBA) (string, error) {
		f, err := os.CreateTemp(dir, "frame-*.tmp")
		if err != nil {
			return "", err
		}
		err = png.Encode(f, im)
		if e := f.Close(); err == nil {
			err = e
		}
		if err != nil {
			_ = os.Remove(f.Name())
			return "", err
		}
		prepared <- f.Name()
		return f.Name(), nil
	}
	r := newWallpaperRenderer(stage, func(p string, _ *image.RGBA, err error, current func() bool) {
		if err == nil && current() {
			signals <- p
		}
	})
	defer r.Close()
	await := func(c <-chan string) string {
		t.Helper()
		select {
		case v := <-c:
			return v
		case <-time.After(3 * time.Second):
			t.Fatal("wallpaper endpoint timed out")
			return ""
		}
	}
	ahead := wallpaperSource{album: origin.URL}
	cold := time.Now()
	r.Update(ahead, wallpaperSource{}, 720, 480)
	_ = await(prepared)
	_ = await(signals)
	t.Logf("cold source, download + decode + stage: %s", time.Since(cold))
	r.Update(wallpaperSource{}, ahead, 720, 480)
	_ = await(prepared) // fallback
	_ = await(signals)
	warmed := await(prepared)
	select {
	case got := <-signals:
		t.Fatalf("lookahead wrote desktop early: %s", got)
	default:
	}
	now := time.Now()
	r.Update(ahead, wallpaperSource{}, 720, 480)
	if got := await(signals); got != warmed || requests.Load() != 2 {
		t.Fatalf("next album re-requested or encoded again: %v / %v, requests=%d", got, warmed, requests.Load())
	}
	t.Logf("prepared next, track change to publish: %s", time.Since(now))
}

func TestWallpaperManualSkipDoesNotWaitForLookahead(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "album.png")
	saveWallpaperFixture(t, f, 80, 60)
	b, err := os.ReadFile(f)
	if err != nil {
		t.Fatal(err)
	}
	started, aborted := make(chan struct{}, 4), make(chan struct{}, 4)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/slow" {
			started <- struct{}{}
			<-r.Context().Done()
			aborted <- struct{}{}
			return
		}
		_, _ = w.Write(b)
	}))
	defer server.Close()
	wrote := make(chan image.Point, 4)
	r := newWallpaperRenderer(nil, func(_ string, im *image.RGBA, _ error, current func() bool) {
		if current() {
			wrote <- im.Bounds().Size()
		}
	})
	defer r.Close()
	ready := func(ch <-chan struct{}) {
		t.Helper()
		select {
		case <-ch:
		case <-time.After(3 * time.Second):
			t.Fatal("lookahead I/O did not start or cancel")
		}
	}
	slow := wallpaperSource{album: server.URL + "/slow"}
	r.Update(wallpaperSource{}, slow, 40, 22)
	ready(started)
	// A manual jump with the same next item must still interrupt its old
	// in-flight prefetch before requesting the new current album.
	r.Update(wallpaperSource{album: server.URL + "/fast"}, slow, 40, 22)
	ready(aborted)
	for {
		select {
		case sz := <-wrote:
			if sz == image.Pt(80, 60) {
				return
			}
		case <-time.After(3 * time.Second):
			t.Fatal("foreground starved behind slow lookahead")
		}
	}
}
