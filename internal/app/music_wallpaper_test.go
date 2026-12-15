package app

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"mygo-music/internal/music"
)

func TestWallpaperPreferenceIsIndependent(t *testing.T) {
	s := defaultSettings()
	if err := json.Unmarshal([]byte(`{"desktopLyrics":true,"desktopLyricsX":420}`), &s); err != nil {
		t.Fatal(err)
	}
	if s.MusicWallpaper {
		t.Fatal("wallpaper must require opt-in")
	}
	s.MusicWallpaper = true
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	var got settings
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	if !got.MusicWallpaper || !got.DesktopLyrics || got.DesktopLyricsX != 420 {
		t.Fatal("lost the independent wallpaper or desktop lyrics preference")
	}
}

// No window, OS wallpaper, network, or live audio device is touched. These are
// actual MYTide view, layout, rendering, input and player paths on a fake clock.
func wallpaperTester(t *testing.T) (*app, *musicWallpaper, *ui.Tester) {
	t.Helper()
	a := newTestApp()
	var tracks []music.Track
	for i, name := range []string{"Blue Hour", "After the Rain", "Low Tide", "Night Ferry", "A very long title at the end of the queue"} {
		tr := music.Track{ID: fmt.Sprint(i + 1), Name: name, Artists: []music.Artist{{Name: "North Arcade"}}, Duration: 200000}
		if path := os.Getenv(fmt.Sprintf("MM_WALLPAPER_COVER_%d", i)); path != "" {
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			bmp, err := ui.DecodeBitmap(data)
			if err != nil {
				t.Fatal(err)
			}
			tr.Album.ImageURL = "file:///wallpaper-test-" + tr.ID + ".jpg"
			px := 96
			if i == 0 {
				px = 600
			}
			url := sized(tr.Album.ImageURL, px)
			a.art.add(a.art.request(url).MemoryKey(url), &artwork{bmp: bmp})
		}
		tracks = append(tracks, tr)
	}
	a.pl.Cue(tracks)
	a.pl.Hold(76 * time.Second)
	n := newWallpaperPanel(a)
	tt := ui.NewTester(n.view, wallpaperWidth, wallpaperHeight)
	t.Cleanup(tt.Close)
	settled(tt)
	return a, n, tt
}

func TestWallpaperStoryboard(t *testing.T) {
	a, n, tt := wallpaperTester(t)
	dir := os.Getenv("MM_FRAMES")
	frames := os.Getenv("MM_WALLPAPER_MOTION")
	i := 0
	frame := func(name string) {
		if dir != "" && name != "" {
			saveFrame(t, dir, "wallpaper-"+name+".png", tt.Image())
		}
		if frames != "" {
			saveFrame(t, frames, fmt.Sprintf("wallpaper-%03d.png", i), tt.Image())
		}
		i++
	}
	step := func() {
		// Advance includes a final 16ms refresh; sample the spring at 60 Hz.
		tt.Advance(time.Second/60 - 16*time.Millisecond)
		frame("")
	}
	if n.layout != wallpaperGeometry(0, 0) || !tt.HasText("Blue Hour") || tt.HasText(T("Up Next")) {
		t.Fatalf("compact: %v, %v", n.layout, tt.Texts())
	}
	frame("compact")
	tt.ClickAt(ui.Point{X: 225, Y: 202})
	frame("")
	tt.MoveTo(ui.Point{})
	frame("")
	if n.mode.Peek() != wallpaperCover {
		t.Fatal("the thumbnail did not expand")
	}
	last := n.layout.expanded
	moving := 0
	for range 36 {
		step()
		tick := n.layout.expanded
		if tick < last || tick-last > .26 {
			t.Fatalf("cover jumped %f → %f", last, tick)
		}
		if tick != last {
			moving++
		}
		last = tick
	}
	if moving < 8 || n.layout != wallpaperGeometry(1, 0) {
		t.Fatalf("cover motion: %d frames, %v", moving, n.layout)
	}
	frame("cover")
	locked := n.layout
	tt.ClickAt(ui.Point{X: 307, Y: 78})
	frame("")
	tt.MoveTo(ui.Point{})
	frame("")
	if n.mode.Peek() != wallpaperQueue {
		t.Fatal("cover did not open queue")
	}
	last = n.layout.revealed
	for range 36 {
		step()
		r := n.layout
		if r.player != locked.player || r.title != locked.title || r.play != locked.play || r.cover != locked.cover {
			t.Fatalf("right column moved on queue reveal: %v", r)
		}
		if r.revealed < last || r.revealed-last > .26 {
			t.Fatalf("queue jumped %f → %f", last, r.revealed)
		}
		last = r.revealed
	}
	if n.layout != wallpaperGeometry(1, 1) || !tt.HasText("After the Rain") || !tt.HasText("Night Ferry") {
		t.Fatalf("queue: %v, %v", n.layout, tt.Texts())
	}
	frame("queue")
	tt.ClickAt(ui.Point{X: 186, Y: 83})
	frame("")
	tt.MoveTo(ui.Point{})
	frame("")
	for range 36 {
		step()
	}
	if n.layout != wallpaperGeometry(1, 0) {
		t.Fatal("close queue left it open")
	}
	tt.ClickAt(ui.Point{X: 268, Y: 142})
	frame("")
	tt.MoveTo(ui.Point{})
	frame("")
	for range 36 {
		step()
	}
	if n.layout != wallpaperGeometry(0, 0) || tt.HasText("After the Rain") {
		t.Fatal("title did not close player")
	}
	if a.pl.Position() != 76*time.Second || a.pl.Current().Name != "Blue Hour" {
		t.Fatal("navigation changed playback")
	}
}

