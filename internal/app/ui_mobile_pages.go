//go:build android || mytide_mobile

package app

import (
	"github.com/egoist/mygo/ui"
	"mygo-music/internal/i18n"
	"mygo-music/internal/music"
	"strconv"
)

func (a *app) mobileListHeader(c *ui.Context, title, sub, url string, tracks []music.Track) {
	ui.Column(c).Padding(0, 12, 12, 12).Gap(18).Children(func() {
		ui.Row(c).Gap(16).AlignItems(ui.Center).Children(func() {
			a.coverSeeded(c, url, title, 320, 112, 26)
			ui.Column(c).Grow(1).MinWidth(0).Gap(6).Children(func() {
				ui.Text(c, title).FontSize(23).FontWeight(800).MaxLines(2).LineHeight(1.2)
				ui.Text(c, i18n.Songs(len(tracks))+" · "+sub).FontSize(12.5).TextColor(a.pal.muted).MaxLines(2)
			})
		})
		ui.Row(c).Gap(10).Children(func() {
			if pillButton(c, iconPlay, T("Play All"), a.pal.accent, white).Height(40).Grow(1).Disabled(len(tracks) == 0).Clicked() {
				a.pl.PlayQueue(tracks, firstPlayable(tracks))
				a.pl.SetOrigin(title)
			}
			if pillButton(c, iconShuffle, T("Shuffle"), a.pal.card2, a.pal.text).Height(40).Grow(1).Disabled(len(tracks) == 0).Clicked() {
				a.pl.PlayShuffled(tracks)
				a.pl.SetOrigin(title)
			}
		})
	})
}
func (a *app) mobileBrowse(c *ui.Context, page *music.Browse, pageID string, header func(*ui.Context)) {
	ui.Scroll(c.Key(a.route)).Grow(1).TrackScroll(&a.pageScroll).Children(func() {
		ui.Column(c).Padding(8, 20, 24, 20).Gap(18).Children(func() {
			header(c)
			for si := range page.Sections {
				sec := &page.Sections[si]
				if len(sec.Tracks) > 0 {
					if si == 0 && pageID == "" {
						a.mobileFeature(c, sec, pageID, si)
					} else {
						ui.Row(c).AlignItems(ui.Center).Children(func() {
							ui.Text(c, sec.Title).FontSize(18).FontWeight(700).Grow(1).MinWidth(0)
							if len(sec.Tracks) > 4 || sec.MorePage != "" {
								if pillButton(c, nil, T("See All"), ui.Transparent, a.pal.muted).Clicked() {
									if sec.MorePage != "" {
										a.open(route{page: pageBrowse, id: sec.MorePage})
									} else {
										a.open(route{page: pageSection, id: pageID, query: strconv.Itoa(si)})
									}
								}
							}
						})
						for i := 0; i < min(4, len(sec.Tracks)); i++ {
							i := i
							a.mobileSongRow(c.Key(sec.Tracks[i].ID), &sec.Tracks[i], func() { a.pl.PlayTrack(sec.Tracks, i); a.pl.SetOrigin(sec.Title) }, nil)
						}
					}
				} else if sec.Title != "" {
					ui.Text(c, sec.Title).FontSize(18).FontWeight(700)
				}
				count := len(sec.Playlists) + len(sec.Albums) + len(sec.Artists) + len(sec.Links) + len(sec.Shows) + len(sec.Stations)
				if count > 0 {
					ui.ScrollHorizontal(c.Key(si)).Height(184).Children(func() {
						ui.Row(c).Gap(14).Children(func() {
							for i := range sec.Playlists {
								pl := &sec.Playlists[i]
								ui.Box(c.Key(pl.ID)).Width(132).Shrink(0).Children(func() { a.playlistCard(c, pl) })
							}
							for i := range sec.Albums {
								al := &sec.Albums[i]
								ui.Box(c.Key(al.ID)).Width(132).Shrink(0).Children(func() {
									if a.coverCard(c, al.Name, al.ImageURL, (&music.Track{Artists: al.Artists}).ArtistNames(), nil) {
										a.open(route{page: pageAlbum, id: al.ID})
									}
								})
							}
							for i := range sec.Artists {
								ar := &sec.Artists[i]
								ui.Box(c.Key(ar.ID)).Width(132).Shrink(0).Children(func() { a.artistCard(c, ar) })
							}
							for i := range sec.Links {
								link := &sec.Links[i]
								ui.Box(c.Key(link.Page)).Width(132).Shrink(0).Children(func() {
									if a.coverCard(c, link.Title, link.ImageURL, link.Subtitle, nil) {
										a.open(route{page: pageBrowse, id: link.Page})
									}
								})
							}
							for i := range sec.Shows {
								show := &sec.Shows[i]
								ui.Box(c.Key(show.ID)).Width(132).Shrink(0).Children(func() { a.showCard(c, show) })
							}
							for i := range sec.Stations {
								station := &sec.Stations[i]
								ui.Box(c.Key(station.ID)).Width(132).Shrink(0).Children(func() { a.stationCard(c, station) })
							}
						})
					})
				}
				if count == 0 && len(sec.Tracks) == 0 && sec.Empty != "" {
					ui.Text(c, sec.Empty).FontSize(13).TextColor(a.pal.muted)
				}
			}
		})
	})
}
func (a *app) mobileFeature(c *ui.Context, sec *music.Section, pageID string, index int) {
	songs := sec.Tracks
	if len(songs) == 0 {
		return
	}
	card := ui.Box(c).Height(238).Radius(28).Clip().Background(ui.Hex("#f2b84b")).TextColor(ui.Hex("#282722"))
	card.Children(func() {
		ui.Box(c).Absolute().Right(-38).Top(-36).Size(200, 200).Radius(100).Background(ui.Hex("#dfa335")).PassThrough()
		for i := min(2, len(songs)-1); i >= 0; i-- {
			i := i
			ui.Box(c.Key(i)).Absolute().Right(float32(14+16*i)).Top(float32(32+8*i)).Size(100, 100).Rotate(float32(-8 * i)).PassThrough().Children(func() { a.coverSeeded(c, songs[i].Album.ImageURL, songs[i].ID, 240, 100, 22) })
		}
		ui.Column(c).Fill().Padding(22).Gap(8).Children(func() {
			ui.Text(c, i18n.Today(c.Now())).FontSize(11).FontWeight(700)
			ui.Text(c, sec.Title).FontSize(28).FontWeight(800).MaxWidthPercent(56).MaxLines(2)
			ui.Text(c, sec.Subtitle).FontSize(12).MaxWidthPercent(55).MaxLines(2)
			ui.Spacer(c)
			ui.Row(c).Gap(8).Children(func() {
				if pillButton(c, iconPlay, T("Play All"), white.Alpha(.4), ui.Hex("#282722")).Height(40).Clicked() {
					a.pl.PlayQueue(songs, firstPlayable(songs))
					a.pl.SetOrigin(sec.Title)
				}
				if iconButton(c, iconArrowRight, 20, ui.Hex("#282722"), T("See All")).Size(40, 40).Clicked() {
					a.open(route{page: pageSection, id: pageID, query: strconv.Itoa(index)})
				}
			})
		})
	})
}
func (a *app) mobileSearchEmpty(c *ui.Context) {
	p := a.pal
	ui.Scroll(c).Grow(1).Children(func() {
		ui.Column(c).Padding(24, 20).Gap(18).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Children(func() {
				ui.Text(c, T("Recent Searches")).FontSize(18).FontWeight(700).Grow(1)
				if iconButton(c, iconTrash, 18, p.muted, T("Clear Search History")).Size(40, 40).Clicked() {
					a.clearSearchHistory()
				}
			})
			ui.Row(c).Wrap().Gap(8).Children(func() {
				for _, q := range a.settings.SearchHistory {
					q := q
					if pillButton(c.Key(q), nil, q, p.card2, p.text).Height(34).Clicked() {
						a.query = q
						a.search(q)
					}
				}
			})
			if len(a.settings.SearchHistory) == 0 {
				ui.Text(c, T("Search songs, albums, artists")).FontSize(14).TextColor(p.muted)
			}
		})
	})
}
