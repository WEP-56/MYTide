package app

import (
	"time"

	"github.com/egoist/mygo/ui"

	"mygo-music/internal/i18n"
	"mygo-music/internal/player"
)

// scrubState is a progress bar's own: the value dragged, while it is, and
// the levels of the music its wave follows.
type scrubState struct {
	v float64
	// held is set while the pointer pressed on the bar is down, wherever
	// it has gone since: Pressed is false off the bar, which is thin.
	held       bool
	active     bool // dragged since the last frame, to seek once let go
	scope      progressScope
	path       ui.Path // reuse the curve's command storage between paints
	lastPos    float64
	nextSample time.Time
}

func secs(s float64) time.Duration { return time.Duration(s * float64(time.Second)) }

// scrubber shows how far the track is, and seeks where it is dragged or
// clicked. Only the played side of a reactive track moves.
func (a *app) scrubber(c *ui.Context, st *scrubState, track, fill ui.Color, height float32, reactive bool) ui.Element {
	return a.scrubberTrack(c, st, track, fill, height, reactive, 4)
}

// The stage uses a finer line without shrinking the seek target.
func (a *app) scrubberTrack(c *ui.Context, st *scrubState, track, fill ui.Color, height float32, reactive bool, lineWidth float32) ui.Element {
	pl := a.pl
	dur := pl.Duration().Seconds()
	if !st.active && !st.held {
		st.v = pl.Position().Seconds()
	}
	s := ui.SliderBase(c, &st.v, 0, max(dur, 1)).Height(height).FocusRing(false).Label(T("Progress")).Cursor(ui.CursorPointer)
	// The press and its release come to the bar wherever the pointer is,
	// and go on to the slider, which follows the pointer.
	s.HandleInput(func(ev ui.InputEvent) bool {
		switch ev.Kind {
		case ui.InputPointerDown:
			st.held = ev.Button == 0
		case ui.InputPointerUp:
			st.held = false
		}
		return false
	})
	pressed := st.held
	switch {
	case pressed:
		st.active = true
	case st.active:
		// Let go: there, but not right at the end, which would end the
		// song as it begins to play.
		st.active = false
		pl.Seek(secs(min(st.v, max(0, dur-1))))
	case s.Changed():
		pl.Seek(secs(min(st.v, max(0, dur-1))))
	}
	hot := s.Hovered() || pressed
	thick := lineWidth
	if hot {
		thick = lineWidth + 2
	}
	thick = s.AnimateTo("thick", thick, ui.Snappy)
	knob := float32(0)
	if hot {
		knob = 1
	}
	knob = s.AnimateTo("knob", knob, ui.Snappy)
	wave := reactive && a.settings.ProgressWave && !a.lowOverhead() && !c.Preferences().ReduceMotion
	s.Draw(func(p *ui.Painter, r ui.Rect) {
		at := st.v
		if !st.active {
			at = pl.Position().Seconds()
		}
		frac := float32(0)
		if dur > 0 {
			frac = float32(min(1, max(0, at/dur)))
		}
		y := r.Y + (r.H-thick)/2
		head, cy := r.X+r.W*frac, r.Y+r.H/2
		if head < r.X+r.W {
			p.Fill(ui.Rect{X: head, Y: y, W: r.X + r.W - head, H: thick}, track, thick/2)
		}
		now := p.Now()
		sampling := wave && dur > 0 && pl.Playing() && pl.Ready() && !pl.Loading() && !st.active
		// Only smooth samples after aligning their phase (see progressScope).
		if !sampling {
			st.scope = progressScope{}
			st.nextSample = time.Time{}
		} else if !now.Before(st.nextSample) {
			trace, live := pl.CurrentWaveform()
			if at < st.lastPos || at-st.lastPos > .35 || !live {
				st.scope = progressScope{}
			}
			if live {
				st.scope.update(trace, now)
			}
			st.lastPos = at
			interval := time.Second / 30
			if !live {
				interval = 250 * time.Millisecond
			}
			st.nextSample = now.Add(interval)
		}
		played := head - r.X
		peak := st.scope.peak
		if wave && played > 0 {
			drawProgressCurve(p, &st.path, r.X, cy, played, r.H, thick, fill, &st.scope)
		} else if played > 0 {
			p.Fill(ui.Rect{X: r.X, Y: y, W: played, H: thick}, fill, thick/2)
		}
		if wave || mobileShell {
			base := max(5, thick+2)
			if mobileShell {
				base = 10
			}
			hh := min(r.H-2, base+4*peak)
			p.Fill(ui.Rect{X: head - 1.5, Y: cy - hh/2, W: 3, H: hh}, fill.Mix(white, .16*peak).Alpha(1-clamp01(knob)), 1.5)
		}
		if knob > 0.01 {
			k := 12 * knob
			p.Shadow(ui.Rect{X: head - k/2, Y: r.Y + (r.H-k)/2, W: k, H: k}, k/2, 0, 1, 3, 0, ui.RGBA(0, 0, 0, 0.3))
			p.Fill(ui.Rect{X: head - k/2, Y: r.Y + (r.H-k)/2, W: k, H: k}, fill, k/2)
		}
		switch {
		case sampling:
			p.After(max(time.Millisecond, st.nextSample.Sub(now)))
		case a.lowOverhead() && pl.Playing() && !st.active && dur > 0:
			p.After(250 * time.Millisecond)
		case pl.Playing() && !st.active && dur > 0:
			// Again when the fill has moved a pixel of the screen, which
			// takes a good part of a second, rather than every frame.
			perPixel := dur / float64(r.W*p.Scale())
			p.After(max(16*time.Millisecond, secs(perPixel)))
		}
	})
	return s
}

