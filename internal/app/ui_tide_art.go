package app

import (
	"hash/fnv"
	"math"
	"time"

	"github.com/egoist/mygo/ui"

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
	bg     ui.Color
	fg     ui.Color
	accent ui.Color
	deep   ui.Color
	soft   ui.Color
	c      [3]ui.Color
}

var tideArtPals = []tideArtPal{
	{
		kind: kindHorizon, bg: ui.Hex("#1e2a47"), fg: ui.Hex("#f4efe6"),
		accent: ui.Hex("#f2b84b"), deep: ui.Hex("#3c5a9e"), soft: ui.Hex("#8fa8e0"),
		c: [3]ui.Color{ui.Hex("#f2b84b"), ui.Hex("#2e3f6b"), ui.Hex("#e8735a")},
	},
	{
		kind: kindWaves, bg: ui.Hex("#2f7f79"), fg: ui.Hex("#f7f1e3"),
		accent: ui.Hex("#f08a6c"), deep: ui.Hex("#2f7f79"), soft: ui.Hex("#6fc3bb"),
		c: [3]ui.Color{ui.Hex("#f1e3c8"), ui.Hex("#245f5b"), ui.Hex("#e8735a")},
	},
	{
		kind: kindArches, bg: ui.Hex("#c8553d"), fg: ui.Hex("#fbf0e2"),
		accent: ui.Hex("#f5c16c"), deep: ui.Hex("#c8553d"), soft: ui.Hex("#f08a6c"),
		c: [3]ui.Color{ui.Hex("#f5e6d0"), ui.Hex("#e58b5a"), ui.Hex("#8e3426")},
	},
	{
		kind: kindMoon, bg: ui.Hex("#2b2540"), fg: ui.Hex("#f1ecfa"),
		accent: ui.Hex("#b9a7e8"), deep: ui.Hex("#7058c4"), soft: ui.Hex("#b9a7e8"),
		c: [3]ui.Color{ui.Hex("#b9a7e8"), ui.Hex("#f6e7a1"), ui.Hex("#4a3f6b")},
	},
	{
		kind: kindLeaves, bg: ui.Hex("#3f6b4f"), fg: ui.Hex("#eef5e6"),
		accent: ui.Hex("#f1b7b0"), deep: ui.Hex("#3f8a5c"), soft: ui.Hex("#8fd0a4"),
		c: [3]ui.Color{ui.Hex("#cfe3c8"), ui.Hex("#f1b7b0"), ui.Hex("#2a4a37")},
	},
	{
		kind: kindDots, bg: ui.Hex("#dce6f2"), fg: ui.Hex("#1f2a3a"),
		accent: ui.Hex("#4f78b3"), deep: ui.Hex("#4f78b3"), soft: ui.Hex("#8db3e8"),
		c: [3]ui.Color{ui.Hex("#6c8ebf"), ui.Hex("#2f343b"), ui.Hex("#f4f8fc")},
	},
	{
		kind: kindStripes, bg: ui.Hex("#f0c15a"), fg: ui.Hex("#3a2616"),
		accent: ui.Hex("#7a4b2a"), deep: ui.Hex("#c98a0f"), soft: ui.Hex("#f0c15a"),
		c: [3]ui.Color{ui.Hex("#5a3b28"), ui.Hex("#f7e7c0"), ui.Hex("#d9893b")},
	},
	{
		kind: kindBlocks, bg: ui.Hex("#1d1b24"), fg: ui.Hex("#f5f3f8"),
		accent: ui.Hex("#d7f05a"), deep: ui.Hex("#d13f7c"), soft: ui.Hex("#f07aa8"),
		c: [3]ui.Color{ui.Hex("#e85d8e"), ui.Hex("#d7f05a"), ui.Hex("#5b4fe0")},
	},
	{
		kind: kindPeaks, bg: ui.Hex("#8a9ba8"), fg: ui.Hex("#10202b"),
		accent: ui.Hex("#c65a3a"), deep: ui.Hex("#c65a3a"), soft: ui.Hex("#f08e6c"),
		c: [3]ui.Color{ui.Hex("#edefea"), ui.Hex("#c65a3a"), ui.Hex("#51636f")},
	},
	{
		kind: kindRings, bg: ui.Hex("#edeae2"), fg: ui.Hex("#121212"),
		accent: ui.Hex("#e4372b"), deep: ui.Hex("#e4372b"), soft: ui.Hex("#ff7468"),
		c: [3]ui.Color{ui.Hex("#121212"), ui.Hex("#e4372b"), ui.Hex("#9a968c")},
	},
}

