package app

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/audio"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mygo-music/internal/i18n"
	"mygo-music/internal/lyrics"
	"mygo-music/internal/music"
)

// twoLines is a pair of lyric lines, the second with a translation.
func twoLines() []lyrics.Line {
	return []lyrics.Line{
		{At: 2 * time.Second, End: 4 * time.Second, Text: "first line"},
		{At: 4 * time.Second, End: 8 * time.Second, Text: "second line", Translation: "第二行"},
	}
}

func TestDesktopLyricsPlacementPreservesLockedPosition(t *testing.T) {
	display := mygo.Display{Bounds: mygo.Rectangle{X: -1920, Width: 1920, Height: 1080}, WorkArea: mygo.Rectangle{X: -1920, Width: 1920, Height: 1032}}
	s := settings{DesktopLyricsTaskbar: true, DesktopLyricsUnlocked: false, DesktopLyricsX: -1500, DesktopLyricsY: 1033, DesktopLyricsW: 700, DesktopLyricsH: 45}
	x, y, w, h := desktopLyricsPlacement(s, display)
	if x != -1500 || y != 1033 || w != 700 || h != 45 {
		t.Fatalf("locked bar moved: %d,%d %dx%d", x, y, w, h)
	}
	s.DesktopLyricsW, s.DesktopLyricsH = 5000, 3000
	x, y, w, h = desktopLyricsPlacement(s, display)
	if x != display.Bounds.X || y != 0 || w != 1920 || h != 1080 {
		t.Fatal("oversized saved bounds escaped display")
	}
}

func TestDesktopLyricsColorWellFollowsTheme(t *testing.T) {
	a := newTestApp()
	a.settings.DesktopLyrics = true
	tt := ui.NewTester(func() {
		a.pal = appPalette
		a.desktopLyricsSettings(func(title, _ string, build func()) {
			if title == T("Played Color") {
				build()
			}
		}, func(string, func()) {})
	}, 300, 120)
	defer tt.Close()
	for _, test := range []struct {
		dark bool
		want string
	}{{false, "#ea4f27"}, {true, "#ff6a42"}, {false, "#ea4f27"}} {
		tt.SetDark(test.dark)
		tt.Frame()
		node, ok := tt.AccessByRole(ui.RoleColorWell, T("Played Color"))
		if !ok || node.Value != test.want {
			t.Fatalf("dark=%v: color picker value %q, want %q", test.dark, node.Value, test.want)
		}
	}
}

func TestDesktopLyricsLowOverheadBudget(t *testing.T) {
	if mobileShell {
		t.Skip("desktop feature")
	}
	a := newTestApp()
	a.settings.DesktopLyrics, a.settings.LowOverhead = true, true
	a.pl.Cue([]music.Track{song("7", "Track")})
	a.pl.SetLyrics(twoLines())
	a.pl.Hold(3 * time.Second)
	d := &desktopLyrics{a: a}
	d.sync()
	builds := 0
	tt := ui.NewTester(func() { builds++; d.view() }, float32(920), float32(80))
	settled(tt)
	before := builds
	for range 60 {
		tt.Advance(time.Second / 60)
	}
	if builds-before > 2 {
		t.Fatalf("low overhead lyrics rebuilt %d times", builds-before)
	}
	a.quitting = true
	if d.sync() {
		t.Fatal("overlay survives quit")
	}
}

