package app

import (
	"runtime"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"mygo-music/internal/lyrics"
	"mygo-music/internal/music"
)

const windowsDock = runtime.GOOS == "windows"
const dockHeight = 72
const dockRadius = 22
const dockGap = 12

const dockSkipPath = `<path d="M4 5.2c0-.9 1-1.4 1.8-.9l10 6.8c.7.4.7 1.4 0 1.8l-10 6.8c-.8.5-1.8 0-1.8-.9zM18 4h2.5v16H18z"/>`

var (
	dockNext = fillIcon(dockSkipPath)
	dockPrev = fillIcon(`<g transform="matrix(-1 0 0 1 24 0)">` + dockSkipPath + `</g>`)
)

// The dock spans the whole window, including the navigation rail.
func dockLayout(w float32) barLayout {
	l := barLayout{slots: map[string]barSlot{}}
	put := func(k string, x, y, width, height float32) { l.slots[k] = barSlot{x, y, width, height, true} }
	pad, transport, info := float32(14), float32(250), float32(164)
	if w >= 1080 {
		l.mode = 2
		pad, transport, info = 24, min(368, w*.30), 188
	} else if w >= 840 {
		l.mode = 1
		pad, transport, info = 19, 292, 176
	}
	// Playback and mode controls anchor opposite ends of the seek row.
	end := pad + transport
	put("play", pad, 8, 52, 30)
	put("next", pad+54, 7, 32, 32)
	put("shuffle", end-68, 7, 32, 32)
	put("repeat", end-32, 7, 32, 32)
	put("prev", pad, 39, 30, 28)
	put("progress", pad+30, 43, transport-30, 20)
	x := end + 18
	put("volume", x, 19, 34, 34)
	if l.mode > 0 {
		put("slider", x+36, 25, 78, 22)
	}
	right := w - pad - info
	put("info", right, 12, info, 48)
	for i, key := range []string{"like", "queue", "lyrics"} {
		put(key, right-36*float32(i+1), 19, 34, 34)
	}
	return l
}

type playbackDock struct {
	frame, page, bar func() sty.Color
	panel            *ui.Memo[sty.Color]
	accent           *ui.AnimatedColor
}

func (a *app) newPlaybackDock() *playbackDock {
	c := ui.Current()
	tint := ui.NewMemo(func() sty.Color {
		if tr := a.ps.track.Get(); tr != nil && tr.Album.ImageURL != "" {
			if art := a.art.watch(sized(tr.Album.ImageURL, 120), false); art != nil && !art.failed && art.tint.A > 0 {
				return art.tint
			}
		}
		return c.Theme().Resolve(a.pal.tint)
	})
	vibrancy := c.Vibrancy()
	glass := ui.NewMemo(func() windowGlass {
		a.glassRev.Get()
		g := a.settings.WindowGlass
		if !vibrancy.Get() || !g.Enabled {
			return windowGlass{Tint: 100}
		}
		return g
	})
	strength := func() float32 { return float32(clampPercent(glass.Get().Tint)) / 100 }
	fade := ui.Animation{Duration: 600 * time.Millisecond, Ease: ui.EaseInOut}
	frame := ui.AnimateColorTo(func() sty.Color {
		if c.Theme().Dark {
			return sty.Hex("#0c0d10").MixOklab(tint.Get(), .14*strength())
		}
		return white.MixOklab(tint.Get(), .12*strength())
	}, fade)
	page := ui.AnimateColorTo(func() sty.Color {
		return c.Theme().Resolve(a.pal.bg).MixOklab(tint.Get(), .05*strength())
	}, fade)
	bg := ui.AnimateColorTo(func() sty.Color {
		if c.Theme().Dark {
			return sty.Hex("#101114").MixOklab(tint.Get(), .26*strength())
		}
		return sty.Hex("#fafafa").MixOklab(tint.Get(), .16*strength())
	}, fade)
	return &playbackDock{
		frame: func() sty.Color { return glassColor(frame.Get(), glass.Get().Frame) },
		page:  func() sty.Color { return glassColor(page.Get(), glass.Get().Page) },
		bar:   func() sty.Color { return glassColor(bg.Get(), glass.Get().Bar) },
		panel: ui.NewMemo(func() sty.Color { return glassColor(bg.Get(), glass.Get().Panel) }),
		accent: ui.AnimateColorTo(func() sty.Color {
			color := c.Theme().Resolve(a.pal.tint).MixOklab(tint.Get(), strength())
			if c.Theme().Dark {
				return color.MixOklab(white, .57)
			}
			return color.MixOklab(sty.Hex("#101114"), .57)
		}, fade),
	}
}

