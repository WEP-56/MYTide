//go:build android || mytide_mobile

package app

import (
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"mygo-music/internal/i18n"
	"mygo-music/internal/music"
	"strconv"
)

func (a *app) mobileListHeader(title, sub, url string, tracks []music.Track) {
	ui.Column().Style(sty.Padding(0, 12, 12, 12), sty.Gap(18)).Children(func() {
		ui.Row().Style(sty.Gap(16), sty.Align(sty.Center)).Children(func() {
			a.coverSeeded(url, title, 320, 112, 26)
			ui.Column().Style(sty.Grow(1), sty.MinWidth(0), sty.Gap(6)).Children(func() {
				ui.Text(title).Style(sty.FontSize(23), sty.FontWeight(800), sty.MaxLines(2), sty.LineHeight(1.2))
				ui.Text(i18n.Songs(len(tracks))+" · "+sub).Style(sty.FontSize(12.5), sty.TextColor(a.pal.muted), sty.MaxLines(2))
			})
		})
		ui.Row().Style(sty.Gap(10)).Children(func() {
			pillButton(iconPlay, T("Play All"), a.pal.accent, white).Style(sty.Height(40), sty.Grow(1)).Disabled(len(tracks) == 0).OnClick(func() {
				a.pl.PlayQueue(tracks, firstPlayable(tracks))
				a.pl.SetOrigin(title)
			})
			pillButton(iconShuffle, T("Shuffle"), a.pal.card2, a.pal.text).Style(sty.Height(40), sty.Grow(1)).Disabled(len(tracks) == 0).OnClick(func() {
				a.pl.PlayShuffled(tracks)
				a.pl.SetOrigin(title)
			})
		})
	})
}
func (a *app) mobileBrowse(page *music.Browse, pageID string, header func()) {
	ui.ScrollView().Key(a.route.Get()).Style(sty.Grow(1)).TrackScroll(a.pageScroll).Children(func() {
		ui.Column().Style(sty.Padding(8, 20, 24, 20), sty.Gap(18)).Children(func() {
			header()
			for si := range page.Sections {
				sec := &page.Sections[si]
				if len(sec.Tracks) > 0 {
					if si == 0 && pageID == "" {
						a.mobileFeature(sec, pageID, si)
					} else {
						ui.Row().Style(sty.Align(sty.Center)).Children(func() {
							ui.Text(sec.Title).Style(sty.FontSize(18), sty.FontWeight(700), sty.Grow(1), sty.MinWidth(0))
							if len(sec.Tracks) > 4 || sec.MorePage != "" {
								pillButton(nil, T("See All"), sty.Transparent, a.pal.muted).OnClick(func() {
									if sec.MorePage != "" {
										a.open(route{page: pageBrowse, id: sec.MorePage})
									} else {
										a.open(route{page: pageSection, id: pageID, query: strconv.Itoa(si)})
									}
								})
							}
						})
						for i := 0; i < min(4, len(sec.Tracks)); i++ {
							i := i
							a.mobileSongRow(&sec.Tracks[i], func() { a.pl.PlayTrack(sec.Tracks, i); a.pl.SetOrigin(sec.Title) }, nil)
						}
					}
				} else if sec.Title != "" {
					ui.Text(sec.Title).Style(sty.FontSize(18), sty.FontWeight(700))
				}
				count := len(sec.Playlists) + len(sec.Albums) + len(sec.Artists) + len(sec.Links) + len(sec.Shows) + len(sec.Stations)
				if count > 0 {
					ui.ScrollView().Style(sty.Direction(sty.Horizontal), sty.Overflow(sty.ScrollX), sty.Height(184)).Key(si).Children(func() {
						ui.Row().Style(sty.Gap(14)).Children(func() {
							for i := range sec.Playlists {
								pl := &sec.Playlists[i]
								ui.Box().Key(pl.ID).Style(sty.Width(132), sty.NoShrink(true)).Children(func() { a.playlistCard(pl) })
							}
							for i := range sec.Albums {
								al := &sec.Albums[i]
								ui.Box().Key(al.ID).Style(sty.Width(132), sty.NoShrink(true)).Children(func() {
									a.coverCard(al.Name, al.ImageURL, (&music.Track{Artists: al.Artists}).ArtistNames(), nil, func() {
										a.open(route{page: pageAlbum, id: al.ID})
									})
								})
							}
							for i := range sec.Artists {
								ar := &sec.Artists[i]
								ui.Box().Key(ar.ID).Style(sty.Width(132), sty.NoShrink(true)).Children(func() { a.artistCard(ar) })
							}
							for i := range sec.Links {
								link := &sec.Links[i]
								ui.Box().Key(link.Page).Style(sty.Width(132), sty.NoShrink(true)).Children(func() {
									a.coverCard(link.Title, link.ImageURL, link.Subtitle, nil, func() {
										a.open(route{page: pageBrowse, id: link.Page})
									})
								})
							}
							for i := range sec.Shows {
								show := &sec.Shows[i]
								ui.Box().Key(show.ID).Style(sty.Width(132), sty.NoShrink(true)).Children(func() { a.showCard(show) })
							}
							for i := range sec.Stations {
								station := &sec.Stations[i]
								ui.Box().Key(station.ID).Style(sty.Width(132), sty.NoShrink(true)).Children(func() { a.stationCard(station) })
							}
						})
					})
				}
				if count == 0 && len(sec.Tracks) == 0 && sec.Empty != "" {
					ui.Text(sec.Empty).Style(sty.FontSize(13), sty.TextColor(a.pal.muted))
				}
			}
		})
	})
}
func (a *app) mobileFeature(sec *music.Section, pageID string, index int) {
	c := ui.Current()
	songs := sec.Tracks
	if len(songs) == 0 {
		return
	}
	card := ui.Box().Style(sty.Height(238), sty.Radius(28), sty.Overflow(sty.Clip), sty.Background(sty.Hex("#f2b84b")), sty.TextColor(sty.Hex("#282722")))
	card.Children(func() {
		ui.Box().Style(sty.Position(sty.Absolute), sty.Right(-38), sty.Top(-36), sty.Width(200), sty.Height(200), sty.Radius(100), sty.Background(sty.Hex("#dfa335"))).PassThrough(true)
		for i := min(2, len(songs)-1); i >= 0; i-- {
			i := i
			ui.Box().Key(i).Style(sty.Position(sty.Absolute), sty.Right(float32(14+16*i)), sty.Top(float32(32+8*i)), sty.Width(100), sty.Height(100)).Style(sty.Rotate(float32(-8 * i))).PassThrough(true).Children(func() { a.coverSeeded(songs[i].Album.ImageURL, songs[i].ID, 240, 100, 22) })
		}
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(22), sty.Gap(8)).Children(func() {
			ui.Text(i18n.Today(c.Now())).Style(sty.FontSize(11), sty.FontWeight(700))
			ui.Text(sec.Title).Style(sty.FontSize(28), sty.FontWeight(800), sty.MaxWidth(sty.Percent(56)), sty.MaxLines(2))
			ui.Text(sec.Subtitle).Style(sty.FontSize(12), sty.MaxWidth(sty.Percent(55)), sty.MaxLines(2))
			ui.Spacer()
			ui.Row().Style(sty.Gap(8)).Children(func() {
				pillButton(iconPlay, T("Play All"), white.Alpha(.4), sty.Hex("#282722")).Style(sty.Height(40)).OnClick(func() {
					a.pl.PlayQueue(songs, firstPlayable(songs))
					a.pl.SetOrigin(sec.Title)
				})
				iconButton(iconArrowRight, 20, sty.Hex("#282722"), T("See All")).Style(sty.Width(40), sty.Height(40)).OnClick(func() {
					a.open(route{page: pageSection, id: pageID, query: strconv.Itoa(index)})
				})
			})
		})
	})
}
func (a *app) mobileSearchEmpty() {
	p := a.pal
	ui.ScrollView().Style(sty.Grow(1)).Children(func() {
		ui.Column().Style(sty.Padding(24, 20), sty.Gap(18)).Children(func() {
			ui.Row().Style(sty.Align(sty.Center)).Children(func() {
				ui.Text(T("Recent Searches")).Style(sty.FontSize(18), sty.FontWeight(700), sty.Grow(1))
				iconButton(iconTrash, 18, p.muted, T("Clear Search History")).Style(sty.Width(40), sty.Height(40)).OnClick(func() {
					a.clearSearchHistory()
				})
			})
			ui.DynamicOn(a.settingsRev.Get, func(int) {
				ui.Row().Style(sty.Wrap(true), sty.Gap(8)).Children(func() {
					for _, q := range a.settings.SearchHistory {
						q := q
						pillButton(nil, q, p.card2, p.text).Style(sty.Height(34)).OnClick(func() {
							a.query.Set(q)
							a.search(q)
						})
					}
				})
				if len(a.settings.SearchHistory) == 0 {
					ui.Text(T("Search songs, albums, artists")).Style(sty.FontSize(14), sty.TextColor(p.muted))
				}
			})
		})
	})
}
