//go:build windows && !mytide_mobile

package app

import (
	"errors"
	"github.com/egoist/mygo/ui"
	"maps"
	"mygo-music/internal/i18n"
	"path/filepath"
	"testing"
)

func fakeHotkeys(t *testing.T) (map[string]func(), *string) {
	t.Helper()
	oldRegister, oldUnregister := registerHotkey, unregisterHotkey
	handlers := map[string]func(){}
	blocked := ""
	registerHotkey = func(key string, fn func()) error {
		if key == blocked || handlers[key] != nil {
			return errors.New("busy")
		}
		handlers[key] = fn
		return nil
	}
	unregisterHotkey = func(key string) { delete(handlers, key) }
	t.Cleanup(func() { registerHotkey, unregisterHotkey = oldRegister, oldUnregister })
	return handlers, &blocked
}
func TestHotkeyNormalization(t *testing.T) {
	for raw, want := range map[string]string{" alt + control + p ": "Ctrl+Alt+P", "Win+Shift+left": "Super+Shift+Left", "Ctrl+F01": "Ctrl+F1", "": ""} {
		got, err := normalizeHotkey(raw)
		if err != nil || got != want {
			t.Fatalf("%q => %q %v", raw, got, err)
		}
	}
	for _, raw := range []string{"A", "Shift+A", "Ctrl+", "Ctrl+Alt+Typo", "Ctrl+F25", "Ctl+P"} {
		if _, err := normalizeHotkey(raw); err == nil {
			t.Fatalf("accepted %q", raw)
		}
	}
	_, _, err := normalizedBindings(hotkeySettings{Enabled: true, Bindings: map[string]string{"play": "Ctrl+F1", "next": "Control+f01"}})
	if err == nil {
		t.Fatal("duplicate aliases accepted")
	}
}
func TestHotkeyTransactionAndDisable(t *testing.T) {
	handlers, blocked := fakeHotkeys(t)
	a := newTestApp()
	a.settings.path = filepath.Join(t.TempDir(), "settings.json")
	original := hotkeySettings{Enabled: true, Bindings: map[string]string{"play": "Ctrl+Alt+P"}}
	if err := a.applyHotkeys(original, true); err != nil {
		t.Fatal(err)
	}
	*blocked = "Ctrl+Alt+N"
	if err := a.applyHotkeys(hotkeySettings{Enabled: true, Bindings: map[string]string{"next": "Ctrl+Alt+N", "window": "Ctrl+Alt+M"}}, true); err == nil {
		t.Fatal("conflict ignored")
	}
	if len(handlers) != 1 || handlers["Ctrl+Alt+P"] == nil || !maps.Equal(a.settings.Hotkeys.Bindings, map[string]string{"play": "Ctrl+Alt+P", "next": "", "previous": "", "window": ""}) {
		t.Fatal("conflict damaged original bindings")
	}
	*blocked = ""
	a.settings.path = t.TempDir()
	if err := a.applyHotkeys(hotkeySettings{Enabled: true, Bindings: map[string]string{"next": "Ctrl+Alt+N"}}, true); err == nil {
		t.Fatal("failed save ignored")
	}
	if len(handlers) != 1 || handlers["Ctrl+Alt+P"] == nil {
		t.Fatal("failed save leaked registration")
	}
	a.settings.path = ""
	if err := a.applyHotkeys(hotkeySettings{Bindings: map[string]string{"play": "invalid draft"}}, true); err != nil {
		t.Fatal("could not disable invalid draft", err)
	}
	if len(handlers) != 0 {
		t.Fatal("disabled shortcuts still registered")
	}
}
func TestHotkeyActionSwapDoesNotKeepOldAction(t *testing.T) {
	handlers, _ := fakeHotkeys(t)
	a := newTestApp()
	if err := a.applyHotkeys(hotkeySettings{Enabled: true, Bindings: map[string]string{"play": "Ctrl+Alt+P", "next": "Ctrl+Alt+N"}}, false); err != nil {
		t.Fatal(err)
	}
	if err := a.applyHotkeys(hotkeySettings{Enabled: true, Bindings: map[string]string{"next": "Ctrl+Alt+P", "play": "Ctrl+Alt+N"}}, false); err != nil {
		t.Fatal(err)
	}
	if len(handlers) != 2 || a.hotkeys.active["Ctrl+Alt+P"] != "next" {
		t.Fatal("swap lost registrations")
	}
	a.releaseHotkeys()
	if len(handlers) != 0 {
		t.Fatal("quit leaked registrations")
	}
}
func TestHotkeySettingsEditing(t *testing.T) {
	fakeHotkeys(t)
	a := newTestApp()
	a.settings.Hotkeys.Enabled = true
	tt := ui.NewTester(func() {
		c := ui.Current()
		a.pal = paletteFor(c.Theme())
		a.settingsGroup(a.pal, settingsSection{id: "hotkeys", build: func(row settingsRow, block settingsBlock) { a.hotkeySettingsView(row, block) }}, T("Global shortcuts"), "")
	}, float32(720), float32(700))
	tt.Frame()
	clickSettingRole(t, tt, ui.RoleTextField, T("Play/Pause")+" · "+T("Shortcut"))
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("Ctrl+Alt+F9")
	tt.Frame()
	if err := tt.Click(T("Save shortcuts")); err != nil {
		t.Fatal(err)
	}
	if a.settings.Hotkeys.Bindings["play"] != "Ctrl+Alt+F9" {
		t.Fatal("typed draft was lost")
	}
}
func TestHotkeySettingsFrames(t *testing.T) {
	dir := framesDir(t)
	i18n.SetLanguage(i18n.Chinese)
	defer i18n.SetLanguage(i18n.English)
	for _, dark := range []bool{false, true} {
		a := newTestApp()
		a.route.Set(route{page: pageSettings})
		a.settingsQuery.Set(T("Global shortcuts"))
		tt := ui.NewTester(a.view, float32(900), float32(850))
		tt.SetDark(dark)
		settled(tt)
		name := "hotkeys-light.png"
		if dark {
			name = "hotkeys-dark.png"
		}
		saveFrame(t, dir, name, tt.Image())
	}
}

func TestHotkeySettingsEnableResetAndFeedback(t *testing.T) {
	fakeHotkeys(t)
	a := newTestApp()
	tt := ui.NewTester(func() {
		a.settingsGroup(a.pal, settingsSection{id: "hotkeys", build: a.hotkeySettingsView}, T("Global shortcuts"), "")
	}, 720, 900)
	defer tt.Close()
	tt.Frame()
	if err := tt.Click(T("Enable global shortcuts")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	label := T("Play/Pause") + " · " + T("Shortcut")
	clickSettingRole(t, tt, ui.RoleTextField, label)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("Ctrl+Alt+F9")
	if a.hotkeys.draft.Bindings["play"] != "Ctrl+Alt+F9" {
		t.Fatal("enabling shortcuts did not enable the editor")
	}
	if err := tt.Click(T("Use suggested keys")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText(T("Suggested keys loaded. Save to apply.")) {
		t.Fatal("reset feedback did not update")
	}
	if err := tt.Click(T("Save shortcuts")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.settings.Hotkeys.Bindings["play"] != "Ctrl+Alt+Space" || !tt.HasText(T("Keyboard shortcuts saved")) {
		t.Fatal("reset keys or save feedback stayed stale")
	}
}
