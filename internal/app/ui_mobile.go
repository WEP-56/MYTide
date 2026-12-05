//go:build android || mytide_mobile

package app

import (
	"github.com/egoist/mygo/ui"

	"mygo-music/internal/local"

	"mygo-music/internal/music"
)

const mobileShell = true
const pagePad = 20

func mobileSearchInput(in ui.Element) {
	in.PaddingEnd(44).Keyboard(ui.KeyboardSearch).ReturnKey(ui.ReturnSearch)
}

// The phone has one listening surface; routes only cover it temporarily.
func (a *app) mobileView(c *ui.Context) {
	p := a.pal
	theme := *c.Theme()
	theme.Background, theme.Surface, theme.Text, theme.TextMuted = p.bg, p.card, p.text, p.muted
	c.SetTheme(&theme)
	a.npT = 1
	a.nowPlaying = !a.mobilePage
	// Android offers Escape before Back and checks these registrations to
	// enable its back callback. Keep them on home too, so back stays in the app.
	c.OnShortcut(0, ui.KeyEscape, a.mobileBack)
	c.OnShortcut(0, ui.KeyBack, a.mobileBack)
	ui.Column(c.Key("mobile-shell")).Fill().Background(p.bg).Children(func() {
		if a.mobilePage {
			page := ui.Column(c.Key(struct {
				Kind  string
				Route route
			}{"mobile-page-shell", a.route})).Fill().Background(p.bg).Transition(ui.ElementTransition{Animation: &mobileGlide, Enter: &ui.Motion{X: 100}, Exit: &ui.Motion{X: 100}})
			page.Children(func() {
				ui.Row(c).Height(52).Shrink(0).PaddingX(12).AlignItems(ui.Center).Children(func() {
					if iconButton(c.Key("mobile-back"), iconArrowLeft, 20, p.text, T("Back")).Size(44, 44).Clicked() {
						a.mobileBack()
					}
					ui.Text(c, a.mobilePageTitle()).FontSize(16).FontWeight(600).TextColor(p.text)
					ui.Spacer(c)
					if iconButton(c, iconMenu, 20, p.text, T("Navigation")).Size(44, 44).Clicked() {
						a.mobileNav = true
					}
				})
				ui.Column(c.Key("mobile-page")).Grow(1).MinHeight(0).Clip().Children(func() {
					if a.route.page == pageSearch {
						ui.Box(c).PaddingX(16).Children(func() { a.searchField(c) })
					}
					if a.route.page == pageSearch && a.route.query == "" {
						a.mobileSearchEmpty(c)
					} else if a.route.page == pageSettings {
						a.mobileSettings(c)
					} else if a.route.page == pageLibrary {
						a.mobileLibrary(c)
					} else {
						a.content(c)
					}
				})
				a.mobileMini(c)
			})
		} else {
			a.mobileHome(c)
		}
	})
	a.mobileNavigation(c)

	a.mobileSheets(c)
	a.toastViewport(c)
	a.signInDialog(c, p)
	a.installDialog(c, p)
	a.playlistNameDialog(c)
	a.deletePlaylistDialog(c)
	a.signOutDialog(c)
	a.mobileSystemBars(c)
	if a.toast != "" {
		c.Toast(a.toast)
		a.toast = ""
	}
	a.askLikes()
}

func (a *app) mobileBack() {
	switch {
	case a.mobile.sheetOpen:
		a.mobile.sheetOpen = false
	case a.queueOpen:
		a.queueOpen = false
	case a.mobileSources:
		a.mobileSources = false
	case a.mobileNav:
		a.mobileNav = false
	case a.mobilePage:
		a.mobileHomeReturn()
	}
}

