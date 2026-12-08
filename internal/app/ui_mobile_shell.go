//go:build android || mytide_mobile

package app

import (
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The phone has one listening surface. Navigation mounts the page covering it;
// playback clocks and gestures update only their own bindings.
func (a *app) mobileView() {
	a.mobile.init()
	ui.Watch(a.mobilePage.Get, func(page, _ bool) { a.npT.Set(1); a.nowPlaying.Set(!page) })
	ui.Shortcut(0, ui.KeyEscape, a.mobileBack)
	ui.Shortcut(0, ui.KeyBack, a.mobileBack)
	ui.Column().Key("mobile-shell").Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(a.pal.bg)).Children(func() {
		ui.Show(a.mobilePage, func() {
			page := ui.Column().Key("mobile-page-shell").Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(a.pal.bg),
				sty.Dynamic(func() sty.Attr {
					a.settingsRev.Get()
					if a.lowOverhead() {
						return sty.Of()
					}
					return sty.Of(ui.Animate(&ui.Transition{Animation: mobileGlide}), sty.Enter(sty.Translate(100, 0)), sty.Exit(sty.Translate(100, 0)))
				}))
			page.Children(func() {
				ui.Row().Style(sty.Height(52), sty.NoShrink(true), sty.PaddingX(12), sty.Align(sty.Center)).Children(func() {
					iconButton(iconArrowLeft, 20, a.pal.text, T("Back")).Style(sty.Width(44), sty.Height(44)).OnClick(a.mobileBack)
					ui.Text(func() string {
						a.externalRev.Get()
						a.libSig.Get()
						a.library.pageRev.Get()
						a.library.plRev.Get()
						return a.mobilePageTitle()
					}).Style(sty.FontSize(16), sty.FontWeight(600), sty.TextColor(a.pal.text))
					ui.Spacer()
					iconButton(iconMenu, 20, a.pal.text, T("Navigation")).Style(sty.Width(44), sty.Height(44)).OnClick(func() { a.mobileNav.Set(true) })
				})
				ui.Column().Key("mobile-page").Style(sty.Grow(1), sty.MinHeight(0), sty.Overflow(sty.Clip)).Children(func() {
					ui.DynamicOn(a.route.Get, func(r route) {
						if r.page == pageSearch {
							ui.Box().Style(sty.PaddingX(16)).Children(a.searchField)
						}
						switch {
						case r.page == pageSearch && r.query == "":
							a.mobileSearchEmpty()
						case r.page == pageSettings:
							a.mobileSettings()
						case r.page == pageLibrary:
							a.mobileLibrary()
						default:
							a.content()
						}
					})
				})
				a.mobileMini()
			})
		}, a.mobileHome)
	})
	a.mobileNavigation()
	a.mobileSheets()
	a.toastViewport()
	a.signInDialog(a.pal)
	a.installDialog(a.pal)
	a.playlistNameDialog()
	a.deletePlaylistDialog()
	a.signOutDialog()
	a.mobileSystemBars()
	a.askLikes()
}
