package app

import (
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"time"
)

// Skeletons stand in for what is loading: gray blocks in its shape, which
// it takes the place of without moving anything, and over them a lighter
// band sweeping, across all the blocks of a view in step.

// shimmer is how the blocks of a skeleton look.
type shimmer struct {
	base, sheen sty.Color
	span        func() float32 // the width the band crosses: the window's
}

const (
	shimmerPeriod = 1600 * time.Millisecond
	shimmerSweep  = 1100 * time.Millisecond // of the period, the band crossing; then it rests
	shimmerBand   = 260                     // DIPs
)

var (
	pageShimmerBase  = sty.LightDark(sty.RGBA(0, 0, 0, 0.06), white.Alpha(0.07))
	pageShimmerSheen = sty.LightDark(sty.RGBA(0, 0, 0, 0.022), white.Alpha(0.13))
)

// pageShimmer is the shimmer of the pages, on their background.
func (a *app) pageShimmer() shimmer {
	return shimmer{base: pageShimmerBase, sheen: pageShimmerSheen}.in()
}

// npShimmer is the shimmer over the now playing view's backdrop.
func npShimmer() shimmer {
	return shimmer{base: white.Alpha(0.1), sheen: white.Alpha(0.2)}.in()
}

func (s shimmer) in() shimmer {
	sz := ui.Current().Size()
	s.span = func() float32 { return sz.Peek().Width }
	return s
}

// paint fills r, its corners rounded by radius, as a block of the skeleton.
func (s shimmer) paint(p *ui.Painter, r ui.Rect, radius float32) {
	base := p.Theme().Resolve(s.base)
	sheen := p.Theme().Resolve(s.sheen)
	if p.ReduceMotion() || r.W <= 0 {
		p.Fill(r, base, radius)
		return
	}
	at := time.Duration(p.Now().UnixNano() % int64(shimmerPeriod))
	if at >= shimmerSweep {
		p.Fill(r, base, radius)
		p.RepaintAfter(shimmerPeriod - at)
		return
	}
	p.AnimationFrameRate(60)
	t := float32(at) / float32(shimmerSweep)
	span := float32(1200)
	if s.span != nil {
		span = s.span()
	}
	x := -shimmerBand/2 + t*(span+shimmerBand)
	if x+shimmerBand/2 < r.X || x-shimmerBand/2 > r.X+r.W {
		p.Fill(r, base, radius)
		return
	}
	// The band's place along the block, which it may lie partly beyond.
	along := func(x float32) float32 { return (x - r.X) / r.W }
	p.FillGradient(r, ui.LinearGradient{Angle: 90, Stops: []ui.GradientStop{
		{Color: base, At: along(x - shimmerBand/2)},
		{Color: sheen, At: along(x)},
		{Color: base, At: along(x + shimmerBand/2)},
	}}, radius)
}

// bone is a block of the skeleton, as big as it is laid out.
func (s shimmer) bone(radius float32) ui.Element {
	return ui.Box().Style(sty.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) { s.paint(p, r, radius) })
}

// text is a line of text at size, as tall as the line and as wide as it
// is laid out, its block the height of the letters.
func (s shimmer) text(size, lineHeight float32) ui.Element {
	return ui.Box().Style(sty.NoShrink(true), sty.Height(size*lineHeight)).Draw(func(p *ui.Painter, r ui.Rect) {
		h := size * 0.78
		s.paint(p, ui.Rect{X: r.X, Y: r.Y + (r.H-h)/2, W: r.W, H: h}, h*0.32)
	})
}

// boneWidths vary the lines of a skeleton, as the lengths of what they
// stand for do, as percentages.
var boneWidths = [...]float32{62, 44, 78, 53, 70, 38, 66, 49, 82, 57, 41, 73}

func boneWidth(i int) float32 { return boneWidths[i%len(boneWidths)] }

// Skeletons of the pages, shaped as homePage, trackRows and the cards they
// show.

// homeSkeleton is homePage's cards while they load, or with feature, as
// browseRows starts a source's own Home: the card of its first songs, then a
// row of cards under a title.
func (a *app) homeSkeleton(s shimmer, feature bool) {
	ui.Column().Key("home-skeleton").Style(sty.Padding(0, 12, 0, 12)).Children(func() {
		if !feature {
			a.playlistCardsSkeleton(s, a.columnsPeek(168)*2, 168, false)
			return
		}
		s.bone(dailyRadius).Style(sty.Height(dailyHeight))
		ui.Box().Style(sty.Margin(34, 0, 14, 0)).Children(func() { s.text(19, 1.3).Style(sty.Width(120)) })
		a.playlistCardsSkeleton(s, a.columnsPeek(156), 156, false)
	})
}

// playlistCardsSkeleton is n of playlistCard's cards, in columns at least
// min DIPs wide, with a line for how often they update if freq.
func (a *app) playlistCardsSkeleton(s shimmer, n int, min float32, freq bool) {
	ui.Box().Style(
		sty.Dynamic(func() sty.Attr { return sty.Columns(sty.Repeat(a.columns(min), sty.Fr(1))) }),
		sty.GapX(20), sty.GapY(28),
	).Children(func() {
		for i := range n {
			ui.Column().Key(i).Style(sty.Gap(10), sty.Align(sty.Stretch)).Children(func() {
				s.bone(10).Style(sty.AspectRatio(1))
				ui.Column().Style(sty.Gap(0)).Children(func() {
					s.text(13, 1.35).Style(sty.Width(sty.Percent(92)))
					s.text(13, 1.35).Style(sty.Width(sty.Percent(boneWidth(i))))
				})
				if freq {
					s.text(12, 1.3).Style(sty.Width(sty.Percent(40)), sty.Margin(-6, 0, 0, 0))
				}
			})
		}
	})
}

