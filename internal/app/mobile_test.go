//go:build mytide_mobile

package app

import (
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"mygo-music/internal/i18n"
	"mygo-music/internal/lyrics"
	"mygo-music/internal/music"
	"strings"
	"testing"
	"time"
)

func TestMobileNavigationAndGestures(t *testing.T) {
	a := newTestApp()
	a.pl.Cue([]music.Track{song("1", "First"), song("2", "Second")})
	a.pl.SetLyrics([]lyrics.Line{{Text: "A quiet tide", At: 0}, {Text: "Carries us home", At: 10 * time.Second}})
	tt := ui.NewTester(a.view, 393, 800)
	mobileSettled(tt)
	tt.FingerDown(ui.Point{X: 300, Y: 350})
	tt.Advance(16 * time.Millisecond)
	tt.FingerMove(ui.Point{X: 160, Y: 350})
	tt.Frame()
	tt.Advance(16 * time.Millisecond)
	tt.FingerUp(ui.Point{X: 140, Y: 350})
	mobileSettled(tt)
	if a.npPane.Get() != paneStage {
		t.Fatalf("horizontal swipe did not switch mode: %d", a.npPane.Get())
	}

	tt.FingerDown(ui.Point{X: 100, Y: 350})
	tt.Advance(16 * time.Millisecond)
	tt.FingerMove(ui.Point{X: 220, Y: 350})
	tt.Frame()
	tt.Advance(16 * time.Millisecond)
	tt.FingerUp(ui.Point{X: 300, Y: 350})
	mobileSettled(tt)
	if a.npPane.Get() != paneLyrics {
		t.Fatalf("stage swipe back did not switch: %d", a.npPane.Get())
	}
	a.choosePane(paneStage)
	a.open(route{page: pageSettings})
	mobileSettled(tt)
	if !a.mobilePage.Get() {
		t.Fatal("route did not cover listening surface")
	}
	a.queueOpen.Set(true)
	a.mobileBack()
	if a.queueOpen.Get() || !a.mobilePage.Get() {
		t.Fatal("back should close queue before page")
	}
	a.history = nil
	a.mobileBack()
	mobileSettled(tt)
	if a.mobilePage.Get() {
		t.Fatal("back should return to listening")
	}
	a.mobileSwipe(8, 12)
	if a.npPane.Get() != paneStage {
		t.Fatal("short drag changed mode")
	}
}

func TestMobileFrames(t *testing.T) {
	dir := framesDir(t)
	before := i18n.Language()
	i18n.SetLanguage(i18n.Chinese)
	defer i18n.SetLanguage(before)
	a := newTestApp()
	tracks := framesTracks(a)
	a.pl.Cue(tracks)
	a.pl.SetLyrics([]lyrics.Line{{Text: "潮水轻轻漫过岸边", At: 0}, {Text: "把夜色留给远方", At: 10 * time.Second}, {Text: "我们听见了微光", At: 20 * time.Second}})
	for _, size := range []struct {
		name string
		w, h int
	}{{"phone", 393, 852}, {"small", 320, 640}} {
		a.mobilePage.Set(false)
		a.npPane.Set(paneLyrics)
		tt := ui.NewTester(a.view, float32(size.w), float32(size.h))
		mobileSettled(tt)
		saveFrame(t, dir, "mobile-"+size.name+".png", tt.Image())
		a.queueOpen.Set(true)
		mobileSettled(tt)
		saveFrame(t, dir, "mobile-"+size.name+"-queue.png", tt.Image())
		a.queueOpen.Set(false)
		a.mobile.sheetOpen.Set(false)
		mobileSettled(tt)
		a.mobileNav.Set(true)
		mobileSettled(tt)
		saveFrame(t, dir, "mobile-"+size.name+"-nav.png", tt.Image())
		a.mobileNav.Set(false)
		mobileSettled(tt)
		a.open(route{page: pageSettings})
		mobileSettled(tt)
		saveFrame(t, dir, "mobile-"+size.name+"-settings.png", tt.Image())
		a.open(route{page: pageLibrary})
		mobileSettled(tt)
		saveFrame(t, dir, "mobile-"+size.name+"-library.png", tt.Image())
		a.open(route{page: pagePlugins})
		mobileSettled(tt)
		saveFrame(t, dir, "mobile-"+size.name+"-plugins.png", tt.Image())
		a.mobilePage.Set(false)

	}
}

