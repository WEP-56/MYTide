package app

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mygo-music/internal/lyrics"
)

// The desktop lyrics: a bar of the song's words above the taskbar, frameless,
// transparent, on top of everything and passed through by the pointer. It
// shows the app's own lyrics, a line at a time as they are sung, each word
// lighting from the color to come to the color sung. The listener sets its
// font, its size and its colors, has it sit on the taskbar itself, and
// unlocks it to move and resize it by hand.

// desktopLyricsW is the floating bar's width, shrunk on a narrow display.
const desktopLyricsW = 920

// desktopLyrics is that bar. Its window is hidden until its setting and the
// lyrics both ask for it, as sync sees on the main thread.
type desktopLyrics struct {
	rev       *ui.Signal[int]
	a         *app
	win       *mygo.Window // nil in tests, which drive shown themselves
	shown     bool         // whether the bar shows, as it last asked
	w, h      int          // the window's size as last placed, 0 before that
	applying  bool         // placing it itself, not by the listener's hand
	saveTimer *time.Timer  // debounces keeping the bar's place as it's dragged
	unwatch   func()
	closed    bool
}

func (a *app) syncDesktopLyrics() {
	if mobileShell {
		return
	}
	if a.dlyr == nil && a.settings.DesktopLyrics && a.win != nil {
		a.dlyr = newDesktopLyrics(a)
	}
	if a.dlyr != nil {
		a.dlyr.applySettings()
		a.dlyr.sync()
	}
}

func (d *desktopLyrics) close() {
	if d.closed {
		return
	}
	if d.saveTimer != nil {
		d.saveTimer.Stop()
		d.savePlace()
	}
	d.closed = true
	if d.unwatch != nil {
		d.unwatch()
		d.unwatch = nil
	}
	if d.win != nil {
		d.win.Destroy()
		d.win = nil
	}
}

// newDesktopLyrics makes the bar, hidden until lyrics come.
func newDesktopLyrics(a *app) *desktopLyrics {
	d := &desktopLyrics{a: a}
	x, y, w, h := d.place()
	d.w, d.h = w, h
	d.win = mygo.NewWindow(mygo.WindowOptions{
		Title:         Tf("%s Desktop Lyrics", mygo.App.Name()),
		Panel:         true,
		Hidden:        true,
		Frameless:     true,
		Transparent:   true,
		DisableShadow: true,
		DisableResize: true,
		AlwaysOnTop:   true,
		SkipTaskbar:   true,
		X:             x,
		Y:             y,
		Width:         w,
		Height:        h,
		Content:       ui.View(d.view),
	})
	// Closed, it stays until the app quits: the setting and the lyrics decide
	// when it shows, in sync.
	hideWindowBorder(d.win.NativeHandle())
	d.win.OnClose(func(e *mygo.CloseEvent) {
		if !a.quitting {
			e.PreventDefault()
		}
	})
	d.win.SetIgnoreMouseEvents(true) // nothing to click: the pointer passes through
	d.applyMode()
	// Moved or resized by hand, the bar keeps where it is left for the next
	// run, once the listener stops dragging it.
	d.win.OnResize(d.movedPlace)
	d.win.OnMove(d.movedPlace)
	d.unwatch = mygo.Screen.OnDisplaysChanged(func() {
		d.applySettings()
	})
	return d
}

// place says where the bar sits: on the taskbar itself when asked and not
// left somewhere else by hand, where the listener left it, else floating at
// the foot of the work area.
func (d *desktopLyrics) place() (x, y, w, h int) {
	s := &d.a.settings
	disp := mygo.Screen.PrimaryDisplay()
	if s.DesktopLyricsW > 0 && s.DesktopLyricsH > 0 {
		disp = mygo.Screen.DisplayMatching(mygo.Rectangle{X: s.DesktopLyricsX, Y: s.DesktopLyricsY, Width: s.DesktopLyricsW, Height: s.DesktopLyricsH})
	} else if d.a.win != nil {
		disp = mygo.Screen.DisplayMatching(d.a.win.Bounds())
	}
	return desktopLyricsPlacement(*s, disp)
}

