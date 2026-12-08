package app

import (
	"fmt"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"time"

	"mygo-music/internal/player"
)

// palette holds the app's colors, for the light and the dark appearance.
type palette struct {
	dark      bool
	bg        sty.Color // --surface: the content's background
	sidebar   sty.Color // --mica: the window shell and sidebar background
	card      sty.Color // --card: elevated surface cards
	card2     sty.Color // --card2: tonal secondary fills
	text      sty.Color // --ink: primary text
	muted     sty.Color // --ink2: secondary text
	faint     sty.Color // --ink3: subtle text
	hairline  sty.Color
	hover     sty.Color
	press     sty.Color
	accent    sty.Color // --brand
	onAccent  sty.Color
	tint      sty.Color // --tint: dynamic or default warm gold
	onTint    sty.Color // --ontint: readable foreground on tint
	deep      sty.Color // --deep: dynamic or default deep accent
	cardShade sty.Color
	subtle    sty.Color
}

var lightPalette = palette{
	bg:        sty.Hex("#f6f4ef"),
	sidebar:   sty.Hex("#e7e3da"),
	card:      sty.Hex("#ffffff"),
	card2:     sty.Hex("#eeebe3"),
	text:      sty.Hex("#1d1c19"),
	muted:     sty.Hex("#6a665d"),
	faint:     sty.Hex("#a39e93"),
	hairline:  sty.RGBA(29, 28, 25, 0.07),
	hover:     sty.RGBA(29, 28, 25, 0.05),
	press:     sty.RGBA(29, 28, 25, 0.09),
	accent:    sty.Hex("#ea4f27"),
	onAccent:  sty.Hex("#ffffff"),
	tint:      sty.Hex("#f2b84b"),
	onTint:    sty.Hex("#1d1c19"),
	deep:      sty.Hex("#3c5a9e"),
	cardShade: sty.RGBA(64, 48, 20, 0.14),
	subtle:    sty.RGBA(29, 28, 25, 0.05).Over(sty.Hex("#f6f4ef")),
}

var darkPalette = palette{
	dark:      true,
	bg:        sty.Hex("#1e1d1b"),
	sidebar:   sty.Hex("#151412"),
	card:      sty.Hex("#2a2927"),
	card2:     sty.Hex("#33322f"),
	text:      sty.Hex("#f3f0ea"),
	muted:     sty.Hex("#aaa59b"),
	faint:     sty.Hex("#6f6b63"),
	hairline:  sty.RGBA(255, 255, 255, 0.07),
	hover:     sty.RGBA(243, 240, 234, 0.06),
	press:     sty.RGBA(243, 240, 234, 0.11),
	accent:    sty.Hex("#ff6a42"),
	onAccent:  sty.Hex("#ffffff"),
	tint:      sty.Hex("#f2b84b"),
	onTint:    sty.Hex("#1d1c19"),
	deep:      sty.Hex("#8fa8e0"),
	cardShade: sty.RGBA(0, 0, 0, 0.45),
	subtle:    sty.RGBA(243, 240, 234, 0.06).Over(sty.Hex("#1e1d1b")),
}

// appPalette resolves to lightPalette or darkPalette at paint time, so styles
// follow theme changes without bindings.
var appPalette = palette{
	card:      sty.LightDark(lightPalette.card, darkPalette.card),
	card2:     sty.LightDark(lightPalette.card2, darkPalette.card2),
	tint:      sty.LightDark(lightPalette.tint, darkPalette.tint),
	onTint:    sty.LightDark(lightPalette.onTint, darkPalette.onTint),
	deep:      sty.LightDark(lightPalette.deep, darkPalette.deep),
	bg:        sty.LightDark(lightPalette.bg, darkPalette.bg),
	sidebar:   sty.LightDark(lightPalette.sidebar, darkPalette.sidebar),
	text:      sty.LightDark(lightPalette.text, darkPalette.text),
	muted:     sty.LightDark(lightPalette.muted, darkPalette.muted),
	faint:     sty.LightDark(lightPalette.faint, darkPalette.faint),
	hairline:  sty.LightDark(lightPalette.hairline, darkPalette.hairline),
	hover:     sty.LightDark(lightPalette.hover, darkPalette.hover),
	press:     sty.LightDark(lightPalette.press, darkPalette.press),
	accent:    sty.LightDark(lightPalette.accent, darkPalette.accent),
	onAccent:  sty.Hex("#ffffff"),
	cardShade: sty.LightDark(lightPalette.cardShade, darkPalette.cardShade),
	subtle:    sty.LightDark(lightPalette.subtle, darkPalette.subtle),
}

