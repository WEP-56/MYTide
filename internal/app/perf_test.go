package app

import (
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"net/url"
	"testing"
	"time"

	"mygo-music/internal/lyrics"
	"mygo-music/internal/music"
)

// playingApp is an app playing a track with lyrics, at a position the test
// sets with pl.Seek, and the number of times its view was built.
func playingApp() (*app, *ui.Tester, *int) {
	a := newTestApp()
	a.pl.Cue([]music.Track{song("7", "宝船", "DOUDOU")})
	// A line every 10 seconds, sung over the first 5 of them.
	var lrc string
	for i := range 12 {
		lrc += "[0" + string(rune('0'+i*10/60)) + ":" + string(rune('0'+i*10%60/10)) + "0.00]一二三四五六\n"
	}
	lines := lyrics.Build(lrc, "")
	for i := range lines {
		l := &lines[i]
		l.End = l.At + 5*time.Second
		l.Words = lyrics.SpreadWords(l.Text, l.At, l.End)
	}
	a.pl.SetLyrics(lines)
	a.pl.Hold(0)
	builds := 0
	tt := ui.NewTester(func() { builds++; a.view() }, float32(1200), float32(800))
	return a, tt, &builds
}

// framesAt counts the frames the view asks for over a second, at 60 a
// second, with playback held at pos.
func framesAt(a *app, tt *ui.Tester, pos time.Duration) int {
	a.pl.Seek(pos)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	asked := 0
	for range 60 {
		tt.Advance(time.Second / 60)
		if tt.FrameRequested() {
			asked++
			tt.Frame()
		}
	}
	return asked
}

// Now Playing asks for frames only as fast as what it shows changes. The
// Tester runs timers as it settles a frame, so this counts only what does
// not change for a while: a frame log of the app (MYGO_FRAME_STATS) measures
// the rest.
func TestNowPlayingFrameBudget(t *testing.T) {
	a, tt, builds := playingApp()
	if n := framesAt(a, tt, 12*time.Second); n > 3 {
		t.Errorf("a page under the player: %d frames a second", n)
	}
	// The queue drawer adds no continuous animation to the lyrics.
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	{
		mygoValue0, mygoValue1 := true, paneLyrics
		a.nowPlaying.Set(mygoValue0)
		a.npPane.Set(mygoValue1)
	}
	lyricsFrames := framesAt(a, tt, 12*time.Second)
	a.queueOpen.Set(true)
	if n := framesAt(a, tt, 12*time.Second); n > lyricsFrames+3 {
		t.Errorf("the queue drawer, still: %d frames a second, the lyrics %d", n, lyricsFrames)
	}
	a.queueOpen.Set(false)
	tt.SetPreferences(ui.Preferences{})
	a.npPane.Set(paneStage)
	a.settings.StageSparks = true
	for _, s := range stageStyles {
		a.settings.StageStyle = s.id
		bump(a.settingsRev)
		if n := framesAt(a, tt, 18*time.Second); n > 12 {
			t.Errorf("the stage between lines, in %s: %d frames a second", s.label, n)
		}
	}
	if *builds != 1 {
		t.Errorf("playback rebuilt the root view %d times", *builds)
	}
}

// Home with a source's own page, its feature card at rest while nothing plays,
// asks for no frames once shown.
func TestHomeFrameBudget(t *testing.T) {
	a := newTestApp()
	a.home = &music.Browse{Sections: []music.Section{
		{Title: "For You", Tracks: []music.Track{song("1", "一"), song("2", "二")}},
		{Title: "New Albums", Albums: []music.Album{{ID: "8", Name: "迷跡波"}}},
	}}
	tt := ui.NewTester(a.view, float32(1200), float32(800))
	tt.Advance(2 * time.Second)
	tt.Frame()
	tt.Advance(time.Second)
	if tt.FrameRequested() {
		t.Error("Home asks for frames while idle")
	}
}

// Another song's backdrop fades in over the last one's, which is then let
// go, so that the backdrop stops asking for frames.
func TestBackdropFadeEnds(t *testing.T) {
	a, tt, _ := coverApp(t)
	// coverApp suppresses motion for gesture tests; here we want the fade.
	tt.SetPreferences(ui.Preferences{})
	a.settings.Fog = true
	bump(a.settingsRev)
	a.art.add(sized("a", 600)+"#backdrop", &artwork{tint: sty.RGB(200, 40, 40)})
	a.art.add(sized("b", 600)+"#backdrop", &artwork{tint: sty.RGB(40, 40, 200)})
	q := a.pl.Queue()
	q[1].Album.ImageURL, q[2].Album.ImageURL = "a", "b"
	a.syncPlayer()
	tt.Frame()
	a.pl.Next()
	tt.Frame()
	if a.backdropCache.before == nil {
		t.Fatal("the backdrop changed songs without fading")
	}
	tt.Advance(backdropFade + 100*time.Millisecond)
	tt.Frame()
	if a.backdropCache.before != nil {
		t.Error("the last song's backdrop still fades after the fade")
	}
}

// A retro player paused, its record or reels still and its tonearm at
// rest, asks for no frames.
func TestRetroPlayerPausedFrameBudget(t *testing.T) {
	for _, style := range playerStyles[1:] {
		a := newTestApp()
		a.settings.PlayerStyle = style.id
		a.pl.Cue([]music.Track{song("7", "宝船", "DOUDOU")})
		a.pl.SetLyrics(nil)
		a.pl.Seek(12 * time.Second)
		{
			mygoValue0, // cued, not playing
				mygoValue1 := true, paneLyrics
			a.nowPlaying.Set(mygoValue0)
			a.npPane.Set(mygoValue1)
		}
		tt := ui.NewTester(a.view, float32(1200), float32(800))
		settled(tt)
		tt.Advance(2 * time.Second)
		tt.Frame()
		tt.Advance(time.Second)
		if tt.FrameRequested() {
			t.Errorf("%s paused: asks for frames", style.id)
		}
	}
}

// A rendered row checks live plugin credentials but reuses its parsed request;
// repeated RAM hits should not parse URLs, hash keys or allocate per frame.
func BenchmarkArtworkMemoryHit(b *testing.B) {
	previousHeaders, previousCache := music.ImageHeaders, music.Images
	music.ImageHeaders = func(*url.URL) map[string]string { return nil }
	music.Images = music.NewImageCache(b.TempDir(), 512<<20)
	b.Cleanup(func() { music.ImageHeaders, music.Images = previousHeaders, previousCache })
	c := newArtCache(func(func()) {})
	key := sized("https://example.com/artwork/cover.jpg?param={size}y{size}", 96)
	c.add(key, &artwork{checkAt: time.Now().Add(time.Hour), size: 128})
	c.get(key, false)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		c.get(key, false)
	}
}
