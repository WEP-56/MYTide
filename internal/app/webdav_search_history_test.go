package app

import (
	"context"
	"github.com/egoist/mygo/ui"
	"mygo-music/internal/davsync"
	"slices"
	"testing"
)

func TestMobileHistoryChipSearch(t *testing.T) {
	if !mobileShell {
		t.Skip("mobile search page")
	}
	a := newTestApp()
	asked := fakeSearch(a)
	a.settings.SearchHistory = []string{"迷星叫", "壱雫空"}
	a.open(route{page: pageSearch, src: a.library.id})
	tt := ui.NewTester(a.view, float32(390), float32(844))
	settled(tt)
	select {
	case req := <-asked:
		t.Fatalf("empty page searched %q", req.query)
	default:
	}
	if err := tt.Click("壱雫空"); err != nil {
		t.Fatal(err)
	}
	settled(tt)
	if got := wait(t, asked, "history search"); got.query != "壱雫空" {
		t.Fatalf("searched %q", got.query)
	}
	if a.settings.SearchHistory[0] != "壱雫空" {
		t.Fatal("history was not updated")
	}
}

func TestWebDAVSearchHistoryOptInAndClear(t *testing.T) {
	c, _, _ := syncTestServer(t)
	a, b := newTestApp(), newTestApp()
	a.settings.SearchHistory = []string{"private local query"}
	if issues, err := runSyncTest(t, a, c); err != nil || len(issues) > 0 {
		t.Fatal(issues, err)
	}
	if a.settings.SearchHistoryState != nil {
		t.Fatal("off-by-default created a sync record")
	}
	c.SyncSearchHistory = true
	a.dav.config = c
	b.dav.config = c
	b.settings.SearchHistory = []string{"second device query"}
	c2 := c
	c2.Device = davsync.NewEvent()
	for _, pair := range []struct {
		a *app
		c webDAVConfig
	}{{a, c}, {b, c2}, {a, c}} {
		if issues, err := runSyncTest(t, pair.a, pair.c); err != nil || len(issues) > 0 {
			t.Fatal(issues, err)
		}
	}
	if !slices.Contains(a.settings.SearchHistory, "second device query") || !slices.Contains(b.settings.SearchHistory, "private local query") {
		t.Fatal("history not merged")
	}
	a.clearSearchHistory()
	// An unaware peer adds a query while offline. The newer clear epoch wins.
	b.rememberSearch("stale offline search")
	for _, pair := range []struct {
		a *app
		c webDAVConfig
	}{{a, c}, {b, c2}, {a, c}} {
		if issues, err := runSyncTest(t, pair.a, pair.c); err != nil || len(issues) > 0 {
			t.Fatal(issues, err)
		}
	}
	if len(a.settings.SearchHistory) != 0 || len(b.settings.SearchHistory) != 0 {
		t.Fatal("clear resurrected history")
	}
	b.rememberSearch("after synchronized clear")
	for _, pair := range []struct {
		a *app
		c webDAVConfig
	}{{b, c2}, {a, c}} {
		if issues, err := runSyncTest(t, pair.a, pair.c); err != nil || len(issues) > 0 {
			t.Fatal(issues, err)
		}
	}
	if !slices.Equal(a.settings.SearchHistory, []string{"after synchronized clear"}) {
		t.Fatal("new history after clear was lost")
	}
}

func TestHistoryClearDuringSyncIsNotOverwritten(t *testing.T) {
	a := newTestApp()
	a.dav.config.SyncSearchHistory = true
	a.rememberSearch("before")
	before := davsync.CloneSearchHistory(a.settings.SearchHistoryState)
	a.clearSearchHistory()
	a.rememberSearch("during")
	ch := posts(a)
	done := make(chan struct{})
	plan := &syncPlan{ctx: context.Background(), syncSearch: true, merged: davsync.Document{Version: 2, SearchHistory: before}}
	go func() { a.finishSearchHistory(plan); close(done) }()
	runPost(t, ch)
	<-done
	if !slices.Equal(a.settings.SearchHistory, []string{"during"}) {
		t.Fatal("in-flight merge overwrote local clear/new search")
	}
}

func TestHistorySyncOffDoesNotImportRemote(t *testing.T) {
	c, files, _ := syncTestServer(t)
	remote := searchStateFor([]string{"remote query"})
	sealed, err := davsync.Seal(davsync.Document{Version: 2, SearchHistory: remote}, "test")
	if err != nil {
		t.Fatal(err)
	}
	(*files)["/sync/mytide-sync-v1.json"] = sealed
	a := newTestApp()
	a.settings.SearchHistory = []string{"only local"}
	if issues, err := runSyncTest(t, a, c); err != nil || len(issues) > 0 {
		t.Fatal(issues, err)
	}
	if !slices.Equal(a.settings.SearchHistory, []string{"only local"}) || a.settings.SearchHistoryState != nil {
		t.Fatal("disabled option imported remote searches")
	}
}

func TestHistoryClearWhileSyncOffForgetsLocalMetadata(t *testing.T) {
	a := newTestApp()
	a.settings.SearchHistory = []string{"private"}
	a.settings.SearchHistoryState = searchStateFor(a.settings.SearchHistory)
	epoch := a.settings.SearchHistoryState.Epoch
	a.clearSearchHistory()
	if len(a.settings.SearchHistory) > 0 || len(a.settings.SearchHistoryState.Terms) > 0 || a.settings.SearchHistoryState.Epoch != epoch {
		t.Fatal("local clear retained terms or became a cloud clear")
	}
}
