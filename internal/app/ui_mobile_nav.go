//go:build android || mytide_mobile

package app

import (
	"github.com/egoist/mygo/ui"
	"mygo-music/internal/local"
)

// The drawer's body is supplied by the selected source; only app utilities
// (search, local library, account, plugins, settings) stay in the shell.
func (a *app) mobileNavigation(c *ui.Context) {
	progress := mobileOverlayProgress(c, &a.mobile.navMotion, a.mobileNav)
	if !a.mobileNav && progress <= 0 {
		return
	}
	p := a.pal
	w, _ := c.Size()
	width := min(w*.84, 344)
	top, _, bottom, _ := c.SafeArea()
	ui.Overlay(c, func() {
		backdrop := ui.Box(c.Key("mobile-nav-overlay")).Absolute().Top(0).Bottom(0).Left(0).Right(0).Modal().Background(ui.RGBA(0, 0, 0, .52*progress))
		if backdrop.Clicked() || backdrop.OverlayShortcut(0, ui.KeyEscape) {
			a.mobileNav = false
		}
		backdrop.Children(func() {
			panel := ui.Column(c.Key("mobile-nav-panel")).Absolute().Top(top).Bottom(0).Left(0).Width(width).Padding(10, 12, bottom+4, 12).Radius(0, 18, 18, 0).Background(p.sidebar).TextColor(p.text)
			panel.Translate(-width*(1-progress), 0)
			panel.Draggable(nil, ui.DraggableOptions{Axis: ui.Horizontal, Bounds: &ui.Rect{}, Rigid: true})
			panel.Clicked()
			dx, _, held := panel.Dragged()
			if held {
				a.mobileDX += dx
				panel.Translate(-width*(1-progress)+min(float32(0), a.mobileDX), 0)
			}
			if _, _, end := panel.DragEnded(); end {
				if a.mobileDX < -56 {
					a.mobileNav = false
				}
				a.mobileDX = 0
			}
			if !held {
				a.mobileDX = 0
			}
			panel.Children(func() {
				ui.Row(c).Height(48).PaddingX(8).Gap(12).AlignItems(ui.Center).Children(func() {
					tideLogo(c, 36)
					ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
						ui.Text(c, "MYTide").FontSize(19).FontWeight(800)
						ui.Text(c, T("Let music become your tide")).FontSize(11).TextColor(p.faint).SingleLine()
					})
					icon := iconMoon
					if p.dark {
						icon = iconSun
					}
					if iconButton(c, icon, 20, p.muted, T("Switch Theme")).Size(40, 40).Clicked() {
						a.toggleAppearance()
					}
				})
				if a.can("search") {
					search := ui.ButtonBase(c.Key("mobile-search-entry")).Height(46).Shrink(0).Margin(16, 0, 12, 0).Radius(23).Background(p.card2).PaddingX(16).Gap(12).AlignItems(ui.Center).Label(T("Search"))
					search.Children(func() {
						ui.Icon(c, iconSearch).Size(18, 18).TextColor(p.faint)
						ui.Text(c, T("Search songs, albums, artists")).FontSize(14).TextColor(p.faint)
					})
					if search.Clicked() {
						a.open(route{page: pageSearch})
						a.history = nil
					}
				}
				ui.Scroll(c).Grow(1).MinHeight(0).Children(func() {
					ui.Column(c).Children(func() {
						for _, entry := range a.sidebarItems() {
							if a.mobileNavItem(c.Key(entry.route), entry.icon, entry.label).Clicked() {
								a.open(entry.route)
								a.history = nil
							}
						}
						if a.library.id != local.ID {
							if a.mobileNavItem(c, iconFolder, T("Local music")).Clicked() {
								a.open(route{page: pageLibrary, src: local.ID})
								a.history = nil
							}
						}
						if len(a.mine) > 0 || len(a.saved) > 0 || a.can("createPlaylist") {
							ui.Text(c, T("Playlists")).FontSize(11.5).FontWeight(700).TextColor(p.faint).Padding(20, 12, 6, 12)
							if a.mobileNavItem(c, iconPlaylist, T("My Playlists")).Clicked() {
								a.mobile.listTab = 0
								a.mobile.addSong = nil
								a.mobileOpen("playlists")
							}
							if a.mobileNavItem(c, iconAlbum, T("Saved Playlists")).Clicked() {
								a.mobile.listTab = 1
								a.mobile.addSong = nil
								a.mobileOpen("playlists")
							}
						}
					})
				})
				a.mobileAccount(c)
			})
		})
	})
}
func (a *app) mobileNavItem(c *ui.Context, icon *ui.SVG, label string) ui.Element {
	p := a.pal
	b := ui.ButtonBase(c).Height(46).Shrink(0).PaddingX(12).Radius(14).Gap(14).AlignItems(ui.Center).Label(label)
	if b.Pressed() {
		b.Background(p.press)
	}
	b.Children(func() {
		ui.Icon(c, icon).Size(20, 20).TextColor(p.muted)
		ui.Text(c, label).FontSize(15).FontWeight(600).TextColor(p.text).SingleLine().Grow(1).MinWidth(0)
	})
	return b
}