var (
	pillAccentHover = sty.LightDark(
		lightPalette.accent.Mix(sty.RGB(255, 255, 255), 0.12),
		darkPalette.accent.Mix(sty.RGB(255, 255, 255), 0.12),
	)
	pillSubtleHover = sty.LightDark(
		lightPalette.subtle.Mix(sty.RGB(255, 255, 255), 0.12),
		darkPalette.subtle.Mix(sty.RGB(255, 255, 255), 0.12),
	)
)

// useAccent makes the app's accent the theme's, with its hover and press: left
// alone, those stay MyGo's blue, which primary buttons turned under the pointer.
// They go darker in light mode; in dark mode hover goes lighter, as MyGo's do.
func useAccent(t *ui.Theme, p palette) {
	black, white := sty.Hex("#000000"), sty.Hex("#ffffff")
	t.Accent, t.AccentText = p.accent, p.onAccent
	t.AccentHover, t.AccentPressed = p.accent.MixOklab(black, 0.1), p.accent.MixOklab(black, 0.2)
	if p.dark {
		t.AccentHover, t.AccentPressed = p.accent.MixOklab(white, 0.15), p.accent.MixOklab(black, 0.15)
	}
}

func appThemes() (light, dark *ui.Theme) {
	light = ui.LightTheme()
	useAccent(light, lightPalette)
	light.Selection = lightPalette.accent.Alpha(0.3)
	dark = ui.DarkTheme()
	useAccent(dark, darkPalette)
	dark.Selection = darkPalette.accent.Alpha(0.3)
	return light, dark
}

func paletteFor(t *ui.Theme) palette {
	if t.Dark {
		return darkPalette
	}
	return lightPalette
}

var (
	roundBtnTransition = ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true, Pose: true})
	pillBtnTransition  = ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true, Pose: true})
	hoverColor120      = ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 120 * time.Millisecond}, Colors: true})
	hoverColor100      = ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 100 * time.Millisecond}, Colors: true})
)

// iconButton is a borderless button showing an icon, which a soft circle
// marks under the pointer and which gives a little as it is pressed.
func iconButton(icon *ui.SVG, size float32, color sty.Color, label string) ui.Element {
	b := roundButton(size, color, label)
	b.Children(func() { ui.Icon(icon).Style(sty.Width(size), sty.Height(size)) })
	return b
}

// iconButtonDyn is an iconButton whose icon, color, and label follow functions.
func iconButtonDyn(icon func() *ui.SVG, size float32, color func() sty.Color, label func() string) ui.Element {
	b := ui.ButtonBase().Style(
		sty.Width(size+16), sty.Height(size+16),
		sty.Align(sty.Center), sty.Justify(sty.Center),
		sty.Radius(999),
		sty.TextColor(color),
		sty.Background(sty.Transparent),
		sty.Hover(sty.Background(sty.RGBA(128, 128, 128, 0.14))),
		sty.Pressed(sty.Scale(0.88)),
		roundBtnTransition,
	).Label(label)
	b.Children(func() { ui.Icon(icon).Style(sty.Width(size), sty.Height(size)) })
	return b
}

// playButton is the icon button that plays and pauses, its icon turning
// from one into the other.
func playButton(playing func() bool, size float32, color sty.Color) ui.Element {
	b := roundButton(size, color, T("Play/Pause"))
	b.Children(func() { playPause(playing, size) })
	return b
}

