//go:build android || mytide_mobile

package app

import (
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mygo-music/internal/local"

	"mygo-music/internal/music"
)

const mobileShell = true
const pagePad = 20

func mobileSearchInput(in *ui.TextInputElement) {
	in.Keyboard(ui.KeyboardSearch).ReturnKey(ui.ReturnSearch).Style(sty.PaddingEnd(44))
}

func (a *app) mobileBack() {
	switch {
	case a.mobile.sheetOpen.Get():
		a.mobile.sheetOpen.Set(false)
	case a.queueOpen.Get():
		a.queueOpen.Set(false)
	case a.mobileSources.Get():
		a.mobileSources.Set(false)
	case a.mobileNav.Get():
		a.mobileNav.Set(false)
	case a.mobilePage.Get():
		a.mobileHomeReturn()
	}
}

func (a *app) mobileRow(icon *ui.SVG, title, subtitle string, selected bool) ui.Element {
	p := a.pal
	row := ui.ButtonBase().Style(sty.Height(56), sty.NoShrink(true), sty.Padding(0, 14, 0, 14), sty.Gap(12), sty.Radius(16), sty.Align(sty.Center), sty.TextColor(p.text)).Label(title)
	if subtitle != "" {
		row.Style(sty.Height(64))
	}
	if selected {
		row.Style(sty.Background(p.tint.Alpha(0.15)))
	} else {
		row.Style(sty.Pressed(sty.Background(p.press)))
	}
	row.Children(func() {
		if icon != nil {
			col := p.muted
			if selected {
				col = p.accent
			}
			ui.Icon(icon).Style(sty.Width(19), sty.Height(19), sty.TextColor(col))
		}
		ui.Column().Style(sty.Grow(1), sty.MinWidth(0), sty.Gap(4)).Children(func() {
			ui.Text(title).Style(sty.FontSize(14), sty.FontWeight(500), sty.SingleLine(true))
			if subtitle != "" {
				ui.Text(subtitle).Style(sty.FontSize(11), sty.TextColor(p.muted), sty.SingleLine(true))
			}
		})
		if selected {
			ui.Box().Style(sty.Width(5), sty.Height(5), sty.Radius(3), sty.Background(p.accent))
		}
	})
	return row
}

func (a *app) mobilePageTitle() string {
	switch a.route.Get().page {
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
		if pl := a.playlists[a.route.Get().id]; pl != nil {
			return pl.Name
		}
	case pageBrowse:
		if d := a.browses[a.route.Get().id]; d != nil && d.page != nil {
			return d.page.Title
		}
	case pageAlbum:
		if d := a.albums[a.route.Get().id]; d != nil && d.album != nil {
			return d.album.Album.Name
		}
	case pageSection:
		if sec := a.sectionOf(a.route.Get()); sec != nil {
			return sec.Title
		}
	}
	return "MYTide"
}

func (a *app) mobileLibrary() {
	p := a.pal
	ui.ScrollView().Key(a.route.Get()).Style(sty.Grow(1)).TrackScroll(a.pageScroll).Children(func() {
		ui.Column().Style(sty.Padding(16, 20, 24, 20), sty.Gap(12)).Children(func() {
			ui.Dynamic(func() {
				a.libSig.Get()
				a.libsRev.Get()
				a.library.mineRev.Get()
				a.library.accountRev.Get()
				ui.Text(a.name()).Style(sty.FontSize(12), sty.TextColor(p.muted))
				ui.Text(T("Your music, your way")).Style(sty.FontSize(26), sty.FontWeight(700), sty.TextColor(p.text), sty.Margin(0, 0, 12, 0))
				ui.Column().Style(sty.Background(p.card), sty.Radius(22), sty.Padding(8)).Children(func() {
					for _, entry := range []struct {
						id, label string
						icon      *ui.SVG
					}{{"songs", "Songs", iconNote}, {"albums", "Albums", iconAlbum}, {"artists", "Artists", iconUser}} {
						a.mobileRow(entry.icon, T(entry.label), "", false).OnClick(func() {
							a.open(route{page: pageBrowse, id: entry.id})
						})
					}
				})
				if a.local != nil && a.library.id == local.ID {
					pillButton(iconPlus, T("Add a Music Folder"), p.tint, p.onTint).Style(sty.Height(44)).OnClick(func() {
						a.addMusicFolder()
					})
				}
				lists := append(append([]music.Playlist(nil), a.mine...), a.saved...)
				ui.Text(T("Playlists")).Style(sty.FontSize(18), sty.FontWeight(600), sty.Margin(16, 0, 4, 0))
				for i := range lists {
					list := &lists[i]
					row := ui.ButtonBase().Key(list.ID).Style(sty.Height(72), sty.Padding(8), sty.Gap(12), sty.Radius(18), sty.Align(sty.Center)).Label(list.Name)
					row.Style(sty.Pressed(sty.Background(p.hover)))
					row.Children(func() {
						a.coverSeeded(list.ImageURL, list.ID, 128, 56, 16)
						ui.Text(list.Name).Style(sty.FontSize(14), sty.FontWeight(500), sty.TextColor(p.text), sty.SingleLine(true), sty.Grow(1), sty.MinWidth(0))
						ui.Icon(iconArrowRight).Style(sty.Width(16), sty.Height(16), sty.TextColor(p.faint))
					})
					row.OnClick(func() {
						a.open(route{page: pagePlaylist, id: list.ID})
					})
				}
				if len(lists) == 0 {
					ui.Text(T("Your music starts here")).Style(sty.FontSize(14), sty.TextColor(p.muted))
					pillButton(iconPlug, T("Explore music plugins"), p.card2, p.text).Style(sty.Height(44)).OnClick(func() {
						a.open(route{page: pagePlugins, id: communityTab})
					})
				}
			})
		})
	})
}
