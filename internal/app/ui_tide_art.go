package app

import (
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"hash/fnv"
	"math"

	"mygo-music/internal/music"
)

type coverKind int

const (
	kindHorizon coverKind = iota
	kindWaves
	kindArches
	kindMoon
	kindLeaves
	kindDots
	kindStripes
	kindBlocks
	kindPeaks
	kindRings
)

type tideArtPal struct {
	kind   coverKind
	bg     sty.Color
	fg     sty.Color
	accent sty.Color
	deep   sty.Color
	soft   sty.Color
	c      [3]sty.Color
}

var tideArtPals = []tideArtPal{
	{
		kind: kindHorizon, bg: sty.Hex("#1e2a47"), fg: sty.Hex("#f4efe6"),
		accent: sty.Hex("#f2b84b"), deep: sty.Hex("#3c5a9e"), soft: sty.Hex("#8fa8e0"),
		c: [3]sty.Color{sty.Hex("#f2b84b"), sty.Hex("#2e3f6b"), sty.Hex("#e8735a")},
	},
	{
		kind: kindWaves, bg: sty.Hex("#2f7f79"), fg: sty.Hex("#f7f1e3"),
		accent: sty.Hex("#f08a6c"), deep: sty.Hex("#2f7f79"), soft: sty.Hex("#6fc3bb"),
		c: [3]sty.Color{sty.Hex("#f1e3c8"), sty.Hex("#245f5b"), sty.Hex("#e8735a")},
	},
	{
		kind: kindArches, bg: sty.Hex("#c8553d"), fg: sty.Hex("#fbf0e2"),
		accent: sty.Hex("#f5c16c"), deep: sty.Hex("#c8553d"), soft: sty.Hex("#f08a6c"),
		c: [3]sty.Color{sty.Hex("#f5e6d0"), sty.Hex("#e58b5a"), sty.Hex("#8e3426")},
	},
	{
		kind: kindMoon, bg: sty.Hex("#2b2540"), fg: sty.Hex("#f1ecfa"),
		accent: sty.Hex("#b9a7e8"), deep: sty.Hex("#7058c4"), soft: sty.Hex("#b9a7e8"),
		c: [3]sty.Color{sty.Hex("#b9a7e8"), sty.Hex("#f6e7a1"), sty.Hex("#4a3f6b")},
	},
	{
		kind: kindLeaves, bg: sty.Hex("#3f6b4f"), fg: sty.Hex("#eef5e6"),
		accent: sty.Hex("#f1b7b0"), deep: sty.Hex("#3f8a5c"), soft: sty.Hex("#8fd0a4"),
		c: [3]sty.Color{sty.Hex("#cfe3c8"), sty.Hex("#f1b7b0"), sty.Hex("#2a4a37")},
	},
	{
		kind: kindDots, bg: sty.Hex("#dce6f2"), fg: sty.Hex("#1f2a3a"),
		accent: sty.Hex("#4f78b3"), deep: sty.Hex("#4f78b3"), soft: sty.Hex("#8db3e8"),
		c: [3]sty.Color{sty.Hex("#6c8ebf"), sty.Hex("#2f343b"), sty.Hex("#f4f8fc")},
	},
	{
		kind: kindStripes, bg: sty.Hex("#f0c15a"), fg: sty.Hex("#3a2616"),
		accent: sty.Hex("#7a4b2a"), deep: sty.Hex("#c98a0f"), soft: sty.Hex("#f0c15a"),
		c: [3]sty.Color{sty.Hex("#5a3b28"), sty.Hex("#f7e7c0"), sty.Hex("#d9893b")},
	},
	{
		kind: kindBlocks, bg: sty.Hex("#1d1b24"), fg: sty.Hex("#f5f3f8"),
		accent: sty.Hex("#d7f05a"), deep: sty.Hex("#d13f7c"), soft: sty.Hex("#f07aa8"),
		c: [3]sty.Color{sty.Hex("#e85d8e"), sty.Hex("#d7f05a"), sty.Hex("#5b4fe0")},
	},
	{
		kind: kindPeaks, bg: sty.Hex("#8a9ba8"), fg: sty.Hex("#10202b"),
		accent: sty.Hex("#c65a3a"), deep: sty.Hex("#c65a3a"), soft: sty.Hex("#f08e6c"),
		c: [3]sty.Color{sty.Hex("#edefea"), sty.Hex("#c65a3a"), sty.Hex("#51636f")},
	},
	{
		kind: kindRings, bg: sty.Hex("#edeae2"), fg: sty.Hex("#121212"),
		accent: sty.Hex("#e4372b"), deep: sty.Hex("#e4372b"), soft: sty.Hex("#ff7468"),
		c: [3]sty.Color{sty.Hex("#121212"), sty.Hex("#e4372b"), sty.Hex("#9a968c")},
	},
}