func (a *app) dockOpen() bool             { return a.queueOpen.Get() || a.dockLyrics.Get() }
func (a *app) setDock(lyrics, queue bool) { a.dockLyrics.Set(lyrics); a.queueOpen.Set(queue) }
func (a *app) dockWidth() float32         { return min(384, max(312, a.windowWidth()*.27)) }
func (a *app) dockInset() float32 {
	if a.dockOpen() && a.windowWidth()-a.sideWidth()-a.dockWidth()-2*dockGap >= 520 {
		return a.dockWidth() + 2*dockGap
	}
	return 0
}
func (a *app) pageRailWidth() float32 {
	if windowsDock && !mobileShell {
		return a.sideWidth() + a.dockInset()
	}
	return sidebarWidth
}

func (a *app) dockPanel(d *playbackDock) {
	c := ui.Current()
	height := func() float32 { return max(0, c.Size().Get().Height-topBar()-dockHeight) }
	progress := ui.NewAnimated(b2f(ui.Untrack(a.dockOpen)), ui.Animation{Duration: 320 * time.Millisecond, Ease: ui.EaseOut})
	// Keep the outgoing tab mounted until it has slipped behind the player.
	queue := ui.NewSignal(a.queueOpen.Peek()).OwnedWrite()
	ui.Watch(func() [2]bool { return [2]bool{a.dockOpen(), a.queueOpen.Get()} }, func(next, prev [2]bool) {
		if next[0] {
			queue.Set(next[1])
		}
		if next[0] == prev[0] {
			return
		}
		if next[0] {
			progress.Set(1)
		} else {
			progress.Animate(0, ui.Animation{Duration: 240 * time.Millisecond, Ease: ui.EaseInOut})
		}
	})
	ui.Show(func() bool { return a.dockOpen() || progress.Get() > 0 }, func() {
		// Clip the moving surface at the bar, leaving its controls operable.
		ui.Box().Key("dock-viewport").PassThrough(true).Style(sty.Position(sty.Absolute), sty.Top(topBar), sty.Bottom(dockHeight), sty.Right(0), sty.Width(func() float32 { return a.dockWidth() + 2*dockGap }), sty.Overflow(sty.Clip)).Children(func() {
			ui.Column().Key("playback-panel").Style(sty.Position(sty.Absolute), sty.Top(0), sty.Bottom(0), sty.Right(dockGap), sty.Left(dockGap), sty.Overflow(sty.Clip), sty.Radius(dockRadius, dockRadius, 0, 0), sty.Background(d.panel.Get),
				ui.LivePose(func() sty.Transform { return sty.Transform{Y: height() * (1 - progress.Get())} })).Children(func() {
				ui.Row().Style(sty.Padding(12, 12, 6, 22), sty.Gap(20), sty.Align(sty.Center), sty.NoShrink(true)).Children(func() {
					for i, label := range []string{T("Lyrics"), T("Queue")} {
						selected := func() bool { return queue.Get() == (i == 1) }
						ui.ButtonBase().Label(label).Style(sty.Height(38), sty.Direction(sty.Vertical), sty.Justify(sty.Center), sty.Gap(6)).OnClick(func() { a.setDock(i == 0, i == 1) }).Children(func() {
							ui.Text(label).Style(sty.FontSize(15), sty.FontWeight(600), sty.TextColor(func() sty.Color {
								if selected() {
									return a.pal.text
								}
								return a.pal.muted
							}))
							ui.Box().Style(sty.Width(24), sty.Height(3), sty.Radius(2), sty.Background(d.accent.Get), sty.Invisible(func() bool { return !selected() }))
						})
					}
					ui.Box().Style(sty.Grow(1))
					iconButton(iconX, 17, a.pal.muted, T("Close")).OnClick(func() { a.setDock(false, false) })
				})
				ui.DynamicOn(queue.Get, func(showQueue bool) {
					ui.Column().Style(sty.Grow(1), sty.MinHeight(0), sty.Enter(sty.Opacity(0)), ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 140 * time.Millisecond, Ease: ui.EaseOut}})).Children(func() {
						if showQueue {
							a.queueContents(true)
						} else {
							a.dockLines(d)
						}
					})
				})
			})
			d.dockFlares(progress, height)
		})
	})
}