// Midpoint quadratics share their tangent at each join. Endpoint control
// points hold the exact start and playhead positions; no curve can overshoot
// the samples' vertical bounds. Round caps also work for a flat silent trace.
func progressCurve(path *ui.Path, points [][2]float32) {
	path.Reset().Cap(ui.RoundCap).Join(ui.RoundJoin)
	if len(points) == 0 {
		return
	}
	path.MoveTo(points[0][0], points[0][1])
	for i := 0; i+1 < len(points); i++ {
		a, b := points[i], points[i+1]
		path.QuadTo(a[0], a[1], (a[0]+b[0])/2, (a[1]+b[1])/2)
	}
	last := points[len(points)-1]
	path.QuadTo(last[0], last[1], last[0], last[1])
}

func drawProgressCurve(p *ui.Painter, path *ui.Path, x, cy, played, height, thick float32, fill ui.Color, scope *progressScope) {
	// Use the same path at silence and at onset instead of swapping between
	// a rectangle and a fine stroke at an arbitrary signal threshold.
	activity := clamp01(scope.peak / .16)
	activity = activity * activity * (3 - 2*activity)
	stroke := lerp(thick, min(thick, 1.8), activity)
	glow := 3 * activity
	var points [maxProgressPoints][2]float32
	n := progressWavePoints(&points, x, cy, played, max(0, (height-stroke-glow)/2), scope)
	progressCurve(path, points[:n])
	if activity > .001 {
		p.StrokePath(path, stroke+glow, fill.Alpha(.12*activity))
	}
	p.StrokePathGradient(path, stroke, ui.LinearGradient{
		Angle: 90, Oklab: true,
		From: fill.Alpha(1 - .22*activity), To: fill.Mix(white, .18*activity),
	})
}

// The trace is already aligned and band-limited. Keep its endpoints tied to
// the track, and reduce detail on the first few pixels without inventing peaks.
func progressWavePoints(points *[maxProgressPoints][2]float32, x, mid, played, amp float32, s *progressScope) int {
	points[0] = [2]float32{x, mid}
	if played <= 0 {
		return 1
	}
	n := min(scopeKnots, max(1, int(played/2)))
	for i := range n {
		var v float32
		for _, sample := range s.line[i*scopeKnots/n : (i+1)*scopeKnots/n] {
			if abs32(sample) > abs32(v) {
				v = sample
			}
		}
		u := float32(i+1) / float32(n+1)
		edge := min(1, 8*u, 8*(1-u))
		points[i+1] = [2]float32{x + u*played, mid - v*amp*edge*min(1, played/8)}
	}
	points[n+1] = [2]float32{x + played, mid}
	return n + 2
}

