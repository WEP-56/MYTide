package app

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"mygo-music/internal/lyrics"
	"os"
	"testing"
	"time"
)

func TestDockLayout(t *testing.T) {
	for _, w := range []float32{720, 839, 840, 1079, 1080, 1440, 2560} {
		l := dockLayout(w)
		play, prev, seek := l.slots["play"], l.slots["prev"], l.slots["progress"]
		if play.x != prev.x || prev.y+prev.h/2 != seek.y+seek.h/2 || play.y+play.h > prev.y || l.slots["next"].x >= l.slots["shuffle"].x {
			t.Errorf("%v: expected two aligned transport rows", w)
		}
		for key, r := range l.slots {
			if r.x < 0 || r.y < 0 || r.x+r.w > w || r.y+r.h > dockHeight {
				t.Errorf("%v %s outside dock", w, key)
			}
			for k, s := range l.slots {
				if key < k && r.x < s.x+s.w && s.x < r.x+r.w && r.y < s.y+s.h && s.y < r.y+r.h {
					t.Errorf("%v %s overlaps %s", w, key, k)
				}
			}
		}
	}
}

func TestDockTabs(t *testing.T) {
	if !windowsDock {
		t.Skip()
	}
	a := newTestApp()
	tracks := framesTracks(a)
	a.pl.Cue(tracks)
	var lines []lyrics.Line
	for i := range 24 {
		at := time.Duration(i) * 5 * time.Second
		lines = append(lines, lyrics.Line{At: at, End: at + 5*time.Second, Text: fmt.Sprintf("A long way north, line %d", i), Translation: "一路向北"})
	}
	a.pl.SetLyrics(lines)
	a.pl.Hold(52 * time.Second)
	tt := ui.NewTester(a.view, float32(1250), float32(740))
	defer tt.Close()
	settled(tt)
	click := func(label string) {
		t.Helper()
		if err := tt.Click(T(label)); err != nil {
			t.Fatal(err)
		}
		settled(tt)
		settled(tt)
	}
	click("Lyrics")
	for _, w := range []int{1250, 980, 720} {
		tt.SetDark(w != 980)
		tt.Resize(float32(w), 740)
		settled(tt)
		settled(tt)
		if r, ok := tt.Find(lines[10].Text); !ok || r.Y < 90 || r.Y > 600 || r.X < float32(w)-400 {
			t.Errorf("width %d lyric %+v found %v", w, r, ok)
		}
		if dir := os.Getenv("MM_FRAMES"); dir != "" {
			saveFrame(t, dir, fmt.Sprintf("dock-%d.png", w), tt.Image())
		}
	}
	click("Queue")
	if !a.queueOpen.Get() {
		t.Fatal("queue tab missing")
	}
	if dir := os.Getenv("MM_FRAMES"); dir != "" {
		saveFrame(t, dir, "dock-queue.png", tt.Image())
	}
	click("Close")
	if a.dockOpen() {
		t.Fatal("panel still open")
	}
}

func TestDockCoverChange(t *testing.T) {
	if !windowsDock {
		t.Skip()
	}
	a := newTestApp()
	tracks := framesTracks(a)
	a.pl.Cue(tracks)
	a.dockLyrics.Set(true)
	tt := ui.NewTester(a.view, 1250, 740)
	defer tt.Close()
	for _, dark := range []bool{true, false} {
		tt.SetDark(dark)
		sample := func() [3][3]uint32 {
			settled(tt)
			settled(tt)
			img := tt.Image()
			r, g, b, _ := img.At(600, 700).RGBA()
			x, y, z, _ := img.At(930, 200).RGBA()
			if r != x || g != y || b != z {
				t.Fatal("panel and dock colors differ")
			}
			fr, fg, fb, _ := img.At(150, 400).RGBA()
			pr, pg, pb, _ := img.At(500, 400).RGBA()
			return [3][3]uint32{{r, g, b}, {fr, fg, fb}, {pr, pg, pb}}
		}
		first := sample()
		if dark {
			a.pl.Cue(tracks[1:])
		} else {
			a.pl.Cue(tracks)
		}
		next := sample()
		for i, name := range []string{"dock", "frame", "page"} {
			if next[i] == first[i] {
				t.Errorf("%s did not follow new artwork (dark=%t)", name, dark)
			}
		}
	}
}

func TestDockSlide(t *testing.T) {
	if !windowsDock {
		t.Skip()
	}
	a := newTestApp()
	a.pl.Cue(framesTracks(a))
	tt := ui.NewTester(a.view, 980, 740)
	defer tt.Close()
	settled(tt)
	toggle := func() {
		t.Helper()
		if err := tt.Click(T("Playback Queue")); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	position := func(ms int) ui.Rect {
		t.Helper()
		tt.Advance(time.Duration(ms) * time.Millisecond)
		tt.Frame()
		r, ok := tt.Find(T("Close"))
		if !ok {
			t.Fatal("missing panel")
		}
		return r
	}
	toggle()
	rising := position(100)
	open := position(400)
	if rising.X != open.X || rising.Y <= open.Y || rising.Y >= 740-dockHeight {
		t.Fatalf("opening %v -> %v", rising, open)
	}
	img := tt.Image()
	bar := img.At(500, 700)
	for _, x := range []int{654, 969} {
		if img.At(x, 666) != bar || img.At(x, 658) == bar {
			t.Errorf("unexpected join at x=%d", x)
		}
	}
	toggle()
	falling := position(120)
	if falling.X != open.X || falling.Y <= open.Y {
		t.Fatalf("closing %v -> %v", open, falling)
	}
	toggle()
	if again := position(100); again.Y >= falling.Y || again.X != open.X {
		t.Errorf("reversing %v -> %v", falling, again)
	}
	settled(tt)
	toggle()
	settled(tt)
	if _, ok := tt.Find(T("Close")); ok {
		t.Error("panel still mounted")
	}
}
