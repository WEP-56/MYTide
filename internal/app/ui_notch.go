package app

import (
	"runtime"
	"strings"
	"time"

	"github.com/egoist/mygo"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mygo-music/internal/lyrics"
	"mygo-music/internal/music"
	"mygo-music/internal/player"
)

// notch is the quick player around the camera housing at the top of the
// screen: black like the housing, it grows out of it as music plays (the
// cover on the left, the music's levels on the right) and opens into the
// player under the pointer. On a display without a notch it hangs from the
// top of the screen all the same.
type notch struct {
	rev *ui.Signal[int]
	a   *app
	win *mygo.Window

	w0, h0     float32 // the housing's size
	barH       float32 // the menu bar's height: what the rest state is as tall as
	real       bool    // the display has one: else the notch hides until wanted
	winW, winH float32
	screenX    float32 // the window's left on the screen
	screenY    float32

	open       bool // the pointer is over it: it shows the player
	hello      bool // it shows itself, turned off, with a way to keep it
	enteredAt  time.Time
	lastInside time.Time
	passing    bool   // clicks pass through to what is under the window
	watched    bool   // the pointer's moves poll
	unwatch    func() // stops them polling, nil while they don't
	active     bool   // the app is active, when they go unseen over the menu bar
	polling    bool   // a poll is due

	bars  barState
	scrub scrubState

	wordsText  string    // what the notch says beside the housing
	wordsSince time.Time // when it began to say it: the slide starts over
}

const (
	notchOpenW  = 468
	notchIdleW  = 330
	notchHelloW = 340
)

func newNotch(a *app) *notch {
	n := &notch{a: a}
	n.measure()
	n.winW, n.winH = notchOpenW+60, 240
	n.place()
	n.win = mygo.NewWindow(mygo.WindowOptions{
		Title:         Tf("%s Mini Player", mygo.App.Name()),
		Panel:         true,
		Hidden:        true,
		Frameless:     true,
		Transparent:   true,
		DisableShadow: true,
		DisableResize: true,
		X:             int(n.screenX),
		Y:             int(n.screenY),
		Width:         int(n.winW),
		Height:        int(n.winH),
		Content:       ui.View(n.view),
	})
	// Escape and the like close a panel: this one stays, until the app quits.
	n.win.OnClose(func(e *mygo.CloseEvent) {
		if !a.quitting {
			e.PreventDefault()
		}
	})
	raiseAboveMenuBar(n.win.NativeHandle())
	n.win.SetIgnoreMouseEvents(true)
	n.passing = true
	if a.settings.Notch {
		n.win.ShowInactive()
		pinToTop(n.win.NativeHandle(), float64(n.winW), float64(n.winH))
	}
	mygo.Screen.OnDisplaysChanged(func() {
		n.measure()
		n.place()
		pinToTop(n.win.NativeHandle(), float64(n.winW), float64(n.winH))
	})
	// The pointer's moves wake the notch: it polls only while one may
	// soon open or close it, and costs nothing at rest.
	n.active = true
	mygo.App.OnDidBecomeActive(func() { n.active = true; n.poll() })
	mygo.App.OnDidResignActive(func() { n.active = false })
	n.watch()
	n.poll()
	return n
}

// watch follows the pointer's moves while the notch shows, turned on or
// greeting. Otherwise it lets them be: each, anywhere on the screen, would
// wake the app for nothing.
func (n *notch) watch() {
	on := n.a.settings.Notch || n.hello
	switch {
	case on && n.unwatch == nil:
		n.unwatch, n.watched = watchPointer(n.poll)
	case !on && n.unwatch != nil:
		n.unwatch()
		n.unwatch, n.watched = nil, false
	}
}

// measure finds the housing of the display with the menu bar.
func (n *notch) measure() {
	defer n.bump()
	n.w0, n.h0, n.real = 200, 32, false
	if w, h, ok := notchSize(); ok {
		n.w0, n.h0, n.real = float32(w), float32(h), true
	} else if h := menuBarHeight(); h > 0 {
		// A notch of its own, as high as the menu bar it hangs over.
		n.h0 = float32(h)
	}
	// The bar it rests as tall as: the menu bar, never the housing, which
	// is deeper than the strip the icons sit in. Where the AppKit answer is
	// not at hand, the display says it: the work area starts under the bar.
	n.barH = n.h0
	switch {
	case menuBarHeight() > 0:
		n.barH = float32(menuBarHeight())
	default:
		if d := mygo.Screen.PrimaryDisplay(); d.Bounds.Height > 0 {
			if top := float32(d.WorkArea.Y - d.Bounds.Y); top > 0 && top < 60 {
				n.barH = top
			}
		}
	}
	if n.win != nil {
		n.bump()
	}
}

