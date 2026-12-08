package app

import (
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/go-text/typesetting/segmenter"
	"math"
	"mygo-music/internal/lyrics"
	"strings"
	"time"
	"unicode/utf8"
)

func spatialStage(id string) bool       { return id == "claddagh" || id == "fume" }
func posterStage(id string) bool        { return id == "sonnet" || id == "tempera" }
func seconds(d time.Duration) float32   { return float32(d.Seconds()) }
func bounded(v, lo, hi float32) float32 { return min(hi, max(lo, v)) }
func pow32(x, p float32) float32        { return float32(math.Pow(float64(x), float64(p))) }
func graphemes(text string) []string {
	var seg segmenter.Segmenter
	seg.Init([]rune(text))
	it := seg.GraphemeIterator()
	var gs []string
	for it.Next() {
		gs = append(gs, string(it.Grapheme().Text))
	}
	return gs
}

type stageGlyph struct {
	text       string
	start, end time.Duration
	wordStart  bool
	x, w       float32
}
type stageBlock struct {
	glyphs                  []stageGlyph
	width, font, advance, x float32
	weight                  int
	hero                    bool
}

func makeStageBlock(l *lyrics.Line, index int, w, h float32, ring bool) stageBlock {
	b := stageBlock{font: bounded(w*.044, 30, 52), weight: 600}
	tracking := float32(.015)
	if ring {
		b.font = bounded(min(w*.048, h*.088), 32, 62)
		b.weight = 700
		tracking = .16
	} else if index%3 == 1 && utf8.RuneCountInString(l.Text) <= 28 {
		b.font = bounded(w*.088, 58, 118)
		b.weight = 900
		b.hero = true
		tracking = .03
	}
	for _, word := range l.Words {
		gs := graphemes(word.Text)
		dur := max(word.End-word.Start, 50*time.Millisecond)
		for i, g := range gs {
			gw := ui.ShapeText(g, sty.Of(sty.FontSize(b.font), sty.FontWeight(sty.Weight(b.weight))), 0).Width
			if strings.TrimSpace(g) == "" {
				gw = b.font * .35
			}
			n := time.Duration(len(gs))
			b.glyphs = append(b.glyphs, stageGlyph{g, word.Start + dur*time.Duration(i)/n, word.Start + dur*time.Duration(i+1)/n, i == 0, b.width + gw/2, gw})
			b.width += gw + b.font*tracking
		}
	}
	b.width = max(b.font, b.width-b.font*tracking)
	b.advance = b.font*1.85 + 42
	if b.hero {
		b.advance = b.font*1.65 + 42
	}
	b.x = -b.width/2 + (lineRandom(float64(l.At.Milliseconds())+float64(index*97), 3)-.5)*w*.24
	return b
}

// Center of the singing grapheme, including the travel to the next one. During
// a rest it holds at the destination rather than jumping backwards.
func (b stageBlock) focus(pos time.Duration) float32 {
	for i, g := range b.glyphs {
		if pos < g.start {
			return g.x
		}
		if pos <= g.end {
			return lerp(g.x, b.glyphs[min(i+1, len(b.glyphs)-1)].x, clamp01(seconds(pos-g.start)/max(.04, seconds(g.end-g.start))))
		}
	}
	if len(b.glyphs) > 0 {
		return b.glyphs[len(b.glyphs)-1].x
	}
	return b.width / 2
}
func stageLayer() ui.Element {
	return ui.Box().Style(sty.Position(sty.Absolute), sty.Top(0), sty.Bottom(0), sty.Left(0), sty.Right(0), sty.Overflow(sty.Clip)).PassThrough(true)
}
func stageInk(text string, x, y, size float32, weight int, width float32, color sty.Color) ui.Element {
	return ui.Text(text).Style(sty.Position(sty.Absolute), sty.Left(x-width/2-2), sty.Top(y-size*.62), sty.Width(width+4), sty.TextAlign(sty.Center), sty.LineHeight(1.24), sty.FontSize(size), sty.FontWeight(sty.Weight(weight)), sty.NoWrap(true), sty.TextColor(color)).PassThrough(true)
}

type blockSlot struct {
	line  *lyrics.Line
	index int
	w, h  float32
	block stageBlock
}

func (a *app) spatialScene(lines []lyrics.Line, cur int, pos time.Duration, w, h float32, accent sty.Color, slots *[5]blockSlot) {
	ring := a.settings.stageStyle() == "claddagh"
	scene := stageLayer()
	block := func(i int) *stageBlock {
		s := &slots[i%len(slots)]
		if s.line != &lines[i] || s.index != i || s.w != w || s.h != h {
			*s = blockSlot{&lines[i], i, w, h, makeStageBlock(&lines[i], i, w, h, ring)}
		}
		return &s.block
	}
	scene.Children(func() {
		if ring {
			a.claddagh(lines, cur, pos, w, h, accent, block)
		} else {
			a.fume(lines, cur, pos, w, h, accent, block)
		}
	})
}

