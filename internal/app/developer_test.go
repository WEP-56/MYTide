package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"mygo-music/internal/i18n"
)

func developerTester(a *app, width int) *ui.Tester {
	return ui.NewTester(func() {
		c := ui.Current()
		a.pal = paletteFor(c.Theme())
		for _, sec := range a.settingsSections(a.pal) {
			if sec.id == "developer" {
				a.settingsGroup(a.pal, sec, sec.title, "")
			}
		}
	}, float32(width), float32(650))
}

func TestDeveloperLogControls(t *testing.T) {
	a := newTestApp()
	a.settings.path = filepath.Join(t.TempDir(), "settings.json")
	restore := a.installDeveloperLog()
	defer restore()
	log.Print("not collected")
	tt := developerTester(a, 720)
	tt.Frame()
	if a.settings.DeveloperLogging || a.developerLogs().Snapshot() != "" {
		t.Fatal("logging should be disabled by default")
	}
	onMainThread(func() { clickSettingRole(t, tt, ui.RoleSwitch, T("Enable diagnostic logs")) })
	if !a.settings.DeveloperLogging {
		t.Fatal("logging switch did not enable collection")
	}
	b, err := os.ReadFile(a.settings.path)
	if err != nil {
		t.Fatal(err)
	}
	var saved settings
	if json.Unmarshal(b, &saved) != nil || !saved.DeveloperLogging {
		t.Fatal("choice not persisted")
	}
	a.actionFailed(a.library, errors.New("song already in playlist"), "Could not add")
	if err := tt.Click(T("View logs")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !strings.Contains(a.developer.text, "song already in playlist") {
		t.Fatal("source error was not available in viewer")
	}
	if n, ok := tt.AccessByRole(ui.RoleTextField, T("Log contents")); !ok || !n.ReadOnly {
		t.Fatal("log view should be read-only")
	}
	oldCopy := copyText
	var copied string
	copyText = func(s string) error { copied = s; return nil }
	defer func() { copyText = oldCopy }()
	if err := tt.Click(T("Copy logs")); err != nil {
		t.Fatal(err)
	}
	if copied != a.developer.text {
		t.Fatal("copy did not use displayed logs")
	}
	log.Print("new record")
	if err := tt.Click(T("Refresh logs")); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(a.developer.text, "new record") {
		t.Fatal("refresh did not load new records")
	}
	if err := tt.Click(T("Clear logs")); err != nil {
		t.Fatal(err)
	}
	if a.developer.text != "" || a.developerLogs().Snapshot() != "" {
		t.Fatal("clear left logs behind")
	}
	log.Print("will be forgotten")
	onMainThread(func() { clickSettingRole(t, tt, ui.RoleSwitch, T("Enable diagnostic logs")) })
	if a.settings.DeveloperLogging || a.developer.viewing || a.developerLogs().Snapshot() != "" {
		t.Fatal("disabling did not clear and close logs")
	}
}

// Opt-in native renders cover the new settings at narrow desktop width.
func TestDeveloperAndCacheFrames(t *testing.T) {
	dir := framesDir(t)
	i18n.SetLanguage(i18n.Chinese)
	defer i18n.SetLanguage(i18n.English)
	for _, mode := range []string{"light", "dark"} {
		for _, width := range []int{720, 1100} {
			a := newTestApp()
			a.settings.Appearance = mode
			a.settings.DeveloperLogging = true
			a.developer.viewing = true
			fmt.Fprintln(a.developerLogs(), "2026/12/06 14:30:00 source demo: 暂时无法播放，请稍后重试")
			a.developer.text = a.developerLogs().Snapshot()
			onMainThread(a.settings.applyAppearance)
			tt := developerTester(a, width)
			tt.SetDark(mode == "dark")
			settled(tt)
			saveFrame(t, dir, fmt.Sprintf("developer-%s-%d.png", mode, width), tt.Image())
			cache := ui.NewTester(func() {
				c := ui.Current()
				a.pal = paletteFor(c.Theme())
				for _, sec := range a.settingsSections(a.pal) {
					if sec.id == "cache" {
						a.settingsGroup(a.pal, sec, sec.title, "")
					}
				}
			}, float32(width), float32(500))
			cache.SetDark(mode == "dark")
			settled(cache)
			saveFrame(t, dir, fmt.Sprintf("cache-%s-%d.png", mode, width), cache.Image())
		}
	}
	onMainThread(func() { defaultSettings().applyAppearance() })
}
