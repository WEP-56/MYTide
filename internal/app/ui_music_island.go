package app

import (
	"math"
	"time"

	"github.com/egoist/mygo"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"mygo-music/internal/lyrics"
	"mygo-music/internal/music"
)

// musicIsland is independent of the Mac's camera housing. Its window stays
// fixed during morphs; only the painted outline and its input region change.
type musicIsland struct {
	rev                    *ui.Signal[int]
	a                      *app
	win                    *mygo.Window
	open, polling, blocked bool
	entered, left          time.Time
	canvasW                float32
	x, y                   int
	visual                 ui.Rect
	bridge                 ui.Rect
	bars                   barState
	scrub                  scrubState
	lastFullscreen         time.Time
	displays               []mygo.Display
	displayKeys            []string
	clipScale              float64
	clipAttached           bool
}

const islandExpandedWidth = 326

func newMusicIsland(a *app) *musicIsland {
	n := &musicIsland{a: a, canvasW: 560}
	n.win = mygo.NewWindow(mygo.WindowOptions{
		Title: "MYTide Music Island", Panel: true, Hidden: true,
		Frameless: true, Transparent: true, DisableShadow: true, DisableResize: true,
		AlwaysOnTop: true, SkipTaskbar: true, Width: 560, Height: 250,
		Content: ui.View(n.view),
	})
	release := configureIslandWindow(n.win.NativeHandle())
	n.win.OnClosed(release)
	// Clip before showing even if the first view was built while NewWindow
	// had not returned its handle yet.
	initial := n.visual
	if initial.W <= 0 {
		initial = ui.Rect{X: 232, W: 96, H: 32}
	}
	setIslandWindowShape(n.win.NativeHandle(), initial, a.settings.Island.Attached, islandWindowScale(n.win.NativeHandle())*float64(a.settings.Island.zoom()))
	n.win.OnClose(func(e *mygo.CloseEvent) {
		if !a.quitting {
			e.PreventDefault()
		}
	})
	mygo.Screen.OnDisplaysChanged(n.apply)
	n.apply()
	return n
}

func islandDisplay(id int64, key string, displays []mygo.Display, keys []string, primary mygo.Display) mygo.Display {
	if key != "" {
		for i, k := range keys {
			if k == key && i < len(displays) {
				return displays[i]
			}
		}
		return primary
	}
	if id != 0 {
		for _, d := range displays {
			if d.ID == id {
				return d
			}
		}
	}
	return primary
}

func (n *musicIsland) apply() {
	n.clipScale = 0 // reapply after geometry/material changes, including first show
	s := n.a.settings.Island.normalized()
	n.a.settings.Island = s
	n.displays = mygo.Screen.Displays()
	n.displayKeys = make([]string, len(n.displays))
	for i, d := range n.displays {
		n.displayKeys[i] = islandDisplayKey(d.Label)
	}
	d := islandDisplay(s.Display, s.DisplayKey, n.displays, n.displayKeys, mygo.Screen.PrimaryDisplay())
	// Layout uses unzoomed units. Native bounds and cursor positions use screen DIPs.
	z := s.zoom()
	width := min(int(math.Round(float64(560*z))), max(240, d.Bounds.Width))
	n.canvasW = float32(width) / z
	n.x, n.y = d.Bounds.X+(d.Bounds.Width-width)/2, d.Bounds.Y+s.Top-int(math.Round(float64(8*z)))
	if s.Attached {
		n.y = d.Bounds.Y
	}
	n.open = false
	n.entered, n.left, n.lastFullscreen = time.Time{}, time.Time{}, time.Time{}
	n.bridge = ui.Rect{}
	if n.win != nil {
		n.win.SetIgnoreMouseEvents(s.ClickThrough)
		n.win.SetBounds(mygo.Rectangle{X: n.x, Y: n.y, Width: width, Height: int(math.Ceil(float64(250 * z)))})
		if n.visual.W > 0 {
			setIslandWindowShape(n.win.NativeHandle(), n.visual, s.Attached, islandWindowScale(n.win.NativeHandle())*float64(z))
		}
		n.bump()
	}
	n.poll()
}

