package app

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"mygo-music/internal/music"
)

func TestMouseWheelProgress(t *testing.T) {
	if mobileShell {
		t.Skip("desktop wheel")
	}
	for _, page := range []string{"home", "settings", "comments"} {
		t.Run(page, func(t *testing.T) {
			a := newTestApp()
			state := a.pageScroll
			switch page {
			case "home":
				longHome(a)
			case "settings":
				a.route.Set(route{page: pageSettings})
			case "comments":
				a = longCommentsApp(80)
				state = a.comments.scroll
			}
			tt := ui.NewTester(a.view, 1200, 800)
			defer tt.Close()
			settled(tt)
			p := ui.Point{X: 940, Y: 420}
			tt.MoveTo(p)
			settled(tt)
			if state.MaxY() < 700 {
				t.Fatalf("fixture too short: %v", state.MaxY())
			}
			before := tt.Stats()
			for notch := range 5 {
				start := state.Y()
				tt.Wheel(p, 0, 120, false, 0)
				last := start
				for frame := range 12 {
					tt.Advance(time.Second / 60)
					tt.Frame()
					y := state.Y()
					if y+0.1 < last {
						t.Fatalf("notch %d frame %d jumped back: %v -> %v", notch, frame, last, y)
					}
					last = y
				}
				if math.Abs(float64(state.Y()-start-120)) > 1 {
					t.Errorf("notch %d moved %v, want 120", notch, state.Y()-start)
				}
			}
			after := tt.Stats()
			t.Logf("scroll work: made=%d measured=%d arranged=%d bindings=%d painted=%d", after.Made-before.Made, after.Measured-before.Measured, after.Arranged-before.Arranged, after.Bindings-before.Bindings, after.Painted-before.Painted)
			if page != "comments" && after.Made != before.Made {
				t.Error("scrolling rebuilt existing page controls")
			}
			tt.Advance(4 * time.Second)
			tt.Frame()
			tt.Advance(time.Second)
			if tt.FrameRequested() {
				t.Error("scrolling keeps requesting frames after settling")
			}
		})
	}
}

func TestCommentsKeepPositionAfterUpdates(t *testing.T) {
	if mobileShell {
		t.Skip("desktop comments pane")
	}
	a := longCommentsApp(80)
	tt := ui.NewTester(a.view, 1200, 800)
	defer tt.Close()
	settled(tt)
	a.comments.draft.Set("An unfinished comment")
	p := ui.Point{X: 940, Y: 420}
	tt.MoveTo(p)
	for range 12 {
		tt.Wheel(p, 0, 120, false, 0)
		tt.Advance(20 * time.Millisecond)
	}
	settled(tt)
	var label string
	var bounds ui.Rect
	for _, node := range tt.AccessAll() {
		if node.Role == ui.RoleText && strings.HasPrefix(node.Name, "Listener ") && node.Bounds.Y > 150 && node.Bounds.Y < 650 {
			label, bounds = node.Name, node.Bounds
			break
		}
	}
	if label == "" {
		t.Fatal("no visible comment after scrolling")
	}
	for _, update := range []func(){
		func() { a.comments.loading = true; bump(a.comments.rev) },
		func() {
			for i := 80; i < 100; i++ {
				a.comments.list = append(a.comments.list, music.Comment{ID: fmt.Sprint(i), Author: fmt.Sprint("Listener ", i), Text: "Another page of comments"})
			}
			a.comments.loading = false
			bump(a.comments.rev)
		},
		func() { a.comments.list[16].Likes++; bump(a.comments.rev) },
		func() { a.pl.Seek(time.Second) },
	} {
		update()
		settled(tt)
		r, ok := tt.Find(label)
		if !ok || math.Abs(float64(r.Y-bounds.Y)) > 1 {
			t.Fatalf("comment moved after update: %s, %v -> %v (found %v)", label, bounds, r, ok)
		}
		if a.comments.draft.Peek() != "An unfinished comment" {
			t.Fatal("comment draft was lost")
		}
	}
}

func BenchmarkCommentsScrolling(b *testing.B) {
	if mobileShell {
		b.Skip("desktop comments pane")
	}
	for _, count := range []int{80, 2000} {
		b.Run(fmt.Sprint(count), func(b *testing.B) {
			a := longCommentsApp(count)
			tt := ui.NewTester(a.view, 1200, 800)
			defer tt.Close()
			settled(tt)
			nodes := tt.Stats().Made
			b.ReportAllocs()
			b.ResetTimer()
			for i := range b.N {
				dy := float32(30)
				if i%40 >= 20 {
					dy = -dy
				}
				tt.Scroll(ui.Point{X: 940, Y: 420}, 0, dy)
			}
			b.ReportMetric(float64(nodes), "nodes")
		})
	}
}

func longCommentsApp(n int) *app {
	a := newTestApp()
	a.pl.Cue([]music.Track{song("2", "Two")})
	a.pl.SetLyrics(nil)
	a.comments = commentState{track: "\x002", lib: a.library, id: "2", loaded: true}
	for i := range n {
		a.comments.list = append(a.comments.list, music.Comment{ID: fmt.Sprint(i), Author: fmt.Sprint("Listener ", i), Text: "A comment about the music. Enough content to scroll through.", Likes: i})
	}
	a.comments.init()
	a.nowPlaying.Set(true)
	a.npPane.Set(paneComments)
	return a
}

func TestCommentsMountOnlyVisibleRows(t *testing.T) {
	if mobileShell {
		t.Skip("desktop comments pane")
	}
	var small int
	for _, count := range []int{80, 2000} {
		a := longCommentsApp(count)
		tt := ui.NewTester(a.view, 1200, 800)
		settled(tt)
		made := tt.Stats().Made
		t.Logf("%d comments: %d mounted nodes", count, made)
		if count == 80 {
			small = made
		} else if made > small+100 {
			t.Errorf("mounting offscreen comments: %d nodes, short list %d", made, small)
		}
		tt.Close()
	}
}
