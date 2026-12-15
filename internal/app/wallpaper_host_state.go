package app

import (
	"errors"
	"time"

	"mygo-music/internal/wallpaper"
)

var errWallpaperTransient = errors.New("desktop temporarily unavailable")

type desktopUnavailableError struct{}

func (desktopUnavailableError) Error() string { return T("Windows desktop unavailable.") }
func (desktopUnavailableError) Unwrap() error { return errWallpaperTransient }
func desktopUnavailable() error               { return desktopUnavailableError{} }

func wallpaperRetryable(err error) bool {
	return errors.Is(err, wallpaper.ErrNotReady) || errors.Is(err, wallpaper.ErrDetached) || errors.Is(err, wallpaper.ErrPrimaryChanged)
}

type wallpaperRetry struct {
	deadline time.Time
	delay    time.Duration
}

// Poll slowly with bounded backoff, without sleeping the UI thread. An
// Explorer/monitor restart can take a while on a login with autostart apps.
func (r *wallpaperRetry) next(now time.Time) (time.Duration, bool) {
	if r.deadline.IsZero() {
		r.deadline = now.Add(30 * time.Second)
	}
	if !now.Before(r.deadline) {
		return 0, false
	}
	if r.delay == 0 {
		r.delay = 250 * time.Millisecond
	} else {
		r.delay = min(r.delay*2, 4*time.Second)
	}
	return min(r.delay, r.deadline.Sub(now)), true
}

func wallpaperAnchor(left, top, right, bottom, width, height int32) (int32, int32, bool) {
	x, y := right-width, bottom-height
	return x, y, width > 0 && height > 0 && x >= left && y >= top
}