func (n *musicIsland) visible() bool {
	s := n.a.settings.Island
	return s.Enabled && !n.blocked && (s.ShowIdle || n.a.pl.Current() != nil)
}

func islandSpan(r ui.Rect, y float32, attached bool) (float32, float32) {
	rad := min(r.H/2, float32(24))
	if !attached {
		dy := max(float32(0), max(r.Y+rad-y, y-(r.Y+r.H-rad)))
		inset := rad - float32(math.Sqrt(float64(max(0, rad*rad-dy*dy))))
		return r.X + inset, r.X + r.W - inset
	}
	const shoulder = float32(12)
	if y < r.Y+shoulder {
		dy := r.Y + shoulder - y
		outset := shoulder - float32(math.Sqrt(float64(max(0, shoulder*shoulder-dy*dy))))
		return r.X - outset, r.X + r.W + outset
	}
	dy := max(float32(0), y-(r.Y+r.H-rad))
	inset := rad - float32(math.Sqrt(float64(max(0, rad*rad-dy*dy))))
	return r.X + inset, r.X + r.W - inset
}

func islandContains(r ui.Rect, x, y float32, attached bool) bool {
	if r.W <= 0 || r.H <= 0 || y < r.Y || y >= r.Y+r.H {
		return false
	}
	l, right := islandSpan(r, y, attached)
	return x >= l && x <= right
}

func (n *musicIsland) hover(now time.Time, inside, bridge bool, dragging bool) {
	if n.a.settings.Island.ClickThrough {
		n.open = false
		n.bridge = ui.Rect{}
		n.entered, n.left = time.Time{}, time.Time{}
		return
	}
	if inside || (n.open && bridge) || dragging {
		n.left = time.Time{}
		if n.entered.IsZero() {
			n.entered = now
		}
		if !n.open && !n.a.settings.Island.ClickToExpand && now.Sub(n.entered) >= 100*time.Millisecond {
			n.bridge, n.open = n.visual, true
		}
	} else {
		n.entered = time.Time{}
		if n.left.IsZero() {
			n.left = now
		}
		if n.open && now.Sub(n.left) >= 300*time.Millisecond {
			n.open = false
			n.bridge = ui.Rect{}
		}
	}
}

func (n *musicIsland) poll() {
	if n.a.quitting || n.win == nil {
		return
	}
	s := n.a.settings.Island
	if !s.Enabled {
		n.win.Hide()
		return
	}
	now := time.Now()
	if now.Sub(n.lastFullscreen) >= 250*time.Millisecond {
		n.blocked = s.HideFullscreen && islandFullscreen(n.win.NativeHandle())
		n.lastFullscreen = now
	}
	if n.visible() {
		if !n.win.IsVisible() {
			n.win.ShowInactive()
		}
		pt := mygo.Screen.CursorScreenPoint()
		z := s.zoom()
		x, y := float32(pt.X-n.x)/z, float32(pt.Y-n.y)/z
		before := n.open
		n.hover(now, islandContains(n.visual, x, y, s.Attached), islandContains(n.bridge, x, y, s.Attached), islandDragging(n.win.NativeHandle()))
		if before != n.open {
			n.bump()
		}
	} else {
		if n.win.IsVisible() {
			n.win.Hide()
		}
		if n.open {
			n.open = false
			n.bump()
		}
		n.entered, n.left = time.Time{}, time.Time{}
		n.bridge = ui.Rect{}
	}
	if n.polling {
		return
	}
	n.polling = true
	delay := 20 * time.Millisecond
	if !n.visible() {
		delay = 250 * time.Millisecond
	}
	if s.ClickThrough {
		delay = 250 * time.Millisecond
	}
	time.AfterFunc(delay, func() { mygo.RunOnMain(func() { n.polling = false; n.poll() }) })
}

func islandLine(lines []lyrics.Line, position time.Duration, fallback string) string {
	i := lyrics.Index(lines, position)
	if i >= 0 && lines[i].Text != "" && (lines[i].End <= lines[i].At || position < lines[i].End) {
		return lines[i].Text
	}
	return fallback
}