func TestWallpaperPlayerControls(t *testing.T) {
	a, n, tt := wallpaperTester(t)
	tt.SetReduceMotion(true)
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	click(T("Expand wallpaper player"))
	if n.layout != wallpaperGeometry(1, 0) {
		t.Fatal("ignored reduced motion")
	}
	bar, ok := tt.Find(T("Progress"))
	if !ok || bar.W < 150 {
		t.Fatalf("missing progress control: %+v", bar)
	}
	tt.ClickAt(ui.Point{X: bar.X + bar.W*.75, Y: bar.Y + bar.H/2})
	if a.pl.Position() < 148*time.Second || a.pl.Position() > 152*time.Second {
		t.Fatalf("bad seek: %v", a.pl.Position())
	}
	click(T("Playback Queue"))
	click("Low Tide")
	if tr := a.pl.Current(); tr == nil || tr.Name != "Low Tide" {
		t.Fatalf("queue play: %+v", tr)
	}
	if !tt.HasText("Night Ferry") || tt.HasText("After the Rain") {
		t.Fatalf("queue did not follow playback: %v", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	if n.mode.Peek() != wallpaperCover {
		t.Fatal("escape did not close queue first")
	}
	click(T("Previous"))
	if a.pl.Current().Name != "After the Rain" {
		t.Fatal("previous did not reach player")
	}
	click(T("Next"))
	if a.pl.Current().Name != "Low Tide" {
		t.Fatal("next did not reach player")
	}
	playing := a.pl.Playing()
	click(T("Play/Pause"))
	if a.pl.Playing() == playing {
		t.Fatal("pause did not reach player")
	}
	tt.Key(0, ui.KeyEscape)
	if n.mode.Peek() != wallpaperCompact {
		t.Fatal("escape did not collapse")
	}
}

func TestWallpaperLowOverheadAndEmptyQueue(t *testing.T) {
	a, n, tt := wallpaperTester(t)
	a.settings.LowOverhead = true
	a.pl.Cue([]music.Track{{ID: "only", Name: "Solo", Duration: 60000}})
	tt.Frame()
	tt.ClickAt(ui.Point{X: 267, Y: 204})
	if n.layout != wallpaperGeometry(1, 0) {
		t.Fatal("low-overhead mode still animates")
	}
	tt.ClickAt(ui.Point{X: 300, Y: 44})
	if !tt.HasText(T("No upcoming songs")) {
		t.Fatalf("empty queue state: %v", tt.Texts())
	}
}

func TestWallpaperIdleAndRetarget(t *testing.T) {
	a := newTestApp()
	n := newWallpaperPanel(a)
	tt := ui.NewTester(n.view, wallpaperWidth, wallpaperHeight)
	defer tt.Close()
	settled(tt)
	if !tt.HasText(T("Not Playing")) || tt.FrameRequested() {
		t.Fatalf("idle window should be still: %v", tt.Texts())
	}
	a.pl.Cue([]music.Track{{ID: "long", Name: "A long title that must not force a larger wallpaper player", Artists: []music.Artist{{Name: "A band with a very long name"}}}})
	tt.Frame()
	if r, ok := tt.Find(T("Play/Pause")); !ok || r != n.layout.play {
		t.Fatalf("compact controls displaced by text: %v vs %v", r, n.layout.play)
	}
	tt.ClickAt(ui.Point{X: 224, Y: 201})
	tt.Advance(65 * time.Millisecond)
	between := n.layout.expanded
	if between <= 0 || between >= 1 {
		t.Fatal("no in-between frame")
	}
	tt.Key(0, ui.KeyEscape)
	if n.layout.expanded <= 0 || n.layout.expanded >= 1 {
		t.Fatal("interruption jumped instead of reversing in place")
	}
	settled(tt)
	if n.layout != wallpaperGeometry(0, 0) || tt.FrameRequested() {
		t.Fatalf("interrupted panel did not settle: %v", n.layout)
	}
}

func TestWallpaperRevocationKeepsLyrics(t *testing.T) {
	a := newTestApp()
	a.settings.DesktopLyrics = true
	a.settings.DesktopLyricsX = 342
	a.settings.MusicWallpaper = true
	a.wallpaperFailed(nil)
	if a.settings.MusicWallpaper || !a.settings.DesktopLyrics || a.settings.DesktopLyricsX != 342 || a.wallpaperNote == "" || a.toast.Peek() == "" {
		t.Fatal("revocation must be visible and only turn off wallpaper")
	}
}

func TestWallpaperHitRegions(t *testing.T) {
	for i := 0; i <= 60; i++ {
		k := float32(i) / 60
		r := wallpaperGeometry(k, 0)
		for _, part := range []ui.Rect{r.cover, r.play, r.title} {
			p := r.player
			if p.X > part.X || p.Y > part.Y || p.X+p.W < part.X+part.W || p.Y+p.H < part.Y+part.H {
				t.Fatalf("controls outside hit region at %d: %+v / %+v", i, part, p)
			}
		}
		wide := wallpaperGeometry(1, k)
		if wide.queue.X+wide.queue.W > wide.player.X || wide.queue.Y+wide.queue.H > 224 {
			t.Fatal("queue covers fixed controls or taskbar")
		}
	}
}
