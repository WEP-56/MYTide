//go:build !android

package app

import "mygo-music/internal/player"

func (a *app) saveDownload(song *player.Song, name string) (bool, error) {
	path := saveSongAs(a, name)
	if path == "" {
		song.Close()
		return false, nil
	}
	a.post(func() { a.toast.Set(T("Downloading…")) })
	err := song.SaveTo(path)
	return err == nil, err
}
