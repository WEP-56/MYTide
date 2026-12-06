package app

import (
	"encoding/json"
	"mygo-music/internal/davsync"
	"mygo-music/internal/local"
	"mygo-music/internal/music"
	"mygo-music/internal/player"
	"mygo-music/internal/plugin"
	"path/filepath"
	"testing"
	"time"
)

func TestWebDAVListeningDoesNotReplaceActiveQueue(t *testing.T) {
	c, _, _ := syncTestServer(t)
	c.PluginOnly = false
	oldPath := listeningPath
	defer func() { listeningPath = oldPath }()
	dir := t.TempDir()
	listeningPath = func(c webDAVConfig) string { return filepath.Join(dir, c.Device+".json") }
	a, b := newTestApp(), newTestApp()
	cloud := song("cloud", "Cloud song")
	cloud.Source = "fake"
	a.pl.Cue([]music.Track{cloud})
	a.pl.Hold(42000 * time.Millisecond)
	if issues, err := runSyncTest(t, a, c); err != nil || len(issues) > 0 {
		t.Fatal(issues, err)
	}
	localTrack := song("own", "Own song")
	localTrack.Source = "fake"
	b.pl.Cue([]music.Track{localTrack})
	b.pl.Hold(1000 * time.Millisecond)
	c2 := c
	c2.Device = davsync.NewEvent()
	b.route = route{page: pageCloudSync, src: "fake"}
	before := b.route
	if issues, err := runSyncTest(t, b, c2); err != nil || len(issues) > 0 {
		t.Fatal(issues, err)
	}
	if b.pl.Current().ID != "own" || b.route != before || b.dav.pendingListening == nil {
		t.Fatal("sync replaced active playback or lost cloud offer")
	}
	b.restoreCloudListening()
	if b.pl.Current().ID != "own" {
		t.Fatal("manual restore interrupted active playback")
	}
	b.pl = player.New(func(func()) {})
	b.pl.Source = b.sourceByID
	b.pl.Cue([]music.Track{localTrack})
	ch := posts(b)
	b.restoreCloudListening()
	if b.pl.Current().ID != "cloud" || b.pl.Playing() || b.route.page != pageCloudSync {
		t.Fatal("paused restore failed or navigated away")
	}
	until(t, ch, func() bool { return !b.dav.saving })
}

func TestListeningPayloadExcludesLocalFilesAndValidatesOrder(t *testing.T) {
	a := newTestApp()
	tr := song("remote", "Remote")
	tr.Source = "fake"
	tr.URL = "https://secret/?cookie=x"
	tr.Album.ImageURL = "https://secret/image"
	own := song("C:/private.mp3", "Local")
	own.Source = local.ID
	a.pl.Cue([]music.Track{tr, own})
	content := a.listeningContent()
	if content.Session == nil || len(content.Session.Queue) != 1 || content.Session.Queue[0].URL != "" || content.Session.Queue[0].Album.ImageURL != "" {
		t.Fatal("private/local data included")
	}
	b, _ := json.Marshal(content.Session)
	incoming := &davsync.Listening{Generation: 1, Event: davsync.NewEvent(), Source: "fake", Session: b}
	if _, err := decodeListening(incoming); err != nil {
		t.Fatal(err)
	}
	broken := player.Session{Queue: []music.Track{tr, tr}, Order: []int{0, 0}, At: 0}
	incoming.Session, _ = json.Marshal(broken)
	if _, err := decodeListening(incoming); err == nil {
		t.Fatal("duplicate order accepted")
	}
}

func TestWebDAVSkipsIncompatiblePluginBeforeDownload(t *testing.T) {
	c, files, writes := syncTestServer(t)
	document := davsync.Document{Version: 1, Entries: []davsync.Entry{{ID: "desktop-only", Repo: "owner/desktop", Version: "v1", RequiresProcess: true}}}
	sealed, _ := davsync.Seal(document, "test")
	(*files)["/sync/mytide-sync-v1.json"] = sealed
	oldPlatform := plugin.HostPlatform()
	plugin.SetHostPlatform("android")
	defer plugin.SetHostPlatform(oldPlatform)
	a := newTestApp()
	if issues, err := runSyncTest(t, a, c); err != nil || len(issues) > 0 {
		t.Fatal(issues, err)
	}
	if len(a.plugins) != 0 || a.dav.unsupported["desktop-only"] == "" || *writes != 0 {
		t.Fatal("incompatible plugin installed or removed from cloud")
	}
}
