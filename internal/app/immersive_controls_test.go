package app

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"mygo-music/internal/i18n"
	"mygo-music/internal/music"
	"testing"
	"time"
)

// Long podcast timestamps remain a single line at each player-bar size.
func TestLongDurationPlayerBar(t *testing.T) {
	for _, w := range []int{720, 880, 1280} {
		a := newTestApp()
		a.pl.Cue([]music.Track{{ID: "long", Source: "fake", Name: "Long podcast", Duration: 13847000}})
		tt := ui.NewTester(a.view, w, 700)
		settled(tt)
		r, ok := tt.Find("230:47")
		if !ok || r.H > 20 || r.W < timeLabelWidth(13847*time.Second)-1 {
			t.Errorf("%d: timestamp wrapped or missing %+v", w, r)
		}
	}
}

// Pointer movement reveals the toolbar; idling and leaving hide its hit targets.
func TestImmersiveToolbarIdle(t *testing.T) {
	a := newTestApp()
	a.pl.Cue([]music.Track{song("1", "Track")})
	a.pl.SetLyrics(nil)
	a.nowPlaying = true
	tt := ui.NewTester(a.view, 1000, 700)
	tt.Move(400, 300)
	settled(tt)
	if _, ok := tt.Find(T("Lyrics")); !ok {
		t.Fatal("movement did not reveal icons")
	}
	tt.Advance(4 * time.Second)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	if _, ok := tt.Find(T("Lyrics")); ok {
		t.Fatal("idle toolbar is still accessible")
	}
	tt.Move(401, 300)
	settled(tt)
	if _, ok := tt.Find(T("Lyrics")); !ok {
		t.Fatal("toolbar did not wake")
	}
	tt.Move(-10, -10)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	if _, ok := tt.Find(T("Lyrics")); ok {
		t.Fatal("toolbar stayed after pointer left")
	}
}

// Removed panes route to one drawer; recommendations preserve the former wall data.
func TestUnifiedQueueDrawer(t *testing.T) {
	a := newTestApp()
	a.pl.Cue([]music.Track{song("1", "Earlier"), song("2", "Current"), song("3", "Later")})
	a.pl.Jump(1)
	a.queueOpen = true
	if !a.queueOpen || a.queueTab != 0 {
		t.Fatal("queue did not route to drawer")
	}
	tt := ui.NewTester(a.view, 1200, 800)
	settled(tt)
	if tt.HasText("Earlier") || !tt.HasText("Later") {
		t.Fatal("pending contains history or misses upcoming track")
	}
	if err := tt.Click(T("Recommended")); err != nil {
		t.Fatal(err)
	}
	settled(tt)
	if !tt.HasText("Earlier") || !tt.HasText("Later") {
		t.Fatal("former wall selection missing")
	}
	if err := tt.Click("Earlier"); err != nil {
		t.Fatal(err)
	}
	if a.pl.Current().ID != "1" {
		t.Fatal("recommendation did not play")
	}
	for _, tab := range a.npTabs() {
		if tab.pane != paneLyrics && tab.pane != paneStage && tab.pane != paneComments {
			t.Fatal("removed pane still listed")
		}
	}
}

func TestImmersiveControlsFrames(t *testing.T) {
	dir := framesDir(t)
	i18n.SetLanguage(i18n.Chinese)
	defer i18n.SetLanguage(i18n.English)
	a := newTestApp()
	tracks := framesTracks(a)
	tracks[0].Duration = 13847000
	a.pl.Cue(tracks)
	a.pl.SetLyrics(nil)
	tt := ui.NewTester(a.view, 1200, 800)
	settled(tt)
	saveFrame(t, dir, "long-duration-player.png", tt.Image())
	for _, width := range []int{720, 880} {
		tt.SetSize(width, 580)
		settled(tt)
		saveFrame(t, dir, fmt.Sprintf("long-duration-%d.png", width), tt.Image())
	}
	tt.SetSize(1200, 800)
	settled(tt)
	a.nowPlaying = true
	tt.Move(400, 300)
	settled(tt)
	saveFrame(t, dir, "immersive-icons.png", tt.Image())
	a.queueOpen = true
	settled(tt)
	saveFrame(t, dir, "queue-pending.png", tt.Image())
	tt.Click(T("Recommended"))
	settled(tt)
	saveFrame(t, dir, "queue-recommended.png", tt.Image())
	tt.SetDark(true)
	settled(tt)
	saveFrame(t, dir, "queue-recommended-dark.png", tt.Image())
	a.queueOpen = false
	a.choosePane(paneStage)
	tt.Move(405, 300)
	settled(tt)
	saveFrame(t, dir, "immersive-stage-icons.png", tt.Image())
	tt.Advance(4 * time.Second)
	settled(tt)
	saveFrame(t, dir, "immersive-hidden.png", tt.Image())
}
