//go:build android || mytide_mobile

package app

import (
	sty "github.com/egoist/mygo/style"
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
	if tr, qi := a.mobileNeighbor(dir); tr != nil {
		mobileHaptic()
		if a.lowOverhead() {
			a.pl.Jump(qi)
			return
		}
		a.mobile.turn, a.mobile.turnAt = dir, now
		bump(a.mobile.rev)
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

func (a *app) mobileHome() {
	c := ui.Current()
	m := &a.mobile
	root := ui.Box().Key("mobile-home").Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Overflow(sty.Clip), sty.TextColor(white))
	size := root.Size()
	height := func() float32 {
		h := size.Get().Height
		if h <= 0 {
			h = c.Size().Get().Height
		}
		return max(100, h)
	}
	width := func() float32 {
		w := size.Get().Width
		if w <= 0 {
			w = c.Size().Get().Width
		}
		return w
	}
	offset := ui.NewAnimated(0, mobileGlide)
	hint := ui.NewSignal(float32(0))
	if m.born.IsZero() {
		m.born = c.Now()
	}
	ui.OnCleanup(func() { m.turn = 0; m.dragX, m.dragY, m.axis = 0, 0, 0 })
	ui.Watch(func() int { m.rev.Get(); return m.turn }, func(dir, _ int) {
		if dir == 0 {
			return
		}
		finish := func() {
			if m.turn != dir {
				return
			}
			if _, qi := a.mobileNeighbor(dir); qi >= 0 {
				a.pl.Jump(qi)
			}
			m.turn = 0
			m.dragX, m.dragY, m.axis = 0, 0, 0
			offset.Jump(0)
			bump(m.rev)
		}
		if a.lowOverhead() || c.Preferences().ReduceMotion {
			finish()
			return
		}
		offset.Animate(-float32(dir)*ui.Untrack(height), mobileGlide)
		ui.OnCleanup(c.After(370*time.Millisecond, finish))
	})
	// A one-time nudge explains the vertical queue, without rebuilding pages.
	var hintStart time.Time
	loop := ui.OnFrame(func(f ui.Frame) bool {
		if m.touched || a.lowOverhead() || c.Preferences().ReduceMotion {
			hint.Set(0)
			return false
		}
		t := f.Now.Sub(hintStart).Seconds() / 1.2
		if t >= 1 {
			hint.Set(0)
			m.greeted = true
			return false
		}
		hint.Set(-46 * float32(math.Sin(t*math.Pi)))
		return true
	})
	loop.Stop()
	if !m.greeted && !m.touched {
		ui.OnCleanup(c.After(max(time.Millisecond, 1800*time.Millisecond-c.Now().Sub(m.born)), func() {
			if tr, _ := a.mobileNeighbor(1); tr != nil && !m.touched && !a.lowOverhead() && !c.Preferences().ReduceMotion {
				hintStart = c.Now()
				loop.Start()
			}
		}))
	}
	root.Children(func() {
		pager := ui.Box().Key("mobile-pager").Style(sty.Position(sty.Absolute), sty.Top(0), sty.Left(0), sty.Right(0), sty.Bottom(0), sty.Overflow(sty.Clip))
		pager.Draggable(nil, ui.DraggableOptions{Bounds: &ui.Rect{}, Rigid: true})
		var start, last ui.Point
		var lastAt time.Time
		var velocity float32
		held := false
		pager.OnPointer(func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				if ev.Button != 0 {
					return
				}
				held = true
				start, last = ev.Window, ev.Window
				lastAt = c.Now()
				velocity = 0
			case ui.PointerMove:
				if !held || m.turn != 0 {
					return
				}
				m.touched = true
				hint.Set(0)
				loop.Stop()
				m.dragX, m.dragY = ev.Window.X-start.X, ev.Window.Y-start.Y
				if dt := c.Now().Sub(lastAt).Seconds(); dt > 0 {
					velocity = (ev.Window.Y - last.Y) / float32(dt)
				}
				last, lastAt = ev.Window, c.Now()
				if m.axis == 0 && max(abs32(m.dragX), abs32(m.dragY)) > 8 {
					m.axis = 1
					if abs32(m.dragY) > abs32(m.dragX) {
						m.axis = 2
					}
				}
				if m.axis == 2 {
					y := m.dragY
					dir := 1
					if y > 0 {
						dir = -1
					}
					if tr, _ := a.mobileNeighbor(dir); tr == nil {
						y *= .18
					}
					offset.Jump(y)
				}
			case ui.PointerRelease, ui.PointerCancel:
				if !held {
					return
				}
				held = false
				if ev.Kind == ui.PointerRelease && m.turn == 0 {
					if m.axis == 1 {
						a.mobileSwipe(m.dragX, 0)
					} else if m.axis == 2 && (abs32(m.dragY) > ui.Untrack(height)*.2 || abs32(m.dragY) > 24 && abs32(velocity) > 650) {
						dir := 1
						if m.dragY > 0 {
							dir = -1
						}
						a.mobileTurn(dir, c.Now())
					}
				}
				if m.turn == 0 {
					m.dragX, m.dragY, m.axis = 0, 0, 0
					offset.Animate(0, mobileGlide)
				}
			}
		})
		pager.Children(func() {
			for _, dir := range []int{-1, 0, 1} {
				ui.DynamicOn(func() *music.Track {
					a.ps.queueRev.Get()
					a.settingsRev.Get()
					current := a.ps.track.Get()
					if dir == 0 {
						return current
					}
					if a.lowOverhead() {
						return nil
					}
					tr, _ := a.mobileNeighbor(dir)
					return tr
				}, func(tr *music.Track) {
					if dir != 0 && tr == nil {
						return
					}
					ui.Box().Key(dir).Style(sty.Position(sty.Absolute), sty.Top(func() float32 { return float32(dir) * height() }), sty.Left(0), sty.Right(0), sty.Height(height), sty.Overflow(sty.Clip),
						ui.LivePose(func() sty.Transform { return sty.Transform{Y: offset.Get() + hint.Get()} })).Children(func() { a.mobileTrack(tr, dir == 0, width, height) })
				})
			}
		})
		ui.Column().Key("mobile-dock").Style(sty.Position(sty.Absolute), sty.Bottom(0), sty.Left(0), sty.Right(0), sty.Height(144), sty.PaddingX(24)).Children(func() { a.mobileProgress(); a.mobileTransport(); a.mobileModebar() })
		a.mobileTop(root)
	})
}