const orbitCos = float32(.8660254)

func orbitPoint(x, y float32) (float32, float32) { return orbitCos*x + .5*y, -.5*x + orbitCos*y }
func (a *app) claddagh(lines []lyrics.Line, cur int, pos time.Duration, w, h float32, accent sty.Color, block func(int) *stageBlock) {
	rx := min(w*.42, h*.78, 500)
	ry := rx * .125
	cx, cy := w*.5, h*.47
	active := block(cur)
	stageLayer().Draw(func(p *ui.Painter, r ui.Rect) {
		ox, oy := r.X+cx, r.Y+cy
		for i := range 96 {
			angle := float64(i) * 2 * math.Pi / 96
			end := angle + .034
			x, y := orbitPoint(rx*float32(math.Sin(angle)), ry*float32(math.Cos(angle)))
			ex, ey := orbitPoint(rx*float32(math.Sin(end)), ry*float32(math.Cos(end)))
			p.StrokePolyline([][2]float32{{ox + x, oy + y}, {ox + ex, oy + ey}}, 1, white.Alpha(.15))
		}
		x, y := orbitPoint(rx*1.16, 0)
		p.StrokePolyline([][2]float32{{ox - x, oy - y}, {ox + x, oy + y}}, 1, accent.Alpha(.26))
		x, y = orbitPoint(0, ry)
		radius := active.font * 1.35
		p.FillRadialGradient(ui.Rect{X: ox + x - radius, Y: oy + y - radius, W: 2 * radius, H: 2 * radius}, ui.RadialGradient{Radius: radius, Stops: []ui.GradientStop{{Color: accent.Alpha(.4)}, {At: 1, Color: accent.Alpha(0)}}}, radius)
		p.Fill(ui.Rect{X: ox + x - 3, Y: oy + y - 3, W: 6, H: 6}, accent, 3)
	})
	// Analytic spring (k=55, damping=14, mass=.9), so seeking never depends on the previous frame.
	t := (pos - lines[cur].At).Seconds()
	d := 7 / .9
	omega := math.Sqrt(55/.9 - d*d)
	lag := float32(math.Exp(-d*t) * (math.Cos(omega*t) + d/omega*math.Sin(omega*t)))
	if cur == 0 {
		lag = 0
	}
	angleScale := func(b *stageBlock) float32 { return min(1/max(rx, 2*b.font, 120), 3.9/b.width) }
	progress := clamp01(seconds(pos-lines[cur].At) / max(.3, seconds(lines[cur].End-lines[cur].At)))
	follow := .28*(active.focus(pos)-active.width/2)*angleScale(active) + math.Pi*.52*(1-pow32(1-progress, 1.35))
	// Paint the active line last so the front remains legible in a crossing.
	for _, i := range [...]int{cur - 1, cur + 1, cur} {
		if i < 0 || i >= len(lines) {
			continue
		}
		b := block(i)
		diff := float32(i-cur) + lag
		dist := abs32(diff)
		offset := b.focus(pos)
		back := float32(0)
		if i == cur {
			back = follow * clamp01(dist)
		} else if i > cur {
			back = follow
		}
		for j, g := range b.glyphs {
			if strings.TrimSpace(g.text) == "" {
				continue
			}
			// Do not squeeze a long line into an unreadable knot: let it feed
			// through a finite arc. Open the spacing under the magnified focus.
			rel := (g.x - offset) / max(rx, 1)
			if abs32(rel) > 2.9 {
				continue
			}
			rel += .62 * rel * float32(math.Exp(-float64(abs32(rel))/.65))
			psi := diff*math.Pi + rel - back
			sn, cs := math.Sincos(float64(psi))
			co := float32(cs)
			depth := (co + 1) / 2
			focus := max(0, 1-dist) * pow32(1-clamp01(abs32(psi)/.48), 1.8)
			alpha := (.32 + .68*pow32(depth, 1.5)*(.35+.65*focus)) * (.65 + .35*pow32(depth, 1.8)) * clamp01(2-dist)
			if i < cur {
				alpha *= clamp01(1 - dist)
			}
			if i > cur {
				alpha *= .16 + .84*clamp01(1+seconds(pos-lines[i].At)/.34)
			}
			threshold := 1 - 1.2*clamp01((dist-.3)/.6)
			alpha *= clamp01(1 - (co-threshold)/.15)
			alpha *= clamp01((2.9 - abs32(rel)) / .4)
			if alpha < .015 {
				continue
			}
			x, y := orbitPoint(float32(sn)*rx*(.35+.65*pow32(depth, 1.2)), co*ry)
			tx, ty := orbitPoint(co*rx, -float32(sn)*ry)
			angle := float32(math.Atan2(float64(ty), float64(tx)) * 180 / math.Pi)
			if angle > 90 {
				angle -= 180
			} else if angle < -90 {
				angle += 180
			}
			scale := (.26 + .94*pow32(depth, 1.5)) * (1 + .6*focus)
			ink := white
			if pos < g.start {
				ink = white.Alpha(.62)
			} else if pos < g.end {
				ink = accent
			}
			el := stageInk(g.text, cx+x, cy+y, b.font, b.weight, g.w, ink).Style(sty.Rotate(bounded(angle*(.45+.55*depth), -36, 36))).Style(sty.ScaleX(scale), sty.ScaleY(scale)).Style(sty.Opacity(alpha))
			if focus > .12 {
				el.Style(ui.TextShadow(0, 0, 20*focus, accent))
			}
			if g.wordStart && i == cur && a.settings.StageSparks {
				stageSparks(el, func() float32 { return seconds(pos - g.start) }, float64(g.start.Milliseconds()), j == len(b.glyphs)-1, func() sty.Color { return accent })
			}
		}
	}
}
func (a *app) fume(lines []lyrics.Line, cur int, pos time.Duration, w, h float32, accent sty.Color, block func(int) *stageBlock) {
	// Relative manuscript coordinates are equivalent to subtracting the camera
	// from a song-wide layout, without measuring every line of a long song.
	current := block(cur)
	prev := block(max(0, cur-1))
	focus := func(b *stageBlock, t time.Duration) float32 {
		pull := float32(.35)
		if b.hero {
			pull = .72
		}
		x := b.focus(t)
		return b.x + bounded(lerp(b.width/2, x, pull), x-w*.36, x+w*.36)
	}
	fly := clamp01(seconds(pos-lines[cur].At) / .55)
	if cur == 0 {
		fly = 1
	}
	if fly < .5 {
		fly = 4 * fly * fly * fly
	} else {
		fly = 1 - 4*pow32(1-fly, 3)
	}
	camX := lerp(focus(prev, lines[cur].At), focus(current, pos), fly)
	camY := lerp(-prev.advance, 0, fly)
	zoom := func(b *stageBlock) float32 {
		if b.hero {
			return .94
		}
		return 1.05
	}
	z := lerp(zoom(prev), zoom(current), fly)
	start := max(0, cur-2)
	var y float32
	for i := start; i < cur; i++ {
		y -= block(i).advance
	}
	for i := start; i <= min(cur+2, len(lines)-1); i++ {
		b := block(i)
		left := w/2 + (b.x-camX)*z
		cy := h*.45 + (y-camY)*z
		y += b.advance
		fs := b.font * z
		if cy+fs < 0 || cy-fs > h {
			continue
		}
		alpha := float32(.08)
		if i == cur {
			alpha = 1
		} else if i < cur {
			alpha = .34 - .14*float32(cur-i-1)
		}
		label := "TEXT"
		if b.hero {
			label = "HERO"
		}
		ui.Textf("§%02d   ─   %s", i+1, label).Key([2]int{i, -1}).Style(sty.Position(sty.Absolute), sty.Left(left), sty.Top(cy-fs*.62-18), sty.NoWrap(true), sty.FontSize(10), sty.TextColor(accent.Alpha(.85*alpha)))
		ui.Box().Key([2]int{i, -2}).Style(sty.Position(sty.Absolute), sty.Left(left-10), sty.Top(cy+fs*.65+6), sty.Width(b.width*z+20), sty.Height(1), sty.Background(accent.Alpha(.38*alpha)))
		for j, g := range b.glyphs {
			x := left + g.x*z
			if x+g.w*z < 0 || x-g.w*z > w || strings.TrimSpace(g.text) == "" {
				continue
			}
			ink := alpha
			rise, trail := float32(0), float32(0)
			if i == cur {
				printed := clamp01((seconds(pos-g.start) + .06) / .14)
				ink *= lerp(.1, 1, printed)
				rise = 8 * (1 - printed)
				if pos >= g.start {
					trail = 1 - easeOutCubic(seconds(pos-g.end)/.7)
				}
			}
			el := stageInk(g.text, x, cy+rise, fs, b.weight, g.w*z, white.Alpha(ink))
			if trail > .01 {
				el.Style(ui.TextShadow(0, 0, fs*.32, accent.Alpha(trail)), sty.ScaleX(1+trail*.08), sty.ScaleY(1+trail*.08))
			}
			if i == cur && g.wordStart && a.settings.StageSparks {
				stageSparks(el, func() float32 { return seconds(pos - g.start) }, float64(g.start.Milliseconds()), j == len(b.glyphs)-1, func() sty.Color { return accent })
			}
		}
	}
}