func TestDesktopLyricsAndProxyFrames(t *testing.T) {
	dir := framesDir(t)
	i18n.SetLanguage(i18n.Chinese)
	defer i18n.SetLanguage(i18n.English)
	for _, single := range []bool{false, true} {
		a := newTestApp()
		a.settings.DesktopLyrics, a.settings.DesktopLyricsSingle = true, single
		a.settings.DesktopLyricsBg = true
		a.settings.DesktopLyricsSize = 28
		a.pl.Cue([]music.Track{song("7", "Track")})
		a.pl.SetLyrics(twoLines())
		a.pl.Hold(5 * time.Second)
		d := &desktopLyrics{a: a}
		d.sync()
		tt := ui.NewTester(d.view, float32(720), float32(barHeight(28, single)))
		settled(tt)
		saveFrame(t, dir, fmt.Sprintf("desktop-lyrics-single-%v.png", single), tt.Image())
	}
	for _, dark := range []bool{false, true} {
		a := newTestApp()
		a.route.Set(route{page: pageSettings})
		a.settingsQuery.Set(T("Network"))
		a.proxyEdit = &proxyDraft{"custom", "127.0.0.1:7890"}
		tt := ui.NewTester(a.view, float32(900), float32(850))
		tt.SetDark(dark)
		settled(tt)
		saveFrame(t, dir, fmt.Sprintf("proxy-dark-%v.png", dark), tt.Image())
		a.settingsQuery.Set(T("Desktop Lyrics"))
		a.settings.DesktopLyrics = true
		tt.Frame()
		settled(tt)
		saveFrame(t, dir, fmt.Sprintf("desktop-settings-dark-%v.png", dark), tt.Image())
	}
}

// The bar shows only with lyrics and its setting on: a song without them, or
// the setting off, keeps it away.
func TestDesktopLyricsShowsWithLyrics(t *testing.T) {
	a := newTestApp()
	a.dlyr = &desktopLyrics{a: a}
	a.pl.Cue([]music.Track{song("7", "宝船", "DOUDOU")})

	out := audio.NewPlayer(&silence{})
	out.SetVolume(0)
	a.pl.Attach(out)
	defer out.Close()

	a.settings.DesktopLyrics = true
	if a.dlyr.sync() {
		t.Fatal("showed without lyrics")
	}
	a.pl.SetLyrics(twoLines())
	if !a.dlyr.sync() {
		t.Fatal("did not show with lyrics on and the setting on")
	}
	a.pl.SetLyrics(nil)
	if a.dlyr.sync() {
		t.Fatal("kept showing without lyrics")
	}
	a.pl.SetLyrics(twoLines())
	if !a.dlyr.sync() {
		t.Fatal("did not come back with lyrics")
	}
	a.settings.DesktopLyrics = false
	if a.dlyr.sync() {
		t.Fatal("showed with the setting off")
	}
}

// The bar picks the line at the position: the line itself over its
// translation, or else the line coming next, and nothing before the first.
func TestDesktopLyricsLineChoice(t *testing.T) {
	lines := twoLines()
	if main, _, _ := lyricRows(lines, -1); main != "" {
		t.Fatal("showed a line before the first")
	}
	main, sub, translated := lyricRows(lines, 0)
	if main != "first line" || sub != "second line" || translated {
		t.Fatalf("line 0: got %q / %q / %v", main, sub, translated)
	}
	main, sub, translated = lyricRows(lines, 1)
	if main != "second line" || sub != "第二行" || !translated {
		t.Fatalf("line 1: got %q / %q / %v", main, sub, translated)
	}
	if main, sub, _ := lyricRows(lines[:1], 0); main != "first line" || sub != "" {
		t.Fatalf("last line: got %q / %q", main, sub)
	}
}

// The bar follows the song: nothing sung yet before the first line, the line
// at the position once it is, with its translation under it.
func TestDesktopLyricsViewFollowsTheSong(t *testing.T) {
	a := newTestApp()
	a.dlyr = &desktopLyrics{a: a}
	a.settings.DesktopLyrics = true
	a.pl.Cue([]music.Track{song("7", "宝船", "DOUDOU")})
	a.pl.SetLyrics(twoLines())
	out := audio.NewPlayer(&silence{})
	defer out.Close()
	a.pl.Attach(out)
	a.dlyr.sync()

	tt := ui.NewTester(a.dlyr.view, float32(desktopLyricsW), float32(barHeight(a.settings.DesktopLyricsSize, false)))
	a.pl.Seek(1 * time.Second)
	tt.Frame() // still in the intro
	if tt.HasText("first line") || tt.HasText("second line") {
		t.Fatalf("in the intro: %q", tt.Texts())
	}
	a.pl.Seek(3 * time.Second)
	tt.Frame() // the first line sings
	if !tt.HasText("first line") {
		t.Fatalf("at 3s: %q", tt.Texts())
	}
	a.pl.Seek(5 * time.Second)
	tt.Frame() // the second, with its translation under it
	if !tt.HasText("second line") || !tt.HasText("第二行") {
		t.Fatalf("at 5s: %q", tt.Texts())
	}
}

