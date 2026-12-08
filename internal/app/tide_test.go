package app

import (
	"github.com/egoist/mygo/ui"
	"mygo-music/internal/i18n"
	"mygo-music/internal/lyrics"
	"mygo-music/internal/music"
	"testing"
	"time"
)

// The welcome card opens the real plugin community and Back restores Home.
func TestTideExploreNavigation(t *testing.T) {
	a := localApp(t)
	tt := ui.NewTester(a.view, float32(1280), float32(860))
	tt.Frame()
	if err := tt.Click(T("Explore music plugins")); err != nil {
		t.Fatal(err)
	}
	if a.route.Get().page != pagePlugins || a.route.Get().id != communityTab {
		t.Fatalf("route = %+v", a.route.Get())
	}
	a.back()
	if a.route.Get().page != pageHome {
		t.Fatal("Back did not restore Home")
	}
}

// Visual artifacts cover both themes and the minimum supported window width.
func TestTideFrames(t *testing.T) {
	dir := framesDir(t)
	i18n.SetLanguage(i18n.Chinese)
	defer i18n.SetLanguage(i18n.English)
	for _, item := range []struct {
		name  string
		width int
		dark  bool
	}{
		{"mytide-light", 1280, false}, {"mytide-dark", 1280, true}, {"mytide-small", 880, false},
	} {
		a := localApp(t)
		tt := ui.NewTester(a.view, float32(item.width), float32(860))
		tt.SetDark(item.dark)
		settled(tt)
		saveFrame(t, dir, item.name+".png", tt.Image())
	}
}

// Compact windows keep queue and close controls clickable after the redesign.
func TestTideCompactPlayerControls(t *testing.T) {
	a := newTestApp()
	a.pl.Cue([]music.Track{song("1", "One"), song("2", "Two")})
	a.pl.SetLyrics(nil)
	{
		mygoValue0, mygoValue1 := true, paneLyrics
		a.nowPlaying.Set(mygoValue0)
		a.npPane.Set(mygoValue1)
	}
	tt := ui.NewTester(a.view, float32(880), float32(580))
	settled(tt)
	if err := tt.Click(T("Queue")); err != nil {
		t.Fatal(err)
	}
	if !a.queueOpen.Get() {
		t.Fatal("queue control did not open drawer")
	}
	a.queueOpen.Set(false)
	tt.MoveTo(ui.Point{X: 400, Y: 300})
	settled(tt)
	if err := tt.Click(T("Close")); err != nil {
		t.Fatal(err)
	}
	if a.nowPlaying.Get() {
		t.Fatal("close control did not close player")
	}
}

// The shuffle card queues the source's real tracks rather than a demo list.
func TestTideFeatureShuffle(t *testing.T) {
	a := featureApp("")
	tt := ui.NewTester(a.view, float32(1280), float32(860))
	settled(tt)
	// The hero is the first Shuffle action, above the transport control.
	if err := tt.Click(T("Shuffle")); err != nil {
		t.Fatal(err)
	}
	if len(a.pl.Queue()) != 3 || !a.pl.Shuffle() || a.pl.Current() == nil {
		t.Fatal("feature shuffle did not queue its songs")
	}
}

// The content screens are rendered with fixture covers and real native widgets.
func TestTideContentFrames(t *testing.T) {
	dir := framesDir(t)
	i18n.SetLanguage(i18n.Chinese)
	defer i18n.SetLanguage(i18n.English)
	for _, size := range []struct {
		w, h int
		name string
	}{{1280, 860, "wide"}, {880, 580, "small"}} {
		a := newTestApp()
		tracks := framesTracks(a)
		a.home = &music.Browse{Sections: []music.Section{{Title: "For You", Tracks: tracks}, {Title: "Playlists", Playlists: []music.Playlist{{ID: "p", Name: "Evening Walks", ImageURL: "cover:1"}}}}}
		tt := ui.NewTester(a.view, float32(size.w), float32(size.h))
		settled(tt)
		saveFrame(t, dir, "tide-home-content-"+size.name+".png", tt.Image())
		a.pl.Cue(tracks)
		a.pl.SetLyrics(lyrics.Build("[00:00.00]Northern lights above the sea\n[00:04.00]Quiet waves are calling me\n[00:10.00]Every song will find a home\n[00:18.00]We never listen alone", ""))
		a.pl.Hold(10 * time.Second)
		{
			mygoValue0, mygoValue1 := true, paneLyrics
			a.nowPlaying.Set(mygoValue0)
			a.npPane.Set(mygoValue1)
		}
		settled(tt)
		saveFrame(t, dir, "tide-player-"+size.name+".png", tt.Image())
	}
	for _, dark := range []bool{false, true} {
		a := newTestApp()
		tt := ui.NewTester(a.embeddedSettingsPage, float32(940), float32(760))
		tt.SetDark(dark)
		settled(tt)
		name := "tide-settings-light.png"
		if dark {
			name = "tide-settings-dark.png"
		}
		saveFrame(t, dir, name, tt.Image())
	}
}