// place centers the window at the top of the display with the menu bar,
// where the pointer finds it.
func (n *notch) place() {
	d := mygo.Screen.PrimaryDisplay()
	n.screenX = float32(d.Bounds.X) + (float32(d.Bounds.Width)-n.winW)/2
	n.screenY = float32(d.Bounds.Y)
}

// setEnabled shows the notch player, or hides it for good, as the
// settings say.
func (n *notch) setEnabled(on bool) {
	if n.win == nil {
		return // as in tests
	}
	if on == n.win.IsVisible() {
		n.bump()
		n.watch()
		return
	}
	if on {
		n.win.ShowInactive()
		pinToTop(n.win.NativeHandle(), float64(n.winW), float64(n.winH))
		n.watch()
		n.poll()
		return
	}
	n.open, n.hello = false, false
	n.win.Hide()
	n.watch()
}

// greet shows the notch once, as the first song plays, to a listener who
// never turned it on: it grows out of the housing, or the top of a screen
// without one, with the song and a way to keep it, and goes back in.
func (n *notch) greet() {
	defer n.bump()
	s := &n.a.settings
	if runtime.GOOS != "darwin" || s.Notch || s.NotchGreeted {
		return
	}
	s.NotchGreeted = true
	s.save()
	n.hello = true
	if n.win == nil {
		return // as in tests
	}
	n.win.ShowInactive()
	pinToTop(n.win.NativeHandle(), float64(n.winW), float64(n.winH))
	n.watch()
	n.poll()
	n.byeSoon(7 * time.Second)
}

// byeSoon ends the greeting after d, unless the pointer is on it then.
func (n *notch) byeSoon(d time.Duration) {
	time.AfterFunc(d, func() {
		mygo.RunOnMain(func() {
			switch {
			case !n.hello:
			case n.open || !n.passing:
				n.byeSoon(2 * time.Second)
			default:
				n.bye()
			}
		})
	})
}

// bye ends the greeting: the notch goes back into the housing and, still
// turned off, hides there.
func (n *notch) bye() {
	n.hello = false
	n.bump()
	if n.a.settings.Notch {
		return
	}
	n.open = false
	n.passing = true
	n.win.SetIgnoreMouseEvents(true)
	time.AfterFunc(time.Second, func() {
		mygo.RunOnMain(func() {
			if !n.hello && !n.a.settings.Notch {
				n.win.Hide()
				n.watch()
			}
		})
	})
}

// keep turns the notch player on, from its greeting.
func (n *notch) keep() {
	defer n.bump()
	n.hello = false
	n.a.settings.Notch = true
	n.a.settings.save()
	n.setEnabled(true)
}

// target returns the size the shape goes to.
func (n *notch) target() (w, h float32) {
	tr := n.a.pl.Current()
	s := n.a.settings
	switch {
	case n.open && tr == nil:
		return notchIdleW, n.h0 + 72
	case n.open:
		// Room for the words, where they show here, rather than growing
		// and shrinking as the lyrics come and go.
		if n.a.lyricSurface().notch() {
			return notchOpenW, n.h0 + 178 + 26
		}
		return notchOpenW, n.h0 + 178
	case n.hello && tr != nil:
		return notchHelloW, n.h0 + 58
	case !n.real && !s.NotchVirtual:
		// Over a menu bar without a notch, it would hide the menus and
		// icons there: nothing shows until the pointer asks for it.
		return 0, 0
	case tr != nil && s.Notch && (s.NotchActivity || n.a.lyricSurface().notch()):
		// Wings just wide enough for the cover, the words and the levels,
		// so they hide no more of the menu bar than they must.
		return n.w0 + 2*max(0, n.barH-12) + 20, n.barH
	default:
		return n.w0, n.barH
	}
}

// cursorPoint is where the pointer is on the screen.
var cursorPoint = func() mygo.Point { return mygo.Screen.CursorScreenPoint() }