func (a *app) mobileNight(tr *music.Track) sty.Color {
	a.settingsRev.Get()
	if a.lowOverhead() || tr == nil {
		return sty.Hex("#1e2a47")
	}
	p := artPalFor(tr.Album.Name + tr.Name + tr.ID)
	if art := a.art.watch(sized(tr.Album.ImageURL, 600), true); art != nil && !art.failed {
		return art.tint.Mix(sty.Hex("#151824"), .68)
	}
	// The listening surface uses white text even when a generated cover uses
	// a pastel palette. Give fallback art the same dark treatment as real art.
	return p.bg.Mix(sty.Hex("#151824"), .68)
}

func (a *app) mobileTrack(tr *music.Track, active bool, w, h func() float32) {
	art := ui.NewMemo(func() *artwork {
		a.settingsRev.Get()
		if tr == nil {
			return nil
		}
		return a.art.watch(sized(tr.Album.ImageURL, 600), !a.lowOverhead())
	})
	bg := func() sty.Color { art.Get(); a.settingsRev.Get(); return a.mobileNight(tr) }
	box := ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(bg))
	ui.Effect(func() { a.settingsRev.Get(); box.Repaint() })
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		if a.lowOverhead() {
			return
		}
		p.Fill(ui.Rect{X: r.X + r.W*.44, Y: r.Y - r.H*.09, W: r.W * .8, H: r.W * .8}, white.Alpha(.05), r.W*.4)
		p.Fill(ui.Rect{X: r.X - r.W*.3, Y: r.Y + r.H - r.W*.65, W: r.W * .98, H: r.W * .49 * 2}, white.Alpha(.065), r.W*.49)
	})
	box.Children(func() {
		ui.Show(func() bool {
			a.settingsRev.Get()
			return active && tr != nil && !a.lowOverhead() && a.settings.backdropIndex() != 0
		}, func() {
			a.backdrop(art.Get, func() sty.Color {
				if ar := art.Get(); ar != nil && !ar.failed {
					return ar.tint
				}
				return bg()
			})
		})
		if tr == nil {
			ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Align(sty.Center), sty.Justify(sty.Center), sty.Gap(18)).Children(func() {
				tideLogo(64)
				ui.Text(T("Let music become your tide")).Style(sty.FontSize(22), sty.FontWeight(sty.Bold))
				ui.Text(T("Choose music from the side menu\nSwipe up for next, down for previous")).Style(sty.FontSize(13), sty.TextColor(white.Alpha(.5)), sty.TextAlign(sty.Center))
			})
			return
		}
		morph := a.mobileAnimateTo(func() float32 {
			a.settingsRev.Get()
			if a.effectivePane() == paneStage {
				return 1
			}
			return 0
		}, mobileMorph)
		bh := func() float32 { return max(100, h()-196) }
		cv := func() float32 { return min(w()-56, max(144, bh()*.45)) }
		coverSize := func() float32 { return lerp(cv(), 44, morph.Get()) }
		body := ui.Box().Key("mobile-track-body").Style(sty.Position(sty.Absolute), sty.Top(52), sty.Left(0), sty.Right(0), sty.Height(bh))
		body.Children(func() {
			ui.Show(func() bool { return active && morph.Get() < .99 }, func() {
				ui.Box().Key("mobile-lyrics").Style(sty.Position(sty.Absolute), sty.Top(func() float32 { return cv() + 104 }), sty.Bottom(0), sty.Left(0), sty.Right(0), ui.LiveOpacity(func() float32 { return 1 - morph.Get() })).Children(func() { a.mobileLyrics(tr, w, func() float32 { return max(48, bh()-cv()-104) }) })
			})
			ui.Show(func() bool { return active && morph.Get() > .01 }, func() {
				ui.Column().Key("mobile-stage").Style(sty.Position(sty.Absolute), sty.Top(0), sty.Bottom(72), sty.Left(0), sty.Right(0), ui.LiveOpacity(morph), ui.LivePose(func() sty.Transform { return sty.Transform{Y: 20 * (1 - morph.Get())} })).Children(func() { a.stage(tr, func() sty.Color { return artPalFor(tr.ID).accent }) })
			})
			cover := ui.Box().Key("mobile-cover").Style(sty.Position(sty.Absolute), sty.Left(func() float32 { return lerp(28, 24, morph.Get()) }), sty.Top(func() float32 { return lerp(4, bh()-60, morph.Get()) }),
				sty.Width(coverSize), sty.Height(coverSize), sty.Radius(func() float32 { return lerp(32, 12, morph.Get()) }), sty.Overflow(sty.Clip))
			shadowFloat(cover, a.pal)
			if active {
				scale := a.mobileAnimateTo(func() float32 {
					if a.ps.playing.Get() {
						return 1
					}
					return lerp(.93, 1, morph.Get())
				}, ui.Snappy)
				cover.Style(ui.LivePose(func() sty.Transform { return sty.Transform{Scale: scale.Get()} })).OnClick(a.pl.TogglePlay)
			}
			cover.Children(func() {
				ui.DynamicOn(func() string {
					a.settingsRev.Get()
					if a.lowOverhead() {
						return ""
					}
					return a.settings.PlayerStyle
				}, func(style string) {
					if style != "" {
						a.retroPlayer(style, tr, art.Get, coverSize, bg)
						return
					}
					a.coverSeeded(tr.Album.ImageURL, tr.ID, 600, ui.Untrack(coverSize), 32).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Radius(func() float32 { return lerp(32, 12, morph.Get()) }))
				})
			})
			ui.Column().Key("mobile-meta").Style(sty.Position(sty.Absolute), sty.Left(func() float32 { return lerp(28, 80, morph.Get()) }), sty.Right(func() float32 { return lerp(138, 108, morph.Get()) }),
				sty.Top(func() float32 { return lerp(cv()+22, bh()-57, morph.Get()) }), sty.Gap(func() float32 { return lerp(4, 1, morph.Get()) })).Children(func() {
				ui.Text(tr.Name).Style(sty.FontSize(func() float32 { return lerp(28, 15.5, morph.Get()) }), sty.FontWeight(800), sty.SingleLine(true))
				ui.Text(tr.ArtistNames()).Style(sty.FontSize(func() float32 { return lerp(15, 12, morph.Get()) }), sty.TextColor(white.Alpha(.6)), sty.SingleLine(true))
			})
			ui.Row().Style(sty.Position(sty.Absolute), sty.Right(16), sty.Top(func() float32 { return lerp(cv()+26, bh()-60, morph.Get()) }), sty.Align(sty.Center)).Children(func() {
				ui.Show(func() bool { return morph.Get() < .95 }, func() {
					iconButton(iconComment, 21, white.Alpha(.78), T("Comments")).Style(sty.Width(func() float32 { return 44 * (1 - morph.Get()) }), sty.Height(44), ui.LiveOpacity(func() float32 { return 1 - morph.Get() })).Disabled(!active).OnClick(func() { a.mobileOpenSong("comments", tr) })
				})
				if active {
					a.likeButton(tr, 23, white.Alpha(.78)).Style(sty.Width(44), sty.Height(44))
					iconButton(iconMore, 21, white.Alpha(.78), T("More")).Style(sty.Width(44), sty.Height(44)).OnClick(func() { a.mobileOpenSong("song", tr) })
				}
			})
		})
	})
}

