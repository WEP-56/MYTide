package app

import (
	"github.com/egoist/mygo/ui"
	"mygo-music/internal/music"
	"testing"
)

func batchClick(t *testing.T, tt *ui.Tester, labels ...string) {
	t.Helper()
	for _, label := range labels {
		if err := tt.Click(T(label)); err != nil {
			t.Fatalf("click %s: %v", label, err)
		}
		settled(tt)
	}
}
func checkBatchOrder(t *testing.T, a *app, want string) {
	t.Helper()
	order, at := a.pl.PlayOrder()
	got := ""
	for _, i := range order {
		got += a.pl.Queue()[i].ID
	}
	if got != want || at != 0 || a.pl.Current().ID != "1" {
		t.Fatalf("got %s at %d, want %s at 0", got, at, want)
	}
}
func TestQueueBatchRemove(t *testing.T) {
	a, tt := queueStateView(t)
	batchClick(t, tt, "Remove selected", "Third", "Second", "Remove selected")
	checkBatchOrder(t, a, "1")
}
func TestQueueBatchChanged(t *testing.T) {
	a, tt := queueStateView(t)
	batchClick(t, tt, "Remove selected", "Third")
	a.pl.PlayNext(a.pl.Queue()[2])
	settled(tt)
	batchClick(t, tt, "Remove selected", "Second", "Remove selected")
	checkBatchOrder(t, a, "13")
}
func TestQueueBatchPlaylist(t *testing.T) {
	a := newTestApp()
	a.mobile.greeted = true
	a.settings.LowOverhead = true
	a.pl.Cue([]music.Track{song("1", "First"), song("2", "Second")})
	a.playlists["42"] = &music.Playlist{ID: "42", Name: "Mix", Tracks: []music.Track{song("x", "Track X"), song("y", "Track Y"), song("z", "Track Z")}}
	a.route.Set(route{page: pagePlaylist, src: "fake", id: "42"})
	w := float32(1200)
	if mobileShell {
		w = 360
		a.mobilePage.Set(true)
	}
	tt := ui.NewTester(a.view, w, 820)
	defer tt.Close()
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	settled(tt)
	batchClick(t, tt, "Select songs", "Track Z", "Track X", "Play Next")
	checkBatchOrder(t, a, "1xz2")
	batchClick(t, tt, "Queue all")
	checkBatchOrder(t, a, "1xz2y")
	batchClick(t, tt, "Play all next")
	checkBatchOrder(t, a, "1xyz2")
	a.pl.Cue([]music.Track{song("1", "First")})
	settled(tt)
	batchClick(t, tt, "Select songs", "Select All", "Track Y", "Queue selected")
	checkBatchOrder(t, a, "1xz")
}
