//go:build android || mytide_mobile

package app

import (
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"math"
)

// MyGo already draws edge to edge. Paint the safe area as part of our surface,
// rather than leaving the global light/dark theme behind the transparent bars.
func (a *app) mobileSystemBars() {
	c := ui.Current()
	base := func() sty.Color {
		a.settingsRev.Get()
		if !a.mobilePage.Get() {
			return a.mobileNight(a.ps.track.Get())
		}
		return c.Theme().Resolve(a.pal.bg)
	}
	c.Root().Style(sty.Background(base))
	bar := func() sty.Color {
		color := base().Mix(c.Theme().Resolve(a.pal.sidebar), a.mobile.navMotion.value.Get())
		color = sty.RGBA(0, 0, 0, .52*a.mobile.sheetMotion.value.Get()).Over(color)
		return color
	}
	ui.Show(func() bool { return c.SafeArea().Get().Top > 0 }, func() {
		ui.Overlay(func() {
			ui.Box().Key("mobile-status-background").Style(sty.Position(sty.Absolute), sty.Top(0), sty.Left(0), sty.Right(0), sty.Height(func() float32 { return c.SafeArea().Get().Top }), sty.Background(bar)).PassThrough(true)
		})
	})
	ui.Watch(func() bool {
		color := bar()
		if a.signIn.open.Get() || a.signOutConfirm.open.Get() {
			color = sty.RGBA(0, 0, 0, .4).Over(color)
		}
		return mobileLightBarIcons(color)
	}, func(light, _ bool) {
		style := 1
		if light {
			style = 2
		}
		if a.mobile.barStyle != style {
			a.mobile.barStyle = style
			mobileSetBarIcons(light)
		}
	})
}

// Compare relative luminance, so album colors and overlays choose their own
// readable icon color independently of the app's appearance preference.
func mobileLightBarIcons(color sty.Color) bool {
	linear := func(v uint8) float64 {
		s := float64(v) / 255
		if s <= .04045 {
			return s / 12.92
		}
		return math.Pow((s+.055)/1.055, 2.4)
	}
	return .2126*linear(color.R)+.7152*linear(color.G)+.0722*linear(color.B) < .179
}
