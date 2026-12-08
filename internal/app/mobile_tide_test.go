//go:build mytide_mobile

package app

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"mygo-music/internal/i18n"
)

func TestMobileTideWelcomeLayout(t *testing.T) {
	before := i18n.Language()
	t.Cleanup(func() { i18n.SetLanguage(before) })
	for _, lang := range []string{i18n.Chinese, i18n.English} {
		for _, width := range []int{320, 360, 393} {
			name := fmt.Sprintf("%s-%d", lang, width)
			t.Run(name, func(t *testing.T) {
				i18n.SetLanguage(lang)
				a := localApp(t)
				a.settings.LowOverhead = true
				a.mobile.greeted = true
				a.mobilePage.Set(true)
				tt := ui.NewTester(a.view, float32(width), 720)
				t.Cleanup(tt.Close)
				tt.SetDark(width == 360)
				mobileSettled(tt)
				find := func(label string) ui.Rect {
					t.Helper()
					r, ok := tt.Find(label)
					if !ok || r.W <= 0 || r.H <= 0 {
						t.Fatalf("missing welcome content %q: %+v", label, r)
					}
					if r.X < pagePad-1 || r.X+r.W > float32(width)-pagePad+1 {
						t.Fatalf("welcome content %q exceeds page width: %+v", label, r)
					}
					return r
				}
				var hello ui.Rect
				for _, label := range []string{"Good night", "Good morning", "Good afternoon", "Good evening"} {
					if r, ok := tt.Find(T(label)); ok {
						hello = r
						break
					}
				}
				brand := find(T("MYTide · Feel the music"))
				if hello.H == 0 || hello.Y+hello.H+12 > brand.Y {
					t.Fatalf("welcome heading overlaps the action card: heading=%+v card text=%+v", hello, brand)
				}
				labels := []string{
					"Today sounds\nlike you", "Keep your favorite sounds close.", "Add a Music Folder",
					"Explore music plugins", "My favorite music", "Continue listening", "Your music starts here",
					"Add a music folder or install a music plugin. Your listening history will appear here.",
					"Your music, your way", "Local music", "Plugin sources", "Immersive listening",
				}
				prev := brand
				for _, label := range labels {
					r := find(T(label))
					if r.Y < prev.Y+prev.H-1 {
						t.Fatalf("welcome content %q overlaps the preceding item: previous=%+v current=%+v", label, prev, r)
					}
					prev = r
				}
				for _, label := range []string{"Add a Music Folder", "Explore music plugins"} {
					node, ok := tt.AccessByRole(ui.RoleButton, T(label))
					if !ok || node.Disabled || node.Offscreen || node.Bounds.H < 44 {
						t.Fatalf("welcome action %q is not visible and touchable: %+v", label, node)
					}
				}
				if dir := os.Getenv("MM_FRAMES"); dir != "" {
					saveFrame(t, dir, "mobile-welcome-"+name+".png", tt.Image())
					if width == 360 && lang == i18n.Chinese {
						a.pageScroll.ScrollTo(0, 650)
						mobileSettled(tt)
						saveFrame(t, dir, "mobile-welcome-"+name+"-details.png", tt.Image())
					}
				}
			})
		}
	}
}

func TestMobileTideWelcomeActions(t *testing.T) {
	a := localApp(t)
	a.settings.LowOverhead = true
	a.mobile.greeted = true
	a.mobilePage.Set(true)
	a.community.at = time.Now()
	tt := ui.NewTester(a.view, 360, 720)
	defer tt.Close()
	mobileSettled(tt)
	picked := false
	before := pickFolders
	pickFolders = func(*app, func([]string)) { picked = true }
	defer func() { pickFolders = before }()
	if err := tt.Click(T("Add a Music Folder")); err != nil {
		t.Fatal(err)
	}
	if !picked {
		t.Fatal("welcome action did not open the music folder picker")
	}
	if err := tt.Click(T("Explore music plugins")); err != nil {
		t.Fatal(err)
	}
	if a.route.Peek().page != pagePlugins || a.route.Peek().id != communityTab {
		t.Fatalf("welcome action did not open the plugin community: %+v", a.route.Peek())
	}
}
