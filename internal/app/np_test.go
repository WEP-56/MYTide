package app

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"mygo-music/internal/lyrics"
	"mygo-music/internal/music"
)

// Now Playing closes as one layer, covering the page and the sidebar alike on
// its way out, and is gone once it has.
func TestNowPlayingClosesAsOneLayer(t *testing.T) {
	a := newTestApp()
	a.pl.Cue([]music.Track{song("1", "宝船", "DOUDOU")})
	a.pl.SetLyrics(nil)
	tt := ui.NewTester(a.view, float32(1200), float32(800))
	tt.SetDark(false)
	a.nowPlaying.Set(true)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	if !tt.HasText("No lyrics. Enjoy the music.") {
		t.Fatal("now playing did not open")
	}
	// Mid-way out, it still covers the page and the sidebar alike.
	a.nowPlaying.Set(false)
	tt.Frame()
	tt.Advance(20 * time.Millisecond)
	img := tt.Image()
	sx, sy := img.Bounds().Dx(), img.Bounds().Dy()
	dark := func(x, y float32) bool {
		r, g, b, _ := img.At(int(x*float32(sx)/1200), int(y*float32(sy)/800)).RGBA()
		return (r+g+b)/3 < 0x9000
	}
	if !dark(900, 400) || !dark(100, 400) {
		t.Errorf("page %v, sidebar %v: the closing layer should cover both", dark(900, 400), dark(100, 400))
	}
	tt.Advance(2 * time.Second)
	tt.Frame()
	if tt.HasText("No lyrics. Enjoy the music.") {
		t.Error("now playing still shows after closing")
	}
}

