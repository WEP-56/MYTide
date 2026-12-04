//go:build !android && !mytide_mobile

package app

import (
	"github.com/egoist/mygo/ui"
	"mygo-music/internal/music"
)

const mobileShell = false
const pagePad = 40

func mobileSearchInput(ui.Element) {}

func (a *app) mobileView(c *ui.Context)                                                     {}
func (a *app) mobileOpen(string)                                                            {}
func (a *app) mobileOpenSong(string, *music.Track)                                          {}
func (a *app) mobileSongRow(c *ui.Context, tr *music.Track, play func(), trail func())      {}
func (a *app) mobileListHeader(c *ui.Context, title, sub, url string, tracks []music.Track) {}
func (a *app) mobileBrowse(c *ui.Context, page *music.Browse, pageID string, header func(*ui.Context)) {
}
func (a *app) mobileChoose(title string, options []string, selected string, pick func(string)) {}
