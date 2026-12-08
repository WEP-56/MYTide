package app

import (
	"errors"
	"fmt"
	"github.com/egoist/mygo"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"maps"
	"runtime"
	"strconv"
	"strings"
)

type hotkeySettings struct {
	Enabled  bool              `json:"enabled,omitempty"`
	Bindings map[string]string `json:"bindings,omitempty"`
}
type hotkeyState struct {
	active map[string]string
	draft  *hotkeySettings
	status string
}

var hotkeyActions = []struct{ id, label string }{
	{"play", N("Play/Pause")}, {"previous", N("Previous")}, {"next", N("Next")}, {"window", N("Show / Hide Window")},
}

func defaultHotkeyBindings() map[string]string {
	return map[string]string{"play": "Ctrl+Alt+Space", "previous": "Ctrl+Alt+Left", "next": "Ctrl+Alt+Right", "window": "Ctrl+Alt+M"}
}
func hotkeysAvailable() bool { return runtime.GOOS == "windows" && !mobileShell }

var registerHotkey = mygo.GlobalShortcut.Register
var unregisterHotkey = mygo.GlobalShortcut.Unregister

// Require modifiers so normal typing cannot become a system-wide action.
func normalizeHotkey(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}
	parts := strings.Split(raw, "+")
	mods := map[string]bool{}
	for _, part := range parts[:len(parts)-1] {
		switch strings.ToLower(strings.TrimSpace(part)) {
		case "ctrl", "control":
			mods["Ctrl"] = true
		case "alt":
			mods["Alt"] = true
		case "shift":
			mods["Shift"] = true
		case "win", "super":
			mods["Super"] = true
		default:
			return "", errors.New("unknown modifier")
		}
	}
	if !mods["Ctrl"] && !mods["Alt"] && !mods["Super"] {
		return "", errors.New("Ctrl, Alt or Win is required")
	}
	key := strings.ToUpper(strings.TrimSpace(parts[len(parts)-1]))
	names := map[string]string{"SPACE": "Space", "ENTER": "Enter", "TAB": "Tab", "ESC": "Escape", "ESCAPE": "Escape", "LEFT": "Left", "RIGHT": "Right", "UP": "Up", "DOWN": "Down", "HOME": "Home", "END": "End", "PAGEUP": "PageUp", "PAGEDOWN": "PageDown", "INSERT": "Insert", "DELETE": "Delete", "BACKSPACE": "Backspace"}
	if name, ok := names[key]; ok {
		key = name
	} else if len(key) == 1 && ((key[0] >= 'A' && key[0] <= 'Z') || (key[0] >= '0' && key[0] <= '9')) {
	} else {
		n, err := strconv.Atoi(strings.TrimPrefix(key, "F"))
		if !strings.HasPrefix(key, "F") || err != nil || n < 1 || n > 24 {
			return "", errors.New("unsupported key")
		}
		key = fmt.Sprintf("F%d", n)
	}
	out := []string{}
	for _, m := range []string{"Super", "Ctrl", "Alt", "Shift"} {
		if mods[m] {
			out = append(out, m)
		}
	}
	return strings.Join(append(out, key), "+"), nil
}

func normalizedBindings(s hotkeySettings) (hotkeySettings, map[string]string, error) {
	s.Bindings = maps.Clone(s.Bindings)
	if s.Bindings == nil {
		s.Bindings = defaultHotkeyBindings()
	}
	active := map[string]string{}
	if !s.Enabled {
		return s, active, nil
	}
	for _, action := range hotkeyActions {
		raw, err := normalizeHotkey(s.Bindings[action.id])
		if err != nil {
			return s, nil, fmt.Errorf("%s: %s", T(action.label), T("Use Ctrl, Alt or Win with a letter, arrow, Space or F1-F24"))
		}
		s.Bindings[action.id] = raw
		if raw == "" || !s.Enabled {
			continue
		}
		if _, exists := active[raw]; exists {
			return s, nil, errors.New(Tf("Shortcut %s is assigned more than once", raw))
		}
		active[raw] = action.id
	}
	return s, active, nil
}

