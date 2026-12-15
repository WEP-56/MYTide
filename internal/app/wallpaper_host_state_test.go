package app

import (
	"errors"
	"mygo-music/internal/wallpaper"
	"testing"
	"time"
)

func TestWallpaperStartupRetriesThenStops(t *testing.T) {
	now := time.Unix(1, 0)
	started := now
	var retry wallpaperRetry
	for n := 0; ; n++ {
		delay, ok := retry.next(now)
		if !ok {
			if now.Sub(started) != 30*time.Second || n < 5 || n > 13 {
				t.Fatalf("unbounded readiness: %s, %d", now.Sub(started), n)
			}
			break
		}
		if delay <= 0 || delay > 4*time.Second {
			t.Fatal(delay)
		}
		now = now.Add(delay)
	}
	retry = wallpaperRetry{}
	if delay, ok := retry.next(now); !ok || delay != 250*time.Millisecond {
		t.Fatal("new display transition did not reset readiness")
	}
	if !errors.Is(desktopUnavailable(), errWallpaperTransient) || !wallpaperRetryable(wallpaper.ErrPrimaryChanged) ||
		wallpaperRetryable(wallpaper.ErrUnsupported) || wallpaperRetryable(wallpaper.ErrChanged) {
		t.Fatal("cannot distinguish transient desktop from unsupported or revoked wallpaper")
	}
}
func TestWallpaperNativeWorkAreaAnchor(t *testing.T) {
	for _, u := range []struct{ left, top, right, bottom, w, h, x, y int32 }{
		{0, 0, 1920, 1032, 408, 238, 1512, 794},
		{-1920, -85, -25, 995, 612, 357, -637, 638},
		{0, 40, 1440, 896, 510, 298, 930, 598},
	} {
		x, y, ok := wallpaperAnchor(u.left, u.top, u.right, u.bottom, u.w, u.h)
		if !ok || x != u.x || y != u.y {
			t.Fatalf("wrong bound for %+v: %d %d", u, x, y)
		}
	}
	if _, _, ok := wallpaperAnchor(0, 0, 480, 270, 612, 350); ok {
		t.Fatal("panel overflows physical work area")
	}
}