// poll follows the pointer, which the window cannot always see: it lets
// clicks through where it draws nothing, and opens while over it.
func (n *notch) poll() {
	if !n.a.settings.Notch && !n.hello {
		return
	}
	pt := cursorPoint()
	w, h := n.target()
	x := n.screenX + (n.winW-w)/2
	px, py := float32(pt.X), float32(pt.Y)
	slack := float32(6)
	inside := px >= x-slack && px <= x+w+slack && py >= n.screenY-slack && py <= n.screenY+h+slack
	if !n.real && !n.a.settings.NotchVirtual && !n.open && !n.hello {
		// Without a notch, the pointer pressed against the top edge of
		// the screen, about its middle, opens it.
		cx := n.screenX + n.winW/2
		inside = px >= cx-n.w0/2 && px <= cx+n.w0/2 && py <= n.screenY+1
	}
	now := time.Now()
	changed := false
	if inside {
		if n.lastInside.IsZero() || now.Sub(n.lastInside) > 100*time.Millisecond {
			n.enteredAt = now
		}
		n.lastInside = now
		// A pointer passing by to the menu bar does not open it: one that
		// rests there does. While it greets it stays as it is, the pointer
		// on its button.
		if !n.open && !n.hello && now.Sub(n.enteredAt) >= 300*time.Millisecond {
			n.open, changed = true, true
		}
	} else if n.open && now.Sub(n.lastInside) > 300*time.Millisecond {
		n.open, changed = false, true
	}
	pass := !inside
	if n.win == nil {
		n.passing = pass
		return // as in tests
	}
	if pass != n.passing {
		n.passing = pass
		n.win.SetIgnoreMouseEvents(pass)
	}
	if changed {
		n.bump()
	}
	n.pollAgain(inside)
}

// pollAgain polls again soon while the pointer is over the notch or it is
// open, for the times it rests and leaves; and, more slowly, while the app
// is active, when the pointer's moves outside its windows go unseen, or
// when they are never seen. Otherwise the next move polls.
func (n *notch) pollAgain(inside bool) {
	var d time.Duration
	switch {
	case inside || n.open:
		d = 33 * time.Millisecond
	case n.active || !n.watched:
		d = 100 * time.Millisecond
	}
	if d == 0 || n.polling {
		return
	}
	n.polling = true
	time.AfterFunc(d, func() {
		mygo.RunOnMain(func() {
			n.polling = false
			n.poll()
		})
	})
}

// shape returns the outline of the housing grown to w×h: straight sides
// that flare into the top edge, and a rounded foot.
func shape(cx, w, h, flare, foot float32) *ui.Path {
	const k = 0.5523 // a quarter circle's control points
	l, r := cx-w/2, cx+w/2
	p := &ui.Path{}
	p.MoveTo(l-flare, 0)
	p.CubeTo(l-flare+flare*k, 0, l, flare-flare*k, l, flare)
	p.LineTo(l, h-foot)
	p.CubeTo(l, h-foot+foot*k, l+foot-foot*k, h, l+foot, h)
	p.LineTo(r-foot, h)
	p.CubeTo(r-foot+foot*k, h, r, h-foot+foot*k, r, h-foot)
	p.LineTo(r, flare)
	p.CubeTo(r, flare-flare*k, r+flare-flare*k, 0, r+flare, 0)
	p.Close()
	return p
}

