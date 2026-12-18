package app

import (
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"mygo-music/internal/lyrics"
	"mygo-music/internal/music"
)

func TestMusicIslandSettingsMigration(t *testing.T) {
	s := defaultSettings()
	if err := json.Unmarshal([]byte(`{"volume":0.4,"notch":true,"island":{"width":440}}`), &s); err != nil {
		t.Fatal(err)
	}
	if s.Island.Enabled || !s.Island.Visualizer || !s.Island.ShowIdle || s.Island.Size != 100 || s.Island.Top != 10 {
		t.Fatalf("legacy settings: %+v", s.Island)
	}
	s.Island.Enabled, s.Island.ClickToExpand, s.Island.ShowIdle = true, true, false
	s.Island.Theme, s.Island.Content, s.Island.Display = "cover", "title", 44
	s.Island.Size = 130
	b, _ := json.Marshal(s)
	got := defaultSettings()
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	if got.Island != s.Island {
		t.Fatalf("settings roundtrip: %+v", got.Island)
	}
	invalid := (islandSettings{Size: 9999, Top: -10, Theme: "bad", Content: "bad"}).normalized()
	if invalid.Size != 100 || invalid.Top != 0 || invalid.Theme != "system" || invalid.Content != "lyrics" {
		t.Fatalf("invalid settings: %+v", invalid)
	}
}

func TestMusicIslandHoverAndDrag(t *testing.T) {
	a := newTestApp()
	n := &musicIsland{a: a, visual: ui.Rect{W: 420, H: 32}}
	now := time.Unix(100, 0)
	n.hover(now, true, false, false)
	n.hover(now.Add(99*time.Millisecond), true, false, false)
	if n.open {
		t.Fatal("opened before hover delay")
	}
	n.hover(now.Add(100*time.Millisecond), true, false, false)
	if !n.open {
		t.Fatal("did not open")
	}
	// A long compact lyric may extend beyond the expanded panel.
	n.hover(now.Add(time.Second), false, true, false)
	if !n.open || !n.left.IsZero() {
		t.Fatal("lost the original compact wing")
	}
	n.hover(now.Add(2*time.Second), false, false, true)
	if !n.open {
		t.Fatal("collapsed while dragging")
	}
	n.hover(now.Add(3*time.Second), false, false, false)
	n.hover(now.Add(3299*time.Millisecond), false, false, false)
	if !n.open {
		t.Fatal("closed too early")
	}
	n.hover(now.Add(3300*time.Millisecond), false, false, false)
	if n.open {
		t.Fatal("did not close after leaving")
	}
	a.settings.Island.ClickToExpand = true
	n.hover(now.Add(4*time.Second), true, false, false)
	n.hover(now.Add(5*time.Second), true, false, false)
	if n.open {
		t.Fatal("hover opened click-only island")
	}
	a.settings.Island.ClickThrough = true
	n.open = true
	n.hover(now.Add(6*time.Second), true, true, true)
	if n.open || !n.entered.IsZero() {
		t.Fatal("click-through still expands or captures hover")
	}
}

func TestMusicIslandLyricsAndDisplayFallback(t *testing.T) {
	lines := []lyrics.Line{{At: time.Second, End: 2 * time.Second, Text: "one"}, {At: 3 * time.Second, End: 4 * time.Second, Text: "two"}}
	for _, tt := range []struct {
		pos  time.Duration
		want string
	}{{0, "title"}, {time.Second, "one"}, {2 * time.Second, "title"}, {3 * time.Second, "two"}, {5 * time.Second, "title"}} {
		if got := islandLine(lines, tt.pos, "title"); got != tt.want {
			t.Fatalf("%s: %q", tt.pos, got)
		}
	}
	primary, secondary := mygo.Display{ID: 1}, mygo.Display{ID: 2}
	if got := islandDisplay(2, "", []mygo.Display{primary}, nil, primary); got.ID != 1 {
		t.Fatal("no fallback")
	}
	if got := islandDisplay(2, "", []mygo.Display{primary, secondary}, nil, primary); got.ID != 2 {
		t.Fatal("no restore")
	}
	secondary.ID = 99
	if got := islandDisplay(2, "monitor-b", []mygo.Display{primary, secondary}, []string{"monitor-a", "monitor-b"}, primary); got.ID != 99 {
		t.Fatal("lost monitor after its handle changed")
	}
	if got := islandDisplay(1, "monitor-b", []mygo.Display{primary}, []string{"monitor-a"}, primary); got.ID != 1 {
		t.Fatal("missing persistent monitor fallback")
	}
}