func (a *app) mobileLyrics(tr *music.Track, w, h func() float32) {
	linesFn := func() []lyrics.Line { a.ps.lyricsRev.Get(); lines, _ := a.pl.Lyrics(); return lines }
	cur := a.watchTimedIndex(linesFn, nil)
	ui.Watch(func() bool { a.settingsRev.Get(); return !a.lowOverhead() }, func(on, _ bool) {
		if on {
			a.commentsFor(tr)
		}
	})
	q := a.quietShown(tr, func() ([]lyrics.Line, bool) { a.ps.lyricsRev.Get(); return a.pl.Lyrics() })
	ui.Show(q.quiet, func() {
		ui.Column().Style(sty.Padding(24, 28), sty.Gap(12)).Children(func() {
			ui.Text(func() string {
				if cm := q.cm.Get(); cm != nil {
					return cm.Text
				}
				return ""
			}).Style(sty.FontSize(20), sty.FontWeight(600), sty.TextColor(white.Alpha(.9)))
			ui.Text(func() string {
				if cm := q.cm.Get(); cm != nil {
					return cm.Author
				}
				return ""
			}).Style(sty.FontSize(12), sty.TextColor(white.Alpha(.5)))
		})
	}, func() {
		ui.DynamicOn(a.ps.lyricsRev.Get, func(int) {
			lines, loaded := a.pl.Lyrics()
			if len(lines) == 0 {
				label := T("No lyrics. Enjoy the music.")
				if !loaded {
					label = T("Loading…")
				}
				ui.Text(label).Style(sty.FontSize(22), sty.FontWeight(800), sty.TextColor(white.Alpha(.4)), sty.Padding(26, 28))
				return
			}
			layout := ui.NewMemoFunc(func() (out [][2]float32) {
				y := float32(0)
				for _, line := range lines {
					lh := max(29, ui.ShapeText(line.Text, sty.Of(sty.FontSize(22), sty.FontWeight(800)), w()-52).Height) + 14
					if line.Translation != "" {
						lh += max(19, ui.ShapeText(line.Translation, sty.Of(sty.FontSize(13.5), sty.FontWeight(600)), w()-52).Height) + 2
					}
					out = append(out, [2]float32{y, lh})
					y += lh
				}
				return
			}, nil)
			follow := a.mobileAnimateTo(func() float32 {
				l := layout.Get()
				i := min(len(l)-1, max(0, cur.Get()))
				return h()*.34 - l[i][0] - l[i][1]/2
			}, ui.Animation{Duration: 650 * time.Millisecond})
			ui.Box().Key(tr.Source+tr.ID).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Overflow(sty.Clip)).Children(func() {
				for i, line := range lines {
					alpha := func() float32 {
						d := abs32(float32(i - cur.Get()))
						f := float32(.14)
						switch int(d) {
						case 0:
							f = 1
						case 1:
							f = .42
						case 2:
							f = .34
						case 3:
							f = .27
						case 4:
							f = .2
						}
						l := layout.Get()[i]
						y := l[0] + follow.Get()
						hh := h()
						return f * min(float32(1), max(float32(0), (y+l[1])/(hh*.22))) * min(float32(1), max(float32(0), (hh-y)/(hh*.28)))
					}
					row := ui.ButtonBase().Key(i).Style(sty.Direction(sty.Vertical), sty.Align(sty.Start), sty.Position(sty.Absolute), sty.Left(28), sty.Right(24),
						sty.Top(func() float32 { return layout.Get()[i][0] }), sty.Height(func() float32 { return layout.Get()[i][1] }), sty.Padding(7, 0), sty.Gap(2), sty.TextColor(white),
						ui.LiveOpacity(alpha), ui.LivePose(func() sty.Transform { return sty.Transform{Y: follow.Get()} }), sty.Invisible(func() bool { return abs32(float32(i-cur.Get())) > 9 }), sty.Blur(func() float32 {
							a.settingsRev.Get()
							d := abs32(float32(i - cur.Get()))
							if a.lowOverhead() || d < 2 {
								return 0
							}
							return min(2.6, (d-1)*.6)
						})).Label(line.Text)
					row.Children(func() {
						ui.Text(line.Text).Style(sty.FontSize(22), sty.FontWeight(800), sty.LineHeight(1.32))
						if line.Translation != "" {
							ui.Text(line.Translation).Style(sty.FontSize(13.5), sty.FontWeight(600), sty.TextColor(white.Alpha(.72)))
						}
					})
					row.OnClick(func() {
						a.pl.Seek(line.At)
						if !a.pl.Playing() {
							a.pl.TogglePlay()
						}
					})
				}
			})
		})
	})
}

