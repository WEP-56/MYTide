package player

import (
	"errors"
	"fmt"
	"mygo-music/internal/music"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"
)

type failureSource struct {
	nothing
	mu      sync.Mutex
	calls   []string
	fail    map[string]error
	gate    chan struct{}
	entered chan struct{}
	slow    string
}

func (s *failureSource) Stream(id, _ string) (*music.Stream, error) {
	s.mu.Lock()
	s.calls = append(s.calls, id)
	err := s.fail[id]
	s.mu.Unlock()
	if id == s.slow {
		close(s.entered)
		<-s.gate
	}
	if err != nil {
		return nil, err
	}
	path, _ := filepath.Abs("testdata/seek.mp3")
	return &music.Stream{URL: music.FileURL(path), Type: "mp3"}, nil
}
func (s *failureSource) asked() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.calls)
}
func failurePlayer(s *failureSource) (*Player, chan func()) {
	ch := make(chan func(), 128)
	p := New(func(fn func()) { ch <- fn })
	p.SetVolume(0)
	p.Source = func(string) music.Source { return s }
	return p, ch
}
func TestUnavailableTrackSkippedBeforeResolving(t *testing.T) {
	s := &failureSource{}
	p, ch := failurePlayer(s)
	defer p.stop()
	p.Cue([]music.Track{{ID: "old", Source: "s"}})
	var shown []string
	p.MetadataChanged = func() { shown = append(shown, p.Current().ID) }
	p.PlayQueue([]music.Track{{ID: "blocked", Source: "s", Unavailable: true}, {ID: "good", Source: "s"}}, 0)
	settle(t, ch, p)
	if slices.Contains(shown, "blocked") || slices.Contains(s.asked(), "blocked") || p.Current().ID != "good" {
		t.Fatalf("shown=%v requested=%v", shown, s.asked())
	}
}

func TestReplacingQueueAfterUnavailableHeadKeepsValidIndex(t *testing.T) {
	s := &failureSource{}
	p, ch := failurePlayer(s)
	defer p.stop()
	old := make([]music.Track, 30)
	for i := range old {
		old[i] = music.Track{ID: fmt.Sprint(i), Source: "s"}
	}
	p.Cue(old)
	p.at = 29
	p.track = &p.queue[29]
	p.PlayQueue([]music.Track{{ID: "blocked", Source: "s", Unavailable: true}, {ID: "good", Source: "s"}}, 0)
	if p.at < 0 || p.at >= len(p.order) {
		t.Fatal("old queue index survived replacement")
	}
	settle(t, ch, p)
	if p.Current().ID != "good" {
		t.Fatal("replacement queue didn't play")
	}
}
func TestSkippedCandidatesOnlyPublishOnSuccess(t *testing.T) {
	s := &failureSource{fail: map[string]error{"a": music.ErrUnavailable, "b": music.ErrUnavailable}}
	p, ch := failurePlayer(s)
	defer p.stop()
	var shown []string
	p.MetadataChanged = func() { shown = append(shown, p.Current().ID) }
	p.PlayQueue([]music.Track{{ID: "a", Source: "s"}, {ID: "b", Source: "s"}, {ID: "c", Source: "s"}}, 0)
	settle(t, ch, p)
	if slices.Contains(shown, "b") || p.Current().ID != "c" {
		t.Fatalf("flashed candidates: %v", shown)
	}
}
func TestSourceFailureDoesNotWalkWholeQueue(t *testing.T) {
	for _, permanent := range []bool{false, true} {
		s := &failureSource{fail: map[string]error{}}
		q := make([]music.Track, 200)
		for i := range q {
			id := fmt.Sprint(i)
			q[i] = music.Track{ID: id, Source: "s"}
			s.fail[id] = errors.New("temporary source failure")
			if permanent {
				s.fail[id] = music.ErrUnavailable
			}
		}
		p, ch := failurePlayer(s)
		p.PlayQueue(q, 0)
		settle(t, ch, p)
		count := len(s.asked())
		if permanent && count != maxLoadAttempts || !permanent && count != 1 || p.Playing() || p.Err() == "" {
			t.Fatalf("permanent=%v requests=%d error=%q", permanent, count, p.Err())
		}
		p.stop()
	}
}
func TestLateSkippedCandidateCannotReplaceNewSelection(t *testing.T) {
	s := &failureSource{fail: map[string]error{"a": music.ErrUnavailable}, slow: "b", gate: make(chan struct{}), entered: make(chan struct{})}
	p, ch := failurePlayer(s)
	defer p.stop()
	q := []music.Track{{ID: "a", Source: "s"}, {ID: "b", Source: "s"}, {ID: "c", Source: "s"}}
	p.PlayQueue(q, 0)
	deadline := time.After(2 * time.Second)
	waiting := true
	for waiting {
		select {
		case fn := <-ch:
			fn()
		case <-s.entered:
			waiting = false
		case <-deadline:
			t.Fatal("candidate not requested")
		}
	}
	p.Jump(2)
	settle(t, ch, p)
	close(s.gate)
	// The candidate completion must arrive and be rejected, not merely remain pending.
	done := false
	deadline = time.After(2 * time.Second)
	for !done {
		select {
		case fn := <-ch:
			fn()
			if p.Current().ID != "c" {
				t.Fatal("late candidate changed selection")
			}
			if p.stream != nil && !p.Loading() {
				done = true
			}
		case <-deadline:
			t.Fatal("candidate didn't complete")
		}
	}
}
