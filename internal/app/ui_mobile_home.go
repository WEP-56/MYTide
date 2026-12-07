//go:build android || mytide_mobile

package app

import (
	"github.com/egoist/mygo/ui"
	"math"
	"mygo-music/internal/lyrics"
	"mygo-music/internal/music"
	"mygo-music/internal/player"
	"time"
)

var mobileMorph = ui.Animation{Duration: 550 * time.Millisecond}
var mobileGlide = ui.Animation{Duration: 360 * time.Millisecond}

func (a *app) mobileNeighbor(dir int) (*music.Track, int) {
	order, at := a.pl.PlayOrder()
	q := a.pl.Queue()
	i := at + dir
	if len(order) < 2 || i < 0 || i >= len(order) {
		return nil, -1
	}
	qi := order[i]
	if qi < 0 || qi >= len(q) {
		return nil, -1
	}
	return &q[qi], qi
}
func (a *app) mobileTurn(dir int, now time.Time) {
	if a.mobile.turn != 0 {
		return
	}
	if tr, _ := a.mobileNeighbor(dir); tr != nil {
		mobileHaptic()
		a.mobile.turn = dir
		a.mobile.turnAt = now
	}
}
func (a *app) mobileSwipe(dx, dy float32) {
	if abs32(dx) > abs32(dy) {
		if dx < -56 {
			a.choosePane(paneStage)
		} else if dx > 56 {
			a.choosePane(paneLyrics)
		}
	} else if abs32(dy) > 72 {
		dir := 1
		if dy > 0 {
			dir = -1
		}
		if _, qi := a.mobileNeighbor(dir); qi >= 0 {
			a.pl.Jump(qi)
		}
	}
}
func (a *app) mobileHome(c *ui.Context) {
	w, h := c.Size()
	root := ui.Box(c.Key("mobile-home")).Fill().Clip().TextColor(white)
	if b := root.LayoutBounds(); b.H > 0 {
		w, h = b.W, b.H
	}
	m := &a.mobile
	if m.born.IsZero() {
		m.born = c.Now()
	}
	root.Children(func() {
		pager := ui.Box(c.Key("mobile-pager")).Absolute().Top(0).Left(0).Right(0).Bottom(0).Clip()
		// Claim a pan even when it begins on a lyric or cover button.
		// The page offsets below own the movement; this recognizer stays put.
		pager.Draggable(nil, ui.DraggableOptions{Bounds: &ui.Rect{}, Rigid: true})
		ph := max(100, h)
		dx, dy, held := pager.Dragged()
		if held && m.turn == 0 {
			m.touched = true
			m.dragX += dx
			m.dragY += dy
			if m.axis == 0 && max(abs32(m.dragX), abs32(m.dragY)) > 8 {
				m.axis = 1
				if abs32(m.dragY) > abs32(m.dragX) {
					m.axis = 2
				}
			}
		}
		_, vy, ended := pager.DragEnded()
		if ended && m.turn == 0 {
			if m.axis == 1 {
				a.mobileSwipe(m.dragX, 0)
			} else if m.axis == 2 && (abs32(m.dragY) > ph*0.2 || abs32(m.dragY) > 24 && abs32(vy) > 650) {
				dir := 1
				if m.dragY > 0 {
					dir = -1
				}
				a.mobileTurn(dir, c.Now())
			}
		}
		target := float32(0)
		if m.turn != 0 {
			target = -float32(m.turn) * ph
		}
		if !held && m.turn == 0 {
			m.dragX, m.dragY, m.axis = 0, 0, 0
		}
		if m.turn != 0 && (a.lowOverhead() || c.Preferences().ReduceMotion || c.Now().Sub(m.turnAt) >= 370*time.Millisecond) {
			if _, qi := a.mobileNeighbor(m.turn); qi >= 0 {
				a.pl.Jump(qi)
			}
			m.turn = 0
			m.dragX, m.dragY, m.axis = 0, 0, 0
			target = 0
			pager.Jump("turn", 0)
		}
		offset := float32(0)
		if held && m.axis == 2 && m.turn == 0 {
			offset = m.dragY
			dir := 1
			if offset > 0 {
				dir = -1
			}
			if tr, _ := a.mobileNeighbor(dir); tr == nil {
				offset *= 0.18
			}
			pager.Jump("turn", offset)
		} else {
			offset = pager.AnimateTo("turn", target, mobileGlide)
		}
		if !m.greeted && !m.touched && !a.lowOverhead() && !c.Preferences().ReduceMotion {
			t := c.Now().Sub(m.born).Seconds()
			if t < 1.8 {
				c.After(time.Duration((1.8 - t) * float64(time.Second)))
			} else if t < 3.0 {
				if tr, _ := a.mobileNeighbor(1); tr != nil {
					offset = -46 * float32(math.Sin((t-1.8)/1.2*math.Pi))
					c.AnimationFrame()
				}
			} else {
				m.greeted = true
			}
		}
		if m.turn != 0 {
			c.AnimationFrame()
		}
		pager.Children(func() {
			for _, dir := range []int{-1, 0, 1} {
				if dir != 0 && a.lowOverhead() && offset == 0 {
					continue
				}
				tr := a.pl.Current()
				if dir != 0 {
					tr, _ = a.mobileNeighbor(dir)
				}
				if tr == nil && dir != 0 {
					continue
				}
				ui.Box(c.Key(dir)).Absolute().Top(float32(dir)*ph + offset).Left(0).Right(0).Height(ph).Clip().Children(func() { a.mobileTrack(c, tr, dir == 0, w, ph) })
			}
		})
		// Dock remains fixed while the playlist pages follow the finger.
		ui.Column(c.Key("mobile-dock")).Absolute().Bottom(0).Left(0).Right(0).Height(144).PaddingX(24).Children(func() {
			a.mobileProgress(c)
			a.mobileTransport(c)
			a.mobileModebar(c)
		})
		a.mobileTop(c, root)
	})
}
func (a *app) mobileNight(tr *music.Track) ui.Color {
	if a.lowOverhead() {
		return ui.Hex("#1e2a47")
	}
	if tr == nil {
		return ui.Hex("#1e2a47")
	}
	p := artPalFor(tr.Album.Name + tr.Name + tr.ID)
	bg := p.bg
	if art := a.art.get(sized(tr.Album.ImageURL, 600), true); art != nil && !art.failed {
		bg = art.tint.Mix(ui.Hex("#151824"), 0.68)
	}
	return bg
}
func (a *app) mobileTrack(c *ui.Context, tr *music.Track, active bool, w, h float32) {
	bg := a.mobileNight(tr)
	box := ui.Box(c).Fill().Background(bg)
	if !a.lowOverhead() {
		box.Draw(func(p *ui.Painter, r ui.Rect) {
			p.Fill(ui.Rect{X: r.X + r.W*0.44, Y: r.Y - r.H*.09, W: r.W * .8, H: r.W * .8}, white.Alpha(.05), r.W*.4)
			p.Fill(ui.Rect{X: r.X - r.W*.3, Y: r.Y + r.H - r.W*.65, W: r.W * .98, H: r.W * .98}, white.Alpha(.065), r.W*.49)
		})
	}
	box.Children(func() {
		if active && tr != nil && !a.lowOverhead() && a.settings.backdropIndex() != 0 {
			art := a.art.get(sized(tr.Album.ImageURL, 600), true)
			tint := bg
			if art != nil && !art.failed {
				tint = art.tint
			}
			a.backdrop(c, art, tint)
		}
		if tr == nil {
			ui.Column(c).Fill().Center().Gap(18).Children(func() {
				tideLogo(c, 64)
				ui.Text(c, T("Let music become your tide")).FontSize(22).Bold()
				ui.Text(c, T("Choose music from the side menu\nSwipe up for next, down for previous")).FontSize(13).TextColor(white.Alpha(.5)).TextAlign(ui.Center)
				if pillButton(c, iconMenu, T("Navigation"), white.Alpha(.1), white).Clicked() {
					a.mobileNav = true
				}
			})
			return
		}
		bh := max(100, h-52-150)
		cv := min(w*.56, bh*.38)
		morph := box.AnimateTo("mode", b2f(a.effectivePane() == paneStage), mobileMorph)
		body := ui.Box(c).Absolute().Top(52).Bottom(150).Left(0).Right(0)
		body.Children(func() {
			if active && morph < .99 {
				ly := ui.Box(c.Key("mobile-lyrics")).Absolute().Left(0).Right(0).Top(cv+98).Bottom(0).Clip().Opacity(1-morph).Translate(0, -18*morph)
				ly.Children(func() { a.mobileLyrics(c, tr, w, max(48, bh-cv-104)) })
			}
			if active && morph > .01 {
				ui.Column(c.Key("mobile-stage")).Absolute().Top(0).Bottom(72).Left(0).Right(0).Opacity(morph).Translate(0, 20*(1-morph)).Children(func() { a.stage(c, tr, artPalFor(tr.ID).accent) })
			}
			coverSize := lerp(cv, 44, morph)
			cover := ui.Box(c.Key("mobile-cover")).Absolute().Left(lerp(28, 24, morph)).Top(lerp(4, bh-60, morph)).Size(coverSize, coverSize).Radius(lerp(32, 12, morph)).Clip()
			shadowFloat(cover, a.pal)
			if active {
				scale := float32(1)
				if !a.pl.Playing() {
					scale = lerp(.93, 1, morph)
				}
				scale = cover.AnimateTo("paused", scale, ui.Snappy)
				cover.Scale(scale, scale)
			}
			cover.Children(func() {
				if !a.lowOverhead() && a.settings.PlayerStyle != "" && morph < .98 {
					a.retroPlayer(c, a.settings.PlayerStyle, tr, a.art.get(sized(tr.Album.ImageURL, 600), false), coverSize, bg)
				} else {
					a.coverSeeded(c, tr.Album.ImageURL, tr.ID, 600, coverSize, lerp(32, 12, morph))
				}
			})
			if active && cover.Clicked() {
				a.pl.TogglePlay()
			}
			ui.Column(c.Key("mobile-meta")).Absolute().Left(lerp(28, 80, morph)).Right(lerp(138, 108, morph)).Top(lerp(cv+22, bh-57, morph)).Gap(lerp(4, 1, morph)).Children(func() {
				ui.Text(c, tr.Name).FontSize(lerp(28, 15.5, morph)).FontWeight(800).SingleLine()
				ui.Text(c, tr.ArtistNames()).FontSize(lerp(15, 12, morph)).TextColor(white.Alpha(.6)).SingleLine()
			})
			ui.Row(c).Absolute().Right(16).Top(lerp(cv+26, bh-60, morph)).AlignItems(ui.Center).Children(func() {
				if morph < .95 {
					b := iconButton(c, iconComment, 21, white.Alpha(.78), T("Comments")).Size(44*(1-morph), 44).Opacity(1 - morph)
					if active && b.Clicked() {
						a.mobileOpenSong("comments", tr)
					}
				}
				if active {
					a.likeButton(c, tr, 23, white.Alpha(.78)).Size(44, 44)
					if iconButton(c, iconMore, 21, white.Alpha(.78), T("More")).Size(44, 44).Clicked() {
						a.mobileOpenSong("song", tr)
					}
				}
			})
		})
	})
}
func (a *app) mobileLyrics(c *ui.Context, tr *music.Track, w, h float32) {
	lines, loaded := a.pl.Lyrics()
	if !a.lowOverhead() {
		a.commentsFor(tr)
	}
	pos := a.pl.Position()
	if cm, next := a.quietComment(tr, lines, loaded, pos); cm != nil {
		ui.Column(c).Padding(24, 28).Gap(12).Children(func() {
			ui.Text(c, cm.Text).FontSize(20).FontWeight(600).TextColor(white.Alpha(.9))
			ui.Text(c, cm.Author).FontSize(12).TextColor(white.Alpha(.5))
		})
		if next > 0 && a.pl.Playing() {
			c.After(next)
		}
		return
	}
	cur := lyrics.Index(lines, pos)
	if len(lines) == 0 {
		ui.Text(c, func() string {
			if !loaded {
				return T("Loading…")
			}
			return T("No lyrics. Enjoy the music.")
		}()).FontSize(22).FontWeight(800).TextColor(white.Alpha(.4)).Padding(26, 28)
		return
	}
	if a.pl.Playing() {
		if a.lowOverhead() {
			if cur+1 < len(lines) {
				c.After(max(time.Millisecond, lines[cur+1].At-pos))
			}
		} else {
			c.After(100 * time.Millisecond)
		}
	}
	inner := ui.Box(c.Key(tr.Source + tr.ID)).Fill().Clip()
	inner.Children(func() {
		heights := make([]float32, len(lines))
		tops := make([]float32, len(lines))
		y := float32(0)
		for i, l := range lines {
			_, lh := c.MeasureText(w-52, ui.Span{Text: l.Text, Size: 22, Weight: 800})
			lh = max(29, lh) + 14
			if l.Translation != "" {
				_, th := c.MeasureText(w-52, ui.Span{Text: l.Translation, Size: 13.5, Weight: 600})
				lh += max(19, th) + 2
			}
			tops[i] = y
			heights[i] = lh
			y += lh
		}
		index := max(0, cur)
		target := h*.34 - tops[index] - heights[index]/2
		offset := inner.AnimateTo("follow", target, ui.Animation{Duration: 650 * time.Millisecond})
		for i, l := range lines {
			d := abs32(float32(i - cur))
			if d > 9 {
				continue
			}
			y := tops[i] + offset
			alpha := float32(.14)
			switch int(d) {
			case 0:
				alpha = 1
			case 1:
				alpha = .42
			case 2:
				alpha = .34
			case 3:
				alpha = .27
			case 4:
				alpha = .2
			}
			alpha *= min(float32(1), max(float32(0), (y+heights[i])/(h*.22))) * min(float32(1), max(float32(0), (h-y)/(h*.28)))
			line := ui.ButtonBase(c.Key(i)).Column().AlignItems(ui.Start).Absolute().Left(28).Right(24).Top(y).Height(heights[i]).Padding(7, 0).Gap(2).TextColor(white).Opacity(alpha).Label(l.Text)
			if d >= 2 && !a.lowOverhead() {
				line.Blur(min(2.6, (d-1)*.6))
			}
			line.Children(func() {
				ui.Text(c, l.Text).FontSize(22).FontWeight(800).LineHeight(1.32)
				if l.Translation != "" {
					ui.Text(c, l.Translation).FontSize(13.5).FontWeight(600).TextColor(white.Alpha(.72))
				}
			})
			if line.Clicked() {
				a.pl.Seek(l.At)
				if !a.pl.Playing() {
					a.pl.TogglePlay()
				}
			}
		}
	})
}
func (a *app) mobileTop(c *ui.Context, root ui.Element) {
	shown := true
	if a.effectivePane() == paneStage && a.pl.Playing() {
		shown = a.observeImmersiveInput(c, root)
	}
	bar := ui.Row(c.Key("mobile-top")).Absolute().Top(0).Left(8).Right(8).Height(52).AlignItems(ui.Center)
	if !shown {
		bar.Opacity(0).PassThrough()
	}
	bar.Children(func() {
		ui.Row(c).Width(92).Children(func() {
			if iconButton(c, iconMenu, 22, white.Alpha(.78), T("Navigation")).Size(44, 44).Clicked() {
				a.mobileNav = true
			}
		})
		ui.Column(c).Grow(1).MinWidth(0).Center().Children(func() {
			origin := a.name()
			if tr := a.pl.Current(); tr != nil {
				if lib := a.trackLib(tr); lib != nil {
					origin = lib.name()
				}
			}
			ui.Text(c, Tf("From “%s”", origin)).FontSize(13).FontWeight(700).SingleLine()
		})
		ui.Row(c).Width(92).Justify(ui.End).Children(func() {
			if a.effectivePane() == paneLyrics && a.can("search") {
				if iconButton(c.Key("mobile-home-search"), iconSearch, 21, white.Alpha(.78), T("Search")).Size(44, 44).Shrink(0).Clicked() {
					a.open(route{page: pageSearch})
					a.history = nil
				}
			}
			if a.effectivePane() == paneStage {
				if iconButton(c, iconSparkles, 21, white.Alpha(.78), T("Stage Style")).Size(44, 44).Clicked() {
					a.mobileOpen("stage")
				}
			}
			if iconButton(c, iconQueue, 22, white.Alpha(.78), T("Queue")).Size(44, 44).Clicked() {
				a.mobileOpen("queue")
			}
		})
	})
}
func (a *app) mobileProgress(c *ui.Context) {
	ui.Column(c).Height(40).Children(func() {
		if a.settings.ProgressWave || a.lowOverhead() {
			a.scrubber(c.Key("mobile-progress"), &a.npScrub, white.Alpha(.18), white, 24, true)
		} else {
			v := a.pl.Position().Seconds()
			dur := max(1, a.pl.Duration().Seconds())
			slider := ui.SliderBase(c.Key("mobile-progress"), &v, 0, dur).Height(24).Label(T("Progress"))
			slider.Draw(func(p *ui.Painter, r ui.Rect) {
				x := r.X + r.W*float32(v/dur)
				p.Fill(ui.Rect{X: r.X, Y: r.Y + 11, W: r.W, H: 3}, white.Alpha(.18), 2)
				p.Fill(ui.Rect{X: r.X, Y: r.Y + 11, W: x - r.X, H: 3}, white.Alpha(.9), 2)
				p.Fill(ui.Rect{X: x - 2, Y: r.Y + 4, W: 4, H: 17}, white, 2)
			})
			if slider.Changed() {
				a.pl.Seek(secs(min(v, max(0, dur-1))))
			}
		}
		ui.Row(c).Height(14).AlignItems(ui.Center).Children(func() {
			ui.Text(c, clock(a.pl.Position())).FontSize(11).TextColor(white.Alpha(.5))
			ui.Spacer(c)
			qualityBadge(c, a.pl.Stream())
			ui.Spacer(c)
			ui.Text(c, "-"+clock(max(time.Duration(0), a.pl.Duration()-a.pl.Position()))).FontSize(11).TextColor(white.Alpha(.5))
		})
	})
}
func (a *app) mobileTransport(c *ui.Context) {
	fg := ui.Hex("#f3efe7")
	dim := white.Alpha(.45)
	w, _ := c.Size()
	gap := min(float32(12), max(float32(4), (w-308)/4))
	ui.Row(c).Height(60).Margin(4, 0, 0, 0).Gap(gap).Justify(ui.Center).AlignItems(ui.Center).Children(func() {
		col := dim
		if a.pl.Shuffle() {
			col = white
		}
		if iconButton(c, iconShuffle, 20, col, T("Shuffle")).Size(44, 44).Clicked() {
			a.pl.ToggleShuffle()
		}
		if iconButton(c, iconPrev, 24, white, T("Previous")).Size(48, 48).Background(white.Alpha(.1)).Clicked() {
			a.mobileTurn(-1, c.Now())
		}
		if playButton(c, a.pl.Playing(), 28, a.mobileNight(a.pl.Current())).Size(76, 56).Radius(28).Background(fg).Clicked() {
			a.pl.TogglePlay()
		}
		if iconButton(c, iconNext, 24, white, T("Next")).Size(48, 48).Background(white.Alpha(.1)).Clicked() {
			a.mobileTurn(1, c.Now())
		}
		col = dim
		icon := iconRepeat
		if a.pl.Repeat() != player.RepeatOff {
			col = white
		}
		if a.pl.Repeat() == player.RepeatOne {
			icon = iconRepeat1
		}
		if iconButton(c, icon, 20, col, T("Repeat")).Size(44, 44).Clicked() {
			a.pl.CycleRepeat()
		}
	})
}
func (a *app) mobileModebar(c *ui.Context) {
	ui.Row(c).Height(32).Margin(4, 0, 0, 0).Justify(ui.Center).Gap(34).Children(func() {
		for _, mode := range []struct {
			pane  int
			label string
		}{{paneLyrics, T("Lyrics")}, {paneStage, T("Stage")}} {
			if a.lowOverhead() && mode.pane == paneStage {
				continue
			}
			on := a.effectivePane() == mode.pane
			col := white.Alpha(.32)
			if on {
				col = white.Alpha(.95)
			}
			b := ui.ButtonBase(c.Key(mode.pane)).Height(32).PaddingX(4).Gap(5).AlignItems(ui.Center).Label(mode.label).TextColor(col)
			b.Children(func() {
				a.mobileModeGlyph(c, mode.pane, false, col, on)
				ui.Text(c, mode.label).FontSize(12.5).FontWeight(700).LetterSpacing(1.6)
				a.mobileModeGlyph(c, mode.pane, true, col, on)
			})
			if b.Clicked() {
				a.choosePane(mode.pane)
			}
		}
	})
}
func (a *app) mobileModeGlyph(c *ui.Context, pane int, right bool, col ui.Color, on bool) {
	ui.Box(c).Size(10, 13).Draw(func(p *ui.Painter, r ui.Rect) {
		if pane == paneLyrics {
			if right {
				p.Line(r.X+1, r.Y+11, r.X+7, r.Y+11, 1.5, col)
				p.Line(r.X+7, r.Y+4, r.X+7, r.Y+11, 1.5, col)
			} else {
				p.Line(r.X+3, r.Y+2, r.X+9, r.Y+2, 1.5, col)
				p.Line(r.X+3, r.Y+2, r.X+3, r.Y+9, 1.5, col)
			}
			return
		}
		for i, k := range []float32{.4, .9, .6} {
			if on && a.pl.Playing() && !a.lowOverhead() && !c.Preferences().ReduceMotion {
				k = .2 + .8*float32((math.Sin(float64(c.Now().UnixMilli())/180+float64(i)*1.4)+1)/2)
				c.After(32 * time.Millisecond)
			}
			hh := 13 * k
			p.Fill(ui.Rect{X: r.X + float32(i)*4, Y: r.Y + (13-hh)/2, W: 2, H: hh}, col, 1)
		}
	})
}
func (a *app) mobileMini(c *ui.Context) {
	bg := a.mobileNight(a.pl.Current())
	if a.lowOverhead() && a.pl.Playing() && a.pl.Duration() > 0 {
		c.After(time.Second)
	}
	ui.Row(c.Key("mobile-mini")).Height(54).Shrink(0).Margin(6, 14, 6, 14).Padding(0, 6, 0, 7).Radius(27).Background(bg).TextColor(white).Gap(0).Children(func() {
		b := ui.ButtonBase(c.Key("mobile-return")).Height(54).Grow(1).MinWidth(0).Gap(11).AlignItems(ui.Center).Label(T("Now Playing"))
		b.Children(func() {
			title, artist := T("Now Playing"), "MYTide"
			if tr := a.pl.Current(); tr != nil {
				title, artist = tr.Name, tr.ArtistNames()
				cov := a.coverSeeded(c, tr.Album.ImageURL, tr.ID, 120, 40, 20)
				if a.pl.Playing() && !a.lowOverhead() && !c.Preferences().ReduceMotion {
					cov.Rotate(float32(c.Now().UnixMilli()%14000) / 14000 * 360)
					c.After(50 * time.Millisecond)
				}
			}
			ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
				ui.Text(c, title).FontSize(14).FontWeight(700).SingleLine()
				ui.Text(c, artist).FontSize(11.5).TextColor(white.Alpha(.6)).SingleLine()
			})
		})
		if b.Clicked() {
			a.mobileHomeReturn()
		}
		play := playButton(c.Key("mobile-mini-play"), a.pl.Playing(), 17, white).Size(44, 44).Shrink(0)
		play.DrawOver(func(p *ui.Painter, r ui.Rect) {
			fraction := float32(0)
			if d := a.pl.Duration(); d > 0 {
				fraction = float32(a.pl.Position()) / float32(d)
			}

			// Keep one continuous curve, centered on the button at every width.
			x, y, radius := r.X+r.W/2, r.Y+r.H/2, min(r.W, r.H)/2-5
			p.StrokePath(new(ui.Path).Circle(x, y, radius), 2.5, white.Alpha(.18))
			k := radius * .5522847498
			path := new(ui.Path).MoveTo(x, y-radius).
				CubeTo(x+k, y-radius, x+radius, y-k, x+radius, y).
				CubeTo(x+radius, y+k, x+k, y+radius, x, y+radius).
				CubeTo(x-k, y+radius, x-radius, y+k, x-radius, y).
				CubeTo(x-radius, y-k, x-k, y-radius, x, y-radius).Close()
			p.StrokePath(path.Trim(0, clamp01(fraction)), 2.5, white)
		})
		if play.Clicked() {
			a.pl.TogglePlay()
		}
		if iconButton(c, iconNext, 22, white, T("Next")).Size(44, 44).Shrink(0).Clicked() {
			a.pl.Next()
		}
	})
}
