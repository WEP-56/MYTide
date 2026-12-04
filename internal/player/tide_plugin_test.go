package player

import (
	"fmt"
	"mygo-music/internal/music"
	"mygo-music/internal/plugin"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// A real JavaScript plugin resolves a local stream through the actual decoder.
func TestTidePluginPlayback(t *testing.T) {
	dir := t.TempDir()
	path, err := filepath.Abs("testdata/seek.mp3")
	if err != nil {
		t.Fatal(err)
	}
	manifest := `{"id":"tide-check","name":"Playback check","version":"1.0.0","main":"index.js","playback":"stream"}`
	code := fmt.Sprintf(`export function search(){return {tracks:[{id:"one",name:"Fixture",duration:30000}],more:false}}; export function stream(){return {url:%q,type:"mp3"}}; export function lyrics(){return {lrc:"[00:00.00]Fixture line"}}`, music.FileURL(path))
	for name, body := range map[string]string{"plugin.json": manifest, "index.js": code} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	src, err := plugin.Load(dir, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer src.Close()
	found, err := src.Search("Fixture", music.SearchTracks, 0)
	if err != nil || found == nil || len(found.Tracks) != 1 {
		t.Fatalf("search = %+v, %v", found, err)
	}
	ch := make(chan func(), 64)
	p := New(func(fn func()) { ch <- fn })
	defer p.stop()
	p.SetVolume(0)
	p.Source = func(string) music.Source { return src }
	p.PlayTrack(found.Tracks, 0)
	settle(t, ch, p)
	if !p.Ready() || !p.Playing() || p.Err() != "" {
		t.Fatalf("ready %v, playing %v, error %s", p.Ready(), p.Playing(), p.Err())
	}
	if p.Duration() <= 0 {
		t.Fatal("decoded audio has no duration")
	}
	p.Seek(time.Second)
	guard := time.NewTimer(5 * time.Second)
	defer guard.Stop()
	for p.seeking {
		select {
		case fn := <-ch:
			fn()
		case <-guard.C:
			t.Fatal("seek callback did not complete")
		}
	}
	if p.out.Position() < 900*time.Millisecond {
		t.Fatalf("decoder remained at %v after seeking", p.out.Position())
	}
	if p.Err() != "" {
		t.Fatal(p.Err())
	}
}
