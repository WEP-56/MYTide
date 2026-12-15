package app

import (
	"bytes"
	"context"
	"image"
	"image/color"
	stddraw "image/draw"
	"math"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/image/draw"
	"mygo-music/internal/music"
)

type wallpaperSource struct {
	album string
	local string
}

type wallpaperFrameJob struct {
	w, h   int
	src    wallpaperSource
	req    music.ImageRequest
	ctx    context.Context
	cancel context.CancelFunc
}

// A lookahead can hold one already staged next album. In the common
// sequential case it is promoted into the foreground without refetching,
// decoding, rescaling or encoding. Nothing is presented by lookahead alone.
type wallpaperWork struct {
	job         wallpaperFrameJob
	working     bool
	speculative bool
	ready       bool
	sent        bool
	img         *image.RGBA // used only when no disk stager is configured
	path        string
	err         error
	albumOK     bool
	freshTill   time.Time
}

type wallpaperStage func(context.Context, *image.RGBA) (string, error)
type wallpaperPresent func(path string, frame *image.RGBA, stageErr error, current func() bool)

// One event-driven worker. Updates cancel superseded I/O, and a promoted
// next job keeps the same context, even if its preparation is still running.
type wallpaperRenderer struct {
	sync.Mutex
	current, next *wallpaperWork
	wake          chan struct{}
	closed        bool
	stage         wallpaperStage
	present       wallpaperPresent
}

func newWallpaperRenderer(stage wallpaperStage, present wallpaperPresent) *wallpaperRenderer {
	r := &wallpaperRenderer{wake: make(chan struct{}, 1), stage: stage, present: present}
	go r.work()
	return r
}

func newWallpaperWork(src wallpaperSource, w, h int) *wallpaperWork {
	ctx, cancel := context.WithCancel(context.Background())
	job := wallpaperFrameJob{w: w, h: h, src: src, ctx: ctx, cancel: cancel}
	if src.album != "" {
		// Preserve the provider's original URL, filling only a declared size
		// template, exactly as the regular player does.
		job.req = music.RequestImage(src.album, max(600, min(4096, max(w, h))))
	}
	return &wallpaperWork{job: job}
}

func (p *wallpaperWork) matches(src wallpaperSource, w, h int) bool {
	return p != nil && p.job.src == src && p.job.w == w && p.job.h == h &&
		(src.album == "" || p.job.req.HeadersCurrent())
}

// Called under the mutex. The worker owns a path once it leaves this state.
func (p *wallpaperWork) cancel() {
	if p == nil {
		return
	}
	p.job.cancel()
	if p.path != "" {
		_ = os.Remove(p.path)
		p.path = ""
	}
	p.img = nil
}

func (r *wallpaperRenderer) Update(src, ahead wallpaperSource, w, h int) {
	if w <= 0 || h <= 0 {
		return
	}
	r.Lock()
	defer r.Unlock()
	if r.closed {
		return
	}
	if !r.current.matches(src, w, h) {
		old := r.current
		if r.next.matches(src, w, h) && (!r.next.ready ||
			(r.next.err == nil && r.next.albumOK && time.Now().Before(r.next.freshTill))) {
			r.current, r.next = r.next, nil
		} else {
			r.current = newWallpaperWork(src, w, h)
			// A manual jump takes priority even if the previous lookahead
			// remains its next track. Don't wait for that slow CDN request.
			if r.next != nil && !r.next.ready {
				r.next.cancel()
				r.next = nil
			}
		}
		old.cancel()
	}
	if src.local != "" || ahead.album == "" || ahead == src {
		r.next.cancel()
		r.next = nil
	} else if !r.next.matches(ahead, w, h) {
		r.next.cancel()
		r.next = newWallpaperWork(ahead, w, h)
	}
	select {
	case r.wake <- struct{}{}:
	default:
	}
}

// Called by the UI on disabling wallpaper or quitting. A presenter can be
// waiting for the UI thread, so never join it here.
func (r *wallpaperRenderer) Close() {
	r.Lock()
	defer r.Unlock()
	if !r.closed {
		r.closed = true
		r.current.cancel()
		r.next.cancel()
		r.current, r.next = nil, nil
		close(r.wake)
	}
}

func (r *wallpaperRenderer) work() {
	for range r.wake {
		for r.step() {
		}
	}
}