func (n *musicIsland) title(tr *music.Track) string {
	if tr == nil {
		return "MYTide"
	}
	s := n.a.settings.Island
	if s.Content == "none" {
		return ""
	}
	if s.Content == "lyrics" {
		lines, _ := n.a.pl.Lyrics()
		return islandLine(lines, n.a.pl.Position(), tr.Name)
	}
	return tr.Name
}

func (n *musicIsland) colors(themeDark bool) (bg, fg, dim sty.Color) {
	s := n.a.settings.Island
	dark := s.Theme == "dark" || s.Theme == "cover" || (s.Theme != "light" && themeDark)
	if !dark {
		return sty.RGB(245, 245, 247), sty.RGB(25, 25, 29), sty.RGBA(25, 25, 29, .58)
	}
	bg = sty.RGB(20, 20, 23)
	if s.Attached {
		bg = sty.RGB(0, 0, 0)
	}
	if s.Theme == "cover" {
		bg = bg.Mix(n.a.currentArtPal().accent, .20)
	}
	return bg, white, white.Alpha(.58)
}

// Scan lines approximate the outline's input without clipping shadows.
// MyGo's input regions handle cross-process click-through and preserve drags.
func islandRegions(r ui.Rect, attached bool, scale float64) []mygo.Rectangle {
	var out []mygo.Rectangle
	for y := int(math.Floor(float64(r.Y) * scale)); y < int(math.Ceil(float64(r.Y+r.H)*scale)); y++ {
		cy := float32((float64(y) + .5) / scale)
		l, rr := islandSpan(r, cy, attached)
		x := int(math.Floor(float64(l) * scale))
		right := int(math.Ceil(float64(rr) * scale))
		if right > x {
			out = append(out, mygo.Rectangle{X: x, Y: y, Width: right - x, Height: 1})
		}
	}
	return out
}

