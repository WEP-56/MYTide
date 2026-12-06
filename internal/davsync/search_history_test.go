package davsync

import (
	"fmt"
	"slices"
	"testing"
)

func TestSearchMergeDedupLimitAndClear(t *testing.T) {
	a, b := &SearchHistory{Epoch: 1}, &SearchHistory{Epoch: 1}
	for i := range 25 {
		a.Add(fmt.Sprint(i))
		b.Add(fmt.Sprint(i + 10))
	}
	ab, ba := MergeSearchHistory(a, b), MergeSearchHistory(b, a)
	if Digest(ab) != Digest(ba) || len(ab.Terms) != 20 {
		t.Fatal("non-convergent or unbounded history")
	}
	if err := ab.Validate(); err != nil {
		t.Fatal(err)
	}
	cleared := CloneSearchHistory(ab)
	cleared.Clear()
	b.Add("offline query")
	if got := MergeSearchHistory(cleared, b); len(got.Terms) != 0 {
		t.Fatal("old offline query resurrected cleared history")
	}
	after := MergeSearchHistory(cleared, b)
	after.Add("after clear")
	if !slices.Equal(MergeSearchHistory(after, cleared).Queries(), []string{"after clear"}) {
		t.Fatal("new query lost")
	}
	d := Document{Version: 2, SearchHistory: after}
	sealed, err := Seal(d, "test")
	if err != nil {
		t.Fatal(err)
	}
	opened, err := Open(sealed, "test")
	if err != nil || Digest(opened) != Digest(d) {
		t.Fatal("encrypted roundtrip failed", err)
	}
}
func TestSearchHistoryInvalidInput(t *testing.T) {
	h := &SearchHistory{Epoch: 1}
	h.Add("  查询  ")
	if h.Queries()[0] != "查询" {
		t.Fatal("whitespace not normalized")
	}
	h.Terms = append(h.Terms, h.Terms[0])
	if h.Validate() == nil {
		t.Fatal("duplicate query accepted")
	}
}
