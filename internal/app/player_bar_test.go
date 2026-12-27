package app

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"mygo-music/internal/music"
	"testing"
	"time"
)

// At each breakpoint controls must remain inside the pill, without relying on clipping.
func TestPlayerBarLayoutBounds(t *testing.T) {
	for _, w := range []float32{288, 360, 479, 480, 600, 719, 720, 900, 1120} {
		l := playerLayout(w)
		for key, r := range l.slots {
			if r.x < 0 || r.y < 0 || r.x+r.w > w || r.y+r.h > 88 {
				t.Errorf("width %v: %s outside pill: %+v", w, key, r)
			}
		}
	}
}

// Resizing preserves the queued song and keeps play, queue and seek targets usable.
func TestPlayerBarResize(t *testing.T) {
	a := newTestApp()
	a.pl.Cue([]music.Track{song("1", "A long song name for truncation"), song("2", "Another")})
	tt := ui.NewTester(a.view, float32(1280), float32(800))
	for _, w := range []int{1280, 1000, 720, 751, 752, 991, 992, 1280} {
		tt.Resize(float32(w), float32(800))
		settled(tt)
		for _, label := range []string{T("Play/Pause"), T("Playback Queue"), T("Progress"), T("Open Now Playing")} {
			r, ok := tt.Find(label)
			if !ok {
				t.Fatalf("%d: missing %s", w, label)
			}
			left, right := a.sideWidth()+16, float32(w)-15
			if windowsDock {
				left, right = 14, float32(w)-14
			}
			if r.X < left || r.X+r.W > right || r.Y+r.H > 800 {
				t.Errorf("%d: %s out of bounds %+v", w, label, r)
			}
		}
		if err := tt.Click(T("Playback Queue")); err != nil {
			t.Fatal(err)
		}
		if !a.queueOpen.Get() {
			t.Fatal("queue failed to open")
		}
		a.queueOpen.Set(false)
		if a.pl.Current().ID != "1" {
			t.Fatal("resize changed current track")
		}
	}
}

// The transport follows an intermediate position rather than snapping to a new stage.
func TestPlayerBarMorph(t *testing.T) {
	a := newTestApp()
	a.pl.Cue([]music.Track{song("1", "Song")})
	tt := ui.NewTester(a.view, float32(880), float32(800))
	settled(tt)
	before, _ := tt.Find(T("Play/Pause"))
	tt.Resize(float32(720), float32(800))
	tt.Frame()
	tt.Advance(120 * time.Millisecond)
	tt.Frame()
	mid, _ := tt.Find(T("Play/Pause"))
	tt.Advance(time.Second)
	tt.Frame()
	after, _ := tt.Find(T("Play/Pause"))
	if !(after.X < mid.X && mid.X < before.X) {
		t.Fatalf("expected intermediate position: %v -> %v -> %v", before.X, mid.X, after.X)
	}
	if a.pl.Current().ID != "1" {
		t.Fatal("animation changed playback")
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Resize(float32(880), float32(800))
	tt.Frame()
	r, _ := tt.Find(T("Play/Pause"))
	if r.X != before.X {
		t.Errorf("reduced motion did not settle immediately: %v vs %v", r.X, before.X)
	}
}

// Source-declared navigation remains authoritative, without injected app pages.
func TestSidebarUsesOnlySourceNavigation(t *testing.T) {
	a := newTestApp()
	fake(a).info.Navigation = []music.NavItem{{Title: "Only source page", Page: "custom"}}
	tt := ui.NewTester(a.view, float32(1200), float32(800))
	settled(tt)
	for _, label := range []string{T("Explore"), T("Library")} {
		if _, ok := tt.Find(label); ok {
			t.Errorf("injected %s", label)
		}
	}
	if err := tt.Click("Only source page"); err != nil {
		t.Fatal(err)
	}
	if a.route.Get().page != pageBrowse || a.route.Get().id != "custom" {
		t.Fatal("plugin navigation no longer works")
	}
}

// Screenshots show the three stages and the same instance during a resize.
func TestPlayerBarFrames(t *testing.T) {
	dir := framesDir(t)
	a := newTestApp()
	a.pl.Cue(framesTracks(a))
	tt := ui.NewTester(a.view, float32(1280), float32(800))
	for _, w := range []int{1280, 880, 720} {
		tt.Resize(float32(w), float32(800))
		settled(tt)
		saveFrame(t, dir, fmt.Sprintf("player-bar-%d.png", w), tt.Image())
	}
	tt.Resize(float32(1280), float32(800))
	tt.Frame()
	tt.Advance(120 * time.Millisecond)
	tt.Frame()
	saveFrame(t, dir, "player-bar-transition.png", tt.Image())
}
