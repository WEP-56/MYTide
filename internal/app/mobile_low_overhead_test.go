//go:build mytide_mobile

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
	"mygo-music/internal/lyrics"
	"mygo-music/internal/music"
)

func TestMobileLowOverheadSettingsAndPlayback(t *testing.T) {
	for _, width := range []int{320, 393} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			a := newTestApp()
			a.settings.path = filepath.Join(t.TempDir(), "settings.json")
			a.settings.LyricsStage, a.settings.StageSparks, a.settings.ProgressWave = true, true, true
			a.settings.StageStyle, a.settings.Backdrop, a.settings.PlayerStyle = "tempera", "aurora", "vinyl"
			a.npPane.Set(paneStage)
			before := a.settings
			a.pl.Cue([]music.Track{song("1", "First"), song("2", "Second")})
			a.pl.SetLyrics([]lyrics.Line{{Text: "A quiet tide", At: 0}, {Text: "Carries us home", At: 10 * time.Second}})
			a.open(route{page: pageSettings})
			tt := ui.NewTester(a.view, float32(width), 720)
			tt.SetDark(width == 393)
			mobileSettled(tt)
			toggle := func() {
				t.Helper()
				node, ok := tt.AccessByRole(ui.RoleSwitch, T("Low overhead mode"))
				if !ok {
					t.Fatal("low overhead toggle is missing")
				}
				r := node.Bounds
				onMainThread(func() { tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}) })
				mobileSettled(tt)
			}
			toggle()
			if !a.lowOverhead() || a.pl.VisualizationEnabled() || !a.art.plain {
				t.Fatal("mobile setting did not disable analysis and decorative artwork")
			}
			b, err := os.ReadFile(a.settings.path)
			var saved settings
			if err != nil || json.Unmarshal(b, &saved) != nil || !saved.LowOverhead || !saved.LyricsStage || saved.PlayerStyle != "vinyl" {
				t.Fatal("low overhead mode or the original appearance was not saved")
			}
			// Loading the saved values must apply the same policy on startup.
			restarted := newTestApp()
			restarted.settings = saved
			restarted.applyLowOverhead()
			if restarted.pl.VisualizationEnabled() || !restarted.art.plain {
				t.Fatal("saved setting did not apply after restart")
			}
			if dir := os.Getenv("MM_FRAMES"); dir != "" {
				saveFrame(t, dir, fmt.Sprintf("mobile-low-overhead-settings-%d.png", width), tt.Image())
			}

			a.mobileHomeReturn()
			mobileSettled(tt)
			if tt.HasText(T("Stage")) || tt.HasText(T("Stage Style")) || !tt.HasText("A quiet tide") {
				t.Fatal("listening surface did not switch from stage to plain lyrics")
			}
			for _, label := range []string{"Progress", "Previous", "Next", "Play/Pause", "Queue", "Search"} {
				if _, ok := tt.Find(T(label)); !ok {
					t.Fatalf("missing playback control: %s", label)
				}
			}
			a.mobileSwipe(-100, 0)
			a.mobileSwipe(100, 0)
			if a.effectivePane() != paneLyrics || a.npPane.Get() != paneStage || !a.settings.LyricsStage {
				t.Fatal("swiping re-enabled stage or discarded the saved preference")
			}
			if dir := os.Getenv("MM_FRAMES"); dir != "" {
				saveFrame(t, dir, fmt.Sprintf("mobile-low-overhead-home-%d.png", width), tt.Image())
			}
			a.mobileTurn(1, time.Now())
			tt.Frame()
			if a.mobile.turn != 0 || a.pl.Current().ID != "2" {
				t.Fatal("next track still waited for the decorative transition")
			}
			a.mobileOpen("queue")
			tt.Frame()
			if a.mobile.sheetMotion.progress != 1 {
				t.Fatal("queue opening still required animation frames")
			}
			a.mobileBack()
			a.mobileNav.Set(true)
			tt.Frame()
			if a.mobile.navMotion.progress != 1 {
				t.Fatal("navigation opening still required animation frames")
			}
			a.mobileBack()
			a.open(route{page: pageSettings})
			mobileSettled(tt)
			toggle()
			if !reflect.DeepEqual(a.settings, before) || !a.pl.VisualizationEnabled() || a.art.plain || a.effectivePane() != paneStage {
				t.Fatal("disabling low overhead did not restore the original appearance and analysis")
			}
		})
	}
}

func TestMobileLowOverheadBuildBudget(t *testing.T) {
	for _, progressWave := range []bool{false, true} {
		t.Run(fmt.Sprint(progressWave), func(t *testing.T) {
			a := newTestApp()
			a.settings.LowOverhead, a.settings.ProgressWave, a.settings.LyricsStage = true, progressWave, true
			a.settings.Backdrop, a.settings.PlayerStyle = "fog", "cassette"
			a.npPane.Set(paneStage)
			a.applyLowOverhead()
			a.pl.Cue([]music.Track{song("1", "First"), song("2", "Second")})
			a.pl.SetLyrics([]lyrics.Line{{Text: "A quiet tide", At: 0}, {Text: "Carries us home", At: 30 * time.Second}})
			a.pl.Hold(12 * time.Second)
			builds := 0
			tt := ui.NewTester(func() { builds++; a.view() }, 393, 800)
			mobileSettled(tt)
			start := builds
			made := tt.Stats().Made
			for range 180 {
				tt.Advance(time.Second / 60)
			}
			// Signal bindings and the progress painter update without rebuilding the root.
			if n := builds - start; n != 0 {
				t.Fatalf("retained home rebuilt %d times in three seconds", n)
			}
			if n := tt.Stats().Made - made; n != 0 {
				t.Fatalf("idle home recreated %d nodes", n)
			}
			if !a.npScrub.nextSample.IsZero() || a.backdropCache.canvas != nil || a.comments.track != "" {
				t.Fatal("visualization, backdrop or automatic comments remained active")
			}
			a.open(route{page: pageSettings})
			mobileSettled(tt)
			start = builds
			made = tt.Stats().Made
			for range 180 {
				tt.Advance(time.Second / 60)
			}
			if n := builds - start; n != 0 {
				t.Fatalf("retained mini player rebuilt the root %d times", n)
			}
			if n := tt.Stats().Made - made; n != 0 {
				t.Fatalf("idle mini player recreated %d nodes", n)
			}
			// The retained mini must still follow a playback change.
			a.pl.Jump(1)
			mobileSettled(tt)
			if !tt.HasText("Second") {
				t.Fatal("retained mini did not follow the current track")
			}
		})
	}
}