// trackSkeleton is trackRows while its tracks load: rows of blocks under
// the header, which may hold blocks of its own.
func (a *app) trackSkeleton(s shimmer, covers bool, header func()) {
	c := ui.Current()
	sz := c.Size()
	w := sz.Peek().Width
	h := sz.Peek().Height
	wide := w-sidebarWidth > 820
	top, bottom := a.insets()
	ui.Column().Key("skeleton").Style(
		sty.Grow(1),
		sty.Padding(top+pageGap, pagePad-12, bottom+32, pagePad-12),
	).Children(func() {
		header()
		for i := range max(8, int(h/54)) {
			ui.Row().Key(i).Style(sty.Height(54), sty.NoShrink(true), sty.Padding(0, 12, 0, 12), sty.Gap(14), sty.Align(sty.Center)).Children(func() {
				ui.Box().Style(sty.Width(26), sty.Align(sty.Center), sty.Justify(sty.Center)).Children(func() { s.text(13, 1.3).Style(sty.Width(12)) })
				if covers {
					s.bone(6).Style(sty.Width(38), sty.Height(38))
				}
				ui.Column().Style(sty.Grow(3), sty.Basis(0), sty.MinWidth(0), sty.Gap(3)).Children(func() {
					s.text(14, 1.3).Style(sty.Width(sty.Percent(boneWidth(i) * 0.8)))
					s.text(12.5, 1.3).Style(sty.Width(sty.Percent(boneWidth(i+5) * 0.55)))
				})
				if wide {
					ui.Box().Style(sty.Grow(2), sty.Basis(0), sty.MinWidth(0)).Children(func() {
						s.text(12.5, 1.3).Style(sty.Width(sty.Percent(boneWidth(i+3) * 0.8)))
					})
				}
				ui.Box().Style(sty.Width(32), sty.Height(32))
				ui.Row().Style(sty.Width(44), sty.Justify(sty.End)).Children(func() { s.text(12.5, 1.3).Style(sty.Width(30)) })
			})
		}
	})
}

// playlistHeaderSkeleton is playlistHeader while the playlist loads.
func (a *app) playlistHeaderSkeleton(s shimmer) {
	ui.Row().Style(sty.Gap(28), sty.Align(sty.End), sty.Padding(0, 0, 26, 0)).Children(func() {
		s.bone(14).Style(sty.Width(212), sty.Height(212))
		ui.Column().Style(sty.Grow(1), sty.Shrink(1), sty.MinWidth(0), sty.Gap(8)).Children(func() {
			s.text(12, 1.3).Style(sty.Width(36))
			s.text(30, 1.2).Style(sty.Width(sty.Percent(48)))
			s.text(13, 1.3).Style(sty.Width(180))
			ui.Column().Style(sty.Margin(2, 0, 0, 0)).Children(func() {
				s.text(12.5, 1.45).Style(sty.Width(sty.Percent(78)))
				s.text(12.5, 1.45).Style(sty.Width(sty.Percent(52)))
			})
			ui.Row().Style(sty.Gap(10), sty.Margin(10, 0, 0, 0)).Children(func() {
				s.bone(18).Style(sty.Width(92), sty.Height(36))
				s.bone(18).Style(sty.Width(120), sty.Height(36))
			})
		})
	})
}

// Skeletons of the now playing view.

// commentSkeleton is n of commentRow's comments.
func commentSkeleton(s shimmer, n int) {
	for i := range n {
		ui.Row().Key(i).Style(sty.Padding(12), sty.Gap(12), sty.Align(sty.Start)).Children(func() {
			s.bone(17).Style(sty.Width(34), sty.Height(34))
			ui.Column().Style(sty.Grow(1), sty.Shrink(1), sty.MinWidth(0), sty.Gap(6)).Children(func() {
				s.text(13, 1.3).Style(sty.Width(60 + boneWidth(i)))
				ui.Column().Children(func() {
					s.text(15, 1.55).Style(sty.Width(sty.Percent(94)))
					if i%3 != 2 {
						s.text(15, 1.55).Style(sty.Width(sty.Percent(boneWidth(i + 2))))
					}
				})
				s.text(11.5, 1.3).Style(sty.Width(96))
			})
		})
	}
}

// lyricsSkeleton is lyricsPane's lines while they load.
func lyricsSkeleton(s shimmer) {
	ui.Column().Style(sty.Gap(6), sty.Padding(0, 8, 0, 0)).Children(func() {
		for i := range 7 {
			ui.Box().Key(i).Style(sty.Padding(10, 12)).Children(func() {
				s.text(30, 1.25).Style(sty.Width(sty.Percent(boneWidth(i+1) * 0.9)))
			})
		}
	})
}

// stageSkeleton is stageLine's words while the lyrics load.
func stageSkeleton(s shimmer, f, w float32) {
	ui.Row().Style(sty.Wrap(true), sty.Justify(sty.Center), sty.Align(sty.Center), sty.Padding(0, w*0.1), sty.Gap(f*0.35)).Children(func() {
		for i, n := range []float32{2.2, 1.3, 3.1, 1.8} {
			s.bone(f*0.22).Key(i).Style(sty.Width(f*n), sty.Height(f*0.85))
		}
	})
}