func (a *app) mobileTop(root ui.Element) {
	shown := a.observeImmersiveInput(root)
	bar := ui.Row().Key("mobile-top").Style(sty.Position(sty.Absolute), sty.Top(0), sty.Left(8), sty.Right(8), sty.Height(52), sty.Align(sty.Center),
		ui.LiveOpacity(func() float32 {
			if a.effectivePane() == paneStage && a.ps.playing.Get() && !shown.Get() {
				return 0
			}
			return 1
		})).IgnoreInput(func() bool { return a.effectivePane() == paneStage && a.ps.playing.Get() && !shown.Get() })
	bar.Children(func() {
		ui.Row().Style(sty.Width(92)).Children(func() {
			iconButton(iconMenu, 22, white.Alpha(.78), T("Navigation")).Style(sty.Width(44), sty.Height(44)).OnClick(func() { a.mobileNav.Set(true) })
		})
		ui.Column().Style(sty.Grow(1), sty.MinWidth(0), sty.Align(sty.Center), sty.Justify(sty.Center)).Children(func() {
			ui.Text(func() string {
				a.libSig.Get()
				origin := a.name()
				if tr := a.ps.track.Get(); tr != nil {
					if lib := a.trackLib(tr); lib != nil {
						origin = lib.name()
					}
				}
				return Tf("From “%s”", origin)
			}).Style(sty.FontSize(13), sty.FontWeight(700), sty.SingleLine(true))
		})
		ui.Row().Style(sty.Width(92), sty.Justify(sty.End)).Children(func() {
			ui.Show(func() bool {
				a.libSig.Get()
				a.settingsRev.Get()
				return a.effectivePane() == paneLyrics && a.can("search")
			}, func() {
				iconButton(iconSearch, 21, white.Alpha(.78), T("Search")).Style(sty.Width(44), sty.Height(44), sty.NoShrink(true)).OnClick(func() { a.open(route{page: pageSearch}); a.history = nil })
			})
			ui.Show(func() bool { a.settingsRev.Get(); return a.effectivePane() == paneStage }, func() {
				iconButton(iconSparkles, 21, white.Alpha(.78), T("Stage Style")).Style(sty.Width(44), sty.Height(44)).OnClick(func() { a.mobileOpen("stage") })
			})
			iconButton(iconQueue, 22, white.Alpha(.78), T("Queue")).Style(sty.Width(44), sty.Height(44)).OnClick(func() { a.mobileOpen("queue") })
		})
	})
}

