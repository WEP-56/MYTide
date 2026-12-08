package app

import (
	"github.com/egoist/mygo"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"

	"mygo-music/internal/music"
)

// copyText puts text on the clipboard; tests replace it.
var copyText = func(text string) error { return mygo.Clipboard.Write(transfer.TextData(text)) }

// songMenu is three dots that open the menu of tr.
func (a *app) songMenu(tr *music.Track, size float32, color sty.Color) ui.Element {
	b := iconButton(iconMore, size, color, T("More"))
	if mobileShell {
		b.Style(sty.Width(44), sty.Height(44))
		b.OnClick(func() {
			a.mobileOpenSong("song", tr)
		})
		return b
	}
	b.Menu(a.songItems(tr, ""))
	return b
}

func (a *app) playNextTrack(tr music.Track) {
	if tr.Unavailable {
		return
	}
	switch a.pl.PlayNext(tr) {
	case 0, 1:
		a.toast.Set(T("Playing next"))
	case 2:
		a.toast.Set(T("Already playing this song"))
	}
}

func (a *app) enqueueTrack(tr music.Track) {
	if tr.Unavailable {
		return
	}
	if a.pl.Enqueue(tr) {
		a.toast.Set(T("Added to queue"))
	} else {
		a.toast.Set(T("Already in queue"))
	}
}

// songItems builds the menu of what can be done with tr, behind its dots
// or a right click on its row: playing next or adding to queue, copying its
// title, its title with its artists, or the link to its page, downloading it,
// opening its artists', album's or show's, and adding it to a playlist or
// taking it out of pid, the playlist it is listed in, if set; as far as its
// source can.
func (a *app) songItems(tr *music.Track, pid string) func(m *ui.Menu) {
	return func(m *ui.Menu) {
		lib := a.trackLib(tr)
		if !tr.Unavailable {
			m.Item(T("Play Next")).OnClick(func() {
				a.playNextTrack(*tr)
			})
			m.Item(T("Add to Queue")).OnClick(func() {
				a.enqueueTrack(*tr)
			})
			m.Separator()
		}
		m.Item(T("Copy Title")).OnClick(func() {
			copyText(tr.Name)
		})
		if names := tr.ArtistNames(); names != "" {
			m.Item(T("Copy Title and Artists")).OnClick(func() {
				copyText(tr.Name + " - " + names)
			})
		}
		if tr.URL != "" {
			m.Separator()
			m.Item(T("Copy Link")).OnClick(func() {
				copyText(tr.URL)
			})
		}
		if a.canDownload(tr) {
			m.Separator()
			m.Item(T("Download…")).OnClick(func() {
				a.download(*tr)
			})
		}
		// Its artists', album's and show's pages, those the source has.
		linked := tr.Album.ID != "" && lib.can("album") || tr.ShowID != "" && lib.can("show")
		for _, ar := range tr.Artists {
			linked = linked || ar.ID != "" && lib.can("artist")
		}
		if linked {
			m.Separator()
		}
		if tr.ShowID != "" && lib.can("show") {
			m.Item(T("Go to Podcast")).OnClick(func() {
				a.openPage(route{page: pageShow, src: lib.id, id: tr.ShowID})
			})
		}
		for _, ar := range tr.Artists {
			ar := ar
			if ar.ID != "" && lib.can("artist") {
				m.Item(Tf("Go to Artist: %s", ar.Name)).OnClick(func() {
					a.openArtist(lib.id, ar.ID)
				})
			}
		}
		if tr.Album.ID != "" && lib.can("album") {
			m.Item(Tf("Go to Album: %s", tr.Album.Name)).OnClick(func() {
				a.openPage(route{page: pageAlbum, src: lib.id, id: tr.Album.ID})
			})
		}
		a.playlistItems(m, tr, pid)
	}
}