func (n *notch) view() {
	c := ui.Current()
	n.init()
	a := n.a
	c.SetThemes(appThemes())
	c.Root().Style(sty.Background(sty.Transparent))
	a.watchPlaybackClock()

	type notchTarget struct {
		w, h  float32
		open  bool
		hello bool
	}
	targetMemo := ui.NewMemo(func() notchTarget {
		n.rev.Get()
		a.ps.track.Get()
		a.settingsRev.Get()
		tw, th := n.target()
		return notchTarget{tw, th, n.open, n.hello}
	})
	initT := targetMemo.Peek()
	springFor := func(open bool) ui.Animation {
		if a.lowOverhead() {
			return ui.Animation{Duration: time.Millisecond}
		}
		b := 0.28
		if !open {
			b = 0.12
		}
		return ui.Animation{Spring: ui.SpringOptions{Duration: 520 * time.Millisecond, Bounce: b}}
	}
	wAnim := ui.NewAnimated(initT.w, springFor(initT.open))
	hAnim := ui.NewAnimated(initT.h, springFor(initT.open))
	openAnim := ui.NewAnimated(b2f(initT.open), springFor(initT.open))
	helloAnim := ui.NewAnimated(b2f(initT.hello), springFor(initT.open))

	ui.Watch(targetMemo.Get, func(t, _ notchTarget) {
		sp := springFor(t.open)
		wAnim.Animate(t.w, sp)
		hAnim.Animate(t.h, sp)
		openAnim.Animate(b2f(t.open), sp)
		helloAnim.Animate(b2f(t.hello), sp)
	})

	wFn := func() float32 { return max(0, wAnim.Get()) }
	hFn := func() float32 { return max(0, hAnim.Get()) }
	footFn := func() float32 { return 10 + 18*openAnim.Get() }
	cx := n.winW / 2

	stage := ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill))
	ui.Effect(func() {
		wAnim.Get()
		hAnim.Get()
		openAnim.Get()
		stage.Repaint()
	})
	stage.Draw(func(p *ui.Painter, r ui.Rect) {
		w := max(0, wAnim.Peek())
		h := max(0, hAnim.Peek())
		if w < 1 || h < 1 {
			return
		}
		open := openAnim.Peek()
		foot := 10 + 18*open
		flare := 6 + 8*open
		path := shape(r.X+cx, w, h, flare, foot)
		if open > 0.05 {
			p.Shadow(ui.Rect{X: r.X + cx - w/2, Y: r.Y + h - 40, W: w, H: 40}, foot, 0, 14, 30, -6, sty.RGBA(0, 0, 0, 0.45*open))
		}
		p.FillPath(path, sty.RGB(0, 0, 0))
	})

	stage.Children(func() {
		body := ui.Box().Style(
			sty.Position(sty.Absolute),
			sty.Top(0),
			sty.Left(func() sty.Length { return sty.Length(cx - wFn()/2) }),
			sty.Width(func() sty.Length { return sty.Length(wFn()) }),
			sty.Height(func() sty.Length { return sty.Length(hFn()) }),
			sty.Overflow(sty.Clip),
			sty.TextColor(white),
			sty.Dynamic(func() sty.Attr {
				f := footFn()
				return sty.Radius(0, 0, f, f)
			}),
		)
		body.Children(func() {
			ui.DynamicOn(func() *music.Track { return a.ps.track.Get() }, func(tr *music.Track) {
				if tr == nil {
					n.idle(openAnim, wFn)
					return
				}
				ui.Show(func() bool {
					a.settingsRev.Get()
					show := (a.settings.Notch && (a.settings.NotchActivity || a.lyricSurface().notch())) || helloAnim.Get() > 0.02
					return show && (1-openAnim.Get()) >= 0.02
				}, func() {
					n.compact(tr, openAnim)
				})
				ui.Show(func() bool {
					return helloAnim.Get()*(1-openAnim.Get()) >= 0.02
				}, func() {
					n.helloRow(helloAnim, openAnim, wFn)
				})
				ui.Show(func() bool {
					return openAnim.Get() > 0.02
				}, func() {
					n.expanded(tr, openAnim, wFn)
				})
			})
		})
	})

	ui.Watch(func() int { return a.ps.rev.Get() }, func(_, _ int) {
		a.syncWindows()
	})
}

// compact shows the cover on the housing's left and the levels on its right.
func (n *notch) compact(tr *music.Track, openAnim *ui.Animated) {
	a := n.a
	s := max(12, n.barH-8)
	ui.Row().Style(
		sty.Position(sty.Absolute), sty.Top(0), sty.Left(0), sty.Right(0),
		sty.Height(n.barH), sty.Padding(0, 7, 0, 7), sty.Align(sty.Center),
		ui.LiveOpacity(func() float32 { return 1 - openAnim.Get() }),
	).Children(func() {
		a.cover(tr.Album.ImageURL, 96, s, s*0.28)
		n.words(tr)
		n.levels(tr, 16, s*0.7, 4)
	})
}

// compactWords is what the notch says beside the housing while a song plays:
// the line being sung once it is sung, and until then the song, its singers
// and who wrote it, as a player bar would say them. A credit line, as 作词,
// is never taken for a line to sing.
func (a *app) compactWords(tr *music.Track) string {
	if a.lyricSurface().notch() {
		if l, ok := a.currentLyric(); ok {
			if text := strings.TrimSpace(l.Text); text != "" && !lyrics.IsCredit(text) {
				return text
			}
		}
	}
	parts := make([]string, 0, 4)
	if name := strings.TrimSpace(tr.Name); name != "" {
		parts = append(parts, name)
	}
	if names := strings.TrimSpace(tr.ArtistNames()); names != "" {
		parts = append(parts, names)
	}
	// Who wrote it, from the credits the lyrics carry, the first two.
	credited := 0
	if lines, ok := a.pl.Lyrics(); ok {
		for _, l := range lines {
			credit := strings.TrimSpace(l.Text)
			if credit == "" || !lyrics.IsCredit(credit) {
				continue
			}
			parts = append(parts, credit)
			if credited++; credited == 2 {
				break
			}
		}
	}
	return strings.Join(parts, " · ")
}