func (a *app) mobileProgress() {
	ui.Column().Style(sty.Height(40)).Children(func() {
		a.scrubber(&a.npScrub, white.Alpha(.18), white, 24, true).Key("mobile-progress")
		ui.Row().Style(sty.Height(14), sty.Align(sty.Center)).Children(func() {
			ui.Text(func() string { return clock(a.ps.pos.Get()) }).Style(sty.FontSize(11), sty.TextColor(white.Alpha(.5)))
			ui.Spacer()
			ui.DynamicOn(a.ps.stream.Get, func(s *music.Stream) { qualityBadge(s) })
			ui.Spacer()
			ui.Text(func() string { return "-" + clock(max(time.Duration(0), a.ps.dur.Get()-a.ps.pos.Get())) }).Style(sty.FontSize(11), sty.TextColor(white.Alpha(.5)))
		})
	})
}

func (a *app) mobileTransport() {
	c := ui.Current()
	fg := sty.Hex("#f3efe7")
	dim := white.Alpha(.45)
	ui.Row().Style(sty.Height(60), sty.Margin(4, 0, 0, 0), sty.Gap(func() float32 { return min(float32(12), max(float32(4), (c.Size().Get().Width-308)/4)) }), sty.Justify(sty.Center), sty.Align(sty.Center)).Children(func() {
		iconButton(iconShuffle, 20, dim, T("Shuffle")).Style(sty.Width(44), sty.Height(44), sty.TextColor(func() sty.Color {
			if a.ps.shuffle.Get() {
				return white
			}
			return dim
		})).OnClick(a.pl.ToggleShuffle)
		iconButton(iconPrev, 24, white, T("Previous")).Style(sty.Width(48), sty.Height(48), sty.Background(white.Alpha(.1))).OnClick(func() { a.mobileTurn(-1, c.Now()) })
		playButton(a.ps.playing.Get, 28, sty.Hex("#1e2a47")).Style(sty.Width(76), sty.Height(56), sty.Radius(28), sty.Background(fg), sty.TextColor(func() sty.Color { return a.mobileNight(a.ps.track.Get()) })).OnClick(a.pl.TogglePlay)
		iconButton(iconNext, 24, white, T("Next")).Style(sty.Width(48), sty.Height(48), sty.Background(white.Alpha(.1))).OnClick(func() { a.mobileTurn(1, c.Now()) })
		iconButtonDyn(func() *ui.SVG {
			if a.ps.repeat.Get() == player.RepeatOne {
				return iconRepeat1
			}
			return iconRepeat
		}, 20, func() sty.Color {
			if a.ps.repeat.Get() != player.RepeatOff {
				return white
			}
			return dim
		}, func() string { return T("Repeat") }).Style(sty.Width(44), sty.Height(44)).OnClick(a.pl.CycleRepeat)
	})
}

