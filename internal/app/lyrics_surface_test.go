package app

import "testing"

// Settings saved before the choice existed keep showing on the desktop bar.
func TestParseLyricSurfaceKeepsOlderSettings(t *testing.T) {
	cases := []struct {
		saved string
		want  lyricSurface
	}{
		{"", lyricSurfaceDesktop},
		{"desktop", lyricSurfaceDesktop},
		{"notch", lyricSurfaceNotch},
		{"both", lyricSurfaceBoth},
		{"unreadable", lyricSurfaceDesktop},
	}
	for _, c := range cases {
		if got := parseLyricSurface(c.saved); got != c.want {
			t.Fatalf("parseLyricSurface(%q) = %v, want %v", c.saved, got, c.want)
		}
	}
	for _, s := range []lyricSurface{lyricSurfaceDesktop, lyricSurfaceNotch, lyricSurfaceBoth} {
		if parseLyricSurface(s.id()) != s {
			t.Fatalf("%q does not read back as itself", s.id())
		}
	}
}

func TestLyricSurfaceTellsWhichSidesShow(t *testing.T) {
	cases := []struct {
		surface        lyricSurface
		desktop, notch bool
	}{
		{lyricSurfaceDesktop, true, false},
		{lyricSurfaceNotch, false, true},
		{lyricSurfaceBoth, true, true},
	}
	for _, c := range cases {
		if c.surface.desktop() != c.desktop || c.surface.notch() != c.notch {
			t.Fatalf("%q shows desktop=%v notch=%v", c.surface.id(), c.surface.desktop(), c.surface.notch())
		}
	}
}
