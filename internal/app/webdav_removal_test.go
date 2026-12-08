package app

import (
	"errors"
	"mygo-music/internal/davsync"
	"mygo-music/internal/music"
	"mygo-music/internal/plugin"
	"os"
	"path/filepath"
	"testing"
)

func addSyncPlugin(a *app, p *plugin.Plugin) *library {
	lib := newLibrary(p)
	a.plugins = append(a.plugins, p)
	a.allLibs = append(a.allLibs, lib)
	a.enabledChanged()
	return lib
}

func TestWebDAVRemovalRoundTripAndNoResurrection(t *testing.T) {
	c, files, _ := syncTestServer(t)
	a, b := newTestApp(), newTestApp()
	a.pluginInventory = davsync.NewInventory(filepath.Join(t.TempDir(), "inventory.json"))
	p, q := syncTestPlugin(t, "delete-sync", "login"), syncTestPlugin(t, "delete-sync", "")
	lib := addSyncPlugin(a, p)
	addSyncPlugin(b, q)
	c2 := c
	c2.Device = davsync.NewEvent()
	for _, pair := range []struct {
		a *app
		c webDAVConfig
	}{{a, c}, {b, c2}} {
		if issues, err := runSyncTest(t, pair.a, pair.c); err != nil || len(issues) > 0 {
			t.Fatal(issues, err)
		}
	}
	stale, err := p.ExportAuth()
	if err != nil {
		t.Fatal(err)
	}
	old := davsync.Document{Version: 1, Entries: []davsync.Entry{{ID: p.Info().ID, Repo: "owner/sync-test", Version: "v1", Auth: stale}}}
	sealed, _ := davsync.Seal(old, "test")
	(*files)["/sync/mytide-sync-v1.json"] = sealed
	remove := removePluginFiles
	defer func() { removePluginFiles = remove }()
	removePluginFiles = func(p *plugin.Plugin) error { return p.Remove(nil) }
	ch := posts(a)
	a.removePlugin(lib)
	until(t, ch, func() bool { return a.installer.removing == 0 })
	if len(a.plugins) != 0 {
		t.Fatal("local plugin not removed")
	}
	if _, err := os.Stat(p.Dir()); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("local plugin files remain", err)
	}
	if issues, err := runSyncTest(t, a, c); err != nil || len(issues) > 0 {
		t.Fatal(issues, err)
	}
	b.route.Set(route{page: pageCloudSync, src: b.library.id})
	b.pl.Cue([]music.Track{song("local-track", "Keep this queue")})
	routeBefore := b.route
	if issues, err := runSyncTest(t, b, c2); err != nil || len(issues) > 0 {
		t.Fatal(issues, err)
	}
	if len(b.plugins) != 0 || b.route != routeBefore || b.pl.Current().ID != "local-track" {
		t.Fatal("remote removal failed or changed navigation/playback")
	}
	for range 2 {
		if issues, err := runSyncTest(t, b, c2); err != nil || len(issues) > 0 {
			t.Fatal("deleted plugin returned", issues, err)
		}
	}
}

func TestWebDAVFailedRemovalKeepsUIAndRetries(t *testing.T) {
	c, _, _ := syncTestServer(t)
	a := newTestApp()
	p := syncTestPlugin(t, "retry-remove", "")
	lib := addSyncPlugin(a, p)
	remove := removePluginFiles
	defer func() { removePluginFiles = remove }()
	removePluginFiles = func(*plugin.Plugin) error { return errors.New("file is in use") }
	ch := posts(a)
	a.removePlugin(lib)
	until(t, ch, func() bool { return a.installer.removing == 0 })
	if len(a.plugins) != 1 || a.libOf(lib.id) == nil {
		t.Fatal("failed removal disappeared from UI")
	}
	doc, err := a.syncInventory().Snapshot()
	if err != nil || !doc.Entries[0].Deleted() {
		t.Fatal("pending removal was lost", err)
	}
	removePluginFiles = func(p *plugin.Plugin) error { return p.Remove(nil) }
	if issues, err := runSyncTest(t, a, c); err != nil || len(issues) > 0 {
		t.Fatal(issues, err)
	}
	if len(a.plugins) != 0 {
		t.Fatal("pending removal was not retried")
	}
}
