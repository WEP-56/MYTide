package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestWebDAVRetainedFormAndStatus(t *testing.T) {
	a := newTestApp()
	a.dav.loaded = true
	tt := ui.NewTester(a.cloudSyncPage, 720, 1000)
	defer tt.Close()
	tt.Frame()
	label := T("WebDAV server address")
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
	tt.Type("https://example.com")
	// A background callback may update other data while the user is typing.
	bump(a.externalRev)
	tt.Frame()
	if !tt.Focused(label) {
		t.Fatal("background update replaced the WebDAV editor")
	}
	tt.Type("/dav")
	if a.dav.draft.URL != "https://example.com/dav" {
		t.Fatal("WebDAV draft or caret was lost")
	}
	if err := tt.Click(T("Save and sync")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText(T("Enter the WebDAV username")) {
		t.Fatal("validation feedback did not update")
	}
	// A loaded connection switches between the summary and editable form.
	a.dav.config = webDAVConfig{URL: "https://example.com/dav", Username: "test", Secret: "test-only"}
	a.dav.draft = a.dav.config
	bump(a.externalRev)
	tt.Frame()
	if _, ok := tt.Find(label); ok {
		t.Fatal("saved connection still shows the form")
	}
	if err := tt.Click(T("Connection settings")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if _, ok := tt.Find(label); !ok {
		t.Fatal("connection settings did not open")
	}
}
