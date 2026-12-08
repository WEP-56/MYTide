package app

import (
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func TestAboutUsesRuntimeVersionAndRepository(t *testing.T) {
	before := mygo.App.Version()
	defer mygo.App.SetVersion(before)
	mygo.App.SetVersion("9.8.7-test")
	a := newTestApp()
	tt := ui.NewTester(func() {
		c := ui.Current()
		a.pal = paletteFor(c.Theme())
		a.aboutContent()
	}, float32(360), float32(280))
	tt.Frame()
	if _, ok := tt.Find(Tf("Current Version %s", "9.8.7-test")); !ok {
		t.Fatal("About did not display runtime version metadata")
	}
	if err := tt.Click(T("GitHub Repository")); err != nil {
		t.Fatal(err)
	}
	if urls := tt.OpenedURLs(); len(urls) != 1 || urls[0] != repositoryURL {
		t.Fatalf("wrong repository link: %v", urls)
	}
	mygo.App.SetVersion("")
	if got := appVersionLabel(); got != T("Development build") {
		t.Fatalf("unpackaged build displays a fabricated version: %q", got)
	}
}