func mobileSettled(tt *ui.Tester) {
	for i := 0; i < 90; i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
	}
}

func TestMobileBackReturnsHomeWithoutWalkingHistory(t *testing.T) {
	for _, input := range []string{"android-escape", "back-key", "toolbar"} {
		t.Run(input, func(t *testing.T) {
			a := newTestApp()
			a.pl.Cue([]music.Track{song("1", "Still playing")})
			a.choosePane(paneStage)
			a.open(route{page: pageSettings})
			a.open(route{page: pageSearch})
			if len(a.history) == 0 {
				t.Fatal("test needs nested page history")
			}
			tt := ui.NewTester(a.view, 360, 780)
			mobileSettled(tt)
			switch input {
			case "android-escape":
				// MyGo dispatches Android's system back as Escape first.
				tt.Key(0, ui.KeyEscape)
			case "back-key":
				tt.Key(0, ui.KeyBack)
			case "toolbar":
				if err := tt.Click(T("Back")); err != nil {
					t.Fatal(err)
				}
			}
			mobileSettled(tt)
			if a.mobilePage.Get() || !a.nowPlaying.Get() || len(a.history) != 0 || len(a.forward) != 0 {
				t.Fatal("back walked desktop history instead of returning to listening")
			}
			if a.npPane.Get() != paneStage || a.pl.Current().ID != "1" {
				t.Fatal("returning home changed mode or song")
			}
			for _, pane := range []int{paneLyrics, paneStage} {
				a.choosePane(pane)
				mobileSettled(tt)
				before := a.route.Get()
				for i := 0; i < 3; i++ {
					tt.Key(0, ui.KeyEscape)
					tt.Key(0, ui.KeyBack)
					mobileSettled(tt)
				}
				if a.mobilePage.Get() || !a.nowPlaying.Get() || a.route.Get() != before || a.npPane.Get() != pane || a.pl.Current().ID != "1" {
					t.Fatal("back on home changed the listening surface")
				}
			}
		})
	}
}

// Browsing another source must not relabel the playing song. The shortcut
// opens a full search page, whose mini player stays usable with a long title.
func TestMobileHomeSearchAndMini(t *testing.T) {
	a := newTestApp()
	tr := song("1", strings.Repeat("Long song title ", 12))
	tr.Source = a.library.id
	a.pl.Cue([]music.Track{tr})
	a.pl.SetOrigin("A playlist, not a plugin")
	a.library = addFake(a, newFakeSource("other"))
	a.libSig.Set(a.library)
	r := a.route.Peek()
	r.src = a.library.id
	a.route.Set(r)
	tt := ui.NewTester(a.view, 320, 640)
	mobileSettled(tt)
	if _, ok := tt.Find(Tf("From “%s”", "fake")); !ok {
		t.Fatal("home did not identify the playing plugin")
	}
	if _, ok := tt.Find(T("Now Playing")); ok {
		t.Fatal("redundant heading still visible")
	}
	if err := tt.Click(T("Search")); err != nil {
		t.Fatal(err)
	}
	mobileSettled(tt)
	if !a.mobilePage.Get() || a.route.Get().page != pageSearch || a.route.Get().src != "other" {
		t.Fatalf("search shortcut did not open current source: %+v", a.route.Get())
	}
	button, ok := tt.Find(T("Play/Pause"))
	if !ok || button.W != 44 || button.H != 44 {
		t.Fatalf("mini player squeezed by long title: %+v", button)
	}
	if err := tt.Click(T("Now Playing")); err != nil {
		t.Fatal(err)
	}
	mobileSettled(tt)
	if a.mobilePage.Get() || a.pl.Current().ID != tr.ID {
		t.Fatal("mini did not return to the same song")
	}
	a.choosePane(paneStage)
	mobileSettled(tt)
	if _, ok := tt.Find(T("Search")); ok {
		t.Fatal("lyrics shortcut also occupied the stage toolbar")
	}
}

// Plugin navigation must not acquire a shell-injected route to the local source.
func TestMobileDrawerStaysOnPlugin(t *testing.T) {
	a := newTestApp()
	plugin := fake(a)
	plugin.info.Navigation = []music.NavItem{{Builtin: "liked", Title: "Plugin favorites"}}
	plugin.caps["liked"] = true
	a.mobileNav.Set(true)
	tt := ui.NewTester(a.view, 393, 800)
	mobileSettled(tt)
	if _, ok := tt.Find(T("Local music")); ok {
		t.Fatal("plugin drawer contains a local source shortcut")
	}
	if err := tt.Click("Plugin favorites"); err != nil {
		t.Fatal(err)
	}
	mobileSettled(tt)
	if a.route.Get().src != plugin.info.ID || a.library.id != plugin.info.ID || a.route.Get().page != pageLiked {
		t.Fatalf("plugin navigation changed source or page: %+v", a.route.Get())
	}
}