// tickTimes redraws the view as the next second of the track begins, for
// the times shown.
func (a *app) tickTimes(c *ui.Context) {
	if a.pl.Playing() && a.pl.Ready() {
		pos := a.pl.Position()
		c.After(time.Second - pos%time.Second + 10*time.Millisecond)
	}
}

// volumeButton is the speaker, which opens the volume in a popover above
// it, as an AppKit popover: a native slider standing up, the volume in
// percent over it. The wheel over the speaker turns it up and down
// without opening it.
func (a *app) volumeButton(c *ui.Context, color ui.Color) {
	b := iconButton(c.Key("volume-button"), volumeIcon(a.volume), 16, color, T("Volume"))
	if b.Clicked() {
		a.volumeOpen = !a.volumeOpen
	}
	b.HandleInput(func(ev ui.InputEvent) bool { return a.scrollVolume(ev) })
	pop := popoverColors(a.pal.dark)
	ui.PopoverBase(c.Key("volume-popover"), b, &a.volumeOpen, func(panel ui.Element) {
		const arrow = 7
		panel.AttachTo(b, ui.AnchorTop, ui.AnchorBottom).Margin(0, 0, arrow+3, 0).Width(52).Padding(11, 0, 12, 0).
			Radius(12).Background(pop.fill).Border(0.5, pop.edge).Shadow(0, 8, 24, -4, ui.RGBA(0, 0, 0, 0.2)).
			AlignItems(ui.Center).Gap(8).Label(T("Volume"))
		panel.Draw(func(p *ui.Painter, r ui.Rect) {
			// The arrow pointing at the speaker, its sides edged as the
			// panel is, over the panel's border.
			cx, foot := r.X+r.W/2, r.Y+r.H
			tip := (&ui.Path{}).MoveTo(cx-arrow-1, foot-0.75).LineTo(cx-1.2, foot+arrow-1.2).
				QuadTo(cx, foot+arrow, cx+1.2, foot+arrow-1.2).LineTo(cx+arrow+1, foot-0.75).Close()
			p.FillPath(tip, pop.fill)
			edge := (&ui.Path{}).MoveTo(cx-arrow-1, foot).LineTo(cx-1.2, foot+arrow-1.2).
				QuadTo(cx, foot+arrow, cx+1.2, foot+arrow-1.2).LineTo(cx+arrow+1, foot)
			p.StrokePath(edge, 0.5, pop.edge)
		})
		ui.Textf(c, "%d%%", int(a.volume*100+0.5)).FontSize(11).FontWeight(500).FontFeatures("tnum").TextColor(a.pal.muted)
		a.nativeVolumeSlider(c, pop)
	})
}

// popover holds the colors of a popover as AppKit draws them.
type popover struct {
	fill, edge, track, knob ui.Color
}

func popoverColors(dark bool) popover {
	if dark {
		return popover{fill: ui.Hex("#2b2b2e"), edge: ui.RGBA(255, 255, 255, 0.14), track: ui.RGBA(255, 255, 255, 0.16), knob: ui.Hex("#ececec")}
	}
	return popover{fill: ui.Hex("#f6f6f6"), edge: ui.RGBA(0, 0, 0, 0.12), track: ui.RGBA(0, 0, 0, 0.12), knob: ui.Hex("#ffffff")}
}

