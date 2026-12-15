package app

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"image"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	"mygo-music/internal/music"
)

const wallpaperMaxBytes = 48 << 20

var errWallpaperImage = errors.New("not an accessible, bounded image")

var wallpaperPictureDir = func() (string, error) {
	dir, err := os.UserCacheDir() // LocalAppData, outside WebDAV and artwork cache management.
	return filepath.Join(dir, "MYTide", "WallpaperPictures"), err
}

var chooseWallpaperFile = func(parent *mygo.Window) (string, error) {
	files, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent: parent, Title: T("Choose a wallpaper image"), ButtonLabel: T("Open"),
		Filters: []mygo.FileFilter{{Name: T("Wallpaper images"), Extensions: []string{"png", "jpg", "jpeg", "webp", "gif"}}},
	})
	if err != nil || len(files) == 0 {
		return "", err
	}
	return files[0], nil
}

func wallpaperPicturePath(dir, name string) string {
	part, ok := strings.CutSuffix(name, ".image")
	if !ok || len(part) != 2*sha256.Size {
		return ""
	}
	if _, err := hex.DecodeString(part); err != nil {
		return ""
	}
	return filepath.Join(dir, name)
}

// Read only the local file selected by the listener. Both bytes and pixel
// bounds are checked before image decoding. A remote URL is not an input.
func readWallpaperImage(path string) ([]byte, image.Image, error) {
	if !filepath.IsAbs(path) || strings.HasPrefix(path, `\\`) || strings.HasPrefix(path, "//") {
		return nil, nil, errWallpaperImage
	}
	valid := func(info os.FileInfo, err error) bool {
		return err == nil && info.Mode().IsRegular() && info.Size() > 0 && info.Size() <= wallpaperMaxBytes
	}
	if !valid(os.Stat(path)) {
		return nil, nil, errWallpaperImage
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()
	if !valid(f.Stat()) {
		return nil, nil, errWallpaperImage
	}
	b, err := io.ReadAll(io.LimitReader(f, wallpaperMaxBytes+1))
	if err != nil {
		return nil, nil, err
	}
	img, err := decodeWallpaperImage(b)
	if err != nil {
		return nil, nil, err
	}
	return b, img, nil
}

func stageWallpaperPicture(dir, path string) (string, error) {
	b, _, err := readWallpaperImage(path)
	if err != nil {
		return "", err
	}
	key := sha256.Sum256(b)
	name := hex.EncodeToString(key[:]) + ".image"
	dst := wallpaperPicturePath(dir, name)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	f, err := os.CreateTemp(dir, "picture-*.tmp")
	if err != nil {
		return "", err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(b)
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return "", err
	}
	if err := os.Rename(f.Name(), dst); err != nil {
		return "", err
	}
	return name, nil
}

func (a *app) wallpaperSource(tr *music.Track) wallpaperSource {
	if a.settings.MusicWallpaperCustom {
		if dir, err := wallpaperPictureDir(); err == nil {
			return wallpaperSource{local: wallpaperPicturePath(dir, a.settings.MusicWallpaperImage)}
		}
		return wallpaperSource{}
	}
	if tr == nil {
		return wallpaperSource{}
	}
	return wallpaperSource{album: tr.Album.ImageURL}
}

type wallpaperTargets struct{ current, next wallpaperSource }

func (a *app) wallpaperTargets(tr *music.Track) wallpaperTargets {
	t := wallpaperTargets{current: a.wallpaperSource(tr)}
	if tr == nil || a.settings.MusicWallpaperCustom || a.lowOverhead() {
		return t
	}
	if next, ok := a.pl.UpcomingTrack(); ok && !next.Unavailable {
		t.next = a.wallpaperSource(&next)
	}
	return t
}

// Selecting Custom without a valid saved image opens the picker. Cancel or
// a decode failure leaves both choices and the active lease as they were.
func (a *app) selectWallpaperPicture(custom, replace bool) {
	if a.quitting || a.wallpaperPicking {
		return
	}
	if !custom {
		a.commitWallpaperPicture(false, a.settings.MusicWallpaperImage)
		return
	}
	a.wallpaperPicking = true
	bump(a.settingsRev)
	name := a.settings.MusicWallpaperImage
	parent := a.win
	go func() {
		dir, err := wallpaperPictureDir()
		var candidate string
		if err == nil && !replace {
			if _, _, validation := readWallpaperImage(wallpaperPicturePath(dir, name)); validation == nil {
				candidate = name
			}
		}
		if err == nil && candidate == "" {
			var selected string
			selected, err = chooseWallpaperFile(parent)
			if err == nil && selected != "" {
				candidate, err = stageWallpaperPicture(dir, selected)
			}
		}
		a.post(func() {
			a.wallpaperPicking = false
			defer bump(a.settingsRev)
			if a.quitting {
				return
			}
			if err != nil {
				a.toast.Set(T("Choose a readable PNG, JPEG, WebP, or GIF image within 48 MiB."))
				return
			}
			if candidate == "" {
				return
			}
			if a.commitWallpaperPicture(true, candidate) {
				if old := wallpaperPicturePath(dir, name); old != "" && name != candidate {
					_ = os.Remove(old)
				}
			} else if candidate != name {
				_ = os.Remove(wallpaperPicturePath(dir, candidate))
			}
		})
	}()
}

func (a *app) commitWallpaperPicture(custom bool, name string) bool {
	oldMode, oldName := a.settings.MusicWallpaperCustom, a.settings.MusicWallpaperImage
	if oldMode == custom && oldName == name {
		return true
	}
	a.settings.MusicWallpaperCustom, a.settings.MusicWallpaperImage = custom, name
	if err := a.settings.save(); err != nil {
		a.settings.MusicWallpaperCustom, a.settings.MusicWallpaperImage = oldMode, oldName
		a.toast.Set(T("Could not save the wallpaper preference."))
		bump(a.settingsRev)
		return false
	}
	bump(a.settingsRev)
	return true
}