// playlistTones mirrors the pastel/dark-text tones of PLAYLISTS in React.
var playlistTones = []struct{ tone, fg sty.Color }{
	{sty.Hex("#f6e7be"), sty.Hex("#4b3315")},
	{sty.Hex("#e9def2"), sty.Hex("#3b2c66")},
	{sty.Hex("#dce9dc"), sty.Hex("#274b33")},
	{sty.Hex("#f2dccb"), sty.Hex("#6a2e1e")},
	{sty.Hex("#dad6ec"), sty.Hex("#2b2540")},
	{sty.Hex("#cfeae6"), sty.Hex("#14504a")},
}

func seedHash(seed string) int {
	h := fnv.New32a()
	h.Write([]byte(seed))
	return int(h.Sum32() & 0x7fffffff)
}

func artPalFor(seed string) tideArtPal {
	if seed == "" {
		return tideArtPals[0]
	}
	return tideArtPals[seedHash(seed)%len(tideArtPals)]
}

func artPalByKind(k coverKind) tideArtPal {
	idx := int(k) % len(tideArtPals)
	if idx < 0 {
		idx = 0
	}
	return tideArtPals[idx]
}

func playlistColors(seed string, dark bool) (bg, fg sty.Color) {
	pt := playlistTones[seedHash(seed)%len(playlistTones)]
	if dark {
		return pt.fg, pt.tone
	}
	return pt.tone, pt.fg
}