// nativeVolumeSlider is a vertical slider as AppKit draws one: a thin
// track, filled with the accent from the foot to a round knob.
func (a *app) nativeVolumeSlider(c *ui.Context, pop popover) {
	const knob, track = 20, 4
	s := ui.SliderBase(c.Key("volume"), &a.volume, 0, 1).Vertical().Size(knob+8, 124).PaddingY(knob / 2).
		Step(0.01).AutoFocus().FocusRing(false).Label(T("Volume"))
	if s.Changed() {
		a.pl.SetVolume(a.volume)
	}
	s.HandleInput(func(ev ui.InputEvent) bool { return a.scrollVolume(ev) })
	pressed := s.Pressed()
	v := float32(a.volume)
	accent := a.pal.accent
	s.Draw(func(p *ui.Painter, r ui.Rect) {
		top, foot := r.Y+knob/2, r.Y+r.H-knob/2
		x := r.X + (r.W-track)/2
		y := foot - (foot-top)*v
		p.Fill(ui.Rect{X: x, Y: top - track/2, W: track, H: foot - top + track}, pop.track, track/2)
		p.Fill(ui.Rect{X: x, Y: y, W: track, H: foot - y + track/2}, accent, track/2)
		k := ui.Rect{X: r.X + (r.W-knob)/2, Y: y - knob/2, W: knob, H: knob}
		p.Shadow(k, knob/2, 0, 0.5, 1.5, 0, ui.RGBA(0, 0, 0, 0.3))
		p.Shadow(k, knob/2, 0, 1, 4, 0, ui.RGBA(0, 0, 0, 0.12))
		fill := pop.knob
		if pressed {
			fill = fill.Mix(ui.RGB(0, 0, 0), 0.06)
		}
		p.Fill(k, fill, knob/2)
		p.Stroke(k, ui.RGBA(0, 0, 0, 0.08), knob/2, 0.5)
	})
}

// wheelVolumeStep is how much one mouse-wheel event turns the volume.
const wheelVolumeStep = 0.03

// scrollVolume turns the volume up as the wheel or the fingers scroll up.
// Fingers on a touchpad turn it as far as they scroll; a mouse wheel turns
// it a fixed step per event, as how far a notch scrolls depends on the
// system's lines-per-notch setting, so a notch was a third of the volume
// on some machines.
func (a *app) scrollVolume(ev ui.InputEvent) bool {
	if ev.Kind != ui.InputScroll {
		return false
	}
	a.volume = min(1, max(0, a.volume-volumeScroll(ev)))
	a.pl.SetVolume(a.volume)
	return true
}

// volumeScroll is how much a scroll turns the volume down.
func volumeScroll(ev ui.InputEvent) float64 {
	if ev.Precise {
		return float64(ev.DY) / 400
	}
	switch {
	case ev.DY > 0:
		return wheelVolumeStep
	case ev.DY < 0:
		return -wheelVolumeStep
	}
	return 0
}

// volumeIcon is the speaker for volume v: silent, or with one or two waves.
func volumeIcon(v float64) *ui.SVG {
	switch {
	case v == 0:
		return iconMute
	case v < 0.4:
		return iconVolumeLow
	default:
		return iconVolume
	}
}

// muteButton is the speaker, which mutes and unmutes.
func (a *app) muteButton(c *ui.Context, color ui.Color) {
	icon := iconVolume
	if a.volume == 0 {
		icon = iconMute
	}
	if iconButton(c.Key("mute"), icon, 16, color, T("Mute")).Clicked() {
		if a.volume > 0 {
			a.mutedFrom, a.volume = a.volume, 0
		} else {
			a.volume = max(a.mutedFrom, 0.5)
		}
		a.pl.SetVolume(a.volume)
	}
}

// volumeSlider is a slim slider with the speaker before it, which mutes.
func (a *app) volumeSlider(c *ui.Context, color, track ui.Color, width float32) {
	ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
		a.muteButton(c, color)
		s := ui.SliderBase(c.Key("volume"), &a.volume, 0, 1).Width(width).Height(16).FocusRing(false).Label(T("Volume"))
		if s.Changed() {
			a.pl.SetVolume(a.volume)
		}
		hot := s.Hovered() || s.Pressed()
		thick := float32(4)
		if hot {
			thick = 5
		}
		thick = s.AnimateTo("thick", thick, ui.Snappy)
		v := float32(a.volume)
		s.Draw(func(p *ui.Painter, r ui.Rect) {
			y := r.Y + (r.H-thick)/2
			p.Fill(ui.Rect{X: r.X, Y: y, W: r.W, H: thick}, track, thick/2)
			p.Fill(ui.Rect{X: r.X, Y: y, W: max(thick, r.W*v), H: thick}, color, thick/2)
		})
	})
}

