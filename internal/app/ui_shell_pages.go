package app

import (
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"mygo-music/internal/local"
	"mygo-music/internal/music"
	"strings"
)

// Connect the new shell routes to existing source data and native controls.
func (a *app) explorePage() {
	ui.Dynamic(func() {
		a.libSig.Get()
		a.library.homeRev.Get()
		a.library.mineRev.Get()
		if a.library.home != nil && len(a.library.home.Sections) > 0 {
			a.browseRows(a.library.home, "", func() { a.heading(T("Explore"), a.name()) })
			return
		}
		a.scrollPage(func() {
			a.heading(T("Explore"), a.name())
			if a.library.homeLoading {
				a.empty(T("Loading…"))
				return
			}
			if a.library.homeErr != "" {
				ui.Text(a.library.homeErr).Style(sty.TextColor(a.pal.muted))
				pillButton(iconRefresh, T("Retry"), a.pal.card2, a.pal.text).OnClick(func() {
					a.loadHome(a.library)
				})
			}
			pillButton(iconPlug, T("Explore music plugins"), a.pal.accent, a.pal.onAccent).OnClick(func() {
				a.open(route{page: pagePlugins, id: communityTab})
			})
			for _, item := range a.sidebarItems() {
				if item.route.page == pageHome {
					continue
				}
				a.navItem(item.icon, item.label, item.route)
			}
		})
	})
}

func (a *app) libraryPage() {
	ui.Dynamic(func() {
		a.libSig.Get()
		a.library.homeRev.Get()
		a.library.mineRev.Get()
		a.scrollPage(func() {
			a.heading(T("Library"), a.name())
			if a.library.id == local.ID {
				ui.Row().Style(sty.Gap(12)).Children(func() {
					for _, item := range []struct{ id, label string }{{"songs", "Songs"}, {"albums", "Albums"}, {"artists", "Artists"}} {
						pillButton(iconNote, T(item.label), a.pal.card2, a.pal.text).OnClick(func() {
							a.open(route{page: pageBrowse, id: item.id})
						})
					}
				})
				pillButton(iconPlus, T("Add a Music Folder"), a.pal.accent, a.pal.onAccent).Style(sty.Margin(16, 0)).OnClick(func() {
					a.addMusicFolder()
				})
			}
			if a.can("liked") {
				a.navItem(iconHeart, T("Liked Songs"), route{page: pageLiked})
			}
			if a.can("savedAlbums") {
				a.navItem(iconAlbum, T("Saved Albums"), route{page: pageSavedAlbums})
			}
			lists := append(append([]music.Playlist(nil), a.mine...), a.saved...)
			if len(lists) > 0 {
				a.section(T("Playlists"))
				ui.Box().Style(sty.Columns(sty.Repeat(a.columns(168), sty.Fr(1))), sty.Gap(20)).Children(func() {
					for i := range lists {
						a.playlistCard(&lists[i])
					}
				})
			}
		})
	})
}

func (a *app) embeddedSettingsPage() {
	a.scrollPage(func() {
		a.heading(T("Settings"), "MYTide")
		a.settingsSearch(a.pal)
		ui.Dynamic(func() {
			a.settingsRev.Get()
			a.externalRev.Get()
			a.updaterRev.Get()
			a.libsRev.Get()
			a.cacheUsed.Get()
			query := strings.ToLower(strings.TrimSpace(a.settingsQuery.Get()))
			found := false
			for _, section := range a.settingsSections(a.pal) {
				if query == "" || a.settingsFinds(section, query) {
					found = true
					a.settingsGroup(a.pal, section, section.title, query)
				}
			}
			if !found {
				a.empty(T("No settings found"))
			}
		})
	})
}
