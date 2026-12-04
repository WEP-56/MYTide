package app

import (
	"github.com/egoist/mygo/ui"
	"mygo-music/internal/i18n"
	"mygo-music/internal/music"
	"strconv"
	"time"
)

// tideFeature uses the source's actual songs for both the hero and its picks.
func (a *app) tideFeature(c *ui.Context, sec *music.Section, pageID string, at int, now time.Time) {
	songs := sec.Tracks
	if len(songs) == 0 {
		return
	}
	w, _ := c.Size()
	ours, playing := a.dailyPlaying(songs)
	ui.Row(c).Height(dailyHeight).Shrink(0).AlignItems(ui.Stretch).Gap(20).Children(func() {
		card := ui.ButtonBase(c.Key("daily")).Grow(7).Basis(0).Height(dailyHeight).Radius(36).Clip().Background(ui.Hex("#f2b84b")).TextColor(ui.Hex("#282722")).Label(sec.Title)
		card.Children(func() {
			if w >= 1240 {
				ui.Box(c).Absolute().Right(-40).Top(30).Size(240, 240).Radius(120).Background(ui.Hex("#dfa335")).PassThrough()
				for i := min(2, len(songs)-1); i >= 0; i-- {
					n := i
					size := float32(152 - 18*i)
					ui.Box(c.Key(i)).Absolute().Right(float32(22+40*i)).Top(float32(78+10*i)).Size(size, size).Rotate(float32(-9*i)).Radius(22).PassThrough().Shadow(0, 12, 28, -8, a.pal.cardShade).Children(func() { a.coverFill(c, songs[n].Album.ImageURL, 400, 22) })
				}
			}
			ui.Column(c).Fill().Padding(30).Gap(12).Children(func() {
				ui.Text(c, i18n.Today(now)).FontSize(12).Bold()
				ui.Text(c, sec.Title).FontSize(34).Bold().MaxWidth(260).MaxLines(2).LineHeight(1.15)
				ui.Text(c, dailyArtists(songs)).FontSize(13).MaxWidth(230).MaxLines(2)
				ui.Spacer(c)
				ui.Row(c).Children(func() { a.dailyPlayButton(c.Key("play"), songs, ours, playing) })
			})
		})
		if card.Clicked() {
			if sec.MorePage != "" {
				a.open(route{page: pageBrowse, id: sec.MorePage})
			} else {
				a.open(route{page: pageSection, id: pageID, query: strconv.Itoa(at)})
			}
		}
		ui.Column(c).Grow(4).Basis(0).Height(dailyHeight).Gap(14).Children(func() {
			shuffle := ui.ButtonBase(c.Key("featured-shuffle")).Height(100).Padding(20).Radius(28).Background(a.pal.accent).Label(T("Shuffle"))
			shuffle.Children(func() {
				ui.Column(c).Gap(7).Children(func() {
					ui.Text(c, T("Shuffle")).FontSize(22).Bold().TextColor(white)
					ui.Text(c, i18n.Songs(len(songs))).FontSize(13).TextColor(white.Alpha(0.8))
				})
			})
			if shuffle.Clicked() {
				a.pl.PlayShuffled(songs)
			}
			ui.Column(c).Grow(1).Padding(10).Radius(28).Background(tideSurface(a.pal)).Children(func() {
				for i := 0; i < min(3, len(songs)); i++ {
					tr := songs[i]
					b := ui.ButtonBase(c.Key(tr.ID)).Grow(1).PaddingX(8).Gap(10).AlignItems(ui.Center).Radius(16).Label(tr.Name)
					if b.Hovered() {
						b.Background(a.pal.hover)
					}
					b.Children(func() {
						ui.Text(c, strconv.Itoa(i+1)).FontSize(13).Bold().TextColor(a.pal.accent).Width(14)
						ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
							ui.Text(c, tr.Name).FontSize(14).Bold().SingleLine()
							ui.Text(c, tr.ArtistNames()).FontSize(12).TextColor(a.pal.muted).SingleLine()
						})
					})
					if b.Clicked() {
						a.pl.PlayQueue(songs, i)
					}
				}
			})
		})
	})
}

func tideSurface(p palette) ui.Color {
	if p.dark {
		return ui.Hex("#2a2927")
	}
	return white
}

// Recent tiles start the selected song with the same visible list as its queue.
func (a *app) tideRecent(c *ui.Context, tracks []music.Track) {
	ui.Grid(c).Columns(a.columns(c, 260)).Gap(12).Children(func() {
		for i, tr := range tracks {
			b := ui.ButtonBase(c.Key(tr.Source + "/" + tr.ID)).Height(76).Padding(10).Gap(14).Radius(22).AlignItems(ui.Center).Label(tr.Name).Background(tideSurface(a.pal))
			if b.Hovered() {
				b.Background(a.pal.accent.Alpha(0.1))
			}
			b.Children(func() {
				a.cover(c, tr.Album.ImageURL, 120, 56, 14)
				ui.Column(c).Grow(1).MinWidth(0).Gap(4).Children(func() {
					ui.Text(c, tr.Name).FontSize(14).Bold().SingleLine()
					ui.Text(c, tr.ArtistNames()).FontSize(12).TextColor(a.pal.muted).SingleLine()
				})
				ui.Icon(c, iconPlay).Size(16, 16).TextColor(a.pal.accent)
			})
			if b.Clicked() {
				a.pl.PlayTrack(tracks, i)
			}
		}
	})
}
