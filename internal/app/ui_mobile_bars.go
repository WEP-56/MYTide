//go:build android || mytide_mobile

package app

import (
	"math"

	"github.com/egoist/mygo/ui"
)

// MyGo already draws edge to edge. Paint the safe area as part of our surface,
// rather than leaving the global light/dark theme behind the transparent bars.
func (a *app) mobileSystemBars(c *ui.Context) {
	base := a.pal.bg
	if !a.mobilePage {
		base = a.mobileNight(a.pl.Current())
	}
	c.Root().Background(base)
	bar := base.Mix(a.pal.sidebar, a.mobile.navMotion.progress)
	bar = ui.RGBA(0, 0, 0, .52*a.mobile.sheetMotion.progress).Over(bar)
	if a.signIn.open || a.signOutConfirm.open {
		bar = ui.RGBA(0, 0, 0, .4).Over(bar)
	}
	top, _, _, _ := c.SafeArea()
	if top > 0 {
		ui.Overlay(c, func() {
			ui.Box(c.Key("mobile-status-background")).Absolute().Top(0).Left(0).Right(0).Height(top).Background(bar).PassThrough()
		})
	}
	style := 1
	if mobileLightBarIcons(bar) {
		style = 2
	}
	if a.mobile.barStyle != style {
		a.mobile.barStyle = style
		mobileSetBarIcons(style == 2)
	}
}

// Compare relative luminance, so album colors and overlays choose their own
// readable icon color independently of the app's appearance preference.
func mobileLightBarIcons(color ui.Color) bool {
	linear := func(v uint8) float64 {
		s := float64(v) / 255
		if s <= .04045 {
			return s / 12.92
		}
		return math.Pow((s+.055)/1.055, 2.4)
	}
	return .2126*linear(color.R)+.7152*linear(color.G)+.0722*linear(color.B) < .179
}
