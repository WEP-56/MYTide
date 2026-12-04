package app

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"mygo-music/internal/local"
	"mygo-music/internal/music"
)

// Connect the new shell routes to existing source data and native controls.
func (a *app) explorePage(c *ui.Context) {
	if a.library.home != nil && len(a.library.home.Sections) > 0 {
		a.browseRows(c, a.library.home, "", func(c *ui.Context) { a.heading(c, T("Explore"), a.name()) })
		return
	}
	a.scrollPage(c, func() {
		a.heading(c, T("Explore"), a.name())
		if a.library.homeLoading {
			a.empty(c, T("Loading…"))
			return
		}
		if a.library.homeErr != "" {
			ui.Text(c, a.library.homeErr).TextColor(a.pal.muted)
			if pillButton(c, iconRefresh, T("Retry"), a.pal.card2, a.pal.text).Clicked() {
				a.loadHome(a.library)
			}
		}
		if pillButton(c, iconPlug, T("Explore music plugins"), a.pal.accent, a.pal.onAccent).Clicked() {
			a.open(route{page: pagePlugins, id: communityTab})
		}
		for _, item := range a.sidebarItems() {
			if item.route.page == pageHome {
				continue
			}
			a.navItem(c, item.icon, item.label, item.route)
		}
	})
}

func (a *app) libraryPage(c *ui.Context) {
	a.scrollPage(c, func() {
		a.heading(c, T("Library"), a.name())
		if a.library.id == local.ID {
			ui.Row(c).Gap(12).Children(func() {
				for _, item := range []struct{ id, label string }{{"songs", "Songs"}, {"albums", "Albums"}, {"artists", "Artists"}} {
					if pillButton(c.Key(item.id), iconNote, T(item.label), a.pal.card2, a.pal.text).Clicked() {
						a.open(route{page: pageBrowse, id: item.id})
					}
				}
			})
			if pillButton(c, iconPlus, T("Add a Music Folder"), a.pal.accent, a.pal.onAccent).Margin(16, 0).Clicked() {
				a.addMusicFolder()
			}
		}
		if a.can("liked") {
			a.navItem(c, iconHeart, T("Liked Songs"), route{page: pageLiked})
		}
		if a.can("savedAlbums") {
			a.navItem(c, iconAlbum, T("Saved Albums"), route{page: pageSavedAlbums})
		}
		lists := append(append([]music.Playlist(nil), a.mine...), a.saved...)
		if len(lists) > 0 {
			a.section(c, T("Playlists"))
			ui.Grid(c).Columns(a.columns(c, 168)).Gap(20).Children(func() {
				for i := range lists {
					a.playlistCard(c.Key(lists[i].ID), &lists[i])
				}
			})
		}
	})
}

func (a *app) embeddedSettingsPage(c *ui.Context) {
	theme := *c.Theme()
	a.pal = paletteFor(&theme)
	useAccent(&theme, a.pal)
	c.SetTheme(&theme)
	query := strings.ToLower(strings.TrimSpace(a.settingsQuery))
	a.scrollPage(c, func() {
		a.heading(c, T("Settings"), "MYTide")
		a.settingsSearch(c, a.pal)
		found := false
		for _, section := range a.settingsSections(c, a.pal) {
			if query == "" || a.settingsFinds(section, query) {
				found = true
				a.settingsGroup(c, a.pal, section, section.title, query)
			}
		}
		if !found {
			a.empty(c, T("No settings found"))
		}
	})
}
