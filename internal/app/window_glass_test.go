package app

import (
	"github.com/egoist/mygo/ui"
	"testing"
)

func TestWindowGlassControls(t *testing.T) {
	if !windowsDock || mobileShell {
		t.Skip()
	}
	a := newTestApp()
	a.open(route{page: pageAppearance})
	tt := ui.NewTester(a.view, 1200, 1050)
	defer tt.Close()
	tt.SetVibrancy(true)
	settled(tt)
	click := func(label string) {
		t.Helper()
		if err := tt.Click(T(label)); err != nil {
			t.Fatal(err)
		}
		settled(tt)
	}
	click("Fine-tune")
	click("Main content")
	g := &a.settings.WindowGlass
	if g.Page == 60 || g.Frame != 85 || g.Panel != 25 || g.Bar != 20 || g.Tint != 35 {
		t.Fatalf("slider: %+v", g)
	}
	page := g.Page
	click("Window transparency")
	if g.Enabled || tt.HasText(T("Fine-tune")) {
		t.Fatal("glass still on")
	}
	click("Window transparency")
	if !g.Enabled || g.Page != page {
		t.Fatal("lost glass preference")
	}
	click("Fine-tune")
	click("Restore defaults")
	if *g != defaultWindowGlass() {
		t.Fatalf("reset: %+v", g)
	}
}

func TestWindowGlassLayers(t *testing.T) {
	if !windowsDock || mobileShell {
		t.Skip()
	}
	a := newTestApp()
	var dock *playbackDock
	tt := ui.NewTester(func() {
		a.pal = appPalette
		dock = a.newPlaybackDock()
	}, 800, 600)
	defer tt.Close()
	settled(tt)
	opaque := func() {
		t.Helper()
		if dock.frame().A != 255 || dock.page().A != 255 || dock.panel.Get().A != 255 || dock.bar().A != 255 {
			t.Fatal("expected solid surfaces")
		}
	}
	opaque()
	tt.SetVibrancy(true)
	settled(tt)
	if !(dock.frame().A < dock.page().A && dock.page().A < dock.panel.Get().A && dock.panel.Get().A < dock.bar().A && dock.bar().A < 255) {
		t.Fatal("wrong layer opacity order")
	}
	a.settings.WindowGlass.Enabled = false
	bump(a.glassRev)
	settled(tt)
	opaque()
}
