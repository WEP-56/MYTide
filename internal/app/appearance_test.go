package app

import (
	"image"
	"os"
	"testing"

	"github.com/egoist/mygo/ui"

	"mygo-music/internal/i18n"
)

// The Appearance page is reachable from the app menu, and its stage cards
// choose the stage's default style: the one chosen is kept, and the page
// shows the effects that moved out of the settings.
func TestAppearancePage(t *testing.T) {
	i18n.SetLanguage(i18n.English)
	a := newTestApp()
	a.open(route{page: pageAppearance})
	w, h := 1000, 760
	if mobileShell {
		w, h = 390, 844
	}
	tt := ui.NewTester(a.view, float32(w), float32(h))
	settled(tt)
	for _, text := range []string{"Appearance", "Stage", "Flow", "Steps", "Tilt", "Tempera", "Sparks", "Playback Effects", "Progress Wave", "Player Background"} {
		if !tt.HasText(text) {
			t.Fatalf("the page lacks %q", text)
		}
	}
	for _, style := range stageStyles {
		if tt.HasText(T(style.label)) != stageStyleAvailable(style.id) {
			t.Fatalf("unexpected visibility for %s", style.id)
		}
	}
	for _, option := range []struct{ label, mode string }{{"Dark", "dark"}, {"Light", "light"}, {"Follow System", "system"}} {
		var clickErr error
		onMainThread(func() { clickErr = tt.Click(option.label) })
		if clickErr != nil {
			t.Fatal(clickErr)
		}
		settled(tt)
		if a.settings.Appearance != option.mode {
			t.Fatalf("theme choice %s: got %q", option.label, a.settings.Appearance)
		}
	}
	if tt.HasText("Grow From the Cover") || tt.HasText("Experiments") {
		t.Fatal("the removed setting or the old section is still shown")
	}
	if err := tt.Click("Tilt"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.settings.StageStyle != "tilt" {
		t.Fatalf("choosing a card did not set the style: %q", a.settings.StageStyle)
	}
	if err := tt.Click("Flow"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.settings.StageStyle != "" {
		t.Fatalf("the default card did not clear the style: %q", a.settings.StageStyle)
	}
	// Scroll the expanded style gallery to bring its switch into the viewport.
	if n, ok := tt.AccessByRole(ui.RoleSwitch, "Sparks"); ok && n.Bounds.Y > float32(h)-100 {
		tt.Scroll(ui.Point{X: float32(w) * .7, Y: float32(h) * .6}, 0, n.Bounds.Y-float32(h)*.55)
		settled(tt)
	}
	clickSettingRole(t, tt, ui.RoleSwitch, "Sparks")
	if !a.settings.StageSparks {
		t.Fatal("the sparks switch did not turn on")
	}
	dir := os.Getenv("MM_FRAMES")
	if dir == "" {
		return
	}
	name := "appearance-desktop.png"
	if mobileShell {
		name = "appearance-mobile.png"
	}
	// Capture the Chinese dark appearance as well as the interaction fixture.
	i18n.SetLanguage(i18n.Chinese)
	defer i18n.SetLanguage(i18n.English)
	tt.SetDark(true)
	settled(tt)
	saveFrame(t, dir, name, tt.Image())
}

func TestBackdropPickerCards(t *testing.T) {
	if mobileShell {
		t.Skip("desktop appearance layout")
	}
	a := newTestApp()
	a.settings.Fog = true
	a.settings.StageStyle = "tilt"
	a.open(route{page: pageAppearance})
	tt := ui.NewTester(a.view, float32(1280), float32(1020))
	tt.SetDark(true)
	settled(tt)
	for _, style := range backdropStyles {
		if _, ok := tt.AccessByRole(ui.RoleRadio, T(style.label)); !ok {
			t.Fatalf("missing card: %s", style.id)
		}
	}
	clickSettingRole(t, tt, ui.RoleRadio, T("Aurora Silk"))
	settled(tt)
	if a.settings.Backdrop != "aurora" || a.settings.Fog || a.settings.StageStyle != "tilt" {
		t.Fatal("card did not replace the legacy background independently of stage style")
	}
	if dir := os.Getenv("MM_FRAMES"); dir != "" {
		i18n.SetLanguage(i18n.Chinese)
		defer i18n.SetLanguage(i18n.English)
		settled(tt)
		saveFrame(t, dir, "background-picker.png", tt.Image())
		if group, ok := tt.AccessByRole(ui.RoleRadioGroup, T("Player Background")); ok {
			r := group.Bounds
			area := image.Rect(int(r.X)-20, int(r.Y)-62, int(r.X+r.W)+20, int(r.Y+r.H)+20)
			saveFrame(t, dir, "background-cards.png", tt.Image().SubImage(area))
		}
	}
}