// inlineVolumeBar is the compact horizontal volume slider shown beside the
// speaker button on wide desktop windows, matching React's VolumeControl.
func (a *app) inlineVolumeBar(c *ui.Context, color, track ui.Color, width float32) {
	s := ui.SliderBase(c.Key("inline-volume"), &a.volume, 0, 1).Width(width).Height(22).FocusRing(false).
		Label(T("Adjust Volume")).Cursor(ui.CursorPointer)
	if s.Changed() {
		a.pl.SetVolume(a.volume)
	}
	s.HandleInput(func(ev ui.InputEvent) bool { return a.scrollVolume(ev) })
	hot := s.Hovered() || s.Pressed()
	thick := float32(4)
	if hot {
		thick = 5.5
	}
	thick = s.AnimateTo("thick", thick, ui.Snappy)
	knob := s.AnimateTo("knob", b2f(hot), ui.Snappy)
	v := float32(min(1, max(0, a.volume)))
	ringCol := a.pal.card
	s.Draw(func(p *ui.Painter, r ui.Rect) {
		y := r.Y + (r.H-thick)/2
		p.Fill(ui.Rect{X: r.X, Y: y, W: r.W, H: thick}, track, thick/2)
		head := r.X + r.W*v
		p.Fill(ui.Rect{X: r.X, Y: y, W: max(thick, head-r.X), H: thick}, color, thick/2)
		if knob > 0.02 {
			rad := 6.5 * knob
			kr := ui.Rect{X: head - rad, Y: r.Y + r.H/2 - rad, W: 2 * rad, H: 2 * rad}
			p.Fill(kr, color, rad)
			p.Stroke(kr, ringCol, rad, 1.5)
		}
	})
}

// transport is the row of controls: shuffle, previous, play, next, repeat.
func (a *app) transport(c *ui.Context, color, dim, on ui.Color, size float32) {
	pl := a.pl
	ui.Row(c).Gap(size * 0.42).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
		shuffleOn := pl.Shuffle()
		shuffleCol := dim
		if shuffleOn {
			shuffleCol = on
		}
		shuf := iconButton(c.Key("shuffle"), iconShuffle, size*0.72, shuffleCol, T("Shuffle"))
		if shuffleOn {
			shuf.DrawOver(func(p *ui.Painter, r ui.Rect) {
				p.Fill(ui.Rect{X: r.X + r.W/2 - 2, Y: r.Y + r.H - 5, W: 4, H: 4}, shuffleCol, 2)
			})
		}
		if shuf.Clicked() {
			pl.ToggleShuffle()
		}

		if iconButton(c.Key("prev"), iconPrev, size*0.88, color, T("Previous")).Clicked() {
			pl.Prev()
		}

		if size >= 28 {
			radius := float32(34)
			if pl.Playing() {
				radius = 24
			}
			play := playButton(c.Key("play"), pl.Playing(), 26, readableOn(color))
			play.Size(68, 68).Radius(play.AnimateTo("tide-radius", radius, ui.Snappy)).Background(color)
			shadowLift(play, a.pal)
			if play.Clicked() {
				pl.TogglePlay()
			}
		} else {
			playBg := a.pal.tint
			if pl.Current() != nil {
				playBg = a.currentArtPal().accent
			}
			playFg := readableOn(playBg)
			diameter, glyph := float32(46), float32(20)
			if size < 20 {
				diameter, glyph = 32, 16
			} // Compact stage transport.
			play := playButton(c.Key("play"), pl.Playing(), glyph, playFg)
			play.Size(diameter, diameter).Radius(999).Background(play.AnimateColor("play-bg", playBg, ui.Animation{Duration: 360 * time.Millisecond}))
			if play.Hovered() {
				shadowFloat(play, a.pal)
			} else {
				shadowLift(play, a.pal)
			}
			if play.Clicked() {
				pl.TogglePlay()
			}
		}

		if iconButton(c.Key("next"), iconNext, size*0.88, color, T("Next")).Clicked() {
			pl.Next()
		}

		repeatOn := pl.Repeat() != player.RepeatOff
		repeatCol, ricon := dim, iconRepeat
		switch pl.Repeat() {
		case player.RepeatAll:
			repeatCol = on
		case player.RepeatOne:
			repeatCol, ricon = on, iconRepeat1
		}
		rep := iconButton(c.Key("repeat"), ricon, size*0.72, repeatCol, T("Repeat"))
		if repeatOn {
			rep.DrawOver(func(p *ui.Painter, r ui.Rect) {
				p.Fill(ui.Rect{X: r.X + r.W/2 - 2, Y: r.Y + r.H - 5, W: 4, H: 4}, repeatCol, 2)
			})
		}
		if rep.Clicked() {
			pl.CycleRepeat()
		}
	})
}

