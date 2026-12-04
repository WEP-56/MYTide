package app

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"mygo-music/internal/player"
)

// palette holds the app's colors, for the light and the dark appearance.
type palette struct {
	dark      bool
	bg        ui.Color // --surface: the content's background
	sidebar   ui.Color // --mica: the window shell and sidebar background
	card      ui.Color // --card: elevated surface cards
	card2     ui.Color // --card2: tonal secondary fills
	text      ui.Color // --ink: primary text
	muted     ui.Color // --ink2: secondary text
	faint     ui.Color // --ink3: subtle text
	hairline  ui.Color
	hover     ui.Color
	press     ui.Color
	accent    ui.Color // --brand
	onAccent  ui.Color
	tint      ui.Color // --tint: dynamic or default warm gold
	onTint    ui.Color // --ontint: readable foreground on tint
	deep      ui.Color // --deep: dynamic or default deep accent
	cardShade ui.Color
}

// useAccent makes the app's accent the theme's, with its hover and press: left
// alone, those stay MyGo's blue, which primary buttons turned under the pointer.
// They go darker in light mode; in dark mode hover goes lighter, as MyGo's do.
func useAccent(t *ui.Theme, p palette) {
	black, white := ui.Hex("#000000"), ui.Hex("#ffffff")
	t.Accent, t.AccentText = p.accent, p.onAccent
	t.AccentHover, t.AccentPressed = p.accent.MixOklab(black, 0.1), p.accent.MixOklab(black, 0.2)
	if p.dark {
		t.AccentHover, t.AccentPressed = p.accent.MixOklab(white, 0.15), p.accent.MixOklab(black, 0.15)
	}
}

func paletteFor(t *ui.Theme) palette {
	if t.Dark {
		return palette{
			dark:      true,
			bg:        ui.Hex("#1e1d1b"),
			sidebar:   ui.Hex("#151412"),
			card:      ui.Hex("#2a2927"),
			card2:     ui.Hex("#33322f"),
			text:      ui.Hex("#f3f0ea"),
			muted:     ui.Hex("#aaa59b"),
			faint:     ui.Hex("#6f6b63"),
			hairline:  ui.RGBA(255, 255, 255, 0.07),
			hover:     ui.RGBA(243, 240, 234, 0.06),
			press:     ui.RGBA(243, 240, 234, 0.11),
			accent:    ui.Hex("#ff6a42"),
			onAccent:  ui.Hex("#ffffff"),
			tint:      ui.Hex("#f2b84b"),
			onTint:    ui.Hex("#1d1c19"),
			deep:      ui.Hex("#8fa8e0"),
			cardShade: ui.RGBA(0, 0, 0, 0.45),
		}
	}
	return palette{
		bg:        ui.Hex("#f6f4ef"),
		sidebar:   ui.Hex("#e7e3da"),
		card:      ui.Hex("#ffffff"),
		card2:     ui.Hex("#eeebe3"),
		text:      ui.Hex("#1d1c19"),
		muted:     ui.Hex("#6a665d"),
		faint:     ui.Hex("#a39e93"),
		hairline:  ui.RGBA(29, 28, 25, 0.07),
		hover:     ui.RGBA(29, 28, 25, 0.05),
		press:     ui.RGBA(29, 28, 25, 0.09),
		accent:    ui.Hex("#ea4f27"),
		onAccent:  ui.Hex("#ffffff"),
		tint:      ui.Hex("#f2b84b"),
		onTint:    ui.Hex("#1d1c19"),
		deep:      ui.Hex("#3c5a9e"),
		cardShade: ui.RGBA(64, 48, 20, 0.14),
	}
}

// readableOn picks dark or white text for readable contrast on bg.
func readableOn(bg ui.Color) ui.Color {
	lum := 0.2126*float64(bg.R) + 0.7152*float64(bg.G) + 0.0722*float64(bg.B)
	if lum > 0.6 {
		return ui.Hex("#1d1c19")
	}
	return ui.Hex("#ffffff")
}