func desktopLyricsPlacement(s settings, disp mygo.Display) (x, y, w, h int) {
	wa := disp.WorkArea
	if s.DesktopLyricsTaskbar && (s.DesktopLyricsW == 0 || s.DesktopLyricsH == 0) {
		if tx, ty, tw, th, ok := taskbarRect(disp.Bounds, wa); ok {
			return tx, ty, tw, th
		}
		// A taskbar beside the work, above it, or hidden until the pointer
		// asks leaves no strip to sit on; float as ever instead.
	}
	if s.DesktopLyricsW > 0 && s.DesktopLyricsH > 0 {
		w, h = min(max(360, s.DesktopLyricsW), disp.Bounds.Width), min(max(40, s.DesktopLyricsH), disp.Bounds.Height)
		// To the edge of the screen, not the work area: the bar may be left
		// on the taskbar, which the work area leaves out.
		x = min(max(s.DesktopLyricsX, disp.Bounds.X), disp.Bounds.X+disp.Bounds.Width-w)
		y = min(max(s.DesktopLyricsY, disp.Bounds.Y), disp.Bounds.Y+disp.Bounds.Height-h)
		return
	}
	w = max(1, min(desktopLyricsW, wa.Width-32))
	h = barHeight(s.DesktopLyricsSize, s.DesktopLyricsSingle || s.DesktopLyricsTaskbar)
	x = wa.X + (wa.Width-w)/2
	y = wa.Y + wa.Height - h - 6
	return
}

// taskbarRect is the strip the taskbar sits on: below the work area, wide as
// the display and tall as the taskbar. It answers ok false with no strip to
// sit on, as when the taskbar is beside the work or above it.
func taskbarRect(bounds, wa mygo.Rectangle) (x, y, w, h int, ok bool) {
	x, y = wa.X, wa.Y+wa.Height
	w, h = wa.Width, bounds.Y+bounds.Height-y
	if h < 28 || wa.Width <= 0 {
		return 0, 0, 0, 0, false
	}
	return x, y, w, h, true
}

// barHeight is how tall the floating bar stands at a font size: room for the
// line sung, and for the second line under it unless it shows one.
func barHeight(size int, single bool) int {
	if size == 0 {
		size = 22
	}
	size = max(size, 12)
	h := size*3/2 + max(10, size*6/10)*3/2 + 22
	if single {
		h = size*3/2 + 26
	}
	return min(max(h, 40), 160)
}

// applySettings puts the window as its settings ask, as they or the displays
// change: where it sits, how big, and whether it takes the pointer.
func (d *desktopLyrics) applySettings() {
	if d.win == nil || d.closed {
		return
	}
	d.applying = true // its own moves are not the listener's
	defer func() { d.applying = false }()
	x, y, w, h := d.place()
	d.w, d.h = w, h
	d.win.SetSize(w, h)
	d.win.SetPosition(x, y)
	d.applyMode()
}

// applyMode takes the pointer while the bar floats unlocked, on the taskbar
// or off it, to move it by its face and resize it by its edges; locked, the
// pointer passes through as ever.
func (d *desktopLyrics) applyMode() {
	if d.win == nil {
		return
	}
	free := d.a.settings.DesktopLyricsUnlocked
	d.win.SetIgnoreMouseEvents(!free)
	d.win.SetResizable(free)
	if free {
		d.win.SetMinimumSize(360, 40)
		// Resizing brings the frame DWM draws back: hide it once more.
		hideWindowBorder(d.win.NativeHandle())
	}
}

// movedPlace keeps where the listener leaves the bar, saved once they stop
// dragging it.
func (d *desktopLyrics) movedPlace() {
	s := &d.a.settings
	if d.win == nil || d.applying || !s.DesktopLyricsUnlocked {
		return
	}
	d.w, d.h = d.win.Size()
	s.DesktopLyricsX, s.DesktopLyricsY = d.win.Position()
	s.DesktopLyricsW, s.DesktopLyricsH = d.w, d.h
	if d.saveTimer != nil {
		d.saveTimer.Stop()
	}
	d.saveTimer = time.AfterFunc(500*time.Millisecond, func() {
		mygo.RunOnMain(d.savePlace)
	})
}