// A word sings from the color to come to the color sung: pending before it,
// played after, and half way between at half way through.
func TestDesktopLyricsWordColor(t *testing.T) {
	played, pending := sty.Hex("#ff0000"), sty.Hex("#00ff00")
	start, end := 2*time.Second, 4*time.Second
	if got := wordColor(played, pending, 1*time.Second, start, end); got != pending {
		t.Fatalf("before the word: got %v", got)
	}
	if got := wordColor(played, pending, 5*time.Second, start, end); got != played {
		t.Fatalf("after the word: got %v", got)
	}
	if got, want := wordColor(played, pending, 3*time.Second, start, end), pending.Mix(played, 0.5); got != want {
		t.Fatalf("half way: got %v want %v", got, want)
	}
}

// The taskbar's strip is the space below the work area, wide as the display,
// and nothing when the taskbar leaves none below it.
func TestDesktopLyricsTaskbarRect(t *testing.T) {
	bounds := mygo.Rectangle{Width: 1920, Height: 1080}
	x, y, w, h, ok := taskbarRect(bounds, mygo.Rectangle{Width: 1920, Height: 1032})
	if !ok || x != 0 || y != 1032 || w != 1920 || h != 48 {
		t.Fatalf("taskbar at the foot: got %d,%d %dx%d ok=%v", x, y, w, h, ok)
	}
	if _, _, _, _, ok := taskbarRect(bounds, mygo.Rectangle{X: 48, Width: 1872, Height: 1080}); ok {
		t.Fatal("taskbar beside the work: a strip below it")
	}
	if _, _, _, _, ok := taskbarRect(bounds, mygo.Rectangle{Y: 48, Width: 1920, Height: 1032}); ok {
		t.Fatal("taskbar above the work: a strip below it")
	}
	if _, _, _, _, ok := taskbarRect(bounds, mygo.Rectangle{Width: 1920, Height: 1075}); ok {
		t.Fatal("strip too short to sit on")
	}
}

// The bar stands taller for two lines than one and for bigger letters, and
// never shorter than 40 nor taller than 160.
func TestDesktopLyricsBarHeight(t *testing.T) {
	if barHeight(22, false) <= barHeight(22, true) {
		t.Fatal("two lines stand no taller than one")
	}
	if barHeight(48, false) <= barHeight(12, false) {
		t.Fatal("bigger letters stand no taller")
	}
	if h := barHeight(200, true); h < 40 || h > 160 {
		t.Fatalf("huge letters: got %d", h)
	}
	if h := barHeight(0, true); h < 40 {
		t.Fatalf("tiny letters: got %d", h)
	}
}

// The single-line bar shows the line being sung but not the one under it.
func TestDesktopLyricsSingleLine(t *testing.T) {
	a := newTestApp()
	a.dlyr = &desktopLyrics{a: a}
	a.settings.DesktopLyrics = true
	a.settings.DesktopLyricsSingle = true
	a.pl.Cue([]music.Track{song("7", "宝船", "DOUDOU")})
	a.pl.SetLyrics(twoLines())
	out := audio.NewPlayer(&silence{})
	defer out.Close()
	a.pl.Attach(out)
	a.dlyr.sync()

	tt := ui.NewTester(a.dlyr.view, float32(desktopLyricsW), float32(barHeight(a.settings.DesktopLyricsSize, true)))
	a.pl.Seek(5 * time.Second)
	tt.Frame() // the second line sings, alone
	if !tt.HasText("second line") {
		t.Fatalf("at 5s: %q", tt.Texts())
	}
	if tt.HasText("第二行") {
		t.Fatalf("the translation shows under a single line: %q", tt.Texts())
	}
}
