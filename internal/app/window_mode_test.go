//go:build !android && !mytide_mobile

package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"mygo-music/internal/music"
)

type testFullscreenWindow struct {
	on    bool
	calls int
}

func (w *testFullscreenWindow) IsFullScreen() bool    { return w.on }
func (w *testFullscreenWindow) SetFullScreen(on bool) { w.on = on; w.calls++ }

func TestFullScreenShortcutAndEscape(t *testing.T) {
	a := newTestApp()
	w := &testFullscreenWindow{}
	a.screen = w
	a.pl.Cue([]music.Track{song("one", "One"), song("two", "Two")})
	tt := ui.NewTester(a.view, float32(1280), float32(800))
	settled(tt)
	tt.Key(ui.Alt, ui.KeyEnter)
	if !w.on || w.calls != 1 {
		t.Fatal("Alt+Enter did not enter full screen once")
	}
	tt.Key(ui.Alt, ui.KeyEnter)
	if w.on || w.calls != 2 {
		t.Fatal("Alt+Enter did not leave full screen once")
	}
	if err := tt.Click(T("Enter full screen")); err != nil {
		t.Fatal(err)
	}
	if !w.on {
		t.Fatal("titlebar button did not enter full screen")
	}
	{
		mygoValue0, mygoValue1 := true, true
		a.nowPlaying.Set(mygoValue0)
		a.queueOpen.Set(mygoValue1)
	}
	settled(tt)
	tt.Key(0, ui.KeyEscape)
	if a.queueOpen.Get() || !w.on {
		t.Fatal("Escape did not dismiss queue first")
	}
	tt.Key(0, ui.KeyEscape)
	if w.on || !a.nowPlaying.Get() {
		t.Fatal("Escape should leave full screen without leaving the song")
	}
	tt.Key(0, ui.KeyEscape)
	if a.nowPlaying.Get() {
		t.Fatal("normal Escape no longer closes now playing")
	}
	if a.pl.Current().ID != "one" || len(a.pl.Queue()) != 2 {
		t.Fatal("window mode changed playback")
	}
}

func TestDisplayAwakeLifecycle(t *testing.T) {
	old := keepDisplayAwake
	defer func() { keepDisplayAwake = old }()
	active, calls := 0, 0
	keepDisplayAwake = func() func() { active++; calls++; return func() { active-- } }
	a := newTestApp()
	a.syncDisplayAwake(true)
	if calls != 0 {
		t.Fatal("display wake should default off")
	}
	a.settings.KeepDisplayAwake = true
	a.syncDisplayAwake(true)
	a.syncDisplayAwake(true)
	if active != 1 || calls != 1 {
		t.Fatal("duplicate or missing wake lock")
	}
	a.syncDisplayAwake(false)
	if active != 0 {
		t.Fatal("hidden window kept display awake")
	}
	a.syncDisplayAwake(true)
	a.settings.KeepDisplayAwake = false
	a.syncDisplayAwake(true)
	if active != 0 {
		t.Fatal("disabled setting retained lock")
	}
	a.settings.KeepDisplayAwake = true
	a.syncDisplayAwake(true)
	a.quitting = true
	a.syncDisplayAwake(true)
	a.releaseDisplay()
	if active != 0 {
		t.Fatal("quit retained or double-released lock")
	}
}
