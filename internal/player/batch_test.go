package player

import (
	"mygo-music/internal/music"
	"slices"
	"testing"
)

func TestBatchShuffle(t *testing.T) {
	p := New(func(func()) {})
	p.Cue([]music.Track{{ID: "a"}, {ID: "b"}, {ID: "c"}, {ID: "d"}})
	p.shuffle = true
	p.order = []int{3, 2, 0, 1}
	p.at = 1
	p.track = &p.queue[2]
	old := p.order
	changes := 0
	p.Changed = func() { changes++ }
	if n := p.PlayNextBatch([]music.Track{{ID: "d"}, {ID: "x"}, {ID: "d"}, {ID: "c"}, {ID: "b"}, {ID: "z", Unavailable: true}}); n != 3 || !slices.Equal(p.order, []int{2, 3, 4, 1, 0}) || p.at != 0 || changes != 1 || !slices.Equal(old, []int{3, 2, 0, 1}) {
		t.Fatalf("next %v %d", p.order, n)
	}
	if n := p.EnqueueBatch([]music.Track{{ID: "a"}, {ID: "a", Source: "other"}, {ID: "a", Source: "other"}}); n != 1 || changes != 2 {
		t.Fatal(n)
	}
	if n := p.RemoveOrders([]int{-1, 0, 1, 1, 3, 6}); n != 2 || changes != 3 || !slices.Equal(p.order, []int{1, 2, 0, 3}) || p.queue[p.order[p.at]].ID != "c" {
		t.Fatalf("remove %v %d", p.order, n)
	}
}

func TestBatchEmptyQueue(t *testing.T) {
	p := New(func(func()) {})
	p.shuffle = true
	if p.EnqueueBatch([]music.Track{{ID: "skip", Unavailable: true}}) != 0 || p.Current() != nil {
		t.Fatal("started unavailable song")
	}
	if n := p.EnqueueBatch([]music.Track{{ID: "a"}, {ID: "b"}, {ID: "a"}, {ID: "c"}}); n != 3 || !p.Shuffle() || !slices.Equal(p.order, []int{0, 1, 2}) || p.Current().ID != "a" || !p.Playing() {
		t.Fatalf("empty start: %v at %d", p.order, p.at)
	}
}