// drawCoverArt paints the 10 geometric album illustrations from Cover.tsx onto
// r, clipped to radius. Coordinates map the 0..100 SVG viewBox onto r.
func drawCoverArt(p *ui.Painter, r ui.Rect, kind coverKind, pal tideArtPal, radius float32) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	s := max(r.W, r.H) / 100.0
	ox := r.X + (r.W-100*s)/2
	oy := r.Y + (r.H-100*s)/2
	px := func(x float32) float32 { return ox + x*s }
	py := func(y float32) float32 { return oy + y*s }
	ps := func(v float32) float32 { return v * s }
	fillCircle := func(cx, cy, rad float32, col sty.Color) {
		rr := ps(rad)
		p.Fill(ui.Rect{X: px(cx) - rr, Y: py(cy) - rr, W: rr * 2, H: rr * 2}, col, rr)
	}
	waveFill := func(y float32, col sty.Color) {
		var path ui.Path
		path.MoveTo(px(0), py(y))
		for seg := 0; seg < 4; seg++ {
			x0 := float32(seg) * 25
			dir := float32(-11)
			if seg%2 == 1 {
				dir = 11
			}
			path.QuadTo(px(x0+12.5), py(y+dir), px(x0+25), py(y))
		}
		path.LineTo(px(100), py(100)).LineTo(px(0), py(100)).Close()
		p.FillPath(&path, col)
	}

	p.Clip(r, radius, func() {
		p.Fill(r, pal.bg, 0)
		switch kind {
		case kindHorizon:
			fillCircle(50, 50, 27, pal.c[0])
			p.Fill(ui.Rect{X: px(0), Y: py(58), W: ps(100), H: ps(42)}, pal.c[1], 0)
			p.Fill(ui.Rect{X: px(28), Y: py(64), W: ps(44), H: ps(3)}, pal.c[0].Alpha(0.9), ps(1.5))
			p.Fill(ui.Rect{X: px(36), Y: py(71), W: ps(28), H: ps(3)}, pal.c[0].Alpha(0.65), ps(1.5))
			p.Fill(ui.Rect{X: px(43), Y: py(78), W: ps(14), H: ps(3)}, pal.c[0].Alpha(0.4), ps(1.5))
			fillCircle(16, 18, 1.5, pal.fg)
			fillCircle(82, 14, 1.0, pal.fg)
			fillCircle(72, 30, 1.2, pal.c[2])
		case kindWaves:
			fillCircle(74, 20, 9, pal.c[2])
			waveFill(38, pal.c[0])
			waveFill(54, pal.c[1])
			waveFill(70, pal.c[2])
			waveFill(86, pal.c[0])
		case kindArches:
			arch := func(x, yTop, rad float32, col sty.Color) {
				p.Fill(ui.Rect{X: px(x), Y: py(yTop - rad), W: ps(rad * 2), H: ps(100 - (yTop - rad) + rad)}, col, ps(rad))
			}
			arch(10, 50, 40, pal.c[0])
			arch(24, 52, 26, pal.c[1])
			arch(38, 54, 12, pal.c[2])
		case kindMoon:
			fillCircle(48, 46, 27, pal.c[0])
			fillCircle(60, 38, 23, pal.bg)
			fillCircle(74, 26, 4, pal.c[1])
			fillCircle(22, 22, 1.6, pal.c[1])
			fillCircle(30, 62, 1.2, pal.c[0])
			var dune ui.Path
			dune.MoveTo(px(0), py(82)).QuadTo(px(25), py(68), px(50), py(82)).QuadTo(px(75), py(96), px(100), py(82)).LineTo(px(100), py(100)).LineTo(px(0), py(100)).Close()
			p.FillPath(&dune, pal.c[2])
		case kindLeaves:
			for i, deg := range []float64{0, 60, 120, 180, 240, 300} {
				col := pal.c[0]
				if i%2 == 1 {
					col = pal.c[1]
				}
				rad := deg * math.Pi / 180
				cx := 50 + 21*float32(math.Sin(rad))
				cy := 50 - 21*float32(math.Cos(rad))
				fillCircle(cx, cy, 13, col)
			}
			fillCircle(50, 50, 8, pal.c[2])
		case kindDots:
			for k := range 25 {
				i, j := k%5, k/5
				mid := i == 2 && j == 2
				dk := (i == 0 && j == 4) || (i == 4 && j == 0)
				rad := float32(3) + float32((i*3+j*5)%4)*1.6
				if mid {
					rad = 11
				}
				col := pal.c[0]
				if mid || dk {
					col = pal.c[1]
				}
				fillCircle(float32(14+i*18), float32(14+j*18), rad, col)
			}
		case kindStripes:
			fillCircle(74, 24, 11, pal.c[1])
			for i, h := range []float32{40, 64, 86, 54, 72} {
				col := pal.c[0]
				if i%2 == 1 {
					col = pal.c[2]
				}
				p.Fill(ui.Rect{X: px(10 + float32(i)*17.5), Y: py(100 - h), W: ps(14), H: ps(h + 10)}, col, ps(7))
			}
		case kindBlocks:
			fillCircle(0, 0, 62, pal.c[0])
			fillCircle(78, 24, 14, pal.c[1])
			p.Fill(ui.Rect{X: px(52), Y: py(52), W: ps(48), H: ps(48)}, pal.c[2], 0)
			var tri ui.Path
			tri.MoveTo(px(0), py(100)).LineTo(px(28), py(58)).LineTo(px(56), py(100)).Close()
			p.FillPath(&tri, pal.fg)
		case kindPeaks:
			fillCircle(26, 26, 11, pal.c[1])
			var m1 ui.Path
			m1.MoveTo(px(-10), py(100)).LineTo(px(38), py(36)).LineTo(px(86), py(100)).Close()
			p.FillPath(&m1, pal.c[2])
			var capPath ui.Path
			capPath.MoveTo(px(38), py(36)).LineTo(px(28), py(50)).LineTo(px(34), py(48)).LineTo(px(38), py(54)).LineTo(px(44), py(47)).LineTo(px(48), py(50)).Close()
			p.FillPath(&capPath, pal.c[0])
			var m2 ui.Path
			m2.MoveTo(px(40), py(100)).LineTo(px(74), py(50)).LineTo(px(108), py(100)).Close()
			p.FillPath(&m2, pal.c[0])
		default: // kindRings
			cx, cy := px(50), py(50)
			for _, st := range []struct {
				rad, w float32
				col    sty.Color
			}{
				{41, 1.5, pal.c[0]},
				{34, 3.0, pal.c[0]},
				{26, 5.0, pal.c[0]},
				{17, 2.0, pal.c[2]},
			} {
				ring := (&ui.Path{}).Circle(cx, cy, ps(st.rad))
				p.StrokePath(ring, ps(st.w), st.col)
			}
			fillCircle(50, 50, 10, pal.c[1])
		}
	})
}

// coverArtBox renders a pure geometric cover art square/box.
func coverArtBox(kind coverKind, pal tideArtPal, radius float32) ui.Element {
	return ui.Box().Style(sty.Radius(radius)).Draw(func(p *ui.Painter, r ui.Rect) {
		drawCoverArt(p, r, kind, pal, radius)
	})
}

// coverSeeded renders a real bitmap cover when url is present, or geometric
// vector art derived from seed while empty or failed.
func (a *app) coverSeeded(url, seed string, px int, size, radius float32) ui.Element {
	if url != "" {
		return a.cover(url, px, size, radius)
	}
	pal := artPalFor(seed)
	return ui.Box().Style(sty.Width(size), sty.Height(size), sty.Radius(radius), sty.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
		drawCoverArt(p, r, pal.kind, pal, radius)
	})
}

// coverFillSeeded fills its parent with a real cover image or deterministic
// geometric cover art when url is empty.
func (a *app) coverFillSeeded(url, seed string, px int, radius float32) {
	if url != "" {
		a.coverFill(url, px, radius)
		return
	}
	pal := artPalFor(seed)
	ui.Box().Style(sty.Position(sty.Absolute), sty.Top(0), sty.Left(0), sty.Right(0), sty.Bottom(0), sty.Radius(radius)).Draw(func(p *ui.Painter, r ui.Rect) {
		drawCoverArt(p, r, pal.kind, pal, radius)
	})
}

