//go:build !android && !mytide_mobile

package app

import (
	"github.com/egoist/mygo/ui"
	"mygo-music/internal/music"
)

const mobileShell = false
const pagePad = 40

func mobileSearchInput(*ui.TextInputElement) {}

func (a *app) mobileView()                                                   {}
func (a *app) mobileOpen(string)                                             {}
func (a *app) mobileOpenSong(string, *music.Track)                           {}
func (a *app) mobileSongRow(tr *music.Track, play func(), trail func())      {}
func (a *app) mobileListHeader(title, sub, url string, tracks []music.Track) {}
func (a *app) mobileBrowse(page *music.Browse, pageID string, header func()) {
}
func (a *app) mobileChoose(title string, options []string, selected string, pick func(string)) {}