// playlistTones mirrors the pastel/dark-text tones of PLAYLISTS in React.
var playlistTones = []struct{ tone, fg ui.Color }{
	{ui.Hex("#f6e7be"), ui.Hex("#4b3315")},
	{ui.Hex("#e9def2"), ui.Hex("#3b2c66")},
	{ui.Hex("#dce9dc"), ui.Hex("#274b33")},
	{ui.Hex("#f2dccb"), ui.Hex("#6a2e1e")},
	{ui.Hex("#dad6ec"), ui.Hex("#2b2540")},
	{ui.Hex("#cfeae6"), ui.Hex("#14504a")},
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

func playlistColors(seed string, dark bool) (bg, fg ui.Color) {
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
	fillCircle := func(cx, cy, rad float32, col ui.Color) {
		rr := ps(rad)
		p.Fill(ui.Rect{X: px(cx) - rr, Y: py(cy) - rr, W: rr * 2, H: rr * 2}, col, rr)
	}
	waveFill := func(y float32, col ui.Color) {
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
			arch := func(x, yTop, rad float32, col ui.Color) {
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
				col    ui.Color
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
func coverArtBox(c *ui.Context, kind coverKind, pal tideArtPal, radius float32) ui.Element {
	return ui.Box(c).Radius(radius).Draw(func(p *ui.Painter, r ui.Rect) {
		drawCoverArt(p, r, kind, pal, radius)
	})
}

// coverSeeded renders a real bitmap cover when url is present, or geometric
// vector art derived from seed while empty or failed.
func (a *app) coverSeeded(c *ui.Context, url, seed string, px int, size, radius float32) ui.Element {
	if url != "" {
		return a.cover(c, url, px, size, radius)
	}
	pal := artPalFor(seed)
	return ui.Box(c).Size(size, size).Radius(radius).Shrink(0).Draw(func(p *ui.Painter, r ui.Rect) {
		drawCoverArt(p, r, pal.kind, pal, radius)
	})
}

// coverFillSeeded fills its parent with a real cover image or deterministic
// geometric cover art when url is empty.
func (a *app) coverFillSeeded(c *ui.Context, url, seed string, px int, radius float32) {
	if url != "" {
		a.coverFill(c, url, px, radius)
		return
	}
	pal := artPalFor(seed)
	ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).Radius(radius).Draw(func(p *ui.Painter, r ui.Rect) {
		drawCoverArt(p, r, pal.kind, pal, radius)
	})
}

// mosaicCover renders React's 2x2 Mosaic playlist cover when tracks provide
// multiple distinct covers or fallback tiles; when the playlist has its own
// cover URL and no loaded tracks, it displays that cover cleanly.
func (a *app) mosaicCover(c *ui.Context, pl *music.Playlist, px int, radius float32) {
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
		a.coverFill(c, pl.ImageURL, px, radius)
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
	ui.Grid(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).Columns(2).Gap(3).Padding(3).Radius(radius).Background(a.pal.card2).Children(func() {
		for i := range 4 {
			u, sd := urls[i], seeds[i]
			ui.Box(c.Key(i)).AspectRatio(1).Radius(cellR).Children(func() {
				a.coverFillSeeded(c, u, sd, max(120, px/2), cellR)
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
			bg := t.MixOklab(ui.Hex("#181715"), 0.58)
			fg := ui.Hex("#f5f2ec")
			acc := t.MixOklab(ui.Hex("#ffffff"), 0.22)
			deep := t.MixOklab(ui.Hex("#1d1c19"), 0.18)
			soft := t.MixOklab(ui.Hex("#ffffff"), 0.38)
			return tideArtPal{
				kind: kindHorizon, bg: bg, fg: fg,
				accent: acc, deep: deep, soft: soft,
				c: [3]ui.Color{acc, bg.MixOklab(white, 0.1), soft},
			}
		}
	}
	return artPalFor(tr.Album.ID + tr.Album.Name + tr.Name + tr.ID)
}

// emptyStateCard renders the rounded card with a CoverArt badge, bold title,
// description and optional action from React's common.tsx EmptyState.
func (a *app) emptyStateCard(c *ui.Context, kind coverKind, title, desc string, action func()) {
	p := a.pal
	pal := artPalByKind(kind)
	card := ui.Column(c).Radius(32).Background(p.card).Padding(52, 24).AlignItems(ui.Center).Gap(6)
	shadowSoft(card, p)
	card.Children(func() {
		badge := ui.Box(c).Size(96, 96).Radius(28).Margin(0, 0, 14, 0).Draw(func(pt *ui.Painter, r ui.Rect) {
			drawCoverArt(pt, r, kind, pal, 28)
		})
		shadowLift(badge, p)
		ui.Text(c, title).FontSize(18).FontWeight(700).TextAlign(ui.Center)
		if desc != "" {
			ui.Text(c, desc).FontSize(13.5).TextColor(p.muted).TextAlign(ui.Center).MaxWidth(360).LineHeight(1.5)
		}
		if action != nil {
			ui.Row(c).Margin(14, 0, 0, 0).Gap(10).Justify(ui.Center).Children(action)
		}
	})
}

// waveScrubber draws React's Material 3 Expressive WaveSeek progress bar:
// an animated sine wave ahead of the thumb while playing, flattening smoothly
// when paused, and a vertical rounded pill thumb.
func (a *app) waveScrubber(c *ui.Context, st *scrubState, trackColor, color ui.Color) ui.Element {
	if a.settings.Smoke {
		return a.scrubber(c, st, trackColor, color, 28, color)
	}
	pl := a.pl
	dur := pl.Duration().Seconds()
	if !st.active && !st.held {
		st.v = pl.Position().Seconds()
	}
	const height = 30
	s := ui.SliderBase(c, &st.v, 0, max(dur, 1)).Height(height).FocusRing(false).Label(T("Progress")).Cursor(ui.CursorPointer)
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
		st.active = false
		pl.Seek(secs(min(st.v, max(0, dur-1))))
	case s.Changed():
		pl.Seek(secs(min(st.v, max(0, dur-1))))
	}
	reduce := c.Preferences().ReduceMotion
	playing := pl.Playing() && !pl.Loading()
	ampTarget := float32(0)
	if playing || st.active {
		ampTarget = 1
	}
	amp := s.AnimateTo("wave-amp", ampTarget, ui.Animation{Duration: 380 * time.Millisecond})
	thumbScale := float32(1)
	if st.active {
		thumbScale = 1.18
	}
	thumbScale = s.AnimateTo("thumb-s", thumbScale, ui.Snappy)

	s.Draw(func(p *ui.Painter, r ui.Rect) {
		at := st.v
		if !st.active {
			at = pl.Position().Seconds()
		}
		frac := float32(0)
		if dur > 0 {
			frac = float32(min(1, max(0, at/dur)))
		}
		head := r.X + r.W*frac
		mid := r.Y + r.H/2

		// Unplayed flat track from head to end.
		if head < r.X+r.W {
			p.Fill(ui.Rect{X: head, Y: mid - 2, W: r.X + r.W - head, H: 4}, trackColor, 2)
		}

		// Played wave or line from start to head.
		if head > r.X+1 {
			if amp > 0.02 {
				phase := 0.0
				if playing && !reduce {
					phase = float64(p.Now().UnixMilli()%1000) / 1000.0 * 2 * math.Pi
				}
				const waveLen = 24.0
				amplitude := float64(4.5 * amp)
				var wave ui.Path
				steps := max(8, int((head-r.X)/2.5))
				for i := 0; i <= steps; i++ {
					x := r.X + (head-r.X)*float32(i)/float32(steps)
					ang := float64(x-r.X)/waveLen*2*math.Pi + phase
					y := mid + float32(math.Sin(ang)*amplitude)
					if i == 0 {
						wave.MoveTo(x, y)
					} else {
						wave.LineTo(x, y)
					}
				}
				p.StrokePath(&wave, 4, color)
			} else {
				p.Fill(ui.Rect{X: r.X, Y: mid - 2, W: head - r.X, H: 4}, color, 2)
			}
		}

		// Vertical pill thumb (5x24 at rest).
		tw := 5 * thumbScale
		th := (height - 6) * thumbScale
		p.Fill(ui.Rect{X: head - tw/2, Y: mid - th/2, W: tw, H: th}, color, tw/2)

		switch {
		case playing && !reduce:
			p.After(time.Second / 24)
		case pl.Playing() && !st.active && dur > 0:
			perPixel := dur / float64(max(1, r.W*p.Scale()))
			p.After(max(16*time.Millisecond, secs(perPixel)))
		}
	})
	return s
}