// A click on a song of the queue plays it, the songs before it staying listed.
func TestQueueStaysAsATrackIsPlayed(t *testing.T) {
	a := newTestApp()
	var tracks []music.Track
	for i := range 7 {
		tracks = append(tracks, song(fmt.Sprint(i+1), fmt.Sprintf("歌%02d", i)))
	}
	a.pl.Cue(tracks)
	{
		mygoValue0, mygoValue1, mygoValue2 := true, true, 1
		a.nowPlaying.Set(mygoValue0)
		a.queueOpen.Set(mygoValue1)
		a.queueTab.Set(mygoValue2)
	}
	a.pl.SetLyrics(nil)
	tt := ui.NewTester(a.view, float32(1200), float32(800))
	settled(tt)
	if err := tt.Click("歌05"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	if got := a.pl.Current().Name; got != "歌05" {
		t.Fatalf("playing %q, want 歌05", got)
	}
	// The tracks before it are still listed, as they were.
	for _, s := range []string{"歌01", "歌04", "歌06"} {
		if !tt.HasText(s) {
			t.Errorf("missing %q in %q", s, tt.Texts())
		}
	}
}

// The app chooses Now Playing's pane before it makes the player: it
// crashed on start when the choice asked the player what played.
func TestLyricsPaneBeforePlayer(t *testing.T) {
	a := &app{settings: settings{LyricsStage: true}}
	if pane := a.lyricsPaneChosen(); pane != paneStage {
		t.Errorf("pane %d", pane)
	}
}

// Previous plays the song before, however far this one has played: a few
// seconds in, it went back to this one's start, and took a second click.
func TestPrevGoesBackASong(t *testing.T) {
	a := newTestApp()
	a.pl.Cue([]music.Track{song("1", "一"), song("2", "二")})
	a.pl.SetLyrics(nil)
	a.pl.Hold(30 * time.Second)
	a.nowPlaying.Set(true)
	tt := ui.NewTester(a.view, float32(1200), float32(800))
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	if err := tt.Click("Previous"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if id := a.pl.Current().ID; id != "2" {
		t.Errorf("playing %s, want the one before, 2", id)
	}
}

// Now Playing holds still as the quality's badge goes, while the next song
// loads, and comes back: the row of times grew with it, moving the column.
func TestNowPlayingHoldsStillWithoutBadge(t *testing.T) {
	a := newTestApp()
	a.pl.Cue([]music.Track{song("1", "一")})
	a.pl.SetLyrics(nil)
	a.nowPlaying.Set(true)
	tt := ui.NewTester(a.view, float32(1200), float32(800))
	var at []float32
	for _, st := range []*music.Stream{{Quality: "lossless"}, nil} {
		a.pl.SetStream(st)
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
		r, ok := tt.Find("Album Cover")
		if !ok {
			t.Fatal("no cover")
		}
		at = append(at, r.Y)
	}
	if at[0] != at[1] {
		t.Errorf("the cover moved from %v to %v as the badge went", at[0], at[1])
	}
}

// ⌘ and a number choose Now Playing's tab in that place, for a song and
// for an episode, whose tabs are others: its last is the comments.
func TestCmdNumberChoosesTab(t *testing.T) {
	for _, c := range []struct {
		track music.Track
		keys  []int // from 1, 0 for the last tab
		panes []int
	}{
		{song("1", "宝船"), []int{3, 2, 1}, []int{paneComments, paneStage, paneLyrics}},
		{music.Track{ID: "2", Name: "节目", ShowID: "9", Duration: 200000}, []int{0, 1}, []int{paneComments, paneShow}},
	} {
		a := newTestApp()
		a.pl.Cue([]music.Track{c.track})
		a.pl.SetLyrics(nil)
		a.nowPlaying.Set(true)
		tt := ui.NewTester(a.view, float32(1200), float32(800))
		tt.Frame()
		for i, n := range c.keys {
			if n == 0 {
				n = len(a.npTabs())
			}
			tt.Key(ui.Cmd, ui.Key1+ui.Key(n-1))
			tt.Frame()
			if a.npPane.Get() != c.panes[i] {
				t.Errorf("%s: ⌘%d chose pane %d, want %d", c.track.Name, n, a.npPane.Get(), c.panes[i])
			}
		}
	}
}

// Now Playing's tabs stay where they are going from one pane to another,
// and as the comments' count changes: the lyrics, the queue and the
// comments had them over the pane, and the stage and the wall at the top
// on the right, where a longer count pushed the others along.
func TestNowPlayingTabsStayPut(t *testing.T) {
	a := newTestApp()
	a.pl.Cue([]music.Track{song("1", "一")})
	a.pl.SetLyrics(nil)
	a.nowPlaying.Set(true)
	tt := ui.NewTester(a.view, float32(1200), float32(800))
	wake := float32(400)
	settle := func() {
		wake++
		tt.MoveTo(ui.Point{X: wake, Y: 300})
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
	}
	settle()
	first, ok := tt.Find("Lyrics")
	if !ok {
		t.Fatal("no Lyrics tab")
	}
	for _, tab := range []string{"Stage", "Comments", "Lyrics"} {
		if err := tt.Click(tab); err != nil {
			t.Fatal(err)
		}
		settle()
		if a.npPane.Get() == paneLyrics && tab != "Lyrics" {
			t.Fatalf("%s was not chosen", tab)
		}
		if r, _ := tt.Find("Lyrics"); r.X != first.X || r.Y != first.Y {
			t.Errorf("on %s the Lyrics tab is at %v,%v, was at %v,%v", tab, r.X, r.Y, first.X, first.Y)
		}
	}
	for _, pane := range []int{paneStage, paneLyrics} {
		a.npPane.Set(pane)
		a.comments.loaded, a.comments.total = true, 0
		settle()
		a.comments.total = 12345678
		settle()
		if r, _ := tt.Find("Lyrics"); r.X != first.X || r.Y != first.Y {
			t.Errorf("in pane %d, with the count, the Lyrics tab is at %v,%v, was at %v,%v", pane, r.X, r.Y, first.X, first.Y)
		}
	}
}

// pullNowPlaying opens Now Playing on the queue and pulls it down from the
// gap between the cover and the queue, by dy over steps moves 16 ms apart,
// and lets go after rest: the pointer still for that long, it throws
// nothing.
func pullNowPlaying(t *testing.T, dy float32, steps int, rest time.Duration) (*app, *ui.Tester) {
	t.Helper()
	a := newTestApp()
	a.pl.Cue([]music.Track{song("1", "宝船", "DOUDOU")})
	a.pl.SetLyrics(nil)
	{
		mygoValue0, mygoValue1 := true, paneLyrics
		a.nowPlaying.Set(mygoValue0)
		a.npPane.Set(mygoValue1)
	}
	tt := ui.NewTester(a.view, float32(1200), float32(800))
	tt.Advance(time.Second)
	x, y := float32(450), float32(300)
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.Frame()
	for i := 1; i <= steps; i++ {
		tt.MoveTo(ui.Point{X: x, Y: y + dy*float32(i)/float32(steps)})
	}
	tt.Advance(rest)
	tt.Release(ui.Point{X: x, Y: y + dy})
	tt.Frame()
	tt.Advance(time.Second)
	return a, tt
}

// Pulled down far and let go, Now Playing closes.
func TestPullNowPlayingDownCloses(t *testing.T) {
	a, tt := pullNowPlaying(t, 320, 12, 300*time.Millisecond)
	if a.nowPlaying.Get() || tt.HasText("No lyrics. Enjoy the music.") {
		t.Error("still open after a long pull")
	}
}

// A short, slow pull springs back, Now Playing still open and at rest.
func TestShortPullSpringsBack(t *testing.T) {
	a, tt := pullNowPlaying(t, 60, 6, 300*time.Millisecond)
	if !a.nowPlaying.Get() || !tt.HasText("No lyrics. Enjoy the music.") {
		t.Fatal("closed after a short pull")
	}
	if a.npShift.Get() != 0 || a.npPull != 0 {
		t.Errorf("not back in place: shift %v, pull %v", a.npShift.Get(), a.npPull)
	}
}

// A flick down closes Now Playing, though it went only a little way.
func TestFlickNowPlayingDownCloses(t *testing.T) {
	a, _ := pullNowPlaying(t, 80, 3, 0)
	if a.nowPlaying.Get() {
		t.Error("still open after a flick")
	}
}

// Now Playing slides up from below the window as it opens, rather than
// fading in: the bottom is covered well before the top, and the queue is
// still below its place a little way in.
func TestNowPlayingSlidesUp(t *testing.T) {
	a := newTestApp()
	a.pl.Cue([]music.Track{song("1", "宝船", "DOUDOU")})
	a.pl.SetLyrics(nil)
	a.npPane.Set(paneLyrics)
	tt := ui.NewTester(a.view, float32(1200), float32(800))
	tt.SetDark(false)
	tt.Frame()
	// opening is the window's top right and bottom right corners, before and
	// a little way into opening, and how far below its place the queue's
	// title is then.
	at := func() (px [2][3]uint32) {
		img := tt.Image()
		sc := float32(img.Bounds().Dx()) / 1200
		for i, y := range []float32{60, 780} {
			r, g, b, _ := img.At(int(1100*sc), int(y*sc)).RGBA()
			px[i] = [3]uint32{r, g, b}
		}
		return px
	}
	before := at()
	a.nowPlaying.Set(true)
	tt.Frame()
	tt.Advance(16 * time.Millisecond)
	tt.Frame()
	tt.Advance(60 * time.Millisecond)
	tt.Frame()
	during := at()
	mid, _ := tt.Find("Album Cover")
	tt.Advance(time.Second)
	tt.Frame()
	rest, ok := tt.Find("Album Cover")
	if !ok {
		t.Fatal("now playing did not open")
	}
	// Its backdrop is dark, where the bar under it is light: half faded
	// in, it would be between the two.
	light := func(px [3]uint32) uint32 { return (px[0] + px[1] + px[2]) / 3 }
	if light(during[1]) > light(before[1])/2 {
		t.Errorf("sliding, the bottom right went from %v to only %v: not covered, or not yet all there", before[1], during[1])
	}
	if below := mid.Y - rest.Y; below < 100 {
		t.Errorf("sliding, the queue was only %v below its place", below)
	}
}

// In a window taller than wide, the lyrics start under the tabs, the line
// sung a third of the way down: they started level with the cover, which
// sits ever lower in the middle of its column as the window grows taller,
// leaving the top of the window empty and the lines before cut off.
func TestLyricsFillATallWindow(t *testing.T) {
	var lines []lyrics.Line
	for i := range 30 {
		at := time.Duration(i) * 5 * time.Second
		lines = append(lines, lyrics.Line{At: at, End: at + 5*time.Second, Text: fmt.Sprintf("第%02d句", i)})
	}
	for _, size := range [][2]int{{1200, 800}, {750, 1330}, {600, 1400}} {
		a := newTestApp()
		a.pl.Cue([]music.Track{song("1", "改变", "与非门")})
		a.pl.SetLyrics(lines)
		a.pl.Hold(77 * time.Second) // 第15句
		a.nowPlaying.Set(true)
		w, h := size[0], size[1]
		tt := ui.NewTester(a.view, float32(w), float32(h))
		tt.MoveTo(ui.Point{X: 400, Y: 300})
		settled(tt)
		settled(tt)
		tab, ok := tt.Find("Lyrics")
		if !ok {
			t.Fatal("no Lyrics tab")
		}
		lit, ok := tt.Find("第15句")
		if !ok {
			t.Fatalf("%dx%d: the line sung isn't shown", w, h)
		}
		cover, _ := tt.Find("Album Cover")
		// The pane starts level with the cover where the cover fills its
		// column's height, and right under the tabs where it can't.
		top := max(cover.Y, tab.Y+tab.H+8)
		if h > w {
			top = tab.Y + tab.H + 8
		}
		if want := top + (float32(h)-top)*0.3; lit.Y > want+60 {
			t.Errorf("%dx%d: the line sung is at %v, want about %v, a third of the way down the lyrics", w, h, lit.Y, want)
		}
	}
}