// savePlace writes the bar's place to the settings, there for the next run.
func (d *desktopLyrics) savePlace() {
	if d.win == nil || d.closed {
		return
	}
	s := &d.a.settings
	s.DesktopLyricsX, s.DesktopLyricsY = d.win.Position()
	s.DesktopLyricsW, s.DesktopLyricsH = d.win.Size()
	s.save()
}

// sync shows the bar when its setting and the lyrics both ask for it, and
// hides it when either goes. It says whether the bar shows now.
func (d *desktopLyrics) sync() bool {
	lines, ok := d.a.pl.Lyrics()
	want := !d.closed && !d.a.quitting && d.a.settings.DesktopLyrics && d.a.lyricSurface().desktop() && d.a.pl.Current() != nil && ok && len(lines) > 0
	if want == d.shown {
		return want
	}
	d.shown = want
	d.init()
	bump(d.rev)
	if d.win != nil {
		if want {
			d.win.ShowInactive() // without taking the focus
			// Again: the taskbar is on top too, and may have come above.
			d.win.SetAlwaysOnTop(true)
		} else {
			d.win.Hide()
		}
	}
	return want
}

// playedColor is what the sung words draw in: the listener's pick, or the
// theme's accent.
func (d *desktopLyrics) playedColor() sty.Color {
	if v, ok := parseHexColor(d.a.settings.DesktopLyricsPlayed); ok {
		return v
	}
	return d.a.pal.accent
}

// pendingColor is what the words to come draw in: the listener's pick, or a
// translucent white.
func (d *desktopLyrics) pendingColor() sty.Color {
	if v, ok := parseHexColor(d.a.settings.DesktopLyricsPending); ok {
		return v
	}
	return white.Alpha(0.55)
}

// bgColor is what shows behind the words when asked: the listener's pick
// with its opacity, or a translucent black.
func (d *desktopLyrics) bgColor() sty.Color {
	v := sty.RGB(0, 0, 0)
	if got, ok := parseHexColor(d.a.settings.DesktopLyricsBgColor); ok {
		got.A = 255 // the opacity says how much shows through, not the pick
		v = got
	}
	op := d.a.settings.DesktopLyricsOpacity
	if op == 0 {
		op = 0.6
	}
	return v.Alpha(float32(op))
}

// parseHexColor reads a color written "#rgb", "#rgba", "#rrggbb" or
// "#rrggbbaa", saying whether it is one. Settings keep their colors as such
// strings, which the listener may edit by hand.
func parseHexColor(s string) (sty.Color, bool) {
	h := strings.TrimPrefix(strings.TrimSpace(s), "#")
	if len(h) != 3 && len(h) != 4 && len(h) != 6 && len(h) != 8 {
		return sty.Color{}, false
	}
	for i := 0; i < len(h); i++ {
		c := h[i]
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F') {
			return sty.Color{}, false
		}
	}
	return sty.Hex("#" + h), true
}

// colorHex writes a color for the settings to keep.
func colorHex(v sty.Color) string {
	return fmt.Sprintf("#%02x%02x%02x%02x", v.R, v.G, v.B, v.A)
}

// wordColor is a word's color at pos: played once sung, pending before, and
// the mix across it as it sings.
func wordColor(played, pending sty.Color, pos, start, end time.Duration) sty.Color {
	switch {
	case pos >= end:
		return played
	case pos <= start:
		return pending
	}
	lit := clamp01(float32(pos-start) / float32(max(end-start, 50*time.Millisecond)))
	return pending.Mix(played, lit)
}

// lyricRows picks the bar's rows at a line: the line itself, and under it
// its translation, or else the line coming next. Nothing sings before the
// first line.
func lyricRows(lines []lyrics.Line, cur int) (main, sub string, translated bool) {
	if cur < 0 || cur >= len(lines) {
		return
	}
	main = lines[cur].Text
	if lines[cur].Translation != "" {
		return main, lines[cur].Translation, true
	}
	if cur+1 < len(lines) {
		sub = lines[cur+1].Text
	}
	return
}

