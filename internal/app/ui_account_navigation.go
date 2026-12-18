package app

import (
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	// The left button belongs to the app, so it remains available without an account.
)

func (a *app) accountRow() {
	ui.Dynamic(func() {
		a.libSig.Get()
		a.library.accountRev.Get()
		a.navCollapsed.Get()
		p, lib := a.pal, a.library
		acc := lib.account
		row := ui.Row().Key("account-card").Style(sty.Height(46), sty.Radius(14), sty.Background(p.card), sty.Padding(6, 8), sty.Gap(4), sty.Align(sty.Center))
		if a.navCollapsed.Peek() {
			row.Style(sty.Direction(sty.Vertical)).Style(sty.Height(112)).Style(sty.Padding(6))
		}
		row.Children(func() {
			a.accountNavigation()
			if lib.accountUnknown() {
				if !a.navCollapsed.Peek() {
					a.pageShimmer().text(13, 1.3).Style(sty.Grow(1))
				}
				return
			}
			if acc == nil {
				label := "MYTide"
				if lib.can("signIn") {
					label = Tf("Sign in to %s", lib.name())
				}
				b := ui.ButtonBase().Key("account").Style(sty.Grow(1), sty.MinWidth(0), sty.Gap(8), sty.Align(sty.Center), sty.Justify(sty.Start)).Label(label)
				b.Children(func() {
					ui.Icon(iconUser).Style(sty.Width(20), sty.Height(20), sty.NoShrink(true), sty.TextColor(p.muted))
					if !a.navCollapsed.Peek() {
						ui.Text(label).Style(sty.FontSize(13), sty.SingleLine(true), sty.Shrink(1), sty.MinWidth(0))
					}
				})
				b.OnClick(func() {
					if lib.can("signIn") {
						a.promptSignIn(lib)
					}
				})
				return
			}
			b := ui.ButtonBase().Key("account").Style(sty.Grow(1), sty.MinWidth(0), sty.Gap(8), sty.Align(sty.Center), sty.Justify(sty.Start)).Label(acc.Name)
			b.Children(func() {
				a.avatar(acc.ImageURL, 26, p.card2)
				if !a.navCollapsed.Peek() {
					ui.Text(acc.Name).Style(sty.FontSize(13.5), sty.FontWeight(sty.Bold), sty.SingleLine(true), sty.Shrink(1), sty.MinWidth(0))
				}
			})
			b.OnClick(func() {
				if acc.Page != "" {
					a.openMyPage(lib)
				}
			})
			if lib.can("signOut") {
				red := sty.LightDark(sty.Hex("#d93838"), sty.Hex("#ff6b6b"))
				exit := iconButton(iconSignOut, 17, red, T("Sign Out")).Style(sty.Width(32), sty.Height(32), sty.NoShrink(true), sty.Background(red.Alpha(0.1)))
				exit.OnClick(func() {
					a.manageMenuOpen.Set(false)
					a.requestSignOut(lib)
				})
			}
		})

	})
}

func (a *app) accountNavigation() {
	p := a.pal
	b := iconButton(iconMenu, 17, p.muted, T("App Menu")).Style(sty.Width(28), sty.Height(32), sty.NoShrink(true)).Expanded(a.manageMenuOpen)
	b.Style(sty.Background(func() sty.Color {
		if a.manageMenuOpen.Get() {
			return p.card2
		}
		return sty.Transparent
	}))
	b.OnClick(func() {
		a.manageMenuOpen.Set(!a.manageMenuOpen.Get())
	})
	ui.PopoverBase(b, a.manageMenuOpen, func(panel ui.Element) {
		panel.Key("manage-popover").Style(sty.Width(200)).Style(sty.Padding(6)).Style(sty.Gap(2)).Style(sty.Radius(16)).Style(sty.Background(p.card)).Style(sty.BorderWidth(0.5), sty.BorderColor(p.hairline)).Role(ui.RoleMenu).FocusGroup(ui.Vertical).Label(T("App Menu"))
		shadowFloat(panel, p)
		a.menuItem(iconPlug, T("Plugins"), "").AutoFocus().OnClick(func() {
			a.open(route{page: pagePlugins})
		})
		a.menuItem(iconSettings, T("Settings"), "Ctrl+,").OnClick(func() {
			a.openSettings()
		})
		a.menuItem(iconComponents, T("Components"), "").OnClick(func() {
			a.open(route{page: pageComponents})
		})
		a.menuItem(iconPalette, T("Appearance"), "").OnClick(func() {
			a.open(route{page: pageAppearance})
		})
		a.menuItem(iconCloud, T("Cloud Sync"), "").OnClick(func() {
			a.open(route{page: pageCloudSync})
		})
	}, ui.Placement{Side: ui.SideTop, Align: sty.Start, Offset: 10})

}