// queueDrawer is the floating right-hand queue drawer from React's
// PlayerBar.tsx, accessible over both pages and Now Playing.
func (a *app) queueDrawer(c *ui.Context) {
	p := a.pal
	pl := a.pl
	w, _ := c.Size()
	drawerW := min(float32(376), max(280, w-32))
	topOff := topBar(c) + 8
	bottomOff := float32(playerBarHeight + 12)
	if a.nowPlaying {
		topOff = 64
		bottomOff = 18
	}

	drawer := ui.Column(c.Key("queue-drawer")).Absolute().Right(16).Top(topOff).Bottom(bottomOff).Width(drawerW).
		Radius(32).Clip().Background(p.card).Border(0.5, p.hairline)
	openT := drawer.AnimateTo("open", b2f(a.queueOpen), ui.Snappy)
	if !a.queueOpen && openT <= 0.01 {
		drawer.PassThrough().Opacity(0)
		return
	}
	if !a.queueOpen {
		drawer.PassThrough()
	}
	shadowFloat(drawer, p)
	drawer.Translate((1-openT)*(drawerW+28), 0).Opacity(openT)

	order, at := pl.PlayOrder()
	cur := pl.Current()
	origin := pl.Origin()
	if r := pl.Radio(); r != "" {
		origin = radioLabel(r)
	}

	drawer.Children(func() {
		// Drawer header.
		ui.Row(c).Padding(20, 16, 12, 22).AlignItems(ui.Center).Justify(ui.SpaceBetween).Shrink(0).Children(func() {
			ui.Column(c).Gap(3).Shrink(1).MinWidth(0).Children(func() {
				ui.Text(c, T("Playback Queue")).FontSize(18).FontWeight(700).SingleLine()
				sub := i18n.Songs(len(order))
				if origin != "" {
					sub = Tf("%s · From “%s”", sub, origin)
				}
				ui.Text(c, sub).FontSize(12).TextColor(p.muted).SingleLine()
			})
			ui.Row(c).Gap(2).AlignItems(ui.Center).Shrink(0).Children(func() {
				clearBtn := iconButton(c.Key("clear-queue"), iconTrash, 16, p.muted, T("Clear Upcoming")).Disabled(at >= len(order)-1)
				if at >= len(order)-1 {
					clearBtn.Opacity(0.38)
				}
				if clearBtn.Clicked() && pl.ClearUpcoming() {
					a.toast = T("Cleared upcoming queue")
				}
				if iconButton(c.Key("close-queue"), iconX, 17, p.muted, T("Close Queue")).Clicked() {
					a.queueOpen = false
				}
			})
		})

		if cur == nil || len(order) == 0 {
			ui.Column(c).Grow(1).Center().Padding(24).Gap(8).Children(func() {
				ui.Icon(c, iconPlaylist).Size(28, 28).TextColor(p.faint)
				ui.Text(c, T("Nothing in the queue yet")).FontSize(13.5).TextColor(p.muted)
			})
			return
		}

		// Current track card in warm/dynamic tint.
		ap := a.currentArtPal()
		curCard := ui.Row(c.Key("drawer-cur")).Margin(0, 14, 12, 14).Padding(12).Gap(12).Radius(24).
			AlignItems(ui.Center).Background(ap.accent.Alpha(0.22)).Shrink(0)
		curCard.Children(func() {
			cov := a.coverSeeded(c, cur.Album.ImageURL, cur.Album.ID+cur.Album.Name+cur.Name+cur.ID, 120, 52, 14)
			shadowSoft(cov, p)
			ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
				ui.Text(c, T("Now Playing")).FontSize(10.5).FontWeight(700).LetterSpacing(0.6).TextColor(p.muted).SingleLine()
				ui.Text(c, cur.Name).FontSize(14.5).FontWeight(600).SingleLine()
				ui.Text(c, cur.ArtistNames()).FontSize(12).TextColor(p.muted).SingleLine()
			})
			ui.Box(c).Padding(0, 4, 0, 0).Shrink(0).Children(func() {
				if pl.Playing() {
					a.nowPlayingBars(c)
				} else {
					ui.Icon(c, iconPause).Size(15, 15).TextColor(p.muted)
				}
			})
		})

		ui.Row(c.Key("queue-tabs")).Padding(0, 20, 8, 20).Gap(8).Shrink(0).Children(func() {
			for i, label := range []string{T("Pending"), T("Recommended")} {
				bg, fg := ui.Transparent, p.muted
				if a.queueTab == i {
					bg, fg = p.card2, p.text
				}
				if pillButton(c.Key(i), nil, label, bg, fg).Clicked() {
					a.queueTab = i
					a.drawerList = ui.ListState{}
				}
			}
		})
		// The former cover wall used the entire queue. Retain that data in
		// Recommended; Pending contains only tracks after the current one.
		others := make([]int, 0, len(order))
		for r := range order {
			if (a.queueTab == 0 && r > at) || (a.queueTab == 1 && r != at) {
				others = append(others, r)
			}
		}
		if len(others) == 0 {
			label := T("No upcoming songs")
			if a.queueTab == 1 {
				label = T("No recommendations")
			}
			ui.Column(c).Grow(1).Center().Padding(20).Children(func() { ui.Text(c, label).FontSize(13).TextColor(p.faint) })
			return
		}
		queue := pl.Queue()
		a.drawerList.Key = func(row int) any {
			if row < 0 || row >= len(others) {
				return row
			}
			return order[others[row]]
		}
		ui.List(c.Key("drawer-list"), &a.drawerList, len(others), func(idx int) {
			r := others[idx]
			qi := order[r]
			if qi < 0 || qi >= len(queue) {
				return
			}
			tr := &queue[qi]
			earlier := r < at
			row := ui.ButtonBase(c.Key(qi)).Height(56).PaddingX(10).Gap(12).Radius(16).AlignItems(ui.Center).
				FocusRing(false).Label(tr.Name).ContextMenu(a.songItems(tr, ""))
			hovered := row.Hovered()
			if hovered {
				row.Background(p.hover)
			}
			if tr.Unavailable {
				row.Opacity(0.45)
			}
			removed := false
			row.Children(func() {
				a.coverSeeded(c, tr.Album.ImageURL, tr.Album.ID+tr.Album.Name+tr.Name+tr.ID, 96, 42, 11)
				ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
					titleCol := p.text
					if earlier {
						titleCol = p.muted
					}
					ui.Text(c, tr.Name).FontSize(13.5).FontWeight(500).TextColor(titleCol).SingleLine()
					ui.Text(c, tr.ArtistNames()).FontSize(12).TextColor(p.muted).SingleLine()
				})
				if hovered {
					rm := iconButton(c.Key("rm"), iconX, 14, p.muted, T("Remove from Queue")).Size(28, 28)
					if rm.Clicked() {
						removed = true
						pl.RemoveOrder(r)
					}
				} else {
					ui.Text(c, clock(tr.Length())).SingleLine().Shrink(0).FontSize(12).FontFeatures("tnum").TextColor(p.faint)
				}
			})
			if row.Clicked() && !removed && !tr.Unavailable {
				pl.Jump(qi)
			}
		}).Grow(1).Padding(0, 12, 16, 12).Gap(2)
	})
}
