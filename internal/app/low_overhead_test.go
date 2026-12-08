//go:build !android && !mytide_mobile

package app

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"mygo-music/internal/i18n"
)

func TestLowOverheadPreservesPreferencesAndControls(t *testing.T) {
	a, tt, _ := playingApp()
	a.settings.LyricsStage, a.settings.StageSparks, a.settings.ProgressWave = true, true, true
	a.settings.StageStyle, a.settings.Backdrop, a.settings.PlayerStyle = "tempera", "aurora", "vinyl"
	{
		mygoValue0, mygoValue1 := paneStage, true
		a.npPane.Set(mygoValue0)
		a.nowPlaying.Set(mygoValue1)
	}
	before := a.settings
	a.settings.LowOverhead = true
	a.applyLowOverhead()
	settled(tt)
	if a.pl.VisualizationEnabled() || !a.art.plain {
		t.Fatal("processing was not disabled")
	}
	if tt.HasText(T("Stage")) || tt.HasText(T("Stage Style")) {
		t.Fatal("stage still exposed")
	}
	for _, label := range []string{"Progress", "Next", "Previous", "Lyrics", "Playback Queue"} {
		if _, ok := tt.Find(T(label)); !ok {
			t.Fatalf("missing playback control %s", label)
		}
	}
	if a.effectivePane() != paneLyrics || a.npPane.Get() != paneStage {
		t.Fatal("stage preference was lost")
	}
	a.choosePane(paneStage)
	if a.effectivePane() != paneLyrics {
		t.Fatal("shortcut re-enabled stage")
	}
	a.choosePane(paneComments)
	a.choosePane(paneLyrics)
	if a.npPane.Get() != paneStage || !a.settings.LyricsStage {
		t.Fatal("plain lyrics tab overwrote saved stage choice")
	}
	if a.backdropCache.canvas != nil || a.npCoverState.track != "" || a.npScrub.nextSample != (time.Time{}) {
		t.Fatal("decorative rendering still active")
	}
	a.settings.LowOverhead = false
	a.applyLowOverhead()
	if !reflect.DeepEqual(a.settings, before) || !a.pl.VisualizationEnabled() || a.art.plain || a.effectivePane() != paneStage {
		t.Fatal("normal mode did not restore prior choices")
	}
}

// Count actual view builds, including timer-triggered ones, rather than just
// FramePending. The held playback position keeps this independent of wall time.
func TestLowOverheadBuildBudget(t *testing.T) {
	a, tt, builds := playingApp()
	{
		mygoValue0, mygoValue1 := true, paneStage
		a.nowPlaying.Set(mygoValue0)
		a.npPane.Set(mygoValue1)
	}
	a.pl.Hold(12 * time.Second)
	settled(tt)
	control := *builds
	for range 60 {
		tt.Advance(time.Second / 60)
	}
	if n := *builds - control; n != 0 {
		t.Fatalf("stage rebuilt the root %d times", n)
	}
	a.settings.LowOverhead, a.settings.ProgressWave = true, true
	a.settings.Backdrop, a.settings.PlayerStyle = "fog", "cassette"
	{
		mygoValue0, mygoValue1 := true, paneStage
		a.nowPlaying.Set(mygoValue0)
		a.npPane.Set(mygoValue1)
	}
	a.applyLowOverhead()
	for _, pos := range []time.Duration{12 * time.Second, 18 * time.Second} {
		a.pl.Hold(pos)
		settled(tt)
		start := *builds
		for range 60 {
			tt.Advance(time.Second / 60)
		}
		if n := *builds - start; n > 6 {
			t.Fatalf("%v: %d view builds in one second", pos, n)
		}
	}
	a.pl.TogglePlay()
	settled(tt)
	start := *builds
	for range 60 {
		tt.Advance(time.Second / 60)
	}
	if n := *builds - start; n != 0 {
		t.Fatalf("paused view still rebuilt %d times", n)
	}
}

func TestLowOverheadSettingPersists(t *testing.T) {
	a := newTestApp()
	a.settings.path = filepath.Join(t.TempDir(), "settings.json")
	a.route.Set(route{page: pageSettings})
	a.settingsQuery.Set(T("Low overhead mode"))
	tt := ui.NewTester(a.view, float32(1000), float32(800))
	settled(tt)
	onMainThread(func() { clickSettingRole(t, tt, ui.RoleSwitch, T("Low overhead mode")) })
	if !a.settings.LowOverhead || a.pl.VisualizationEnabled() {
		t.Fatal("setting did not reach running player")
	}
	b, err := os.ReadFile(a.settings.path)
	if err != nil {
		t.Fatal(err)
	}
	var saved settings
	if json.Unmarshal(b, &saved) != nil || !saved.LowOverhead {
		t.Fatal("setting not saved")
	}
	settled(tt)
	onMainThread(func() { clickSettingRole(t, tt, ui.RoleSwitch, T("Low overhead mode")) })
	if a.settings.LowOverhead || !a.pl.VisualizationEnabled() {
		t.Fatal("disabling did not resume analysis")
	}
}

func TestLowOverheadFrames(t *testing.T) {
	dir := framesDir(t)
	i18n.SetLanguage(i18n.Chinese)
	defer i18n.SetLanguage(i18n.English)
	for _, width := range []int{720, 1280} {
		a, _, _ := playingApp()
		a.settings.LowOverhead = true
		{
			mygoValue0, mygoValue1 := paneStage, true
			a.npPane.Set(mygoValue0)
			a.nowPlaying.Set(mygoValue1)
		}
		a.pl.Hold(12 * time.Second)
		a.applyLowOverhead()
		tt := ui.NewTester(a.view, float32(width), float32(800))
		settled(tt)
		saveFrame(t, dir, fmt.Sprintf("low-overhead-%d.png", width), tt.Image())
	}
	for _, dark := range []bool{false, true} {
		a := newTestApp()
		a.screen = &testFullscreenWindow{}
		a.settings.LowOverhead = true
		a.applyLowOverhead()
		a.route.Set(route{page: pageSettings})
		a.settingsQuery.Set(T("General"))
		tt := ui.NewTester(a.view, float32(720), float32(800))
		tt.SetDark(dark)
		settled(tt)
		saveFrame(t, dir, fmt.Sprintf("general-settings-dark-%v.png", dark), tt.Image())
	}
}
