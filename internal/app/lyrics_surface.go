package app

import (
	"mygo-music/internal/lyrics"
)

// lyricSurface is where the words of the song playing show: on the desktop
// bar, in the notch player, or in both. The switch above it, DesktopLyrics,
// stays what turns them on at all; this only says where.
type lyricSurface int

const (
	lyricSurfaceDesktop lyricSurface = iota // the bar, as before the choice existed
	lyricSurfaceNotch
	lyricSurfaceBoth
)

// lyricSurfaces are the ids settings keep, in the order the setting lists them.
var lyricSurfaces = []struct {
	id string
	at lyricSurface
}{
	{"desktop", lyricSurfaceDesktop},
	{"notch", lyricSurfaceNotch},
	{"both", lyricSurfaceBoth},
}

// parseLyricSurface reads the saved id, and settings saved before it existed
// show on the desktop, which is what the switch alone once meant.
func parseLyricSurface(saved string) lyricSurface {
	for _, s := range lyricSurfaces {
		if s.id == saved {
			return s.at
		}
	}
	return lyricSurfaceDesktop
}

// id is what the surface is saved as.
func (s lyricSurface) id() string {
	for _, v := range lyricSurfaces {
		if v.at == s {
			return v.id
		}
	}
	return lyricSurfaces[0].id
}

// desktop tells whether the desktop bar shows.
func (s lyricSurface) desktop() bool { return s == lyricSurfaceDesktop || s == lyricSurfaceBoth }

// notch tells whether the notch player shows the words.
func (s lyricSurface) notch() bool { return s == lyricSurfaceNotch || s == lyricSurfaceBoth }

// lyricSurface is where the listener asked the words to show.
func (a *app) lyricSurface() lyricSurface { return parseLyricSurface(a.settings.LyricSurface) }

// wantLyricsOnNotch turns the notch player on when the words were asked to
// show there and it was off, and answers whether it did. A choice that
// showed nothing would read as the setting doing nothing. A display without
// a housing has the app's own notch, kept showing, for the same reason.
func (a *app) wantLyricsOnNotch() bool {
	s := &a.settings
	if !a.lyricSurface().notch() || s.Notch {
		return false
	}
	s.Notch = true
	if a.notch == nil || !a.notch.real {
		s.NotchVirtual = true
	}
	return true
}

// currentLyric is the line being sung, or false when the song has none yet,
// for the notch and the desktop bar to show the same line.
func (a *app) currentLyric() (lyrics.Line, bool) {
	lines, ok := a.pl.Lyrics()
	if !ok || len(lines) == 0 {
		return lyrics.Line{}, false
	}
	i := lyrics.Index(lines, a.pl.Position())
	if i < 0 || i >= len(lines) {
		return lyrics.Line{}, false
	}
	return lines[i], a.pl.Current() != nil
}
