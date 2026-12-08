package app

import (
	"github.com/egoist/mygo"
	"mygo-music/internal/player"
	"os"
	"path/filepath"
)

// Android's Save gives a staging path, not a user-visible destination.
// Export the completed file through SAF and only report a completed copy.
func (a *app) saveDownload(song *player.Song, name string) (bool, error) {
	defer song.Close()
	dir, err := os.MkdirTemp("", "mytide-export-")
	if err != nil {
		return false, err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, name)
	a.post(func() { a.toast.Set(T("Downloading…")) })
	if err := song.SaveTo(path); err != nil {
		return false, err
	}
	saved, err := mygo.Dialog.SaveCopy(path, name)
	return saved != "" && err == nil, err
}