// words draws compactWords in the room between the cover and the levels:
// centred while they fit, and from the left once they do not, where they
// then slide to their end. A new song and every new line fade in slowly
// enough not to pull the eye, and nothing else moves.
func (n *notch) words(tr *music.Track) {
	c := ui.Current()
	a := n.a
	const size, speed, fade, hold float32 = 12.5, 26, .5, .9
	cur := a.watchTimedIndex(func() []lyrics.Line { a.ps.lyricsRev.Get(); ls, _ := a.pl.Lyrics(); return ls }, nil)
	text := ui.NewMemo(func() string { cur.Get(); a.settingsRev.Get(); a.ps.lyricsRev.Get(); return a.compactWords(tr) })
	box := ui.Box().Style(sty.Grow(1), sty.MinWidth(0), sty.Height(size*1.45), sty.Margin(0, 8), sty.Overflow(sty.Clip))
	box.Children(func() {
		ui.Dynamic(func() {
			a.settingsRev.Get()
			value := text.Get()
			if a.lowOverhead() {
				ui.Text(value).Style(sty.FontSize(size), sty.FontWeight(500), sty.SingleLine(true), sty.TextColor(white.Alpha(.86)))
				return
			}
			n.wordsText, n.wordsSince = value, c.Now()
			elapsed := ui.NewSignal(float32(0)).OwnedWrite()
			wide := ui.ShapeText(value, sty.Of(sty.FontSize(size), sty.FontWeight(500)), 0).Width
			ui.Watch(func() float32 { return box.Bounds().W }, func(room, _ float32) {
				if room <= 0 {
					return
				}
				start := n.wordsSince
				loop := ui.OnFrame(func(f ui.Frame) bool {
					at := float32(f.Now.Sub(start).Seconds())
					elapsed.Set(at)
					stop := fade
					if wide > room {
						stop = fade + hold + (wide-room+6)/speed
					}
					return at < stop
				})
				ui.OnCleanup(loop.Stop)
			})
			ui.Text(value).Style(sty.FontSize(size), sty.FontWeight(500), sty.SingleLine(true), sty.TextColor(white.Alpha(.86)),
				sty.Width(func() float32 { return max(box.Bounds().W, wide+2) }), sty.TextAlign(sty.Center),
				ui.LiveOpacity(func() float32 { k := min(1, elapsed.Get()/fade); return 1 - (1-k)*(1-k)*(1-k) }),
				ui.LivePose(func() sty.Transform {
					room := box.Bounds().W
					off := float32(0)
					if room > 0 && wide > room {
						off = -min(max(0, (elapsed.Get()-fade-hold)*speed), wide-room+6)
					}
					return sty.Transform{X: off, Y: 1}
				}))
		})
	})
}

// levels draws the music's levels in the cover's color.
func (n *notch) levels(tr *music.Track, w, h float32, count int) {
	ui.DynamicOn(func() bool {
		n.a.settingsRev.Get()
		return n.a.lowOverhead()
	}, func(low bool) {
		if low {
			ui.Icon(iconNote).Style(sty.Width(w), sty.Height(h), sty.TextColor(white.Alpha(.7)))
			return
		}
		n.spectrum(tr, w, h, count)
	})
}

func (n *notch) spectrum(tr *music.Track, w, h float32, count int) {
	a := n.a
	box := ui.Box().Style(sty.Width(w), sty.Height(h))
	ui.Effect(func() {
		a.art.watch(sized(tr.Album.ImageURL, 96), false)
		a.ps.playing.Get()
		box.Repaint()
	})
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		color := sty.RGB(255, 255, 255)
		if art := a.art.get(sized(tr.Album.ImageURL, 96), false); art != nil && !art.failed {
			color = art.tint.Mix(white, 0.35)
		}
		lv, live := a.pl.Levels()
		n.bars.step(p.Now(), lv, live)
		drawBars(p, r, &n.bars, count, color, 2.5)
		if live || n.bars.group(0, player.Bands) > 0.01 {
			p.AnimationFrameRate(24)
		}
	})
}