// Keep source switching visible beside the compact Windows-style account strip.
func (a *app) mobileAccount(c *ui.Context) {
	p, lib := a.pal, a.library
	ui.Column(c.Key("mobile-account-area")).Shrink(0).Margin(8, 0, 0, 0).Gap(4).Children(func() {
		source := ui.ButtonBase(c.Key("mobile-source")).Height(32).PaddingX(12).Gap(8).AlignItems(ui.Center).Label(T("Music Source"))
		source.Children(func() {
			ui.Text(c, lib.name()).FontSize(12).TextColor(p.muted).Grow(1).MinWidth(0).SingleLine()
			ui.Icon(c, iconUpDown).Size(16, 16).Shrink(0).TextColor(p.faint)
		})
		if source.Clicked() {
			a.mobileOpen("sources")
		}
		ui.Row(c.Key("mobile-account")).Height(46).Radius(14).Background(p.card).Padding(3, 6).Gap(4).AlignItems(ui.Center).Children(func() {
			if iconButton(c.Key("mobile-manage"), iconMenu, 17, p.muted, T("App Menu")).Size(36, 40).Shrink(0).Clicked() {
				a.mobileOpen("manage")
			}
			if lib.accountUnknown() {
				a.pageShimmer(c).text(c, 13, 1.3).Grow(1)
				return
			}
			if acc := lib.account; acc != nil {
				b := ui.ButtonBase(c.Key("mobile-account-profile")).Height(40).Grow(1).MinWidth(0).Gap(8).AlignItems(ui.Center).Label(acc.Name)
				b.Children(func() {
					a.avatar(c, acc.ImageURL, 26, p.card2)
					ui.Text(c, acc.Name).FontSize(13.5).Bold().SingleLine().Grow(1).MinWidth(0)
				})
				if b.Clicked() && acc.Page != "" {
					a.mobileNav = false
					a.openMyPage(lib)
				}
				if lib.can("signOut") {
					red := ui.Hex("#d93838")
					if p.dark {
						red = ui.Hex("#ff6b6b")
					}
					exit := ui.ButtonBase(c.Key("mobile-sign-out")).Size(40, 40).Shrink(0).Center().Label(T("Sign Out"))
					exit.Children(func() {
						ui.Box(c).Size(32, 32).Radius(16).Background(red.Alpha(.1)).Center().Children(func() {
							ui.Icon(c, iconSignOut).Size(17, 17).TextColor(red)
						})
					})
					if exit.Clicked() {
						a.mobileNav = false
						a.requestSignOut(lib)
					}
				}
			} else {
				label := "MYTide"
				if lib.can("signIn") {
					label = Tf("Sign in to %s", lib.name())
				}
				b := ui.ButtonBase(c.Key("mobile-sign-in")).Height(40).Grow(1).MinWidth(0).Gap(8).AlignItems(ui.Center).Label(label)
				b.Children(func() {
					ui.Icon(c, iconUser).Size(22, 22).Shrink(0).TextColor(p.muted)
					ui.Text(c, label).FontSize(13).SingleLine().Grow(1).MinWidth(0)
				})
				if b.Clicked() && lib.can("signIn") {
					a.mobileNav = false
					a.promptSignIn(lib)
				}
			}
		})
	})
}