func (r *wallpaperRenderer) step() bool {
	r.Lock()
	if r.closed {
		r.Unlock()
		return false
	}
	p := r.current
	if p != nil && p.ready && !p.sent {
		p.sent = true
		img, path, err := p.img, p.path, p.err
		p.img, p.path = nil, ""
		job, albumOK, spec, expiry := p.job, p.albumOK, p.speculative, p.freshTill
		r.Unlock()
		if path != "" {
			defer os.Remove(path)
		}
		var expired atomic.Bool
		if r.present != nil && (img != nil || path != "" || err != nil) {
			r.present(path, img, err, func() bool {
				// This check runs on MyGo's UI thread immediately before Apply.
				if spec && albumOK && !time.Now().Before(expiry) {
					expired.Store(true)
					return false
				}
				return job.ctx.Err() == nil && (!albumOK || job.req.HeadersCurrent())
			})
		}
		if expired.Load() {
			r.Lock()
			if r.current == p && job.ctx.Err() == nil {
				// Re-run as a normal current request if day-end/age elapsed
				// after promoting, while PNG encode or the UI queue was pending.
				p.working, p.ready, p.sent = false, false, false
			}
			r.Unlock()
		}
		return true
	}
	if p == nil || p.working {
		p = r.next
	}
	if p == nil || p.working {
		r.Unlock()
		return false
	}
	p.working, p.speculative = true, p != r.current
	r.Unlock()

	img, albumOK, until := renderWallpaperFrame(p.job)
	var path string
	var err error
	discarded := false
	if img != nil && p.job.ctx.Err() == nil {
		r.Lock()
		// A failed speculative fetch should not prepare a speculative fallback.
		// Current activation may retry or choose the normal fallback.
		stillUseful := r.current == p || (albumOK && time.Now().Before(until))
		r.Unlock()
		if stillUseful && r.stage != nil {
			path, err = r.stage(p.job.ctx, img)
			img = nil
		} else if !stillUseful {
			img, discarded = nil, true
		}
	}
	r.Lock()
	defer r.Unlock()
	if p.job.ctx.Err() != nil {
		if path != "" {
			_ = os.Remove(path)
		}
		return true
	}
	if discarded && r.current == p {
		// It was promoted while the speculative result was being discarded.
		p.working = false
		return true
	}
	p.img, p.path, p.err, p.albumOK, p.freshTill, p.ready = img, path, err, albumOK, until, true
	return true
}

func renderWallpaperFrame(job wallpaperFrameJob) (*image.RGBA, bool, time.Time) {
	if job.ctx.Err() != nil {
		return nil, false, time.Time{}
	}
	if job.src.local != "" {
		_, img, err := readWallpaperImage(job.src.local)
		if err != nil || job.ctx.Err() != nil {
			return nil, false, time.Time{}
		}
		return wallpaperOriginal(img), false, time.Time{}
	}
	if job.src.album != "" {
		result, err := job.req.LoadWallpaper(job.ctx)
		if err == nil && job.ctx.Err() == nil {
			if img, err := decodeWallpaperImage(result.Data); err == nil {
				return wallpaperOriginal(img), true, minWallpaperFreshness(result.CheckAt)
			}
		}
	}
	if job.ctx.Err() != nil {
		return nil, false, time.Time{}
	}
	return wallpaperFallback(job.w, job.h), false, time.Time{}
}

// No speculative frame lingers in readiness beyond the origin's freshness
// or across a long session/idle pause. Ordinary current loads remain allowed.
func minWallpaperFreshness(origin time.Time) time.Time {
	if cap := time.Now().Add(10 * time.Minute); origin.After(cap) {
		return cap
	}
	return origin
}

func decodeWallpaperImage(data []byte) (image.Image, error) {
	if len(data) == 0 || len(data) > wallpaperMaxBytes {
		return nil, errWallpaperImage
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > 12000 || cfg.Height > 12000 ||
		int64(cfg.Width)*int64(cfg.Height) > 32_000_000 ||
		(format != "png" && format != "jpeg" && format != "webp" && format != "gif") {
		return nil, errWallpaperImage
	}
	return decodeImage(data)
}

func wallpaperOriginal(img image.Image) *image.RGBA {
	// Retain original frame, aspect, and colors. Let Windows apply the user's
	// existing fill/fit/stretch preference instead of cropping a second time.
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	scale := min(1, 4096/float64(max(w, h)), math.Sqrt(10_000_000/(float64(w)*float64(h))))
	out := image.NewRGBA(image.Rect(0, 0, max(1, int(math.Round(float64(w)*scale))), max(1, int(math.Round(float64(h)*scale)))))
	stddraw.Draw(out, out.Bounds(), image.Black, image.Point{}, stddraw.Src)
	if scale == 1 {
		stddraw.Draw(out, out.Bounds(), img, b.Min, stddraw.Over)
	} else {
		draw.CatmullRom.Scale(out, out.Bounds(), img, b, draw.Over, nil)
	}
	return out
}

func wallpaperFallback(w, h int) *image.RGBA {
	scale := min(1, 2560/float64(max(w, h)), math.Sqrt(2700000/(float64(w)*float64(h))))
	w, h = max(1, int(math.Round(float64(w)*scale))), max(1, int(math.Round(float64(h)*scale)))
	field := image.NewRGBA(image.Rect(0, 0, max(1, w*176/max(w, h)), max(1, h*176/max(w, h))))
	f := field.Bounds()
	for y := 0; y < f.Dy(); y++ {
		v := float64(y) / float64(max(1, f.Dy()-1))
		for x := 0; x < f.Dx(); x++ {
			u := float64(x) / float64(max(1, f.Dx()-1))
			dusk := math.Exp(-30*(u-.68)*(u-.68) - 68*(v-.42)*(v-.42))
			ridge := .55 + .065*math.Sin(11*u) + .023*math.Sin(22*u+1.6)
			sea := 1 / (1 + math.Exp(-68*(v-ridge)))
			haze := math.Exp(-40 * (v - .52) * (v - .52))
			gain := 1 - .60*(u*u)*(v*v*v)
			c := func(v, base float64) uint8 { return uint8(base + gain*(v-base)) }
			field.SetRGBA(x, y, color.RGBA{c(20+75*dusk+11*haze-11*sea, 10), c(43+25*dusk+12*haze-15*sea, 19), c(69+10*dusk+16*haze-28*sea, 31), 255})
		}
	}
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.BiLinear.Scale(out, out.Bounds(), field, f, draw.Src, nil)
	return out
}
