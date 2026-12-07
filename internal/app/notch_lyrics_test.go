package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"mygo-music/internal/music"
)

// The line being sung shows in the notch player where the listener asked for
// it, and not when the words are the desktop bar's alone.
func TestNotchShowsTheLyricsOnlyWhereAsked(t *testing.T) {
	for _, c := range []struct {
		surface string
		want    bool
	}{
		{"notch", true},
		{"both", true},
		{"desktop", false},
	} {
		a := newTestApp()
		n := &notch{a: a, w0: 200, h0: 32, winW: notchOpenW + 60, winH: 260}
		a.notch = n
		a.settings.Notch = true
		a.settings.DesktopLyrics = true
		a.settings.LyricSurface = c.surface
		a.pl.Cue([]music.Track{{ID: "9", Name: "song", Duration: 20000}})
		a.pl.SetLyrics(twoLines())
		a.pl.Hold(5 * time.Second)
		n.open = true

		tt := ui.NewTester(n.view, int(n.winW), int(n.winH))
		for range 60 {
			tt.Advance(16 * time.Millisecond)
			tt.Frame()
		}
		_, found := tt.Find("second line")
		if found != c.want {
			t.Fatalf("surface %q: lyric line found %v, want %v", c.surface, found, c.want)
		}
	}
}

// The notch says the song and its singers until the words start, then the
// line being sung.
func TestCompactWordsSayTheLineOnceItIsSung(t *testing.T) {
	a := newTestApp()
	tr := &music.Track{ID: "9", Name: "Song", Duration: 20000,
		Artists: []music.Artist{{Name: "One"}, {Name: "Two"}}}
	a.pl.Cue([]music.Track{*tr})

	a.settings.LyricSurface = "desktop"
	a.pl.SetLyrics(twoLines())
	a.pl.Hold(5 * time.Second)
	if got := a.compactWords(tr); got != "Song · One, Two" {
		t.Fatalf("desktop surface says %q", got)
	}

	a.settings.LyricSurface = "notch"
	if got := a.compactWords(tr); got != "second line" {
		t.Fatalf("singing says %q", got)
	}

	a.pl.SetLyrics(nil)
	a.pl.Hold(0)
	if got := a.compactWords(tr); got != "Song · One, Two" {
		t.Fatalf("without lyrics says %q", got)
	}
}