// view draws the bar: the line being sung word by word from the color to
// come to the color sung, its translation or the next line under it, both
// shadowed to read over anything. A new line floats in.
func (d *desktopLyrics) view() {
	c := ui.Current()
	a := d.a
	d.init()
	c.Root().Style(sty.Background(func() sty.Color {
		a.settingsRev.Get()
		if a.settings.DesktopLyricsBg && !a.lowOverhead() {
			return d.bgColor()
		}
		return sty.Transparent
	}))
	ui.Show(func() bool { d.rev.Get(); return d.shown }, func() {
		ui.Dynamic(func() {
			a.settingsRev.Get()
			a.ps.lyricsRev.Get()
			a.ps.track.Get()
			d.rev.Get()
			s := a.settings
			lines, _ := a.pl.Lyrics()
			if len(lines) == 0 {
				return
			}
			cur := a.watchTimedIndex(func() []lyrics.Line { return lines }, nil)
			size := float32(s.DesktopLyricsSize)
			if size == 0 {
				size = 22
			}
			size = min(48, max(size, 12))
			if s.DesktopLyricsTaskbar && d.h > 0 {
				size = max(12, min(size, float32(d.h)-14))
			}
			weight := s.DesktopLyricsWeight
			if weight == 0 {
				weight = 700
			}
			align := sty.Center
			if s.DesktopLyricsAlign == "left" {
				align = sty.Start
			}
			played, pending := d.playedColor(), d.pendingColor()
			rich := !a.lowOverhead() && !c.Preferences().ReduceMotion
			pos := a.positionClock(40*time.Millisecond, func() bool { d.rev.Get(); return d.shown && rich })
			roll := ui.AnimateTo(func() float32 { return float32(cur.Get()) }, ui.Animation{Spring: ui.SpringOptions{Duration: 400 * time.Millisecond}})
			offset := func() float32 {
				if !rich {
					return 0
				}
				return clamp01(float32(cur.Get()) - roll.Get())
			}
			col := ui.Column().Key("col").Style(sty.Position(sty.Absolute), sty.Left(0), sty.Right(0), sty.Top(0), sty.Bottom(0), sty.Align(align), sty.Justify(sty.Center), sty.Gap(6))
			if s.DesktopLyricsUnlocked {
				col.DragWindow()
			} else {
				col.PassThrough(true)
			}
			col.Children(func() {
				ui.DynamicOn(cur.Get, func(i int) {
					if i < 0 {
						return
					}
					main, sub, translated := lyricRows(lines, i)
					if s.DesktopLyricsSingle || s.DesktopLyricsTaskbar {
						sub = ""
					}
					lang := lyrics.Lang(lines)
					subLang := lang
					if translated {
						subLang = c.Locale()
					}
					line := ui.RichText(func() {
						if rich && len(lines[i].Words) > 0 {
							for wi, wd := range lines[i].Words {
								ui.Text(wd.Text).Key(wi).Style(sty.TextColor(func() sty.Color { return wordColor(played, pending, pos.Get(), wd.Start, wd.End) }))
							}
						} else {
							ui.Text(main).Key("plain").Style(sty.TextColor(pending))
						}
					}).Key("line").Lang(lang).Style(sty.FontSize(size), sty.FontWeight(sty.Weight(weight)), sty.TextColor(pending), ui.TextShadow(0, 1, 6, sty.RGBA(0, 0, 0, .45)), sty.TextAlign(align), sty.SingleLine(true), sty.Shrink(1), sty.MinWidth(0), sty.Y(func() float32 { return offset() * 26 }))
					if s.DesktopLyricsFont != "" {
						line.Style(sty.Font(s.DesktopLyricsFont))
					}
					if sub != "" {
						text := ui.Text(sub).Key("sub").Lang(subLang).Style(sty.FontSize(max(float32(10), size*.6)), sty.TextColor(func() sty.Color { return pending.Alpha(.7 * (1 - .45*offset())) }), ui.TextShadow(0, 1, 4, sty.RGBA(0, 0, 0, .4)), sty.TextAlign(align), sty.SingleLine(true), sty.Shrink(1), sty.MinWidth(0), sty.Y(func() float32 { return offset() * 26 }))
						if s.DesktopLyricsFont != "" {
							text.Style(sty.Font(s.DesktopLyricsFont))
						}
					}
				})
			})
		})
	})
}

func (d *desktopLyrics) init() {
	if d.rev == nil {
		d.rev = ui.NewSignal(0)
	}
}