// Exercise account actions through the actual drawer, retaining the plugin
// targeted by each dialog. No real account or external sign-in is involved.
func TestMobileAccountActions(t *testing.T) {
	a := newTestApp()
	a.mobileNav.Set(true)
	tt := ui.NewTester(a.view, 320, 640)
	mobileSettled(tt)
	if err := tt.Click(Tf("Sign in to %s", a.name())); err != nil {
		t.Fatal(err)
	}
	mobileSettled(tt)
	if !a.signIn.open.Get() || a.signIn.lib != a.library || a.mobileNav.Get() {
		t.Fatal("drawer sign-in did not target current plugin")
	}
	if err := tt.Click(T("Cancel")); err != nil {
		t.Fatal(err)
	}
	mobileSettled(tt)
	a.account = &music.Account{ID: "listener", Name: "A long account name that should truncate"}
	bump(a.library.accountRev)
	a.mobileNav.Set(true)
	mobileSettled(tt)
	if err := tt.Click(T("Sign Out")); err != nil {
		t.Fatal(err)
	}
	mobileSettled(tt)
	if !a.signOutConfirm.open.Get() || a.signOutConfirm.lib != a.library || a.account == nil {
		t.Fatal("logout did not open confirmation for current account")
	}
	if err := tt.Click(T("Cancel")); err != nil {
		t.Fatal(err)
	}
	mobileSettled(tt)
	if a.account == nil || a.signOutConfirm.open.Get() {
		t.Fatal("cancelling logout did not preserve account")
	}
	a.mobileNav.Set(true)
	mobileSettled(tt)
	if err := tt.Click(T("Music Source")); err != nil {
		t.Fatal(err)
	}
	mobileSettled(tt)
	if a.mobile.sheet != "sources" || !a.mobile.sheetOpen.Get() {
		t.Fatal("source switching is no longer accessible")
	}
	a.mobileBack()
	a.mobileNav.Set(true)
	mobileSettled(tt)
	if err := tt.Click(T("App Menu")); err != nil {
		t.Fatal(err)
	}
	mobileSettled(tt)
	if err := tt.Click(T("Settings")); err != nil {
		t.Fatal(err)
	}
	mobileSettled(tt)
	if !a.mobilePage.Get() || a.route.Get().page != pageSettings || a.mobile.sheetOpen.Get() {
		t.Fatal("app menu did not open full-screen settings")
	}
	a.mobileOpen("manage")
	mobileSettled(tt)
	a.dav.loaded = true
	if err := tt.Click(T("Cloud Sync")); err != nil {
		t.Fatal(err)
	}
	mobileSettled(tt)
	if !a.mobilePage.Get() || a.route.Get().page != pageCloudSync || a.mobile.sheetOpen.Get() {
		t.Fatal("cloud sync did not open its independent mobile page")
	}
	// Appearance sits in the same drawer and opens its own page, where the
	// stage cards and the effects moved from the settings are.
	a.mobileOpen("manage")
	mobileSettled(tt)
	if err := tt.Click(T("Appearance")); err != nil {
		t.Fatal(err)
	}
	mobileSettled(tt)
	if !a.mobilePage.Get() || a.route.Get().page != pageAppearance || a.mobile.sheetOpen.Get() {
		t.Fatal("appearance did not open its independent mobile page")
	}
	if !tt.HasText(T("Stage")) || !tt.HasText(T("Player Background")) {
		t.Fatal("the appearance page lacks the stage or the effects")
	}
}