// shadowSoft applies --sh1 from the React design system.
func shadowSoft(el ui.Element, p palette) ui.Element {
	if p.dark {
		return el.Shadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, 0.3)).Shadow(0, 3, 10, 0, ui.RGBA(0, 0, 0, 0.22))
	}
	return el.Shadow(0, 1, 2, 0, ui.RGBA(64, 48, 20, 0.06)).Shadow(0, 3, 10, 0, ui.RGBA(64, 48, 20, 0.05))
}

// shadowLift applies --sh2 from the React design system.
func shadowLift(el ui.Element, p palette) ui.Element {
	if p.dark {
		return el.Shadow(0, 2, 4, 0, ui.RGBA(0, 0, 0, 0.3)).Shadow(0, 10, 28, 0, ui.RGBA(0, 0, 0, 0.42))
	}
	return el.Shadow(0, 2, 4, 0, ui.RGBA(64, 48, 20, 0.06)).Shadow(0, 10, 28, 0, ui.RGBA(64, 48, 20, 0.13))
}

// shadowFloat applies --sh3 from the React design system.
func shadowFloat(el ui.Element, p palette) ui.Element {
	if p.dark {
		return el.Shadow(0, 4, 10, 0, ui.RGBA(0, 0, 0, 0.35)).Shadow(0, 26, 60, 0, ui.RGBA(0, 0, 0, 0.6))
	}
	return el.Shadow(0, 4, 10, 0, ui.RGBA(64, 48, 20, 0.08)).Shadow(0, 26, 60, 0, ui.RGBA(64, 48, 20, 0.24))
}

// iconButton is a borderless button showing an icon, which a soft circle
// marks under the pointer and which gives a little as it is pressed.
func iconButton(c *ui.Context, icon *ui.SVG, size float32, color ui.Color, label string) ui.Element {
	b := roundButton(c, size, color, label)
	b.Children(func() { ui.Icon(c, icon).Size(size, size) })
	return b
}

// playButton is the icon button that plays and pauses, its icon turning
// from one into the other.
func playButton(c *ui.Context, playing bool, size float32, color ui.Color) ui.Element {
	b := roundButton(c, size, color, T("Play/Pause"))
	b.Children(func() { playPause(c, b, playing, size) })
	return b
}

// playPause draws the icon of b, a button that plays and pauses: as it
// goes from one to the other, the icon going shrinks and fades as the one
// coming grows in, with a little spring.
func playPause(c *ui.Context, b ui.Element, playing bool, size float32) {
	to := float32(0)
	if playing {
		to = 1
	}
	v := b.AnimateTo("playing", to, ui.Animation{Spring: ui.SpringOptions{Duration: 340 * time.Millisecond, Bounce: 0.3}})
	ui.Box(c).Size(size, size).Children(func() {
		for _, icon := range []struct {
			svg   *ui.SVG
			shown float32
		}{{iconPlay, 1 - v}, {iconPause, v}} {
			if icon.shown <= 0.01 {
				continue
			}
			s := 0.4 + 0.6*icon.shown
			ui.Icon(c, icon.svg).Absolute().Top(0).Left(0).Size(size, size).Scale(s, s).Opacity(min(icon.shown, 1))
		}
	})
}

// roundButton is the button of iconButton, without its icon.
func roundButton(c *ui.Context, size float32, color ui.Color, label string) ui.Element {
	b := ui.ButtonBase(c).Size(size+16, size+16).Center().Radius(999).Label(label).TextColor(color)
	bg := ui.Transparent
	if b.Hovered() {
		bg = ui.RGBA(128, 128, 128, 0.14)
	}
	b.Background(b.AnimateColor("bg", bg, ui.Animation{Duration: 120 * time.Millisecond}))
	pose := ui.Pose{}
	if b.Pressed() {
		pose.Scale = 0.88
	}
	b.AnimatePose(pose, ui.Snappy)
	return b
}