func (a *app) mobileRow(c *ui.Context, icon *ui.SVG, title, subtitle string, selected bool) ui.Element {
	p := a.pal
	row := ui.ButtonBase(c).Height(56).Shrink(0).PaddingX(14).Gap(12).Radius(16).AlignItems(ui.Center).Label(title).TextColor(p.text)
	if subtitle != "" {
		row.Height(64)
	}
	if selected {
		row.Background(p.tint.Alpha(0.15))
	} else if row.Pressed() {
		row.Background(p.press)
	}
	row.Children(func() {
		if icon != nil {
			col := p.muted
			if selected {
				col = p.accent
			}
			ui.Icon(c, icon).Size(19, 19).TextColor(col)
		}
		ui.Column(c).Grow(1).MinWidth(0).Gap(4).Children(func() {
			ui.Text(c, title).FontSize(14).FontWeight(500).SingleLine()
			if subtitle != "" {
				ui.Text(c, subtitle).FontSize(11).TextColor(p.muted).SingleLine()
			}
		})
		if selected {
			ui.Box(c).Size(5, 5).Radius(3).Background(p.accent)
		}
	})
	return row
}

func (a *app) mobilePageTitle() string {
	switch a.route.page {
	case pageSearch:
		return T("Search")
	case pageLibrary:
		return T("Library")
	case pageSettings:
		return T("Settings")
	case pageAppearance:
		return T("Appearance")
	case pageCloudSync:
		return T("Cloud Sync")
	case pagePlugins:
		return T("Plugins")
	case pageLiked:
		return T("Liked Songs")
	case pageHome, pageExplore:
		return T("Explore")
	case pagePlaylist:
		if pl := a.playlists[a.route.id]; pl != nil {
			return pl.Name
		}
	case pageBrowse:
		if d := a.browses[a.route.id]; d != nil && d.page != nil {
			return d.page.Title
		}
	case pageAlbum:
		if d := a.albums[a.route.id]; d != nil && d.album != nil {
			return d.album.Album.Name
		}
	case pageSection:
		if sec := a.sectionOf(a.route); sec != nil {
			return sec.Title
		}
	}
	return "MYTide"
}

func (a *app) mobileLibrary(c *ui.Context) {
	p := a.pal
	ui.Scroll(c.Key(a.route)).Grow(1).TrackScroll(&a.pageScroll).Children(func() {
		ui.Column(c).Padding(16, 20, 24, 20).Gap(12).Children(func() {
			ui.Text(c, a.name()).FontSize(12).TextColor(p.muted)
			ui.Text(c, T("Your music, your way")).FontSize(26).FontWeight(700).TextColor(p.text).Margin(0, 0, 12, 0)
			ui.Column(c).Background(p.card).Radius(22).Padding(8).Children(func() {
				for _, entry := range []struct {
					id, label string
					icon      *ui.SVG
				}{{"songs", "Songs", iconNote}, {"albums", "Albums", iconAlbum}, {"artists", "Artists", iconUser}} {
					if a.mobileRow(c.Key(entry.id), entry.icon, T(entry.label), "", false).Clicked() {
						a.open(route{page: pageBrowse, id: entry.id})
					}
				}
			})
			if a.local != nil && a.library.id == local.ID {
				if pillButton(c, iconPlus, T("Add a Music Folder"), p.tint, p.onTint).Height(44).Clicked() {
					a.addMusicFolder()
				}
			}
			lists := append(append([]music.Playlist(nil), a.mine...), a.saved...)
			ui.Text(c, T("Playlists")).FontSize(18).FontWeight(600).Margin(16, 0, 4, 0)
			for i := range lists {
				list := &lists[i]
				row := ui.ButtonBase(c.Key(list.ID)).Height(72).Padding(8).Gap(12).Radius(18).AlignItems(ui.Center).Label(list.Name)
				if row.Pressed() {
					row.Background(p.hover)
				}
				row.Children(func() {
					a.coverSeeded(c, list.ImageURL, list.ID, 128, 56, 16)
					ui.Text(c, list.Name).FontSize(14).FontWeight(500).TextColor(p.text).SingleLine().Grow(1).MinWidth(0)
					ui.Icon(c, iconArrowRight).Size(16, 16).TextColor(p.faint)
				})
				if row.Clicked() {
					a.open(route{page: pagePlaylist, id: list.ID})
				}
			}
			if len(lists) == 0 {
				ui.Text(c, T("Your music starts here")).FontSize(14).TextColor(p.muted)
				if pillButton(c, iconPlug, T("Explore music plugins"), p.card2, p.text).Height(44).Clicked() {
					a.open(route{page: pagePlugins, id: communityTab})
				}
			}
		})
	})
}