func (n *musicIsland) view() {
	c := ui.Current()
	a := n.a
	n.init()
	c.Root().Style(sty.Background(sty.Transparent))
	a.watchPlaybackClock()
	linesFn := func() []lyrics.Line { a.ps.lyricsRev.Get(); ls, _ := a.pl.Lyrics(); return ls }
	cur := a.watchTimedIndex(linesFn, nil)
	title := ui.NewMemo(func() string { cur.Get(); a.ps.track.Get(); a.settingsRev.Get(); return n.title(a.pl.Current()) })
	type target struct {
		w, h float32
		open bool
	}
	geometry := ui.NewMemo(func() target {
		n.rev.Get()
		a.settingsRev.Get()
		tr := a.ps.track.Get()
		s := a.settings.Island.normalized()
		text := title.Get()
		tw := ui.ShapeText(text, sty.Of(sty.FontSize(12), sty.FontWeight(600)), 0).Width
		width := float32(44) + tw
		if text != "" {
			width += 12
		}
		if tr != nil && s.Visualizer {
			width += 32
		}
		width = max(96, min(n.canvasW-48, width))
		h := float32(32)
		if n.open {
			width = min(islandExpandedWidth, n.canvasW-32)
			h = 188
			if tr == nil {
				h = 84
			}
		}
		return target{width, h, n.open}
	})
	motion := ui.Animation{Spring: ui.SpringOptions{Mass: 1, Stiffness: 290, Damping: 2 * .66 * math.Sqrt(290)}}
	wAnim := ui.NewAnimated(geometry.Peek().w, motion)
	hAnim := ui.NewAnimated(geometry.Peek().h, motion)
	openAnim := ui.NewAnimated(b2f(geometry.Peek().open), motion)
	ui.Watch(geometry.Get, func(t, _ target) {
		m := motion
		if a.lowOverhead() {
			m = ui.Animation{Duration: time.Millisecond}
		}
		wAnim.Animate(t.w, m)
		hAnim.Animate(t.h, m)
		openAnim.Animate(b2f(t.open), m)
	})
	rect := ui.NewMemo(func() ui.Rect {
		n.rev.Get()
		a.settingsRev.Get()
		w, h := max(1, wAnim.Get()), max(1, hAnim.Get())
		y := float32(8)
		if a.settings.Island.Attached {
			y = 0
		}
		return ui.Rect{X: (n.canvasW - w) / 2, Y: y, W: w, H: h}
	})
	ui.Effect(func() {
		n.rev.Get()
		a.settingsRev.Get()
		r := rect.Get()
		z := a.settings.Island.zoom()
		c.SetZoom(z)
		scale := float64(z)
		if n.win != nil {
			scale *= islandWindowScale(n.win.NativeHandle())
		}
		attached := a.settings.Island.Attached
		if r != n.visual || scale != n.clipScale || attached != n.clipAttached {
			n.visual = r
			n.clipScale, n.clipAttached = scale, attached
			if n.win != nil {
				setIslandWindowShape(n.win.NativeHandle(), r, attached, scale)
			}
		}
	})
	type colors struct{ bg, fg, dim sty.Color }
	palette := ui.NewMemo(func() colors {
		a.settingsRev.Get()
		tr := a.ps.track.Get()
		if tr != nil {
			a.art.watch(sized(tr.Album.ImageURL, 400), false)
		}
		bg, fg, dim := n.colors(paletteFor(c.Theme()).dark)
		return colors{bg, fg, dim}
	})
	stage := ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill))
	ui.Effect(func() { rect.Get(); palette.Get(); stage.Repaint() })
	stage.Draw(func(p *ui.Painter, _ ui.Rect) {
		r := rect.Peek()
		bg := palette.Peek().bg
		if a.settings.Island.Attached {
			p.FillPath(shape(r.X+r.W/2, r.W, r.H, 12, min(r.H/2, 24)), bg)
		} else {
			p.Fill(r, bg, min(r.H/2, 24))
		}
	})
	ui.Box().Style(sty.Position(sty.Absolute), sty.Left(func() float32 { return rect.Get().X }), sty.Top(func() float32 { return rect.Get().Y }), sty.Width(func() float32 { return rect.Get().W }), sty.Height(func() float32 { return rect.Get().H }), sty.Overflow(sty.Clip), sty.TextColor(func() sty.Color { return palette.Get().fg }), sty.Dynamic(func() sty.Attr {
		r := rect.Get()
		rad := min(r.H/2, 24)
		top := rad
		if a.settings.Island.Attached {
			top = 0
		}
		return sty.Radius(top, top, rad, rad)
	})).Children(func() {
		ui.Dynamic(func() {
			a.settingsRev.Get()
			s := a.settings.Island.normalized()
			tr := a.ps.track.Get()
			p := palette.Get()
			ui.Show(func() bool { return openAnim.Get() < .98 }, func() {
				b := ui.ButtonBase().Key("island-expand").Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Radius(16), ui.LiveOpacity(func() float32 { return max(0, 1-openAnim.Get()*2) })).FocusRing(false).Label(T("Expand Music Island"))
				b.Children(func() {
					ui.Row().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(0, 6), sty.Gap(8), sty.Align(sty.Center)).Children(func() {
						n.cover(tr, 20)
						ui.Text(title.Get).Style(sty.FontSize(12), sty.FontWeight(600), sty.SingleLine(true), sty.Grow(1), sty.MinWidth(0))
						if tr != nil && s.Visualizer {
							n.spectrum(p.fg, 24, 16)
						}
					})
				})
				b.OnClick(func() {
					if !s.ClickThrough {
						n.bridge, n.open = n.visual, true
						n.bump()
					}
				})
			})
			ui.Show(func() bool { return openAnim.Get() > .02 }, func() {
				expandedW := min(islandExpandedWidth, n.canvasW-32)
				ui.Column().Style(sty.Position(sty.Absolute), sty.Left(func() float32 { return (rect.Get().W - expandedW) / 2 }), sty.Top(0), sty.Width(expandedW), sty.Padding(16), sty.Gap(8), ui.LiveOpacity(func() float32 { return max(0, min(1, (openAnim.Get()-.15)/.65)) })).Children(func() {
					if tr == nil {
						ui.Row().Style(sty.Gap(12), sty.Align(sty.Center)).Children(func() {
							ui.Column().Style(sty.Grow(1), sty.Gap(3)).Children(func() {
								ui.Text("MYTide").Style(sty.FontSize(15), sty.FontWeight(700))
								ui.Text(T("Not Playing")).Style(sty.FontSize(12), sty.TextColor(p.dim))
							})
							iconButton(iconNote, 20, p.fg, T("Open")).OnClick(a.showMain)
						})
						return
					}
					ui.Row().Style(sty.Gap(12), sty.Align(sty.Center)).Children(func() {
						b := ui.ButtonBase().Key("island-cover").Style(sty.Width(48), sty.Height(48), sty.Radius(12)).FocusRing(false).Label(T("Open Now Playing"))
						b.Children(func() { n.cover(tr, 48) })
						b.OnClick(func() { a.nowPlaying.Set(true); a.showMain() })
						ui.Column().Style(sty.Grow(1), sty.MinWidth(0), sty.Gap(4)).Children(func() {
							ui.Text(tr.Name).Style(sty.FontSize(14), sty.FontWeight(700), sty.SingleLine(true))
							ui.Text(func() string {
								if a.ps.loading.Get() {
									return T("Buffering…")
								}
								return tr.ArtistNames()
							}).Style(sty.FontSize(12), sty.TextColor(p.dim), sty.SingleLine(true))
						})
						a.likeButton(tr, 16, p.dim)
						if s.Visualizer {
							n.spectrum(a.currentArtPal().accent, 22, 20)
						}
					})
					ui.Row().Style(sty.Gap(8), sty.Align(sty.Center)).Children(func() {
						ui.Text(func() string { return clock(a.ps.pos.Get()) }).Style(sty.FontSize(10), sty.TextColor(p.dim), sty.Width(30))
						a.scrubber(&n.scrub, p.fg.Alpha(.16), p.fg, 14, false).Style(sty.Grow(1))
						ui.Text(func() string { return clock(a.ps.dur.Get()) }).Style(sty.FontSize(10), sty.TextColor(p.dim), sty.Width(30), sty.TextAlign(sty.End))
					})
					ui.Row().Style(sty.Height(22), sty.Align(sty.Center)).Children(func() {
						ui.Text(func() string {
							a.ps.lyricsRev.Get()
							cur.Get()
							ls, loaded := a.pl.Lyrics()
							if len(ls) > 0 {
								return islandLine(ls, a.pl.Position(), "♪")
							}
							if loaded {
								return T("No lyrics. Enjoy the music.")
							}
							return T("Loading…")
						}).Style(sty.FontSize(12.5), sty.TextColor(p.fg.Alpha(.8)), sty.SingleLine(true), sty.TextAlign(sty.Center), sty.Grow(1), sty.MinWidth(0))
					})
					a.transport(p.fg, p.dim, a.currentArtPal().accent, 20)
				})
			})
		})
	})
	ui.Watch(a.ps.rev.Get, func(_, _ int) { a.syncWindows() })
}

