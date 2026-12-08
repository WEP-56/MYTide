package app

import (
	"github.com/egoist/mygo/ui"
	"mygo-music/internal/i18n"
	"mygo-music/internal/music"
	"testing"
)

// Cancel and Escape preserve the account; confirming invokes the source once.
func TestAccountSignOutConfirmation(t *testing.T) {
	a := newTestApp()
	a.account = &music.Account{ID: "1", Name: "Listener"}
	calls := make(chan bool, 4)
	fake(a).signOut = func() error { calls <- true; return nil }
	tt := ui.NewTester(a.view, float32(1000), float32(700))
	settled(tt)
	for _, cancel := range []bool{true, false} {
		if err := tt.Click(T("Sign Out")); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if a.account == nil || !a.signOutConfirm.open.Get() {
			t.Fatal("signed out before confirmation")
		}
		if cancel {
			if err := tt.Click(T("Cancel")); err != nil {
				t.Fatal(err)
			}
		} else {
			tt.Key(0, ui.KeyEscape)
		}
		tt.Frame()
		if a.account == nil || a.signOutConfirm.open.Get() {
			t.Fatal("cancel did not preserve account")
		}
		select {
		case <-calls:
			t.Fatal("cancel called sign out")
		default:
		}
	}
	tt.Click(T("Sign Out"))
	settled(tt)
	if err := tt.Click(T("Sign Out Now")); err != nil {
		t.Fatal(err)
	}
	wait(t, calls, "source sign-out")
	if a.account != nil || a.signOutConfirm.open.Get() {
		t.Fatal("confirmation did not sign out")
	}
}

// A dialog targets the original source; it cannot sign out a replacement account.
func TestSignOutAccountReplacement(t *testing.T) {
	a := newTestApp()
	a.account = &music.Account{ID: "1", Name: "First"}
	a.requestSignOut(a.library)
	a.account = &music.Account{ID: "2", Name: "Second"}
	tt := ui.NewTester(a.view, float32(1000), float32(700))
	settled(tt)
	if a.signOutConfirm.open.Get() || a.account.ID != "2" {
		t.Fatal("stale confirmation survived account change")
	}
}

// Menu and keyboard settings actions route into the main window and close overlays.
func TestSettingsOpenInMainWindow(t *testing.T) {
	a := newTestApp()
	a.queueOpen.Set(true)
	a.openSettings()
	if a.route.Get().page != pageSettings || a.queueOpen.Get() {
		t.Fatal("settings did not route in main window")
	}
	tt := ui.NewTester(a.view, float32(1200), float32(800))
	settled(tt)
	if _, ok := tt.Find(T("Search Settings")); !ok {
		t.Fatal("embedded settings are missing")
	}
	a.open(route{page: pageHome})
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyComma)
	tt.Frame()
	if a.route.Get().page != pageSettings {
		t.Fatal("shortcut did not use embedded settings")
	}
}

// Capture the card and confirmation in both themes using fixture accounts.
func TestSignOutFrames(t *testing.T) {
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
		saveFrame(t, dir, "account-card-"+name+".png", tt.Image())
		tt.Click(T("Sign Out"))
		settled(tt)
		saveFrame(t, dir, "signout-confirm-"+name+".png", tt.Image())
	}
}
