//go:build !android && !mytide_mobile

package app

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"mygo-music/internal/i18n"
)

// The app menu lists Appearance between Settings and Cloud Sync.
func TestAppearanceInAppMenu(t *testing.T) {
	i18n.SetLanguage(i18n.English)
	a := newTestApp()
	a.manageMenuOpen = true
	w, h := 1000, 760
	if mobileShell {
		w, h = 390, 844
	}
	tt := ui.NewTester(a.view, w, h)
	settled(tt)
	if err := tt.Click("Appearance"); err != nil {
		t.Fatal(err)
	}
	settled(tt)
	if a.route.page != pageAppearance {
		t.Fatalf("the menu opened page %v", a.route.page)
	}
}
