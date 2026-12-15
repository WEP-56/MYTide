package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo"
	"mygo-music/internal/music"
	"mygo-music/internal/player"
)

func TestWallpaperPictureModeIsTransactional(t *testing.T) {
	a := newTestApp()
	post := posts(a)
	a.settings.path = filepath.Join(t.TempDir(), "settings.json")
	dir := t.TempDir()
	art := filepath.Join(t.TempDir(), "selected.png")
	bad := filepath.Join(t.TempDir(), "invalid.png")
	saveWallpaperFixture(t, art, 40, 25)
	if err := os.WriteFile(bad, []byte("broken"), 0600); err != nil {
		t.Fatal(err)
	}
	dirOrig, pickOrig := wallpaperPictureDir, chooseWallpaperFile
	t.Cleanup(func() { wallpaperPictureDir, chooseWallpaperFile = dirOrig, pickOrig })
	wallpaperPictureDir = func() (string, error) { return dir, nil }
	picked := ""
	picks := 0
	chooseWallpaperFile = func(*mygo.Window) (string, error) { picks++; return picked, nil }
	tr := &music.Track{ID: "1", Album: music.Album{ImageURL: "https://example.invalid/old"}}
	album := a.wallpaperSource(tr)
	wait := func() {
		t.Helper()
		runPost(t, post)
		if a.wallpaperPicking {
			t.Fatal("busy after picker")
		}
	}
	a.selectWallpaperPicture(true, false)
	wait()
	if a.settings.MusicWallpaperCustom || a.wallpaperSource(tr) != album {
		t.Fatal("canceled pick changed deck")
	}
	picked = bad
	a.selectWallpaperPicture(true, false)
	wait()
	if a.settings.MusicWallpaperCustom || a.settings.MusicWallpaperImage != "" {
		t.Fatal("invalid image activated")
	}
	picked = art
	a.selectWallpaperPicture(true, false)
	wait()
	src := a.wallpaperSource(tr)
	if !a.settings.MusicWallpaperCustom || src.local == "" || src.local == picked {
		t.Fatal("valid image not copied into local store")
	}
	if err := os.Remove(picked); err != nil {
		t.Fatal(err)
	}
	if _, _, err := readWallpaperImage(src.local); err != nil {
		t.Fatalf("MYTide copy uses original location: %v", err)
	}
	tr.Album.ImageURL = "https://example.invalid/new"
	if a.wallpaperSource(tr) != src || a.wallpaperSource(nil) != src {
		t.Fatal("changing track changed custom wallpaper")
	}
	picked = ""
	a.selectWallpaperPicture(true, true)
	wait()
	if a.wallpaperSource(tr) != src {
		t.Fatal("canceled replacement changed active image")
	}
	picked = bad
	a.selectWallpaperPicture(true, true)
	wait()
	if a.wallpaperSource(tr) != src {
		t.Fatal("invalid replacement changed active image")
	}
	a.selectWallpaperPicture(false, false)
	if a.settings.MusicWallpaperCustom || a.wallpaperSource(tr).album != tr.Album.ImageURL {
		t.Fatal("album did not follow new track")
	}
	was := picks
	a.selectWallpaperPicture(true, false)
	wait()
	if picks != was || a.wallpaperSource(tr) != src {
		t.Fatal("forgot saved custom picture")
	}
}

func TestWallpaperPictureRejectsPaths(t *testing.T) {
	for _, bad := range []string{"../picture.jpg", "/tmp/picture.png", "c:/some/image", "../../0123456789.image", "foo.image"} {
		if wallpaperPicturePath(t.TempDir(), bad) != "" {
			t.Fatalf("accepted %q as managed picture", bad)
		}
	}
	for _, bad := range []string{"https://example.invalid/1.png", "../pic.png", `\\server\share\1.png`, "", t.TempDir()} {
		if _, _, err := readWallpaperImage(bad); err == nil {
			t.Fatalf("accepted invalid source: %q", bad)
		}
	}
}

func TestWallpaperLookaheadFollowsPlaybackOrderAndRepeat(t *testing.T) {
	a := newTestApp()
	q := []music.Track{
		{ID: "one", Album: music.Album{ImageURL: "one"}},
		{ID: "two", Album: music.Album{ImageURL: "two"}},
		{ID: "three", Album: music.Album{ImageURL: "three"}},
	}
	s := player.Session{Queue: q, Order: []int{2, 0, 1}, At: 0, Shuffle: true}
	a.pl.Restore(s)
	got := func() wallpaperTargets { return a.wallpaperTargets(a.pl.Current()) }
	if p := got(); p.current.album != "three" || p.next.album != "one" {
		t.Fatalf("did not follow shuffled order: %+v", p)
	}
	s.At, s.Repeat = 2, player.RepeatAll
	a.pl.Restore(s)
	if p := got(); p.current.album != "two" || p.next.album != "three" {
		t.Fatalf("did not wrap repeat-all: %+v", p)
	}
	a.settings.LowOverhead = true
	if p := got(); p.next.album != "" {
		t.Fatal("low overhead still speculates")
	}
	a.settings.LowOverhead = false
	s.Repeat = player.RepeatOne
	a.pl.Restore(s)
	if p := got(); p.next.album != "" {
		t.Fatal("repeat-one still speculates")
	}
}
