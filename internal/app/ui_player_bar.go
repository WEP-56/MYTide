package app

import (
	"github.com/egoist/mygo/ui"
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

func (a *app) playerBar(c *ui.Context) {
	p, pl := a.pal, a.pl
	tr := pl.Current()
	a.tickTimes(c)
	winW, _ := c.Size()
	width := min(float32(1120), max(0, winW-a.sideWidth()-32))
	layout := playerLayout(width)
	wrap := ui.Row(c.Key("player-wrap")).Absolute().Left(16).Right(16).Bottom(12).Height(88).Justify(ui.Center).PassThrough()
	wrap.Children(func() {
		pill := ui.Box(c.Key("player-pill")).Width(width).Height(88).Radius(30).Background(p.card).Border(0.5, p.hairline)
		shadowFloat(pill, p)
		if tr != nil {
			pill.ContextMenu(a.songItems(tr, ""))
		}
		accent := p.deep
		playBG := p.tint
		if tr != nil {
			ap := a.currentArtPal()
			playBG = ap.accent
			accent = ap.deep
			if p.dark {
				accent = ap.soft
			}
		}
		// Stable keys keep the same controls, focus and slider state through resizing.
		// Clamp animated boxes to the current width, including during a rapid shrink.
		slot := func(k string, draw func(ui.Element)) {
			target, ok := layout.slots[k]
			if !ok {
				target = barSlot{width / 2, 20, 32, 32, false}
			}
			motion := ui.Animation{Duration: 240 * time.Millisecond, Ease: ui.EaseInOut}
			anim := func(key string, v float32) float32 {
				if c.Preferences().ReduceMotion {
					return pill.Jump(k+key, v)
				}
				return pill.AnimateTo(k+key, v, motion)
			}
			sw := min(width, max(0, anim("w", target.w)))
			sh := anim("h", target.h)
			x := min(max(0, width-sw), max(0, anim("x", target.x)))
			y := anim("y", target.y)
			opacity := anim("opacity", b2f(target.visible))
			if opacity <= 0.001 && !target.visible {
				return
			}
			// Optional buttons fade out before crossing other controls and appear
			// only once their new positions are nearly reached.
			e := ui.Box(c.Key(k)).Absolute().Left(x).Top(y).Size(sw, sh).Opacity(smoothstep(0.7, 1, opacity))
			if !target.visible {
				e.Disabled(true).PassThrough()
			}
			draw(e)
		}
		pill.Children(func() {
			slot("info", func(e ui.Element) {
				e.Children(func() {
					b := ui.ButtonBase(c.Key("info")).Fill().Gap(12).AlignItems(ui.Center).Label(T("Open Now Playing")).Disabled(tr == nil)
					b.Children(func() {
						size := float32(48)
						if layout.mode == 2 {
							size = 60
						}
						if c.Preferences().ReduceMotion {
							size = pill.Jump("cover-size", size)
						} else {
							size = pill.AnimateTo("cover-size", size, ui.Animation{Duration: 240 * time.Millisecond})
						}
						mini := ui.Box(c.Key("mini-cover")).Size(size, size).Shrink(0)
						if r := mini.LayoutBounds(); r.W > 0 {
							a.npFrom = r
						}
						mini.Children(func() {
							if tr != nil {
								a.coverSeeded(c, tr.Album.ImageURL, tr.Album.ID+tr.Album.Name+tr.Name+tr.ID, 120, size, 18)
							} else {
								ui.Box(c).Fill().Radius(18).Background(p.card2).Center().Children(func() { ui.Icon(c, iconNote).Size(20, 20).TextColor(p.faint) })
							}
						})
						ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(3).Children(func() {
							if tr == nil {
								ui.Text(c, T("Not Playing")).FontSize(13).SingleLine().TextColor(p.muted)
								return
							}
							ui.Text(c, tr.Name).FontSize(14).Bold().SingleLine()
							sub := tr.ArtistNames()
							if pl.Loading() {
								sub = T("Buffering…")
							} else if pl.Err() != "" {
								sub = pl.Err()
							}
							ui.Text(c, sub).FontSize(12).TextColor(p.muted).SingleLine()
						})
					})
					if b.Clicked() {
						a.nowPlaying = true
					}
				})
			})
			slot("like", func(e ui.Element) {
				e.Children(func() {
					if tr != nil {
						a.likeButton(c, tr, 16, p.muted)
					}
				})
			})
			button := func(k string, icon *ui.SVG, label string, col ui.Color, fn func()) {
				slot(k, func(e ui.Element) {
					e.Children(func() {
						b := iconButton(c.Key(k), icon, 18, col, label).Fill()
						if b.Clicked() {
							fn()
						}
					})
				})
			}
			shuffle := p.muted
			if pl.Shuffle() {
				shuffle = accent
			}
			button("shuffle", iconShuffle, T("Shuffle"), shuffle, pl.ToggleShuffle)
			button("prev", iconPrev, T("Previous"), p.muted, pl.Prev)
			slot("play", func(e ui.Element) {
				e.Children(func() {
					b := playButton(c.Key("play"), pl.Playing(), 22, readableOn(playBG)).Fill().Radius(999).Background(playBG)
					shadowLift(b, p)
					if b.Clicked() {
						pl.TogglePlay()
					}
				})
			})
			button("next", iconNext, T("Next"), p.muted, pl.Next)
			rep, repCol := iconRepeat, p.muted
			if pl.Repeat() != player.RepeatOff {
				repCol = accent
			}
			if pl.Repeat() == player.RepeatOne {
				rep = iconRepeat1
			}
			button("repeat", rep, T("Repeat"), repCol, pl.CycleRepeat)
			lyricsLabel := T("Lyrics")
			if tr != nil && tr.ShowID != "" {
				lyricsLabel = T("About This Episode")
			}
			button("lyrics", iconMicVocal, lyricsLabel, p.muted, func() {
				if tr != nil {
					a.nowPlaying, a.npPane = true, a.lyricsPaneChosen()
				}
			})
			queueCol := p.muted
			if a.queueOpen {
				queueCol = accent
			}
			button("queue", iconQueue, T("Playback Queue"), queueCol, func() { a.queueOpen = !a.queueOpen })
			slot("volume", func(e ui.Element) { e.Children(func() { a.volumeButton(c, p.muted) }) })
			slot("slider", func(e ui.Element) { e.Children(func() { a.inlineVolumeBar(c, accent, p.card2, 72) }) })
			slot("progress", func(e ui.Element) {
				e.Children(func() {
					ui.Row(c).Fill().Gap(10).AlignItems(ui.Center).Children(func() {
						ui.Text(c, clock(pl.Position())).SingleLine().Width(timeLabelWidth(pl.Position())).Shrink(0).FontSize(10.5).FontFeatures("tnum").TextColor(p.muted).TextAlign(ui.End)
						a.scrubber(c.Key("bar-scrub"), &a.barScrub, p.card2, accent, 18, accent).Grow(1).MinWidth(0)
						ui.Text(c, clock(pl.Duration())).SingleLine().Width(timeLabelWidth(pl.Duration())).Shrink(0).FontSize(10.5).FontFeatures("tnum").TextColor(p.muted)
					})
				})
			})
		})
	})
}

// Reserve room for all digits before the progress bar takes the remaining width.
func timeLabelWidth(d time.Duration) float32 { return max(36, float32(len(clock(d)))*7+4) }