// mosaicCover renders React's 2x2 Mosaic playlist cover when tracks provide
// multiple distinct covers or fallback tiles; when the playlist has its own
// cover URL and no loaded tracks, it displays that cover cleanly.
func (a *app) mosaicCover(pl *music.Playlist, px int, radius float32) {
	var urls, seeds []string
	seen := map[string]bool{}
	for i := range pl.Tracks {
		tr := &pl.Tracks[i]
		key := tr.Album.ImageURL
		if key == "" {
			key = "seed:" + tr.Album.ID + ":" + tr.ID
		}
		if !seen[key] {
			seen[key] = true
			urls = append(urls, tr.Album.ImageURL)
			seeds = append(seeds, tr.Album.Name+tr.Name+tr.ID)
			if len(urls) == 4 {
				break
			}
		}
	}
	if len(urls) == 0 && pl.ImageURL != "" {
		a.coverFill(pl.ImageURL, px, radius)
		return
	}
	for len(urls) < 4 {
		idx := len(urls)
		if len(urls) > 0 && urls[0] != "" {
			urls = append(urls, urls[idx%len(urls)])
			seeds = append(seeds, seeds[idx%len(seeds)])
		} else {
			urls = append(urls, "")
			seeds = append(seeds, pl.ID+pl.Name+string(rune('A'+idx)))
		}
	}
	cellR := max(4, radius*0.38)
	ui.Box().Style(sty.Position(sty.Absolute), sty.Top(0), sty.Left(0), sty.Right(0), sty.Bottom(0), sty.Columns(sty.Repeat(2, sty.Fr(1))), sty.Gap(3), sty.Padding(3), sty.Radius(radius), sty.Background(a.pal.card2)).Children(func() {
		for i := range 4 {
			u, sd := urls[i], seeds[i]
			ui.Box().Key(i).Style(sty.AspectRatio(1), sty.Radius(cellR)).Children(func() {
				a.coverFillSeeded(u, sd, max(120, px/2), cellR)
			})
		}
	})
}

// currentArtPal returns a color scheme derived from the currently playing
// track's cover (or its deterministic art palette when no bitmap is loaded).
func (a *app) currentArtPal() tideArtPal {
	tr := a.pl.Current()
	if tr == nil {
		return tideArtPals[0]
	}
	if tr.Album.ImageURL != "" {
		art := a.art.get(sized(tr.Album.ImageURL, 600), true)
		if art == nil {
			art = a.npArt
		}
		if art != nil && !art.failed && art.tint.A > 0 {
			t := art.tint
			bg := t.MixOklab(sty.Hex("#181715"), 0.58)
			fg := sty.Hex("#f5f2ec")
			acc := t.MixOklab(sty.Hex("#ffffff"), 0.22)
			deep := t.MixOklab(sty.Hex("#1d1c19"), 0.18)
			soft := t.MixOklab(sty.Hex("#ffffff"), 0.38)
			return tideArtPal{
				kind: kindHorizon, bg: bg, fg: fg,
				accent: acc, deep: deep, soft: soft,
				c: [3]sty.Color{acc, bg.MixOklab(white, 0.1), soft},
			}
		}
	}
	return artPalFor(tr.Album.ID + tr.Album.Name + tr.Name + tr.ID)
}

// emptyStateCard renders the rounded card with a CoverArt badge, bold title,
// description and optional action from React's common.tsx EmptyState.
func (a *app) emptyStateCard(kind coverKind, title, desc string, action func()) {
	p := a.pal
	pal := artPalByKind(kind)
	card := ui.Column().Style(sty.Radius(32), sty.Background(p.card), sty.Padding(52, 24), sty.Align(sty.Center), sty.Gap(6))
	shadowSoft(card, p)
	card.Children(func() {
		badge := ui.Box().Style(sty.Width(96), sty.Height(96), sty.Radius(28), sty.Margin(0, 0, 14, 0)).Draw(func(pt *ui.Painter, r ui.Rect) {
			drawCoverArt(pt, r, kind, pal, 28)
		})
		shadowLift(badge, p)
		ui.Text(title).Style(sty.FontSize(18), sty.FontWeight(700), sty.TextAlign(sty.Center))
		if desc != "" {
			ui.Text(desc).Style(sty.FontSize(13.5), sty.TextColor(p.muted), sty.TextAlign(sty.Center), sty.MaxWidth(360), sty.LineHeight(1.5))
		}
		if action != nil {
			ui.Row().Style(sty.Margin(14, 0, 0, 0), sty.Gap(10), sty.Justify(sty.Center)).Children(action)
		}
	})
}