func (n *notch) expanded(tr *music.Track, openAnim *ui.Animated, wFn func() float32) {
	a := n.a
	col := ui.Column().Style(
		sty.Position(sty.Absolute),
		sty.Top(n.h0+6),
		sty.Left(func() sty.Length { return sty.Length((wFn() - notchOpenW) / 2) }),
		sty.Width(notchOpenW),
		sty.Padding(8, 22, 16, 22),
		sty.Gap(12),
		ui.LiveOpacity(func() float32 { return max(0, openAnim.Get()*1.4-0.4) }),
		ui.LivePose(func() sty.Transform { return sty.Transform{Y: (1 - openAnim.Get()) * -10} }),
	)
	col.Children(func() {
		ui.Row().Style(sty.Gap(14), sty.Align(sty.Center)).Children(func() {
			hovered := ui.NewSignal(false)
			lift := ui.AnimateTo(func() float32 {
				if hovered.Get() {
					return 1.05
				}
				return 1
			}, ui.Snappy)
			cov := ui.ButtonBase().Key("cover").Style(
				sty.Width(60), sty.Height(60), sty.Radius(12),
				ui.LivePose(ui.AnimatedPose{Scale: lift}),
			).FocusRing(false).Label(T("Open Now Playing")).OnHover(func(in bool) { hovered.Set(in) })
			cov.Children(func() {
				a.cover(tr.Album.ImageURL, 200, 60, 12)
			})
			cov.OnClick(func() {
				a.nowPlaying.Set(true)
				a.showMain()
			})
			ui.Column().Style(sty.Grow(1), sty.MinWidth(0), sty.Gap(4)).Children(func() {
				ui.Text(tr.Name).Style(sty.FontSize(15), sty.FontWeight(700), sty.SingleLine(true))
				ui.Show(a.ps.loading.Get, func() {
					ui.Text(T("Buffering…")).Style(sty.FontSize(12.5), sty.TextColor(white.Alpha(0.55)), sty.SingleLine(true))
				}, func() {
					a.artistLinks(tr, white.Alpha(0.55), white).Style(sty.FontSize(12.5), sty.SingleLine(true))
				})
			})
			a.likeButton(tr, 17, white.Alpha(0.6)).Key("notch-like")
			n.levels(tr, 26, 22, 5)
		})
		ui.Row().Style(sty.Gap(10), sty.Align(sty.Center)).Children(func() {
			ui.Text(func() string { return clock(a.ps.pos.Get()) }).Style(sty.FontSize(10.5), sty.FontFeatures("tnum"), sty.TextColor(white.Alpha(0.5)), sty.Width(30))
			a.scrubber(&n.scrub, white.Alpha(0.18), white.Alpha(0.9), 14, false).Key("notch-scrub").Style(sty.Grow(1))
			ui.Text(func() string { return "-" + clock(a.ps.dur.Get()-a.ps.pos.Get()) }).Style(sty.FontSize(10.5), sty.FontFeatures("tnum"), sty.TextColor(white.Alpha(0.5)), sty.Width(34), sty.TextAlign(sty.End))
		})
		ui.Show(func() bool { a.settingsRev.Get(); return a.lyricSurface().notch() }, func() {
			lines := func() []lyrics.Line { a.ps.lyricsRev.Get(); ls, _ := a.pl.Lyrics(); return ls }
			cur := a.watchTimedIndex(lines, nil)
			ui.Text(func() string {
				ls := lines()
				i := cur.Get()
				if i >= 0 && i < len(ls) {
					return ls[i].Text
				}
				return ""
			}).Style(sty.FontSize(13), sty.TextColor(white.Alpha(.86)), sty.SingleLine(true))
		})
		ui.Box().Style(sty.Margin(-6, 0, 0, 0)).Children(func() {
			a.transport(white, white.Alpha(0.4), a.pal.accent, 20)
		})
	})
}