func (n *musicIsland) cover(tr *music.Track, size float32) {
	box := ui.Box().Style(sty.Width(size), sty.Height(size), sty.Radius(size*.24), sty.Background(white.Alpha(.12)))
	if tr == nil {
		box.Style(sty.Align(sty.Center), sty.Justify(sty.Center)).Children(func() { ui.Icon(iconNote).Style(sty.Width(size*.65), sty.Height(size*.65)) })
		return
	}
	box.Children(func() { n.a.cover(tr.Album.ImageURL, 200, size, size*.24) })
}

func (n *musicIsland) spectrum(color sty.Color, w, h float32) {
	if n.a.lowOverhead() {
		ui.Icon(iconNote).Style(sty.Width(w), sty.Height(h), sty.TextColor(color))
		return
	}
	box := ui.Box().Style(sty.Width(w), sty.Height(h))
	ui.Effect(func() { n.a.ps.playing.Get(); box.Repaint() })
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		lv, live := n.a.pl.Levels()
		n.bars.step(p.Now(), lv, live)
		drawBars(p, r, &n.bars, 5, color, 2)
		if live {
			p.AnimationFrameRate(24)
		}
	})
}

func (n *musicIsland) init() {
	if n.rev == nil {
		n.rev = ui.NewSignal(0)
	}
}
func (n *musicIsland) bump() { n.init(); bump(n.rev) }
