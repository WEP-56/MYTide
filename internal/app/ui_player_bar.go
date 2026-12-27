package app

import (
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"mygo-music/internal/music"
	"mygo-music/internal/player"
	"time"
)

type barSlot struct {
	x, y, w, h float32
	visible    bool
}
type barLayout struct {
	mode  int
	slots map[string]barSlot
}

// Breakpoints use the pill's actual available width, not the window width.
// Every stage reserves its controls first; only song text gives up space.
func playerLayout(w float32) barLayout {
	l := barLayout{slots: map[string]barSlot{}}
	put := func(k string, x, y, width, height float32) { l.slots[k] = barSlot{x, y, width, height, true} }
	if w >= 720 {
		l.mode = 2
		center := min(float32(420), max(280, w*0.38))
		cx := (w - center) / 2
		put("info", 14, 14, max(60, cx-58), 60)
		put("like", cx-42, 27, 32, 32)
		put("progress", cx, 60, center, 18)
		x := w/2 - 116
		for i, k := range []string{"shuffle", "prev", "play", "next", "repeat"} {
			widths := []float32{36, 40, 48, 40, 36}
			offsets := []float32{0, 42, 88, 142, 188}
			put(k, x+offsets[i], 8+(48-widths[i])/2, widths[i], widths[i])
		}
		put("lyrics", w-194, 27, 32, 32)
		put("queue", w-160, 27, 32, 32)
		put("volume", w-126, 27, 32, 32)
		put("slider", w-88, 33, 72, 20)
	} else if w >= 480 {
		l.mode = 1
		put("info", 12, 10, w-312, 48)
		x := w - 290
		for i, k := range []string{"shuffle", "prev", "play", "next", "repeat"} {
			widths := []float32{30, 32, 44, 32, 30}
			offsets := []float32{0, 34, 72, 122, 158}
			put(k, x+offsets[i], 10+(44-widths[i])/2, widths[i], widths[i])
		}
		put("queue", w-84, 16, 32, 32)
		put("volume", w-46, 16, 32, 32)
		put("progress", 14, 62, w-28, 18)
	} else {
		l.mode = 0
		put("info", 10, 10, max(48, w-152), 48)
		put("play", w-132, 12, 40, 40)
		put("next", w-86, 16, 32, 32)
		put("queue", w-44, 16, 32, 32)
		put("progress", 12, 62, w-24, 18)
	}
	return l
}