// playPause draws the icon of a button that plays and pauses: as it
// goes from one to the other, the icon going shrinks and fades as the one
// coming grows in, with a little spring.
func playPause(playing func() bool, size float32) {
	v := ui.AnimateTo(func() float32 {
		if playing() {
			return 1
		}
		return 0
	}, ui.Animation{Spring: ui.SpringOptions{Duration: 340 * time.Millisecond, Bounce: 0.3}})
	ui.Box().Style(sty.Width(size), sty.Height(size)).Children(func() {
		ui.Icon(iconPlay).Style(
			sty.Position(sty.Absolute), sty.Top(0), sty.Left(0),
			sty.Width(size), sty.Height(size),
			ui.LiveOpacity(func() float32 {
				shown := 1 - v.Get()
				if shown <= 0.01 {
					return 0
				}
				return min(shown, 1)
			}),
			ui.LivePose(func() sty.Transform {
				sc := 0.4 + 0.6*(1-v.Get())
				return sty.Transform{Scale: sc}
			}),
		)
		ui.Icon(iconPause).Style(
			sty.Position(sty.Absolute), sty.Top(0), sty.Left(0),
			sty.Width(size), sty.Height(size),
			ui.LiveOpacity(func() float32 {
				shown := v.Get()
				if shown <= 0.01 {
					return 0
				}
				return min(shown, 1)
			}),
			ui.LivePose(func() sty.Transform {
				sc := 0.4 + 0.6*v.Get()
				return sty.Transform{Scale: sc}
			}),
		)
	})
}

// roundButton is the button of iconButton, without its icon.
func roundButton(size float32, color sty.Color, label string) ui.Element {
	return ui.ButtonBase().Style(
		sty.Width(size+16), sty.Height(size+16),
		sty.Align(sty.Center), sty.Justify(sty.Center),
		sty.Radius(999),
		sty.TextColor(color),
		sty.Background(sty.Transparent),
		sty.Hover(sty.Background(sty.RGBA(128, 128, 128, 0.14))),
		sty.Pressed(sty.Scale(0.88)),
		roundBtnTransition,
	).Label(label)
}

func pillHoverColor(bg sty.Color) sty.Color {
	switch bg {
	case appPalette.accent:
		return pillAccentHover
	case appPalette.subtle:
		return pillSubtleHover
	default:
		return bg.Mix(sty.RGB(255, 255, 255), 0.12)
	}
}

// pillButton is a rounded button with an icon and a label.
func pillButton(icon *ui.SVG, label string, bg, fg sty.Color) ui.Element {
	b := ui.ButtonBase().Style(
		sty.Height(36), sty.Padding(0, 18, 0, 18), sty.Gap(8),
		sty.Radius(999), sty.Align(sty.Center),
		sty.TextColor(fg), sty.Background(bg),
		sty.Hover(sty.Background(pillHoverColor(bg))),
		sty.Pressed(sty.Scale(0.96)),
		pillBtnTransition,
	)
	b.Children(func() {
		if icon != nil {
			ui.Icon(icon).Style(sty.Width(14), sty.Height(14))
		}
		ui.Text(label).Style(sty.FontSize(14), sty.FontWeight(600), sty.SingleLine(true))
	})
	return b
}

// pillButtonDyn is a pillButton whose icon and label can change reactively.
func pillButtonDyn(icon func() *ui.SVG, label func() string, bg, fg sty.Color) ui.Element {
	b := ui.ButtonBase().Style(
		sty.Height(36), sty.Padding(0, 18, 0, 18), sty.Gap(8),
		sty.Radius(999), sty.Align(sty.Center),
		sty.TextColor(fg), sty.Background(bg),
		sty.Hover(sty.Background(pillHoverColor(bg))),
		sty.Pressed(sty.Scale(0.96)),
		pillBtnTransition,
	)
	b.Children(func() {
		if icon != nil {
			ui.Show(func() bool { return icon() != nil }, func() {
				ui.Icon(icon).Style(sty.Width(14), sty.Height(14))
			})
		}
		ui.Text(label).Style(sty.FontSize(14), sty.FontWeight(600), sty.SingleLine(true))
	})
	return b
}