func TestMobileClearSearchReturnsToListening(t *testing.T) {
	a := newTestApp()
	a.pl.Cue([]music.Track{song("1", "Still playing")})
	a.choosePane(paneStage)
	a.open(route{page: pageSearch})
	tt := ui.NewTester(a.view, 360, 780)
	mobileSettled(tt)
	if _, ok := tt.Find("Ctrl K"); ok {
		t.Fatal("desktop shortcut displayed on phone")
	}
	a.query.Set("lofi")
	mobileSettled(tt)
	if err := tt.Click(T("Clear Search")); err != nil {
		t.Fatal(err)
	}
	mobileSettled(tt)
	if a.mobilePage.Get() || !a.nowPlaying.Get() || a.npPane.Get() != paneStage || a.query.Get() != "" || a.pl.Current().ID != "1" {
		t.Fatal("clear search did not preserve listening mode and track")
	}
	a.open(route{page: pageSearch})
	mobileSettled(tt)
	if err := tt.Click(T("Back")); err != nil {
		t.Fatal(err)
	}
	mobileSettled(tt)
	if a.mobilePage.Get() || len(a.history) != 0 {
		t.Fatal("back from fresh search did not return to listening")
	}
	a.open(route{page: pagePlaylist, src: "removed-plugin", id: "gone"})
	if a.mobilePage.Get() {
		t.Fatal("missing plugin fallback opened desktop home")
	}
}

func TestMobileDeletedPlaylistFallback(t *testing.T) {
	for _, fromExplore := range []bool{false, true} {
		a := newTestApp()
		posts(a)
		a.mine = []music.Playlist{{ID: "mine", Name: "Temporary"}}
		if fromExplore {
			a.open(route{page: pageHome})
		}
		a.open(route{page: pagePlaylist, id: "mine"})
		a.deleting.id = "mine"
		a.deleteChosen()
		if a.mobilePage.Get() != fromExplore {
			t.Fatalf("playlist removal used wrong fallback, fromExplore=%v", fromExplore)
		}
	}
}

func TestMobileStatusArea(t *testing.T) {
	a := newTestApp()
	a.pl.Cue([]music.Track{song("1", "Tide")})
	tt := ui.NewTester(a.view, 360, 780)
	tt.SetInsets(24, 0, 24, 0)
	tt.SetDark(false)
	mobileSettled(tt)
	check := func(want sty.Color) {
		t.Helper()
		img := tt.Image()
		px := img.RGBAAt(img.Bounds().Dx()/2, int(float32(img.Bounds().Dy())/780*12))
		if px.R != want.R || px.G != want.G || px.B != want.B {
			t.Fatalf("status background %v, want %v", px, want)
		}
		if (a.mobile.barStyle == 2) != mobileLightBarIcons(want) {
			t.Fatal("system icons do not contrast with the background")
		}
	}
	check(a.mobileNight(a.pl.Current()))
	a.open(route{page: pageSearch})
	mobileSettled(tt)
	check(lightPalette.bg)
	a.mobileHomeReturn()
	a.mobileNav.Set(true)
	mobileSettled(tt)
	check(lightPalette.sidebar)
	tt.SetDark(true)
	mobileSettled(tt)
	check(darkPalette.sidebar)
}

func TestMobileStageBackgroundPicker(t *testing.T) {
	a := newTestApp()
	a.settings.StageStyle = "sonnet"
	if a.settings.stageStyle() != "" {
		t.Fatal("old hidden selection still renders")
	}
	a.choosePane(paneStage)
	tt := ui.NewTester(a.view, 390, 844)
	mobileSettled(tt)
	if err := tt.Click(T("Stage Style")); err != nil {
		t.Fatal(err)
	}
	mobileSettled(tt)
	for _, name := range []string{"Claddagh", "Fume", "Sonnet"} {
		if tt.HasText(T(name)) {
			t.Fatalf("hidden style %s in picker", name)
		}
	}
	for _, name := range []string{"Flow", "Steps", "Tilt", "Tempera"} {
		if !tt.HasText(T(name)) {
			t.Fatalf("missing style %s", name)
		}
	}
	if err := tt.Click(T("Tempera")); err != nil {
		t.Fatal(err)
	}
	mobileSettled(tt)
	for _, name := range []string{"Aurora Silk", "Default Background"} {
		n, ok := tt.AccessByRole(ui.RoleRadio, T(name))
		if !ok {
			t.Fatal("missing backdrop")
		}
		if n.Bounds.Y > 700 {
			tt.Scroll(ui.Point{X: 230, Y: 600}, 0, n.Bounds.Y-500)
			mobileSettled(tt)
		}
		clickSettingRole(t, tt, ui.RoleRadio, T(name))
		mobileSettled(tt)
		if backdropStyles[a.settings.backdropIndex()].label != name || a.settings.StageStyle != "tempera" || !a.mobile.sheetOpen.Get() {
			t.Fatal("backdrop selection changed lyrics or closed picker")
		}
	}
}