// Draw the two concave quarter circles at the fixed join, outside the
// translated panel. Shrink them as the panel disappears into the bar.
func (d *playbackDock) dockFlares(progress *ui.Animated, height func() float32) {
	edge := ui.Box().PassThrough(true).Style(sty.Position(sty.Absolute), sty.Left(0), sty.Right(0), sty.Bottom(0), sty.Height(dockGap))
	ui.Effect(func() { progress.Get(); d.panel.Get(); height(); edge.Repaint() })
	edge.Draw(func(p *ui.Painter, r ui.Rect) {
		const k = .55228475
		radius := min(dockGap*progress.Peek(), height()*progress.Peek()-dockRadius)
		if radius <= 0 {
			return
		}
		y := r.Y + r.H
		var path ui.Path
		for _, dir := range []float32{-1, 1} {
			x := r.X + dockGap
			if dir > 0 {
				x = r.X + r.W - dockGap
			}
			path.MoveTo(x, y-radius)
			path.CubeTo(x, y-radius*(1-k), x+dir*radius*(1-k), y, x+dir*radius, y)
			path.LineTo(x, y).Close()
		}
		p.FillPath(&path, d.panel.Peek())
	})
}

func (a *app) dockLines(d *playbackDock) {
	c := ui.Current()
	ui.DynamicOn(a.ps.track.Get, func(tr *music.Track) {
		ui.Dynamic(func() {
			a.ps.lyricsRev.Get()
			lines, loaded := a.pl.Lyrics()
			if tr == nil || len(lines) == 0 {
				label := T("No lyrics. Enjoy the music.")
				if tr == nil {
					label = T("Not Playing")
				} else if !loaded {
					label = T("Loading…")
				}
				ui.Column().Style(sty.Grow(1), sty.Align(sty.Center), sty.Justify(sty.Center), sty.Gap(12)).Children(func() {
					ui.Icon(iconMicVocal).Style(sty.Width(26), sty.Height(26), sty.TextColor(d.accent.Get))
					ui.Text(label).Style(sty.FontSize(14), sty.TextColor(a.pal.muted))
				})
				return
			}
			source := func() []lyrics.Line { return lines }
			cur := a.watchTimedIndex(source, nil)
			state := ui.NewScrollState()
			padding := func() float32 { return max(0, c.Size().Get().Height-topBar()-dockHeight-66) }
			scroll := ui.ScrollView().Key("dock-lines").TrackScroll(state).Style(sty.Grow(1), sty.MinHeight(0), sty.PaddingX(12), sty.PaddingTop(func() float32 { return padding() * .30 }), sty.PaddingBottom(func() float32 { return padding() * .69 }))
			scroll.Mask(ui.Mask{Image: ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
				{At: 0, Color: white.Alpha(0)}, {At: .105, Color: white}, {At: .62, Color: white}, {At: .87, Color: white.Alpha(.58)}, {At: 1, Color: white.Alpha(0)},
			}}})
			a.timedLines(scroll, source, cur.Get, linesStyle{size: 19, weight: 600, lineHeight: 1.38, dock: d, scroll: state}, nil, nil)
		})
	})
}

// Capture the main window during view construction. Layout memos also run
// when navigation changes outside a window event.
func (a *app) pageWidth() float32 {
	if a.windowWidth == nil || !windowsDock || mobileShell {
		return ui.Current().Size().Get().Width - sidebarWidth
	}
	return a.windowWidth() - a.pageRailWidth()
}
