package app

import (
	"fmt"
	"math"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"mygo-music/internal/lyrics"
)

type shotWord struct {
	text             string
	start, end       time.Duration
	weight           int
	x, y, w, h, font float32
	dx, dy, rot      float32
	entrance         int
	vertical         []string
}
type lyricShot struct {
	words                 []shotWord
	kind, hero, secondary int
	x0, y0, x1, y1        float32
}

func makeLyricShot(c *ui.Context, l *lyrics.Line, index int, w, h float32, tempera bool) lyricShot {
	seed := float64(l.At.Milliseconds())
	shot := lyricShot{kind: index % 4, secondary: -1}
	if !tempera {
		seed += float64(index * 53)
		shot.kind = (index + int(lineRandom(seed, 7)*2)) % 4
	} else {
		seed += float64(index * 71)
	}
	best := float32(-1)
	for _, unit := range stageUnits(l.Words) {
		words := l.Words[unit[0]:unit[1]]
		var buf strings.Builder
		for _, word := range words {
			buf.WriteString(word.Text)
		}
		text := strings.TrimSpace(buf.String())
		if text == "" {
			continue
		}
		b := shotWord{text: text, start: words[0].Start, end: max(words[len(words)-1].End, words[0].Start+150*time.Millisecond)}
		chars := float32(min(8, utf8.RuneCountInString(text)))
		dur := seconds(b.end - b.start)
		score := chars*14 + min(2.5, dur)*18
		if tempera {
			score = chars*12 + dur*16
		}
		if score > best {
			shot.hero = len(shot.words)
			best = score
		}
		shot.words = append(shot.words, b)
	}
	bs := shot.words
	if len(bs) == 0 {
		return shot
	}
	if !tempera && len(bs) >= 4 {
		best = -1
		for i, b := range bs {
			n := utf8.RuneCountInString(b.text)
			if n < 2 || i >= shot.hero-1 && i <= shot.hero+1 {
				continue
			}
			score := float32(n)*10 + seconds(b.end-b.start)*12
			if score > best {
				best = score
				shot.secondary = i
			}
		}
	}
	base := bounded(w*.044, 28, 56)
	for i := range bs {
		b := &bs[i]
		factor := float32(.78)
		b.weight = 500
		if tempera {
			factor = .82
			b.weight = 700
		}
		switch i {
		case shot.hero:
			factor = 1.56
			if tempera {
				factor = 1.44
			}
			b.weight = 900
		case shot.secondary:
			factor = 1.15
			b.weight = 700
		}
		b.font = base * factor
		b.w, _ = c.MeasureText(0, ui.Span{Text: b.text, Size: b.font, Weight: b.weight})
		b.h = b.font * 1.2
		if !tempera && shot.kind == 2 && (i == shot.hero || i == shot.secondary) && strings.ContainsFunc(b.text, func(r rune) bool {
			return unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul)
		}) {
			gs := graphemes(b.text)
			if len(gs) <= 5 {
				b.vertical = gs
				b.w = b.font * 1.15
				b.h = b.font * 1.1 * float32(len(gs))
			}
		}
		if tempera {
			b.dx = (lineRandom(seed, float64(i*7+1)) - .5) * 44
			b.dy = (lineRandom(seed, float64(i*7+2))-.5)*32 + 16
			b.rot = (lineRandom(seed, float64(i*7+3)) - .5) * 10
			b.entrance = (int(lineRandom(seed, float64(i*13+5))*7) + i) % 7
			if i == shot.hero {
				b.entrance = 6
			}
		}
	}
	gap := max(14, base*.36)
	hero := &bs[shot.hero]
	// All positions are centers in poster space. Scale the finished composition
	// uniformly so long lines still fit and the lead/support type ratio survives.
	row := func(from, to int, y, shift float32) float32 {
		var width, height float32
		for i := from; i < to; i++ {
			width += bs[i].w + gap
			if tempera && i == shot.hero {
				width += 28
			}
			height = max(height, bs[i].h)
		}
		x := shift - (width-gap)/2
		for i := from; i < to; i++ {
			bw := bs[i].w
			if tempera && i == shot.hero {
				bw += 28
			}
			bs[i].x = x + bw/2
			bs[i].y = y
			x += bw + gap
		}
		return height
	}
	switch {
	case !tempera && shot.kind == 1: // Ribbon: the lead anchors the entire strip.
		row(0, len(bs), 0, 0)
		anchor := hero.x
		for i := range bs {
			bs[i].x -= anchor
			if i != shot.hero {
				bs[i].y = float32(i%2*2-1) * 10
				bs[i].dx = 28
				if i > shot.hero {
					bs[i].dx = -28
				}
			} else {
				bs[i].dy = 18
			}
		}
	case !tempera && shot.kind == 2: // Editorial kicker, column and footer.
		hero.dy = 22
		kickerH := row(0, shot.hero, 0, 0)
		for i := 0; i < shot.hero; i++ {
			bs[i].y = -(hero.h+kickerH)/2 - gap
			bs[i].dx = -18
		}
		if len(hero.vertical) > 0 {
			y := -hero.h / 2
			for i := shot.hero + 1; i < len(bs); i++ {
				bs[i].x = hero.w/2 + gap + bs[i].w/2
				bs[i].y = y + bs[i].h/2
				bs[i].dx = 24
				y += bs[i].h + gap*.7
			}
		} else {
			height := row(shot.hero+1, len(bs), 0, 0)
			for i := shot.hero + 1; i < len(bs); i++ {
				bs[i].y = (hero.h+height)/2 + gap
				bs[i].dy = -18
			}
		}
	case !tempera && shot.kind == 3: // Tableau: a quiet staggered column.
		var y float32
		for i := range bs {
			b := &bs[i]
			b.y = y + b.h/2
			y += b.h + gap*.75
			if i != shot.hero {
				b.x = float32(i%2*2-1) * 44
				b.dx = b.x * .55
			} else {
				b.dy = 18
			}
		}
		for i := range bs {
			bs[i].y -= (y - gap*.75) / 2
		}
	default: // Wrapped poster or collage rows, with room for the hero's ink slab.
		var y float32
		for from, ri := 0, 0; from < len(bs); ri++ {
			to := from
			var width float32
			for to < len(bs) {
				bw := bs[to].w
				if tempera && to == shot.hero {
					bw += 28
				}
				if to > from && width+bw > w*.66 {
					break
				}
				width += bw + gap
				to++
			}
			side := float32(ri%2*2 - 1)
			shift := w * .05 * side
			if tempera {
				shift = 0
				if shot.kind == 3 {
					shift = 24 * side
				}
			}
			rh := row(from, to, y, shift)
			for i := from; i < to; i++ {
				bs[i].y += rh / 2
				if !tempera {
					bs[i].dx = side * 22
					bs[i].dy = float32((i-from)%2*2-1) * 14
				}
			}
			y += rh + gap
			from = to
		}
		for i := range bs {
			bs[i].y -= (y - gap) / 2
		}
	}
	for _, b := range bs {
		shot.x0 = min(shot.x0, b.x-b.w/2)
		shot.x1 = max(shot.x1, b.x+b.w/2)
		shot.y0 = min(shot.y0, b.y-b.h/2)
		shot.y1 = max(shot.y1, b.y+b.h/2)
	}
	scale := min(1, w*.39/max(1, -shot.x0, shot.x1), h*.28/max(1, -shot.y0, shot.y1))
	for i := range bs {
		b := &bs[i]
		b.x *= scale
		b.y *= scale
		b.w *= scale
		b.h *= scale
		b.font *= scale
	}
	shot.x0 *= scale
	shot.x1 *= scale
	shot.y0 *= scale
	shot.y1 *= scale
	return shot
}

