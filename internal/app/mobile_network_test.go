//go:build mytide_mobile

package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"mygo-music/internal/i18n"
)

func TestMobileNetworkAndArtworkSettings(t *testing.T) {
	a := newTestApp()
	a.settings.path = filepath.Join(t.TempDir(), "settings.json")
	a.open(route{page: pageSettings})
	tt := ui.NewTester(a.view, 393, 852)
	mobileSettled(tt)
	click := func(label string) {
		t.Helper()
		for range 10 {
			if err := tt.Click(T(label)); err == nil {
				mobileSettled(tt)
				return
			}
			tt.Scroll(200, 500, 0, 250)
			mobileSettled(tt)
		}
		t.Fatalf("cannot reach %s", label)
	}
	click("Artwork Cache")
	if a.mobile.title != T("Artwork Cache") || !a.mobile.sheetOpen {
		t.Fatal("artwork capacity choice not available")
	}
	click("128 MB")
	if a.settings.ArtworkCacheMB != 128 || a.mobile.sheetOpen {
		t.Fatal("artwork capacity choice did not apply")
	}
	click("Clear Artwork Cache")
	if a.mobile.title != T("Clear Artwork Cache") {
		t.Fatal("clear artwork confirmation not available")
	}
	click("Cancel")
	click("Proxy")
	if a.mobile.sheet != "proxy" || !a.mobile.sheetOpen {
		t.Fatal("proxy editor not available")
	}
	// The draft is independent of persisted settings until Save is clicked.
	a.proxyEdit.mode, a.proxyEdit.address = "custom", "10.0.2.2:7897"
	mobileSettled(tt)
	if _, ok := tt.Find(T("Proxy Address")); !ok {
		t.Fatal("custom address field not available")
	}
	if dir := os.Getenv("MM_FRAMES"); dir != "" {
		saveFrame(t, dir, "mobile-proxy-settings.png", tt.Image())
	}
	click("Save")
	b, err := os.ReadFile(a.settings.path)
	if err != nil || !strings.Contains(string(b), `"proxyURL": "http://10.0.2.2:7897"`) {
		t.Fatalf("proxy not saved: %s, %v", b, err)
	}
}

func TestMobileProxySettingsFrames(t *testing.T) {
	dir := framesDir(t)
	before := i18n.Language()
	i18n.SetLanguage(i18n.Chinese)
	defer i18n.SetLanguage(before)
	for _, dark := range []bool{false, true} {
		a := newTestApp()
		a.open(route{page: pageSettings})
		a.proxyEdit = &proxyDraft{"custom", "http://10.0.2.2:7897"}
		a.mobileOpen("proxy")
		tt := ui.NewTester(a.view, 320, 640)
		tt.SetDark(dark)
		mobileSettled(tt)
		name := "mobile-proxy-light-small.png"
		if dark {
			name = "mobile-proxy-dark-small.png"
		}
		saveFrame(t, dir, name, tt.Image())
	}
}