func (a *app) mobileModebar() {
	ui.Row().Style(sty.Height(32), sty.Margin(4, 0, 0, 0), sty.Justify(sty.Center), sty.Gap(34)).Children(func() {
		for _, mode := range []struct {
			pane  int
			label string
		}{{paneLyrics, T("Lyrics")}, {paneStage, T("Stage")}} {
			ui.Show(func() bool { a.settingsRev.Get(); return !a.lowOverhead() || mode.pane != paneStage }, func() {
				on := func() bool { a.settingsRev.Get(); return a.effectivePane() == mode.pane }
				col := func() sty.Color {
					if on() {
						return white.Alpha(.95)
					}
					return white.Alpha(.32)
				}
				b := ui.ButtonBase().Key(mode.pane).Style(sty.Height(32), sty.PaddingX(4), sty.Gap(5), sty.Align(sty.Center), sty.TextColor(col)).Label(mode.label)
				b.Children(func() {
					a.mobileModeGlyph(mode.pane, false, col, on)
					ui.Text(mode.label).Style(sty.FontSize(12.5), sty.FontWeight(700), sty.LetterSpacing(1.6))
					a.mobileModeGlyph(mode.pane, true, col, on)
				})
				b.OnClick(func() { a.choosePane(mode.pane) })
			})
		}
	})
}

func (a *app) mobileModeGlyph(pane int, right bool, col func() sty.Color, on func() bool) {
	el := ui.Box().Style(sty.Width(10), sty.Height(13))
	ui.Effect(func() { a.ps.playing.Get(); a.settingsRev.Get(); on(); el.Repaint() })
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		color := ui.Untrack(col)
		if pane == paneLyrics {
			if right {
				p.Line(r.X+1, r.Y+11, r.X+7, r.Y+11, 1.5, color)
				p.Line(r.X+7, r.Y+4, r.X+7, r.Y+11, 1.5, color)
			} else {
				p.Line(r.X+3, r.Y+2, r.X+9, r.Y+2, 1.5, color)
				p.Line(r.X+3, r.Y+2, r.X+3, r.Y+9, 1.5, color)
			}
			return
		}
		live := ui.Untrack(on) && a.pl.Playing() && !a.lowOverhead() && !p.ReduceMotion()
		for i, k := range []float32{.4, .9, .6} {
			if live {
				k = .2 + .8*float32((math.Sin(float64(p.Now().UnixMilli())/180+float64(i)*1.4)+1)/2)
			}
			hh := 13 * k
			p.Fill(ui.Rect{X: r.X + float32(i)*4, Y: r.Y + (13-hh)/2, W: 2, H: hh}, color, 1)
		}
		if live {
			p.RepaintAfter(32 * time.Millisecond)
		}
	})
}

