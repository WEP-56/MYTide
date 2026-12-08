//go:build mytide_mobile

package app

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"mygo-music/internal/music"
)

func TestMobileGeneratedBackgroundKeepsWhiteTextReadable(t *testing.T) {
	a := newTestApp()
	for i := range 100 {
		tr := song(fmt.Sprint(i), "Generated cover")
		if !mobileLightBarIcons(a.mobileNight(&tr)) {
			t.Fatalf("generated cover %d needs dark text on the white-text listening surface", i)
		}
	}
}

func TestMobileVerticalPagingAndOverlayDismissal(t *testing.T) {
	a := newTestApp()
	a.mobile.greeted = true
	a.pl.Cue([]music.Track{song("1", "First"), song("2", "Second"), song("3", "Third")})
	tt := ui.NewTester(a.view, 393, 800)
	defer tt.Close()
	mobileSettled(tt)
	swipe := func(from, to ui.Point) {
		t.Helper()
		tt.FingerDown(from)
		tt.Advance(32 * time.Millisecond)
		tt.FingerMove(to)
		tt.Frame()
		tt.FingerUp(to)
		mobileSettled(tt)
	}
	swipe(ui.Point{X: 180, Y: 400}, ui.Point{X: 180, Y: 140})
	if a.pl.Current().ID != "2" || a.mobile.turn != 0 {
		t.Fatal("upward swipe did not settle on next track")
	}
	swipe(ui.Point{X: 180, Y: 250}, ui.Point{X: 180, Y: 560})
	if a.pl.Current().ID != "1" || a.mobile.turn != 0 {
		t.Fatal("downward swipe did not settle on previous track")
	}
	a.mobileNav.Set(true)
	mobileSettled(tt)
	swipe(ui.Point{X: 200, Y: 180}, ui.Point{X: 70, Y: 180})
	if a.mobileNav.Peek() || a.mobilePage.Peek() {
		t.Fatal("drawer swipe did not dismiss without activating navigation")
	}
	a.mobileOpen("queue")
	mobileSettled(tt)
	handle, ok := tt.Find(T("Close"))
	if !ok {
		t.Fatal("sheet grabber is missing")
	}
	from := handle.Center()
	swipe(from, ui.Point{X: from.X, Y: from.Y + 150})
	if a.mobile.sheetOpen.Peek() || a.pl.Current().ID != "1" {
		t.Fatal("pulling sheet changed playback or did not dismiss")
	}
	for _, key := range []ui.Key{ui.KeyEscape, ui.KeyBack} {
		a.mobileOpen("queue")
		mobileSettled(tt)
		tt.Key(0, key)
		mobileSettled(tt)
		if a.mobile.sheetOpen.Peek() || a.mobilePage.Peek() {
			t.Fatalf("system back %v did not close queue", key)
		}
	}
}

func TestMobileQueueTabUpdatesRetainedList(t *testing.T) {
	a := newTestApp()
	a.settings.LowOverhead = true
	a.pl.Cue([]music.Track{song("1", "First"), song("2", "Second"), song("3", "Third")})
	a.pl.Jump(1)
	a.mobileOpen("queue")
	tt := ui.NewTester(a.view, 393, 800)
	defer tt.Close()
	mobileSettled(tt)
	has := func(name string) bool { _, ok := tt.AccessByRole(ui.RoleButton, name); return ok }
	if has("First") || !has("Second") || !has("Third") {
		t.Fatal("pending tab did not start at current track")
	}
	if err := tt.Click(T("Recommended")); err != nil {
		t.Fatal(err)
	}
	mobileSettled(tt)
	if !has("First") || has("Second") || !has("Third") {
		t.Fatal("recommended tab did not replace pending rows")
	}
	if err := tt.Click(T("Pending")); err != nil {
		t.Fatal(err)
	}
	mobileSettled(tt)
	if err := tt.Click(T("Remove from Queue")); err != nil {
		t.Fatal(err)
	}
	mobileSettled(tt)
	if has("Third") || !has("Second") {
		t.Fatal("removed queue row stayed mounted")
	}
}

func TestMobileCommentsKeepDraftThroughRefresh(t *testing.T) {
	a := newTestApp()
	a.settings.LowOverhead = true
	tr := song("1", "First")
	a.pl.Cue([]music.Track{tr})
	a.comments.track = tr.Source + "\x00" + tr.ID
	a.comments.lib = a.library
	a.comments.id = tr.ID
	a.comments.loaded = true
	a.comments.list = []music.Comment{{ID: "old", Text: "Earlier comment"}}
	a.mobileOpenSong("comments", &tr)
	tt := ui.NewTester(a.view, 393, 800)
	defer tt.Close()
	mobileSettled(tt)
	if err := tt.Click(T("Write a comment…")); err != nil {
		t.Fatal(err)
	}
	tt.Type("Keep this draft")
	a.comments.list = append(a.comments.list, music.Comment{ID: "new", Text: "Fresh comment"})
	bump(a.comments.rev)
	mobileSettled(tt)
	if !tt.Focused(T("Write a comment…")) || a.comments.draft.Peek() != "Keep this draft" || !tt.HasText("Fresh comment") {
		t.Fatal("comments refresh replaced the editor or did not update the list")
	}
	tt.Type(" intact")
	if a.comments.draft.Peek() != "Keep this draft intact" {
		t.Fatal("comment editor lost its caret during list refresh")
	}
}