// helloRow says, under the housing, what the notch is, while it greets.
func (n *notch) helloRow(helloAnim, openAnim *ui.Animated, wFn func() float32) {
	a := n.a
	shownFn := func() float32 { return helloAnim.Get() * (1 - openAnim.Get()) }
	row := ui.Row().Style(
		sty.Position(sty.Absolute),
		sty.Top(n.h0+2),
		sty.Left(func() sty.Length { return sty.Length((wFn() - notchHelloW) / 2) }),
		sty.Width(notchHelloW),
		sty.Padding(6, 14, 14, 20),
		sty.Gap(12),
		sty.Align(sty.Center),
		ui.LiveOpacity(func() float32 { return max(0, shownFn()*1.4-0.4) }),
		ui.LivePose(func() sty.Transform { return sty.Transform{Y: (1 - shownFn()) * -8} }),
	)
	row.Children(func() {
		title, hint := T("Control playback from the notch"), T("Rest the pointer here to pause or skip")
		if !n.real {
			title, hint = T("Control playback from the top of the screen"), T("Move the pointer to the top center to pause or skip")
		}
		ui.Column().Style(sty.Grow(1), sty.MinWidth(0), sty.Gap(2)).Children(func() {
			ui.Text(title).Style(sty.FontSize(13.5), sty.FontWeight(700), sty.SingleLine(true))
			ui.Text(hint).Style(sty.FontSize(11.5), sty.TextColor(white.Alpha(0.55)), sty.SingleLine(true))
		})
		b := ui.ButtonBase().Key("keep").Style(sty.Padding(6, 14), sty.Radius(999), sty.Background(a.pal.accent)).FocusRing(false).Label(T("Turn On the Notch Player"))
		b.Children(func() { ui.Text(T("Turn On")).Style(sty.FontSize(12.5), sty.FontWeight(600)) })
		b.OnClick(func() {
			n.keep()
		})
	})
}

// idle is the notch with nothing to play: it opens on a way to the app.
func (n *notch) idle(openAnim *ui.Animated, wFn func() float32) {
	a := n.a
	ui.Show(func() bool { return openAnim.Get() >= 0.02 }, func() {
		ui.Row().Style(
			sty.Position(sty.Absolute),
			sty.Top(n.h0+4),
			sty.Left(func() sty.Length { return sty.Length((wFn() - notchIdleW) / 2) }),
			sty.Width(notchIdleW),
			sty.Padding(10, 20, 14, 20),
			sty.Gap(12),
			sty.Align(sty.Center),
			ui.LiveOpacity(func() float32 { return max(0, openAnim.Get()*1.4-0.4) }),
		).Children(func() {
			ui.Box().Style(sty.Width(36), sty.Height(36), sty.Radius(10), sty.Background(a.pal.accent), sty.Align(sty.Center), sty.Justify(sty.Center)).Children(func() {
				ui.Icon(iconNote).Style(sty.Width(18), sty.Height(18), sty.TextColor(white))
			})
			ui.Column().Style(sty.Grow(1), sty.Gap(2)).Children(func() {
				ui.Text(mygo.App.Name()).Style(sty.FontSize(14), sty.FontWeight(700))
				ui.Text(T("Not Playing")).Style(sty.FontSize(12), sty.TextColor(white.Alpha(0.5)))
			})
			b := ui.ButtonBase().Key("open").Style(sty.Padding(6, 14), sty.Radius(999), sty.Background(white.Alpha(0.14))).FocusRing(false)
			b.Children(func() { ui.Text(T("Open")).Style(sty.FontSize(12.5), sty.FontWeight(600)) })
			b.OnClick(func() {
				a.showMain()
			})
		})
	})
}

// syncWindows redraws both windows when what plays changed in one of
// them, so the other shows it too.
func (a *app) syncWindows() {
	pl := a.pl
	var id string
	if tr := pl.Current(); tr != nil {
		id = tr.Source + "\x00" + tr.ID
	}
	sig := playerSig{id, pl.Playing(), pl.Loading(), pl.Shuffle(), pl.Repeat(), a.volume.Get(), a.nowPlaying.Get(), pl.Err()}
	if sig != a.sig {
		a.sig = sig
		a.redraw()
		if sig.playing && !sig.loading && a.notch != nil {
			a.notch.greet()
		}
	}
}

type playerSig struct {
	track      string
	playing    bool
	loading    bool
	shuffle    bool
	repeat     player.RepeatMode
	volume     float64
	nowPlaying bool
	err        string
}

func (n *notch) init() {
	if n.rev == nil {
		n.rev = ui.NewSignal(0)
	}
}

func (n *notch) bump() {
	n.init()
	bump(n.rev)
}