// cover shows an artwork, or a placeholder of the same size while it loads.
func (a *app) cover(url string, px int, size, radius float32) ui.Element {
	p := a.pal
	box := ui.Box().Style(
		sty.Width(size), sty.Height(size),
		sty.Radius(radius),
		sty.Align(sty.Center), sty.Justify(sty.Center),
	)
	key := sized(url, px)
	if url == "" {
		box.Style(sty.Background(p.hover)).Children(func() {
			ui.Icon(iconNote).Style(sty.Width(size*0.3), sty.Height(size*0.3), sty.TextColor(p.faint))
		})
		return box
	}
	if art := a.art.get(key, false); art != nil {
		if art.bmp != nil {
			box.Children(func() {
				ui.Image(art.bmp).Fit(ui.Cover).Style(
					sty.Position(sty.Absolute), sty.Top(0), sty.Left(0), sty.Right(0), sty.Bottom(0),
					sty.Radius(radius),
				)
			})
			return box
		}
		box.Style(sty.Background(p.hover)).Children(func() {
			ui.Icon(iconNote).Style(sty.Width(size*0.3), sty.Height(size*0.3), sty.TextColor(p.faint))
		})
		return box
	}
	// Still loading: subscribe to this cover's signal and fade in when ready.
	bmp := ui.NewMemo(func() *ui.Bitmap { return bitmap(a.art.watch(key, false)) })
	in := ui.AnimateTo(func() float32 {
		if bmp.Get() != nil {
			return 1
		}
		return 0
	}, artFade)
	showPlaceholder := ui.NewMemo(func() bool { return in.Get() < 1 })
	box.Style(sty.Background(func() sty.Color {
		if showPlaceholder.Get() {
			return p.hover
		}
		return sty.Transparent
	})).Children(func() {
		ui.Show(showPlaceholder, func() {
			ui.Icon(iconNote).Style(
				sty.Width(size*0.3), sty.Height(size*0.3),
				sty.TextColor(p.faint),
				ui.LiveOpacity(func() float32 { return 1 - in.Get() }),
			)
		})
		ui.Show(func() bool { return bmp.Get() != nil }, func() {
			ui.Image(func() ui.ImageSource { return bmp.Get() }).Fit(ui.Cover).Style(
				sty.Position(sty.Absolute), sty.Top(0), sty.Left(0), sty.Right(0), sty.Bottom(0),
				sty.Radius(radius),
				ui.LiveOpacity(in),
			)
		})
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

// artImage fills its parent with bmp, its corners rounded by radius, fading in
// via in (or shown directly if in is nil).
func artImage(bmp *ui.Bitmap, radius float32) {
	if bmp == nil {
		return
	}
	ui.Image(bmp).Fit(ui.Cover).Style(
		sty.Position(sty.Absolute), sty.Top(0), sty.Left(0), sty.Right(0), sty.Bottom(0),
		sty.Radius(radius),
	)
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

func drawBars(p *ui.Painter, r ui.Rect, st *barState, n int, color sty.Color, minH float32) {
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
func (a *app) pageFoot(pg func() paged, next func()) {
	foot := ui.Row().Key("foot").Style(sty.Height(56), sty.Gap(12), sty.Align(sty.Center), sty.Justify(sty.Center))
	foot.Children(func() {
		ui.Dynamic(func() {
			st := pg()
			switch {
			case st.loading:
				ui.Text(T("Loading…")).Style(sty.FontSize(12.5), sty.TextColor(a.pal.muted))
			case st.err != "":
				ui.Text(st.err).Style(sty.FontSize(12.5), sty.TextColor(a.pal.muted))
				ui.Button(T("Retry")).Key("retry").OnClick(func() {
					next()
				})
			}
		})
	})
	inView := foot.InView(ui.InViewOptions{Margin: sty.Pad(800, 0, 800, 0)})
	ui.Watch(func() bool {
		st := pg()
		return inView.Get() && st.more && !st.loading && st.err == ""
	}, func(want, _ bool) {
		if want {
			next()
		}
	})
}

func smoothstep(lo, hi, x float32) float32 {
	t := clamp01((x - lo) / (hi - lo))
	return t * t * (3 - 2*t)
}
