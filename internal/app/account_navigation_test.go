package app

import (
	"github.com/egoist/mygo/ui"
	"mygo-music/internal/i18n"
	"mygo-music/internal/music"
	"testing"
)

// App navigation is reachable from every account state, including a collapsed rail.
func TestAccountNavigation(t *testing.T) {
	for _, state := range []string{"signed-in", "signed-out", "local", "collapsed", "loading"} {
		t.Run(state, func(t *testing.T) {
			a := newTestApp()
			if state == "local" {
				a = localApp(t)
			}
			if state == "signed-in" || state == "collapsed" {
				a.account = &music.Account{ID: "1", Name: "Listener"}
			}
			a.navCollapsed.Set(state == "collapsed")
			if state == "loading" {
				a.library = newLibrary(fake(a))
				a.libs = []*library{a.library}
			}
			tt := ui.NewTester(a.view, float32(1000), float32(700))
			settled(tt)
			for _, name := range []string{T("Plugins"), T("Settings")} {
				if tt.HasText(name) {
					t.Fatalf("%s remains in sidebar", name)
				}
			}
			if err := tt.Click(T("App Menu")); err != nil {
				t.Fatal(err)
			}
			settled(tt)
			if !a.manageMenuOpen.Get() {
				t.Fatal("menu did not open")
			}
			if err := tt.Click(T("Plugins")); err != nil {
				t.Fatal(err)
			}
			if a.route.Get().page != pagePlugins || a.manageMenuOpen.Get() {
				t.Fatal("plugins route did not close menu")
			}
			settled(tt)
			tt.Click(T("App Menu"))
			settled(tt)
			if err := tt.Click(T("Settings")); err != nil {
				t.Fatal(err)
			}
			if a.route.Get().page != pageSettings || a.manageMenuOpen.Get() {
				t.Fatal("settings route did not close menu")
			}
			settled(tt)
			tt.Click(T("App Menu"))
			settled(tt)
			if err := tt.Click(T("Components")); err != nil {
				t.Fatal(err)
			}
			if a.route.Get().page != pageComponents || a.manageMenuOpen.Get() {
				t.Fatal("components route did not close menu")
			}
			settled(tt)
			if !tt.HasText(T("Desktop Lyrics")) {
				t.Fatal("missing desktop lyrics on components page")
			}
			tt.Click(T("App Menu"))
			settled(tt)
			a.dav.loaded = true
			if err := tt.Click(T("Cloud Sync")); err != nil {
				t.Fatal(err)
			}
			if a.route.Get().page != pageCloudSync || a.manageMenuOpen.Get() {
				t.Fatal("cloud sync did not open its independent page")
			}
		})
	}
}

// Escape dismisses the menu without logging out or changing the route.
func TestAccountNavigationEscape(t *testing.T) {
	a := newTestApp()
	a.account = &music.Account{ID: "1", Name: "Listener"}
	tt := ui.NewTester(a.view, float32(1000), float32(700))
	settled(tt)
	tt.Click(T("App Menu"))
	settled(tt)
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.manageMenuOpen.Get() || a.account == nil || a.route.Get().page != pageHome {
		t.Fatal("Escape changed account or page")
	}
}

func TestAccountNavigationFrames(t *testing.T) {
	dir := framesDir(t)
	i18n.SetLanguage(i18n.Chinese)
	defer i18n.SetLanguage(i18n.English)
	for _, dark := range []bool{false, true} {
		a := newTestApp()
		a.account = &music.Account{ID: "1", Name: "weq56"}
		tt := ui.NewTester(a.view, float32(1000), float32(700))
		tt.SetDark(dark)
		settled(tt)
		name := "light"
		if dark {
			name = "dark"
		}
		saveFrame(t, dir, "account-navigation-"+name+".png", tt.Image())
		tt.Click(T("App Menu"))
		settled(tt)
		saveFrame(t, dir, "account-navigation-open-"+name+".png", tt.Image())
	}
}