// pillButton is a rounded button with an icon and a label.
func pillButton(c *ui.Context, icon *ui.SVG, label string, bg, fg ui.Color) ui.Element {
	b := ui.ButtonBase(c).Height(36).PaddingX(18).Gap(8).Radius(999).AlignItems(ui.Center).TextColor(fg)
	fill := bg
	if b.Hovered() {
		fill = bg.Mix(ui.RGB(255, 255, 255), 0.12)
	}
	b.Background(b.AnimateColor("bg", fill, ui.Animation{Duration: 120 * time.Millisecond}))
	pose := ui.Pose{}
	if b.Pressed() {
		pose.Scale = 0.96
	}
	b.AnimatePose(pose, ui.Snappy)
	b.Children(func() {
		if icon != nil {
			ui.Icon(c, icon).Size(14, 14)
		}
		ui.Text(c, label).FontSize(14).FontWeight(600).SingleLine()
	})
	return b
}

// cover shows an artwork, or a placeholder of the same size while it loads.
func (a *app) cover(c *ui.Context, url string, px int, size, radius float32) ui.Element {
	p := a.pal
	box := ui.Box(c).Size(size, size).Radius(radius).Center()
	bmp := bitmap(a.art.get(sized(url, px), false))
	in := artIn(box, bmp)
	if in < 1 {
		box.Background(p.hover)
	}
	box.Children(func() {
		if in < 1 {
			ui.Icon(c, iconNote).Size(size*0.3, size*0.3).TextColor(p.faint).Opacity(1 - in)
		}
		artImage(c, bmp, radius, in)
	})
	return box
}

// bitmap returns the cover of art, nil while it loads.
func bitmap(art *artwork) *ui.Bitmap {
	if art == nil {
		return nil
	}
	return art.bmp
}

// backdrop returns the blurred cover of art, nil while it loads.
func backdrop(art *artwork) *ui.Bitmap {
	if art == nil {
		return nil
	}
	return art.backdrop
}

// artFade is how an artwork fades in over its placeholder.
var artFade = ui.Animation{Duration: 320 * time.Millisecond}

// artIn returns how far bmp has faded in on el, the element that shows it
// or its placeholder: over a moment once it loads while el shows, and at
// once if it was ready as el first showed.
func artIn(el ui.Element, bmp *ui.Bitmap) float32 {
	if bmp == nil {
		return el.Jump("art", 0)
	}
	return el.AnimateTo("art", 1, artFade)
}

// artImage fills its parent with bmp, its corners rounded by radius, as
// far faded in as in.
func artImage(c *ui.Context, bmp *ui.Bitmap, radius, in float32) {
	if bmp == nil || in <= 0 {
		return
	}
	img := ui.Image(c, bmp).Absolute().Top(0).Left(0).Right(0).Bottom(0).Fit(ui.Cover).Radius(radius)
	if in < 1 {
		img.Opacity(in)
	}
}