type shotCache struct {
	l     *lyrics.Line
	index int
	w, h  float32
	shot  lyricShot
}

func (a *app) posterScene(c *ui.Context, l *lyrics.Line, index int, pos time.Duration, w, h, fade float32, accent ui.Color) {
	tempera := a.settings.stageStyle() == "tempera"
	layer := stageLayer(c.Key(struct {
		style string
		line  int
	}{a.settings.stageStyle(), index})).Opacity(fade)
	cache := ui.Local(layer, "shot", func() shotCache { return shotCache{} })
	if cache.l != l || cache.index != index || cache.w != w || cache.h != h {
		*cache = shotCache{l, index, w, h, makeLyricShot(c, l, index, w, h, tempera)}
	}
	shot := &cache.shot
	if len(shot.words) == 0 {
		return
	}
	cx, cy := w*.5, h*.46
	frame := easeOutCubic((seconds(pos-l.At) + .18) / .4)
	layer.Children(func() {
		if tempera {
			shot.collageFrame(c, cx, cy, frame, pos, accent)
		} else {
			sonnetFrame(c, w, h, index, shot.kind, frame, accent)
		}
		for i, b := range shot.words {
			if tempera {
				shot.temperaWord(c, i, b, cx, cy, pos, accent, a.settings.StageSparks)
				continue
			}
			since := seconds(pos-b.start) + .22
			step := springStep(since)
			op := float32(.14)
			if since > 0 {
				op = clamp01(since / .16)
			}
			ink := white.Alpha(.82)
			if i == shot.hero {
				ink = white
			} else if i == shot.secondary {
				ink = accent
			}
			scale := lerp(.86, 1, step)
			glow := float32(0)
			if since >= 0 {
				glow = clamp01(since/.18) * (1 - clamp01(seconds(pos-b.end)/.65))
				scale += .07 * glow
			}
			x, y := cx+b.x+(1-step)*b.dx, cy+b.y+(1-step)*b.dy
			draw := func(k *ui.Context, text string, y float32) ui.Element {
				el := stageInk(k, text, x, y, b.font, b.weight, b.w, ink).Scale(scale, scale).Opacity(op)
				if glow > .02 {
					el.TextShadow(0, 0, b.font*.3, accent.Alpha(glow))
				}
				return el
			}
			var el ui.Element
			if len(b.vertical) > 0 {
				for j, ch := range b.vertical {
					el = draw(c.Key([2]int{i, j}), ch, y+(float32(j)-float32(len(b.vertical)-1)/2)*b.font*1.1)
				}
			} else {
				el = draw(c.Key(i), b.text, y)
			}
			if a.settings.StageSparks {
				stageSparks(el, seconds(pos-b.start), float64(b.start.Milliseconds()), i == len(shot.words)-1, accent)
			}
		}
	})
}
func sonnetFrame(c *ui.Context, w, h float32, index, kind int, progress float32, accent ui.Color) {
	px, py := min(w*.1, 96), min(h*.14, 92)
	stageLayer(c.Key("frame")).Draw(func(p *ui.Painter, r ui.Rect) {
		for _, dx := range []float32{-1, 1} {
			for _, dy := range []float32{-1, 1} {
				x, y := r.X+px, r.Y+py
				if dx < 0 {
					x = r.X + w - px
				}
				col := white.Alpha(.32 * progress)
				if dy < 0 {
					y = r.Y + h - py
					col = accent.Alpha(.5 * progress)
				}
				p.Line(x, y, x+dx*22, y, 1.2, col)
				p.Line(x, y, x, y+dy*22, 1.2, col)
			}
		}
	})
	names := [...]string{"POSTER BLOCK", "TRACK RIBBON", "EDITORIAL COL", "QUIET TABLEAU"}
	ui.Text(c.Key("shot"), fmt.Sprintf("SHOT // %02d · %s", index+1, names[kind])).Absolute().Left(px + 30).Top(py - 6).NoWrap().FontSize(10).TextColor(accent.Alpha(.75 * progress))
}
func (s *lyricShot) collageFrame(c *ui.Context, cx, cy, t float32, pos time.Duration, accent ui.Color) {
	stageLayer(c.Key("collage")).Draw(func(p *ui.Painter, r ui.Rect) {
		x, y := r.X+cx+s.x0-24, r.Y+cy+s.y0-18
		w, h := s.x1-s.x0+48, s.y1-s.y0+36
		mid := r.Y + cy
		dots := func(x, y float32) {
			for i := range 11 {
				for j := range 3 {
					p.Fill(ui.Rect{X: x + float32(i*6), Y: y + float32(j*6), W: 2, H: 2}, accent.Alpha(t*.42), 1)
				}
			}
		}
		switch s.kind {
		case 0:
			p.Fill(ui.Rect{X: x, Y: y, W: w * t, H: h * .48}, white.Alpha(.07), 6)
			p.Line(x-12, mid, x-12+(w+24)*t, mid, 1.6, accent.Alpha(.75))
		case 1:
			p.Transform(ui.Rotation(-3), x+w/2, mid, func() {
				p.Fill(ui.Rect{X: x - 12, Y: mid - 22, W: (w + 24) * t, H: 44}, accent.Alpha(.19), 4)
				p.Line(x-12, mid+22, x-12+(w+24)*t, mid+22, 2, accent.Alpha(.7))
			})
		case 2:
			p.Stroke(ui.Rect{X: x, Y: y, W: w * t, H: h}, white.Alpha(.24), 12, 1.2)
			dots(x+w-66, y-8)
		case 3:
			p.Fill(ui.Rect{X: x, Y: y, W: 9, H: h * t}, accent.Alpha(.85), 2)
			dots(x+16, y+h-12)
		}
		hero := s.words[s.hero]
		reveal := easeOutCubic((seconds(pos-hero.start) + .18) / .25)
		if reveal > 0 {
			slab := ui.Rect{X: r.X + cx + hero.x - hero.w/2 - 12, Y: r.Y + cy + hero.y - hero.h/2 - 5, W: (hero.w + 24) * reveal, H: hero.h + 10}
			p.Fill(slab, accent, 6)
			if reveal > .95 {
				p.Fill(ui.Rect{X: slab.X + slab.W - 8, Y: slab.Y + 4, W: 4, H: 4}, ui.Hex("#241c18"), 2)
			}
		}
	})
}
func (s *lyricShot) temperaWord(c *ui.Context, i int, b shotWord, cx, cy float32, pos time.Duration, accent ui.Color, sparks bool) {
	since := seconds(pos-b.start) + .16
	if since <= 0 {
		return
	}
	t := clamp01(since/.34) - 1
	travel := -t * t * (2.15*t + 1.15)
	scale := 1 - .12*travel
	dx, dy, rot := b.dx, b.dy, b.rot
	mag := float32(math.Hypot(float64(dx), float64(dy)))
	switch b.entrance {
	case 1:
		dx, dy, rot = -mag, .14*mag, rot*.4
	case 2:
		dx, dy, rot = mag, -.14*mag, rot*.4
	case 3:
		dx, dy, rot = .14*mag, -mag, rot*.4
	case 4:
		dx, dy, rot = -.14*mag, mag, rot*.4
	case 5:
		dx *= .6
		dy *= .6
		rot += float32(math.Copysign(14, float64(rot)))
	case 6:
		dx, dy = 0, 0
		rot *= .6
		scale = 1 + .68*max(0, travel)
	}
	op := clamp01(since / .1)
	draw := func(k int, f float32, color ui.Color, alpha float32) ui.Element {
		return stageInk(c.Key([2]int{i, k}), b.text, cx+b.x+dx*f*travel, cy+b.y+dy*f*travel, b.font, b.weight, b.w, color).Scale(scale, scale).Rotate(rot * f * travel).Opacity(alpha)
	}
	if travel > .08 && b.entrance != 6 {
		draw(1, .65, accent, op*travel*.22)
		draw(2, .35, accent, op*travel*.11)
	}
	ink := white.Alpha(.82)
	active := pos >= b.start && pos <= b.end
	if i == s.hero {
		ink = ui.Hex("#14100d")
	} else if active {
		ink = white
	}
	el := draw(0, 1, ink, op)
	if active && i != s.hero {
		el.TextShadow(0, 0, b.font*.32, accent)
	}
	if sparks {
		stageSparks(el, seconds(pos-b.start), float64(b.start.Milliseconds()), i == len(s.words)-1, accent)
	}
}