func (a *app) playerBar(d *playbackDock) {
	c := ui.Current()
	p, pl := a.pal, a.pl
	width := ui.NewMemo(func() float32 {
		if d != nil {
			return c.Size().Get().Width
		}
		return min(1120, max(0, c.Size().Get().Width-a.sideWidth()-32))
	})
	layout := ui.NewMemoFunc(func() barLayout {
		if d != nil {
			return dockLayout(width.Get())
		}
		return playerLayout(width.Get())
	}, nil)
	colors := ui.NewMemo(func() tideArtPal {
		tr := a.ps.track.Get()
		a.settingsRev.Get()
		if d != nil {
			return tideArtPal{}
		}
		if tr != nil {
			a.art.watch(sized(tr.Album.ImageURL, 600), false)
		}
		return a.currentArtPal()
	})
	accent := func() sty.Color {
		if d != nil {
			return d.accent.Get()
		}
		if c.Theme().Dark {
			return colors.Get().soft
		}
		return colors.Get().deep
	}
	playBG := func() sty.Color {
		if d != nil {
			return accent()
		}
		if a.ps.track.Get() == nil {
			return p.tint
		}
		return colors.Get().accent
	}
	wrap := ui.Row().Key("player-wrap").Style(sty.Justify(sty.Center)).PassThrough(true)
	if d != nil {
		wrap.Style(sty.Height(dockHeight), sty.NoShrink(true))
	} else {
		wrap.Style(sty.Position(sty.Absolute), sty.Left(16), sty.Right(16), sty.Bottom(12), sty.Height(88))
	}
	wrap.Children(func() {
		pill := ui.Box().Key("player-pill").Style(sty.Width(width))
		if d != nil {
			pill.Style(sty.Height(dockHeight), sty.Background(d.bg.Get))
		} else {
			pill.Style(sty.Height(88), sty.Radius(30), sty.Background(p.card), sty.BorderWidth(.5), sty.BorderColor(p.hairline))
			shadowFloat(pill, p)
		}
		pill.ContextMenu(func(m *ui.Menu) {
			if tr := a.ps.track.Peek(); tr != nil {
				a.songItems(tr, "")(m)
			}
		})
		slot := func(key string, draw func(ui.Element)) {
			target := ui.NewMemo(func() barSlot {
				v, ok := layout.Get().slots[key]
				if !ok {
					return barSlot{width.Get() / 2, 20, 32, 32, false}
				}
				return v
			})
			motion := ui.Animation{Duration: 240 * time.Millisecond, Ease: ui.EaseInOut}
			x := ui.AnimateTo(func() float32 { return target.Get().x }, motion)
			y := ui.AnimateTo(func() float32 { return target.Get().y }, motion)
			sw := ui.AnimateTo(func() float32 { return target.Get().w }, motion)
			sh := ui.AnimateTo(func() float32 { return target.Get().h }, motion)
			opacity := ui.AnimateTo(func() float32 { return b2f(target.Get().visible) }, motion)
			e := ui.Box().Key(key).Style(sty.Position(sty.Absolute),
				sty.Left(func() float32 { return min(max(0, width.Get()-sw.Get()), max(0, x.Get())) }), sty.Top(y.Get),
				sty.Width(func() float32 { return min(width.Get(), max(0, sw.Get())) }), sty.Height(sh.Get),
				ui.LiveOpacity(func() float32 { return smoothstep(.7, 1, opacity.Get()) }), sty.Invisible(func() bool { return !target.Get().visible && opacity.Get() < .001 })).IgnoreInput(func() bool { return !target.Get().visible }).AccessHidden(func() bool { return !target.Get().visible })

			draw(e)
		}
		pill.Children(func() {
			slot("info", func(e ui.Element) {
				e.Children(func() {
					b := ui.ButtonBase().Key("info").Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Gap(12), sty.Align(sty.Center)).Label(T("Open Now Playing")).Disabled(func() bool { return a.ps.track.Get() == nil })
					if d != nil {
						b.Style(sty.Reverse(true))
					}
					b.OnClick(func() {
						if d != nil {
							a.queueOpen.Set(false)
						}
						a.nowPlaying.Set(true)
					})
					b.Children(func() {
						coverSize := func() float32 {
							if d == nil && layout.Get().mode == 2 {
								return 60
							}
							return 48
						}
						radius := float32(18)
						align := sty.Start
						if d != nil {
							radius = 10
							align = sty.End
						}
						ui.Box().Key("mini-cover").Style(sty.Width(coverSize), sty.Height(coverSize), sty.NoShrink(true)).Children(func() {
							ui.DynamicOn(a.ps.track.Get, func(tr *music.Track) {
								if tr != nil {
									a.coverFillSeeded(tr.Album.ImageURL, tr.Album.ID+tr.Album.Name+tr.Name+tr.ID, 120, radius)
								} else {
									ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Radius(radius), sty.Background(p.card2), sty.Align(sty.Center), sty.Justify(sty.Center)).Children(func() { ui.Icon(iconNote).Style(sty.Width(20), sty.Height(20), sty.TextColor(p.faint)) })
								}
							})
						})
						ui.Column().Style(sty.Grow(1), sty.Shrink(1), sty.MinWidth(0), sty.Gap(3), sty.Align(align)).Children(func() {
							ui.Text(func() string {
								if tr := a.ps.track.Get(); tr != nil {
									return tr.Name
								}
								return T("Not Playing")
							}).Style(sty.FontSize(14), sty.FontWeight(sty.Bold), sty.SingleLine(true))
							ui.Text(func() string {
								if a.ps.loading.Get() {
									return T("Buffering…")
								}
								if e := a.ps.err.Get(); e != "" {
									return e
								}
								if tr := a.ps.track.Get(); tr != nil {
									return tr.ArtistNames()
								}
								return ""
							}).Style(sty.FontSize(12), sty.TextColor(p.muted), sty.SingleLine(true))
						})
					})
				})
			})
			slot("like", func(e ui.Element) {
				e.Children(func() {
					ui.DynamicOn(a.ps.track.Get, func(tr *music.Track) {
						if tr != nil {
							a.likeButton(tr, 16, p.muted)
						}
					})
				})
			})
			prev, next, playSize := iconPrev, iconNext, float32(22)
			if d != nil {
				prev, next, playSize = dockPrev, dockNext, 18
			}
			button := func(key string, icon func() *ui.SVG, label string, color func() sty.Color, action func()) {
				slot(key, func(e ui.Element) {
					e.Children(func() {
						size := float32(18)
						if d != nil {
							size = 16
						}
						iconButtonDyn(icon, size, color, func() string {
							if key == "lyrics" {
								if tr := a.ps.track.Get(); tr != nil && tr.ShowID != "" {
									return T("About This Episode")
								}
							}
							return label
						}).Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).OnClick(action)
					})
				})
			}
			button("shuffle", func() *ui.SVG { return iconShuffle }, T("Shuffle"), func() sty.Color {
				if a.ps.shuffle.Get() {
					return accent()
				}
				return p.muted
			}, pl.ToggleShuffle)
			button("prev", func() *ui.SVG { return prev }, T("Previous"), func() sty.Color { return p.muted }, pl.Prev)
			slot("play", func(e ui.Element) {
				e.Children(func() {
					b := playButton(a.ps.playing.Get, playSize, p.text).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Radius(999), sty.Background(playBG), sty.TextColor(func() sty.Color { return readableOn(c.Theme().Resolve(playBG())) })).OnClick(pl.TogglePlay)
					shadowLift(b, p)
				})
			})
			button("next", func() *ui.SVG { return next }, T("Next"), func() sty.Color { return p.muted }, pl.Next)
			button("repeat", func() *ui.SVG {
				if a.ps.repeat.Get() == player.RepeatOne {
					return iconRepeat1
				}
				return iconRepeat
			}, T("Repeat"), func() sty.Color {
				if a.ps.repeat.Get() != player.RepeatOff {
					return accent()
				}
				return p.muted
			}, pl.CycleRepeat)
			button("lyrics", func() *ui.SVG { return iconMicVocal }, T("Lyrics"), func() sty.Color {
				if d != nil && a.dockLyrics.Get() && !a.queueOpen.Get() {
					return accent()
				}
				return p.muted
			}, func() {
				if d != nil {
					if tr := a.ps.track.Peek(); tr == nil || tr.ShowID == "" {
						a.setDock(!a.dockLyrics.Peek() || a.queueOpen.Peek(), false)
						return
					}
				}
				if a.ps.track.Peek() != nil {
					a.nowPlaying.Set(true)
					if tr := a.ps.track.Peek(); tr != nil && tr.ShowID != "" {
						a.npPane.Set(paneShow)
					} else {
						a.npPane.Set(a.lyricsPaneChosen())
					}
				}
			})
			button("queue", func() *ui.SVG { return iconQueue }, T("Playback Queue"), func() sty.Color {
				if a.queueOpen.Get() {
					return accent()
				}
				return p.muted
			}, func() {
				if d != nil {
					a.setDock(false, !a.queueOpen.Peek())
					return
				}
				a.queueOpen.Set(!a.queueOpen.Peek())
			})
			slot("volume", func(e ui.Element) { e.Children(func() { a.volumeButton(p.muted) }) })
			slot("slider", func(e ui.Element) {
				e.Children(func() {
					if d != nil {
						a.inlineVolumeBar(p.text, p.muted.Alpha(.28), 78)
					} else {
						a.inlineVolumeBar(p.deep, p.card2, 72)
					}
				})
			})
			slot("progress", func(e ui.Element) {
				e.Children(func() {
					ui.Row().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Gap(10), sty.Align(sty.Center)).Children(func() {
						ui.Text(func() string { return clock(a.ps.pos.Get()) }).Style(sty.SingleLine(true), sty.Width(func() float32 { return timeLabelWidth(a.ps.pos.Get()) }), sty.NoShrink(true), sty.FontSize(10.5), sty.FontFeatures("tnum"), sty.TextColor(p.muted), sty.TextAlign(sty.End))
						if d != nil {
							a.scrubberTrack(&a.barScrub, p.muted.Alpha(.28), p.deep, 20, true, 3, d.accent).Style(sty.Grow(1), sty.MinWidth(0))
						} else {
							a.scrubber(&a.barScrub, p.card2, p.deep, 18, true).Style(sty.Grow(1), sty.MinWidth(0))
						}
						ui.Text(func() string { return clock(a.ps.dur.Get()) }).Style(sty.SingleLine(true), sty.Width(func() float32 { return timeLabelWidth(a.ps.dur.Get()) }), sty.NoShrink(true), sty.FontSize(10.5), sty.FontFeatures("tnum"), sty.TextColor(p.muted))
					})
				})
			})
		})
	})
}

// Reserve room for all digits before the progress bar takes the remaining width.
func timeLabelWidth(d time.Duration) float32 { return max(36, float32(len(clock(d)))*7+4) }
