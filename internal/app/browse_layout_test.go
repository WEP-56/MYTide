package app

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"mygo-music/internal/music"
)

func browseLayoutFixture() *music.Browse {
	page := &music.Browse{Title: "Layout catalog", Description: "Several groups of music to browse"}
	for section := range 6 {
		sec := music.Section{Title: fmt.Sprintf("Group %d", section+1)}
		for i := range 11 {
			id := fmt.Sprintf("%d-%d", section, i)
			name := "Card " + id
			if section > 0 && i%3 == 0 {
				name += " — a long title that wraps to another line"
			}
			switch section {
			case 0:
				sec.Playlists = append(sec.Playlists, music.Playlist{ID: id, Name: name, ImageURL: "cover:ranking", TrackCount: 200, Owner: "A music listener"})
			case 1:
				sec.Albums = append(sec.Albums, music.Album{ID: id, Name: name, Released: "2026-12-08"})
			case 2:
				sec.Artists = append(sec.Artists, music.Artist{ID: id, Name: name})
			case 3:
				sec.Links = append(sec.Links, music.Link{Page: id, Title: name, Subtitle: "A music collection"})
			case 4:
				sec.Shows = append(sec.Shows, music.Show{ID: id, Name: name, Publisher: "A publisher"})
			case 5:
				sec.Stations = append(sec.Stations, music.Station{ID: id, Name: name, Description: "A radio station"})
			}
		}
		page.Sections = append(page.Sections, sec)
	}
	return page
}

func TestBrowseCardsKeepRowsApart(t *testing.T) {
	if mobileShell {
		t.Skip("desktop card grid")
	}
	a := newTestApp()
	giveCover(a, "cover:ranking", coverImage(sty.Hex("#518ac7"), sty.Hex("#b84e80")))
	page := browseLayoutFixture()
	a.route.Set(route{page: pageBrowse, src: a.library.id, id: "layout"})
	a.browses["layout"] = &browseData{page: page, at: time.Now()}
	tt := ui.NewTester(a.view, 1200, 800)
	defer tt.Close()
	settled(tt)
	for _, size := range []struct {
		width     float32
		collapsed bool
	}{{1200, false}, {1120, false}, {880, false}, {1440, false}, {880, true}} {
		width := size.width
		a.navCollapsed.Set(size.collapsed)
		tt.Resize(width, 800)
		tt.SetDark(width == 1120)
		a.pageScroll.ScrollTo(0, 0)
		settled(tt)
		visited := map[string]bool{}
		for step := range 60 {
			if step > 0 {
				tt.Scroll(ui.Point{X: width - 140, Y: 360}, 0, 260)
				settled(tt)
			}
			type namedRect struct {
				name string
				r    ui.Rect
			}
			var rows []namedRect
			seen := map[string]bool{}
			for _, node := range tt.AccessAll() {
				card := node.Role == ui.RoleButton && strings.HasPrefix(node.Name, "Card ")
				heading := strings.HasPrefix(node.Name, "Group ")
				if !card && !heading || node.Offscreen || seen[node.Name] {
					continue
				}
				seen[node.Name] = true
				if card {
					visited[node.Name] = true
				}
				r, ok := tt.Find(node.Name)
				if !ok {
					t.Fatalf("missing item %q", node.Name)
				}
				if card && r.H < r.W+20 {
					t.Fatalf("width %g scroll %d: card does not contain its square cover and text: %q %+v", width, step, node.Name, r)
				}
				for _, prev := range rows {
					if r.X < prev.r.X+prev.r.W-1 && prev.r.X < r.X+r.W-1 && r.Y < prev.r.Y+prev.r.H-1 && prev.r.Y < r.Y+r.H-1 {
						t.Fatalf("width %g scroll %d: items overlap: %q %+v and %q %+v", width, step, prev.name, prev.r, node.Name, r)
					}
				}
				rows = append(rows, namedRect{node.Name, r})
			}
			if dir := os.Getenv("MM_FRAMES"); dir != "" && (step == 0 || step == 4 || step == 10) {
				saveFrame(t, dir, fmt.Sprintf("browse-layout-%g-collapsed-%t-%d.png", width, size.collapsed, step), tt.Image())
			}
			if len(visited) == 66 {
				break
			}
		}
		if len(visited) != 66 {
			t.Fatalf("width %g collapsed %t: scroll reached only %d of 66 cards", width, size.collapsed, len(visited))
		}
	}
}

func TestTitleBarSearchIsVerticallyCentered(t *testing.T) {
	if mobileShell {
		t.Skip("desktop title bar")
	}
	a := newTestApp()
	tt := ui.NewTester(a.view, 1200, 800)
	defer tt.Close()
	for _, width := range []float32{1200, 880, 1440} {
		tt.Resize(width, 800)
		settled(tt)
		r, ok := tt.Find(T("Search"))
		if !ok || r.H <= 0 {
			t.Fatal("top search field is missing")
		}
		if r.Y < topEdgePad || abs32(r.Y+r.H/2-float32(buttonsHeight)/2) > 1 {
			t.Fatalf("search is not centered in the title bar at width %g: %+v", width, r)
		}
	}
}