func (a *app) mobileMini() {
	c := ui.Current()
	ui.Row().Key("mobile-mini").Style(sty.Height(54), sty.NoShrink(true), sty.Margin(6, 14), sty.Padding(0, 6, 0, 7), sty.Radius(27), sty.Background(func() sty.Color { return a.mobileNight(a.ps.track.Get()) }), sty.TextColor(white), sty.Gap(0)).Children(func() {
		b := ui.ButtonBase().Key("mobile-return").Style(sty.Height(54), sty.Grow(1), sty.MinWidth(0), sty.Gap(11), sty.Align(sty.Center)).Label(T("Now Playing"))
		b.Children(func() {
			ui.DynamicOn(a.ps.track.Get, func(tr *music.Track) {
				if tr == nil {
					return
				}
				cov := a.coverSeeded(tr.Album.ImageURL, tr.ID, 120, 40, 20)
				angle := ui.NewSignal(float32(0))
				loop := ui.OnFrame(func(f ui.Frame) bool { angle.Set(float32(f.Now.UnixMilli()%14000) / 14000 * 360); return true })
				loop.Stop()
				ui.Watch(func() bool {
					a.settingsRev.Get()
					return a.ps.playing.Get() && !a.lowOverhead() && !c.Preferences().ReduceMotion
				}, func(live, _ bool) {
					if live {
						loop.Start()
					} else {
						loop.Stop()
					}
				})
				cov.Style(sty.Rotate(angle))
			})
			ui.Column().Style(sty.Grow(1), sty.MinWidth(0), sty.Gap(3)).Children(func() {
				ui.Text(func() string {
					if tr := a.ps.track.Get(); tr != nil {
						return tr.Name
					}
					return T("Now Playing")
				}).Style(sty.FontSize(14), sty.FontWeight(700), sty.SingleLine(true))
				ui.Text(func() string {
					if tr := a.ps.track.Get(); tr != nil {
						return tr.ArtistNames()
					}
					return "MYTide"
				}).Style(sty.FontSize(11.5), sty.TextColor(white.Alpha(.6)), sty.SingleLine(true))
			})
		})
		b.OnClick(a.mobileHomeReturn)
		play := playButton(a.ps.playing.Get, 17, white).Style(sty.Width(44), sty.Height(44), sty.NoShrink(true))
		ui.Effect(func() { a.ps.pos.Get(); a.ps.dur.Get(); play.Repaint() })
		play.DrawOver(func(p *ui.Painter, r ui.Rect) {
			fraction := float32(0)
			if d := a.pl.Duration(); d > 0 {
				fraction = float32(a.pl.Position()) / float32(d)
			}
			x, y, radius := r.X+r.W/2, r.Y+r.H/2, min(r.W, r.H)/2-5
			p.StrokePath(new(ui.Path).Circle(x, y, radius), 2.5, white.Alpha(.18))
			k := radius * .5522847498
			path := new(ui.Path).MoveTo(x, y-radius).CubeTo(x+k, y-radius, x+radius, y-k, x+radius, y).CubeTo(x+radius, y+k, x+k, y+radius, x, y+radius).CubeTo(x-k, y+radius, x-radius, y+k, x-radius, y).CubeTo(x-radius, y-k, x-k, y-radius, x, y-radius).Close()
			p.StrokePath(path.Trim(0, clamp01(fraction)), 2.5, white)
		})
		play.OnClick(a.pl.TogglePlay)
		iconButton(iconNext, 22, white, T("Next")).Style(sty.Width(44), sty.Height(44), sty.NoShrink(true)).OnClick(a.pl.Next)
	})
}
