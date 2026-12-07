package app

import (
	"math"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"mygo-music/internal/lyrics"
	"mygo-music/internal/music"
)

// musicIsland is independent of the Mac's camera housing. Its window stays
// fixed during morphs; only the painted outline and its input region change.
type musicIsland struct {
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
	setIslandWindowShape(n.win.NativeHandle(), initial, a.settings.Island.Attached, islandWindowScale(n.win.NativeHandle()))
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
	n.canvasW = float32(min(560, max(240, d.Bounds.Width)))
	n.x, n.y = d.Bounds.X+(d.Bounds.Width-int(n.canvasW))/2, d.Bounds.Y+s.Top-8
	if s.Attached {
		n.y = d.Bounds.Y
	}
	n.open = false
	n.entered, n.left, n.lastFullscreen = time.Time{}, time.Time{}, time.Time{}
	n.bridge = ui.Rect{}
	if n.win != nil {
		n.win.SetIgnoreMouseEvents(s.ClickThrough)
		n.win.SetBounds(mygo.Rectangle{X: n.x, Y: n.y, Width: int(n.canvasW), Height: 250})
		if n.visual.W > 0 {
			setIslandWindowShape(n.win.NativeHandle(), n.visual, s.Attached, islandWindowScale(n.win.NativeHandle()))
		}
		n.win.Invalidate()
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
		x, y := float32(pt.X-n.x), float32(pt.Y-n.y)
		before := n.open
		n.hover(now, islandContains(n.visual, x, y, s.Attached), islandContains(n.bridge, x, y, s.Attached), islandDragging(n.win.NativeHandle()))
		if before != n.open {
			n.win.Invalidate()
		}
	} else {
		if n.win.IsVisible() {
			n.win.Hide()
		}
		n.open = false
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

func (n *musicIsland) colors(themeDark bool) (bg, fg, dim ui.Color) {
	s := n.a.settings.Island
	dark := s.Theme == "dark" || s.Theme == "cover" || (s.Theme != "light" && themeDark)
	if !dark {
		return ui.RGB(245, 245, 247), ui.RGB(25, 25, 29), ui.RGBA(25, 25, 29, .58)
	}
	bg = ui.RGB(20, 20, 23)
	if s.Attached {
		bg = ui.RGB(0, 0, 0)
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

func (n *musicIsland) view(c *ui.Context) {
	a, s := n.a, n.a.settings.Island.normalized()
	a.lowOverheadFrame(c)
	c.Root().Background(ui.Transparent)
	tr := a.pl.Current()
	title := n.title(tr)
	titleW, _ := c.MeasureText(0, ui.Span{Text: title, Size: 12, Weight: 600})
	compactW := float32(44) + titleW
	if title != "" {
		compactW += 12
	}
	if tr != nil && s.Visualizer {
		compactW += 32
	}
	compactW = max(96, min(n.canvasW-48, compactW))
	wantW, wantH := compactW, float32(32)
	expandedW := min(float32(s.Width), n.canvasW-32)
	if n.open {
		wantW, wantH = expandedW, 188
		if tr == nil {
			wantH = 84
		}
	}
	stage := ui.Box(c).Fill()
	// Wacisland's default spring: k=290, damping ratio=1-0.34.
	motion := ui.Animation{Spring: ui.SpringOptions{Mass: 1, Stiffness: 290, Damping: 2 * .66 * math.Sqrt(290)}}
	if a.lowOverhead() {
		motion = ui.Animation{Duration: time.Millisecond}
	}
	w := max(1, stage.AnimateTo("width", wantW, motion))
	h := max(1, stage.AnimateTo("height", wantH, motion))
	open := stage.AnimateTo("open", b2f(n.open), motion)
	r := ui.Rect{X: (n.canvasW - w) / 2, Y: 8, W: w, H: h}
	if s.Attached {
		r.Y = 0
	}
	scale := float64(1)
	if n.win != nil {
		scale = islandWindowScale(n.win.NativeHandle())
	}
	if r != n.visual || scale != n.clipScale || s.Attached != n.clipAttached {
		n.visual = r
		n.clipScale, n.clipAttached = scale, s.Attached
		if n.win != nil {
			setIslandWindowShape(n.win.NativeHandle(), r, s.Attached, scale)
		}
	}
	bg, fg, dim := n.colors(paletteFor(c.Theme()).dark)
	stage.Draw(func(p *ui.Painter, _ ui.Rect) {
		if s.Attached {
			p.FillPath(shape(r.X+r.W/2, r.W, r.H, 12, min(h/2, 24)), bg)
		} else {
			p.Fill(r, bg, min(h/2, 24))
		}
	})
	upperRadius := min(h/2, float32(24))
	if s.Attached {
		upperRadius = 0
	}
	ui.Box(c).Absolute().Left(r.X).Top(r.Y).Size(w, h).Radius(upperRadius, upperRadius, min(h/2, 24), min(h/2, 24)).Clip().TextColor(fg).Children(func() {
		if open < .98 {
			b := ui.ButtonBase(c.Key("island-expand")).Fill().Radius(16).FocusRing(false).Label(T("Expand Music Island"))
			b.Opacity(max(0, 1-open*2)).Children(func() {
				ui.Row(c).Fill().PaddingX(6).Gap(8).AlignItems(ui.Center).Children(func() {
					n.cover(c, tr, 20)
					if title != "" {
						ui.Text(c, title).FontSize(12).FontWeight(600).SingleLine().Grow(1).MinWidth(0)
					} else {
						ui.Spacer(c)
					}
					if tr != nil && s.Visualizer {
						n.spectrum(c, fg, 24, 16)
					}
				})
			})
			if b.Clicked() && !s.ClickThrough {
				n.bridge, n.open = n.visual, true
			}
		}
		if open > .02 {
			ui.Column(c).Absolute().Left((w - expandedW) / 2).Top(0).Width(expandedW).Padding(16).Gap(8).Opacity(max(0, min(1, (open-.15)/.65))).Children(func() {
				if tr == nil {
					ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
						ui.Column(c).Grow(1).Gap(3).Children(func() {
							ui.Text(c, "MYTide").FontSize(15).FontWeight(700)
							ui.Text(c, T("Not Playing")).FontSize(12).TextColor(dim)
						})
						if iconButton(c.Key("island-home"), iconNote, 20, fg, T("Open")).Clicked() {
							a.showMain()
						}
					})
					return
				}
				ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
					b := ui.ButtonBase(c.Key("island-cover")).Size(48, 48).Radius(12).FocusRing(false).Label(T("Open Now Playing"))
					b.Children(func() { n.cover(c, tr, 48) })
					if b.Clicked() {
						a.nowPlaying = true
						a.showMain()
						a.redraw()
					}
					ui.Column(c).Grow(1).MinWidth(0).Gap(4).Children(func() {
						ui.Text(c, tr.Name).FontSize(14).FontWeight(700).SingleLine()
						text := tr.ArtistNames()
						if a.pl.Loading() {
							text = T("Buffering…")
						}
						ui.Text(c, text).FontSize(12).TextColor(dim).SingleLine()
					})
					a.likeButton(c.Key("island-like"), tr, 16, dim)
					if s.Visualizer {
						n.spectrum(c, a.currentArtPal().accent, 22, 20)
					}
				})
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Text(c, clock(a.pl.Position())).FontSize(10).TextColor(dim).Width(30)
					a.scrubber(c.Key("island-seek"), &n.scrub, fg.Alpha(.16), fg, 14, false).Grow(1)
					ui.Text(c, clock(a.pl.Duration())).FontSize(10).TextColor(dim).Width(30).TextAlign(ui.End)
				})
				lines, loaded := a.pl.Lyrics()
				line := T("Loading…")
				if loaded {
					line = T("No lyrics. Enjoy the music.")
				}
				if len(lines) > 0 {
					line = islandLine(lines, a.pl.Position(), "♪")
				}
				ui.Row(c).Height(22).AlignItems(ui.Center).Children(func() {
					ui.Text(c, line).FontSize(12.5).TextColor(fg.Alpha(.8)).SingleLine().TextAlign(ui.Center).Grow(1).MinWidth(0)
				})
				a.transport(c, fg, dim, a.currentArtPal().accent, 20)
			})
		}
	})
	if a.pl.Playing() {
		c.After(100 * time.Millisecond)
	}
	a.syncWindows()
}

func (n *musicIsland) cover(c *ui.Context, tr *music.Track, size float32) {
	box := ui.Box(c).Size(size, size).Radius(size * .24).Background(white.Alpha(.12))
	if tr == nil {
		box.Center().Children(func() { ui.Icon(c, iconNote).Size(size*.65, size*.65) })
		return
	}
	art := n.a.art.get(sized(tr.Album.ImageURL, 200), false)
	in := artIn(box, bitmap(art))
	box.Children(func() { artImage(c, bitmap(art), size*.24, in) })
}

func (n *musicIsland) spectrum(c *ui.Context, color ui.Color, w, h float32) {
	if n.a.lowOverhead() {
		ui.Icon(c, iconNote).Size(w, h).TextColor(color)
		return
	}
	ui.Box(c).Size(w, h).Draw(func(p *ui.Painter, r ui.Rect) {
		lv, live := n.a.pl.Levels()
		n.bars.step(p.Now(), lv, live)
		drawBars(p, r, &n.bars, 5, color, 2)
		if live {
			p.AnimationFrame()
		}
	})
}