// Register additions before releasing old bindings. Failure rolls back only
// additions, leaving the last working configuration in place.
func (a *app) applyHotkeys(s hotkeySettings, persist bool) error {
	if !hotkeysAvailable() {
		return nil
	}
	s, wanted, err := normalizedBindings(s)
	if err != nil {
		return err
	}
	added := []string{}
	rollback := func() {
		for _, key := range added {
			unregisterHotkey(key)
		}
	}
	for key := range wanted {
		if _, exists := a.hotkeys.active[key]; exists {
			continue
		}
		if err := registerHotkey(key, func() { a.runHotkey(a.hotkeys.active[key]) }); err != nil {
			rollback()
			return errors.New(Tf("Couldn't register %s. It may be in use by another app.", key))
		}
		added = append(added, key)
	}
	if persist {
		before := a.settings.Hotkeys
		a.settings.Hotkeys = s
		if err := a.settings.save(); err != nil {
			a.settings.Hotkeys = before
			rollback()
			return errors.New(T("Couldn't save keyboard shortcuts"))
		}
	}
	old := a.hotkeys.active
	a.hotkeys.active = wanted
	for key := range old {
		if _, keep := wanted[key]; !keep {
			unregisterHotkey(key)
		}
	}
	return nil
}
func (a *app) releaseHotkeys() {
	for key := range a.hotkeys.active {
		unregisterHotkey(key)
	}
	a.hotkeys.active = nil
}
func (a *app) runHotkey(action string) {
	if a.quitting || a.pl == nil {
		return
	}
	switch action {
	case "play":
		a.pl.TogglePlay()
	case "previous":
		a.pl.Prev()
	case "next":
		a.pl.Next()
	case "window":
		if a.win != nil && a.win.IsVisible() && !a.win.IsMinimized() {
			a.win.Hide()
		} else {
			a.showMain()
		}
	default:
		return
	}
	a.redraw()
}
func (a *app) hotkeySettingsView(row settingsRow, block settingsBlock) {
	rev := ui.NewSignal(0)
	ui.Dynamic(func() {
		rev.Get()
		a.hotkeySettingsBody(row, block, rev)
	})
}

func (a *app) hotkeySettingsBody(row settingsRow, block settingsBlock, rev *ui.Signal[int]) {
	if a.hotkeys.draft == nil {
		s := a.settings.Hotkeys
		s.Bindings = maps.Clone(s.Bindings)
		if s.Bindings == nil {
			s.Bindings = defaultHotkeyBindings()
		}
		a.hotkeys.draft = &s
	}
	d := a.hotkeys.draft
	row(T("Enable global shortcuts"), T("Works while MYTide runs in the background. Changes apply after saving."), func() {
		boundSwitch(&d.Enabled).Key("hotkeys-on").Label(T("Enable global shortcuts")).OnChange(func() { bump(rev) })
	})
	for _, action := range hotkeyActions {
		row(T(action.label), T("Leave blank to disable this action"), func() {
			value := d.Bindings[action.id]
			field := boundText(&value).Key(action.id).Style(sty.Width(220), sty.MaxWidth(sty.Percent(100))).Label(T(action.label) + " · " + T("Shortcut")).Disabled(!d.Enabled)
			field.OnChange(func() {
				d.Bindings[action.id] = value
			})
		})
	}
	block(T("Save shortcuts"), func() {
		ui.Column().Style(sty.Padding(16), sty.Gap(8)).Children(func() {
			ui.Row().Style(sty.Wrap(true), sty.Gap(8)).Children(func() {
				ui.Button(T("Save shortcuts")).Key("save-hotkeys").OnClick(func() {
					defer bump(rev)
					if err := a.applyHotkeys(*d, true); err != nil {
						a.hotkeys.status = err.Error()
					} else {
						normalized, _, _ := normalizedBindings(*d)
						*d = normalized
						a.hotkeys.status = T("Keyboard shortcuts saved")
					}
				})
				ui.Button(T("Use suggested keys")).Key("reset-hotkeys").OnClick(func() {
					d.Bindings = defaultHotkeyBindings()
					a.hotkeys.status = T("Suggested keys loaded. Save to apply.")
					bump(rev)
				})
			})
			if a.hotkeys.status != "" {
				ui.Text(a.hotkeys.status).Style(sty.FontSize(12), sty.TextColor(a.pal.muted))
			}
		})
	})
}
