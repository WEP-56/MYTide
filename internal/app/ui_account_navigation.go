package app

import "github.com/egoist/mygo/ui"

// The left button belongs to the app, so it remains available without an account.
func (a *app) accountRow(c *ui.Context) {
	p, lib := a.pal, a.library
	acc := lib.account
	row := ui.Row(c.Key("account-card")).Height(46).Radius(14).Background(p.card).Padding(6, 8).Gap(4).AlignItems(ui.Center)
	if a.navCollapsed {
		row.Column().Height(112).Padding(6)
	}
	row.Children(func() {
		a.accountNavigation(c)
		if lib.accountUnknown() {
			if !a.navCollapsed {
				a.pageShimmer(c).text(c, 13, 1.3).Grow(1)
			}
			return
		}
		if acc == nil {
			label := "MYTide"
			if lib.can("signIn") {
				label = Tf("Sign in to %s", lib.name())
			}
			b := ui.ButtonBase(c.Key("account")).Grow(1).MinWidth(0).Gap(8).AlignItems(ui.Center).Justify(ui.Start).Label(label)
			b.Children(func() {
				ui.Icon(c, iconUser).Size(20, 20).Shrink(0).TextColor(p.muted)
				if !a.navCollapsed {
					ui.Text(c, label).FontSize(13).SingleLine().Shrink(1).MinWidth(0)
				}
			})
			if b.Clicked() && lib.can("signIn") {
				a.promptSignIn(lib)
			}
			return
		}
		b := ui.ButtonBase(c.Key("account")).Grow(1).MinWidth(0).Gap(8).AlignItems(ui.Center).Justify(ui.Start).Label(acc.Name)
		b.Children(func() {
			a.avatar(c, acc.ImageURL, 26, p.card2)
			if !a.navCollapsed {
				ui.Text(c, acc.Name).FontSize(13.5).Bold().SingleLine().Shrink(1).MinWidth(0)
			}
		})
		if b.Clicked() && acc.Page != "" {
			a.openMyPage(lib)
		}
		if lib.can("signOut") {
			red := ui.Hex("#d93838")
			if p.dark {
				red = ui.Hex("#ff6b6b")
			}
			exit := iconButton(c.Key("sign-out"), iconSignOut, 17, red, T("Sign Out")).Size(32, 32).Shrink(0).Background(red.Alpha(0.1))
			if exit.Clicked() {
				a.manageMenuOpen = false
				a.requestSignOut(lib)
			}
		}
	})
}

func (a *app) accountNavigation(c *ui.Context) {
	p := a.pal
	b := iconButton(c.Key("manage-menu"), iconMenu, 17, p.muted, T("App Menu")).Size(28, 32).Shrink(0).Expanded(a.manageMenuOpen)
	if a.manageMenuOpen {
		b.Background(p.card2)
	}
	if b.Clicked() {
		a.manageMenuOpen = !a.manageMenuOpen
	}
	ui.PopoverBase(c.Key("manage-popover"), b, &a.manageMenuOpen, func(panel ui.Element) {
		panel.AttachTo(b, ui.AnchorTopStart, ui.AnchorBottomStart).Margin(0, 0, 10, 0).Width(200).Padding(6).Gap(2).Radius(16).
			Background(p.card).Border(0.5, p.hairline).Role(ui.RoleMenu).FocusGroup(ui.Vertical).Label(T("App Menu"))
		shadowFloat(panel, p)
		if a.menuItem(c, iconPlug, T("Plugins"), "").AutoFocus().Clicked() {
			a.open(route{page: pagePlugins})
		}
		if a.menuItem(c, iconSettings, T("Settings"), "Ctrl+,").Clicked() {
			a.openSettings()
		}
		if a.menuItem(c, iconPalette, T("Appearance"), "").Clicked() {
			a.open(route{page: pageAppearance})
		}
		if a.menuItem(c, iconCloud, T("Cloud Sync"), "").Clicked() {
			a.open(route{page: pageCloudSync})
		}
	})
}
