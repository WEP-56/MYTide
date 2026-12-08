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

// Asking for the words on the notch turns the notch player on: a choice that
// showed nothing would look like a setting that does nothing.
func TestChoosingTheNotchTurnsTheNotchPlayerOn(t *testing.T) {
	a := newTestApp()
	a.notch = &notch{a: a, w0: 200, h0: 32}
	a.settings.DesktopLyrics = true
	a.settings.LyricSurface = "desktop"
	if a.wantLyricsOnNotch() {
		t.Fatal("the desktop bar turned the notch player on")
	}
	a.settings.LyricSurface = "notch"
	if !a.wantLyricsOnNotch() {
		t.Fatal("the notch was asked for and left off")
	}
	if !a.settings.Notch || !a.settings.NotchVirtual {
		t.Fatalf("notch %v, virtual %v: a display without a housing needs both", a.settings.Notch, a.settings.NotchVirtual)
	}
	if a.wantLyricsOnNotch() {
		t.Fatal("turned the notch player on again")
	}
}