func TestMusicIslandInputShape(t *testing.T) {
	r := ui.Rect{X: 20, Y: 8, W: 200, H: 32}
	if islandContains(r, 20, 8, false) || !islandContains(r, 120, 24, false) {
		t.Fatal("rounded hit test")
	}
	regions := islandRegions(r, false, 1)
	inside := func(x, y int) bool {
		for _, r := range regions {
			if x >= r.X && x < r.X+r.Width && y >= r.Y && y < r.Y+r.Height {
				return true
			}
		}
		return false
	}
	if inside(20, 8) || inside(0, 24) || !inside(120, 24) {
		t.Fatal("input regions cover transparent pixels or miss center")
	}
	if !islandContains(r, 18, 8, true) || islandContains(r, 18, 24, true) || islandContains(r, 20, 39, true) {
		t.Fatal("attached shoulders or bottom corners")
	}
	for _, scale := range []float64{1, 1.25, 1.5, 2} {
		rows := islandRegions(ui.Rect{X: 100, Y: 0, W: 240, H: 32}, true, scale)
		if rows[len(rows)-1].Y+1 != int(32*scale) {
			t.Fatalf("region extends into hidden canvas at scale %v", scale)
		}
	}
}

func TestMusicIslandBackgroundChoices(t *testing.T) {
	a := newTestApp()
	n := &musicIsland{a: a}
	for _, theme := range []string{"light", "dark", "system", "cover"} {
		a.settings.Island.Theme = theme
		if a.settings.Island.normalized().Theme != theme {
			t.Fatalf("lost %s material", theme)
		}
	}
	a.settings.Island.Theme = "light"
	bg, fg, _ := n.colors(true)
	if bg.R < 200 || fg.R > 60 {
		t.Fatal("light mode followed dark app theme")
	}
	a.settings.Island.Theme = "dark"
	bg, fg, _ = n.colors(false)
	if bg.R > 60 || fg.R < 200 {
		t.Fatal("dark mode followed light app theme")
	}
}

func TestMusicIslandLegacyGlassMigration(t *testing.T) {
	for _, theme := range []string{"glass", "acrylic"} {
		s := defaultSettings()
		data := `{"island":{"enabled":true,"theme":"` + theme + `"}}`
		if err := json.Unmarshal([]byte(data), &s); err != nil {
			t.Fatal(err)
		}
		s.Island = s.Island.normalized()
		if s.Island.Theme != "system" || !s.Island.Enabled {
			t.Fatalf("legacy %s: %+v", theme, s.Island)
		}
		a := newTestApp()
		a.settings = s
		n := &musicIsland{a: a}
		for _, dark := range []bool{true, false} {
			bg, _, _ := n.colors(dark)
			if bg.A != 255 {
				t.Fatalf("legacy %s retained translucent background", theme)
			}
		}
	}
}

func TestMusicIslandFramesAndControls(t *testing.T) {
	a := newTestApp()
	a.settings.Island = defaultIslandSettings()
	a.settings.Island.Theme = "dark"
	a.pl.Cue([]music.Track{{ID: "island", Name: "深夜航行 · A quiet tide", Artists: []music.Artist{{Name: "MYTide"}}, Duration: 193000}})
	a.settings.Island.Content = "title"
	a.pl.SetLyrics([]lyrics.Line{{At: 0, End: 3 * time.Minute, Text: "让每个音符随潮汐轻轻回响"}})
	main := ui.NewTester(a.view, float32(1200), float32(800))
	main.Frame()
	n := &musicIsland{a: a, canvasW: 560}
	tt := ui.NewTester(n.view, float32(560), float32(250))
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	dir := os.Getenv("MM_FRAMES")
	if dir != "" {
		saveFrame(t, dir, "island-compact.png", tt.Image())
	}
	if err := tt.Click("Expand Music Island"); err != nil {
		t.Fatal(err)
	}
	if !n.open {
		t.Fatal("compact click did not expand")
	}
	tt.Advance(time.Second)
	tt.Frame()
	if !tt.HasText("深夜航行 · A quiet tide") || !tt.HasText("MYTide") {
		t.Fatal("expanded metadata missing")
	}
	if !tt.HasText("让每个音符随潮汐轻轻回响") {
		t.Fatal("expanded lyric missing while compact mode shows the title")
	}
	if dir != "" {
		saveFrame(t, dir, "island-expanded.png", tt.Image())
	}
	if err := tt.Click("Shuffle"); err != nil {
		t.Fatal(err)
	}
	if !a.pl.Shuffle() {
		t.Fatal("transport did not reach player")
	}
	a.settings.Island.Theme = "system"
	tt.Frame()
	if dir != "" {
		saveFrame(t, dir, "island-system.png", tt.Image())
	}
}

func TestMusicIslandLiveSize(t *testing.T) {
	a := newTestApp()
	a.settings.Island = defaultIslandSettings()
	n := &musicIsland{a: a, canvasW: 560}
	var c *ui.Context
	tt := ui.NewTester(func() { c = ui.Current(); n.view() }, float32(840), float32(375))
	settled(tt)
	for _, size := range []int{80, 150, 100} {
		a.settings.Island.Size = size
		bump(a.settingsRev)
		settled(tt)
		z := float32(size) / 100
		if c.Zoom() != z || n.clipScale != float64(z) {
			t.Fatalf("size %d: zoom %v, clip %v", size, c.Zoom(), n.clipScale)
		}
	}
}