// clock formats a duration as minutes and seconds.
func clock(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	s := int(d.Round(time.Second) / time.Second)
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

// greeting returns what to say at this hour.
func greeting(now time.Time) string {
	switch h := now.Hour(); {
	case h < 5:
		return T("Good night")
	case h < 12:
		return T("Good morning")
	case h < 18:
		return T("Good afternoon")
	default:
		return T("Good evening")
	}
}

// bars draws n bars of an equalizer in r, from the levels of what plays,
// smoothed in st between frames; idle bars rest low.
type barState struct {
	h    [player.Bands]float32
	last time.Time
}

func (st *barState) step(now time.Time, target [player.Bands]float32, live bool) {
	dt := float32(now.Sub(st.last).Seconds())
	if st.last.IsZero() || dt > 0.2 {
		dt = 0.016
	}
	st.last = now
	for i := range st.h {
		tg := target[i]
		if !live {
			tg = 0
		}
		k := float32(18) // rises fast
		if tg < st.h[i] {
			k = 6 // falls slowly
		}
		st.h[i] += (tg - st.h[i]) * min(1, k*dt)
	}
}

// group returns the mean of bands [from, to).
func (st *barState) group(from, to int) float32 {
	var s float32
	for i := from; i < to; i++ {
		s += st.h[i]
	}
	return s / float32(to-from)
}

func drawBars(p *ui.Painter, r ui.Rect, st *barState, n int, color ui.Color, minH float32) {
	gap := r.W / float32(n) * 0.38
	w := (r.W - gap*float32(n-1)) / float32(n)
	per := player.Bands / n
	for i := range n {
		// Shape the response: low bands are loud already.
		v := st.group(i*per, (i+1)*per)
		v = v * v * 1.15
		h := max(minH, min(r.H, r.H*v))
		x := r.X + float32(i)*(w+gap)
		p.Fill(ui.Rect{X: x, Y: r.Y + (r.H-h)/2, W: w, H: h}, color, w/2)
	}
}

type segmentItem struct {
	label string
	icon  *ui.SVG
}

// segmented is a rounded pill segmented control matching the React Segmented
// component: segments of equal width in a tonal capsule track, the chosen one
// raised on a sliding card pill.
func segmented(c *ui.Context, selected *int, labels ...string) bool {
	items := make([]segmentItem, len(labels))
	for i, l := range labels {
		items[i] = segmentItem{label: l}
	}
	return segmentedItems(c, selected, 0, items...)
}

func segmentedItems(c *ui.Context, selected *int, totalWidth float32, items ...segmentItem) bool {
	if len(items) == 0 {
		return false
	}
	p := paletteFor(c.Theme())
	const height, inset = 40, 4
	segH := float32(height - 2*inset)
	width := float32(0)
	if totalWidth > 0 {
		width = (totalWidth - 2*inset) / float32(len(items))
	} else {
		for _, it := range items {
			w, _ := c.MeasureText(0, ui.Span{Text: it.label, Size: 13.5, Weight: 500})
			extra := float32(28)
			if it.icon != nil {
				extra += 20
			}
			width = max(width, w+extra)
		}
	}
	before := *selected
	idx := max(0, min(*selected, len(items)-1))
	parts := ui.SegmentedBase(c, selected, len(items))
	at := parts.Track.AnimateTo("at", float32(idx), ui.Animation{Spring: ui.SpringOptions{Duration: 300 * time.Millisecond, Bounce: 0.1}})
	parts.Track.Height(height).Padding(inset).Radius(999).Background(p.card2).Draw(func(pt *ui.Painter, r ui.Rect) {
		w := width
		if totalWidth > 0 && r.W > 2*inset {
			w = (r.W - 2*inset) / float32(len(items))
		}
		pill := ui.Rect{X: r.X + inset + at*w, Y: r.Y + inset, W: w, H: r.H - 2*inset}
		if p.dark {
			pt.Shadow(pill, segH/2, 0, 1, 3, 0, ui.RGBA(0, 0, 0, 0.35))
		} else {
			pt.Shadow(pill, segH/2, 0, 1, 2, 0, ui.RGBA(64, 48, 20, 0.08))
			pt.Shadow(pill, segH/2, 0, 3, 8, 0, ui.RGBA(64, 48, 20, 0.06))
		}
		pt.Fill(pill, p.card, segH/2)
	}).Children(func() {
		for i, it := range items {
			seg := parts.Segment(i).Width(width).Height(segH).Gap(6).Center().Radius(999)
			fg := p.muted
			if i == idx || seg.Hovered() {
				fg = p.text
			}
			seg.Children(func() {
				if it.icon != nil {
					ui.Icon(c, it.icon).Size(15, 15).TextColor(fg)
				}
				ui.Text(c, it.label).FontSize(13.5).FontWeight(500).TextColor(fg).SingleLine()
			})
		}
	})
	return *selected != before
}

// tideChip is a pill filter chip matching React's Chip component.
func tideChip(c *ui.Context, active bool, icon *ui.SVG, label string) ui.Element {
	p := paletteFor(c.Theme())
	b := ui.ButtonBase(c).Height(36).PaddingX(16).Gap(6).Radius(999).AlignItems(ui.Center).Justify(ui.Center).FocusRing(false).Label(label)
	bg, fg := p.card, p.muted
	switch {
	case active:
		bg, fg = p.text, p.bg
		shadowLift(b, p)
	case b.Hovered():
		bg, fg = p.card2, p.text
		shadowSoft(b, p)
	default:
		shadowSoft(b, p)
	}
	b.Background(b.AnimateColor("bg", bg, ui.Animation{Duration: 140 * time.Millisecond}))
	pose := ui.Pose{}
	if b.Pressed() {
		pose.Scale = 0.94
	}
	b.AnimatePose(pose, ui.Snappy)
	b.Children(func() {
		if icon != nil {
			ui.Icon(c, icon).Size(14, 14).TextColor(fg)
		}
		ui.Text(c, label).FontSize(13.5).FontWeight(500).TextColor(fg).SingleLine()
	})
	return b
}

// playFab is a circular floating play button matching React's PlayFab.
func playFab(c *ui.Context, size float32, bg, fg ui.Color, label string) ui.Element {
	p := paletteFor(c.Theme())
	b := ui.ButtonBase(c).Size(size, size).Radius(999).Center().Background(bg).TextColor(fg).FocusRing(false).Label(label)
	if b.Hovered() {
		shadowFloat(b, p)
	} else {
		shadowLift(b, p)
	}
	pose := ui.Pose{}
	switch {
	case b.Pressed():
		pose.Scale = 0.94
	case b.Hovered():
		pose.Scale = 1.05
	}
	b.AnimatePose(pose, ui.Snappy)
	iconSz := size * 0.42
	b.Children(func() {
		ui.Icon(c, iconPlay).Size(iconSz, iconSz).Margin(0, 0, 0, 2)
	})
	return b
}

// tideLogo uses the same artwork as the executable, taskbar and tray.
func tideLogo(c *ui.Context, size float32) ui.Element {
	return ui.Image(c, brandBitmap()).Size(size, size).Shrink(0)
}

// sectionHeader renders a 22px bold section heading with an optional right
// pill action button and chevron, matching React's SectionHeader.
func (a *app) sectionHeader(c *ui.Context, title, action string, onAction func()) {
	p := a.pal
	ui.Row(c).AlignItems(ui.End).Justify(ui.SpaceBetween).Margin(0, 0, 14, 0).Children(func() {
		ui.Text(c, title).FontSize(22).FontWeight(700).LetterSpacing(-0.4)
		if action != "" && onAction != nil {
			b := ui.ButtonBase(c.Key("sec-act-" + title)).Height(30).PaddingX(10).Gap(3).Radius(999).AlignItems(ui.Center).FocusRing(false).Label(action)
			fg := p.muted
			if b.Hovered() {
				b.Background(p.hover)
				fg = p.text
			}
			b.Children(func() {
				ui.Text(c, action).FontSize(13.5).FontWeight(500).TextColor(fg)
				ui.Icon(c, iconForward).Size(15, 15).TextColor(fg)
			})
			if b.Clicked() {
				onAction()
			}
		}
	})
}

// paged is how a list loaded a page at a time is coming along.
type paged struct {
	loaded  bool // whether the first page came
	loading bool
	more    bool   // whether there is a page after those loaded
	err     string // why the last page didn't load
}

// pageFoot ends a list loaded a page at a time, asking next for the next
// page once it is within a screen of coming into view: where the last
// failed, it says so, with a button to try again.
func (a *app) pageFoot(c *ui.Context, pg *paged, next func()) {
	foot := ui.Row(c.Key("foot")).Height(56).Gap(12).Center()
	foot.Children(func() {
		switch {
		case pg.loading:
			ui.Text(c, T("Loading…")).FontSize(12.5).TextColor(a.pal.muted)
		case pg.err != "":
			ui.Text(c, pg.err).FontSize(12.5).TextColor(a.pal.muted)
			if ui.Button(c.Key("retry"), T("Retry")).Clicked() {
				next()
			}
		}
	})
	_, h := c.Size()
	if b := foot.Bounds(); pg.more && !pg.loading && pg.err == "" && b.W > 0 && b.Y < 2*h {
		next()
	}
}

// smoothstep eases a value between a and b with flat endpoints.
func smoothstep(a, b, t float32) float32 {
	t = clamp01((t - a) / (b - a))
	return t * t * (3 - 2*t)
}
