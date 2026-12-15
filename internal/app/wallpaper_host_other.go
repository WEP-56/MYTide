//go:build !windows

package app

import (
	"errors"
	"github.com/egoist/mygo"
)

type desktopWallpaperHost struct{}

func recoverDesktopWallpaper() error                         { return nil }
func recoverDesktopWallpaperOnReady(done func(error)) func() { done(nil); return func() {} }
func (*desktopWallpaperHost) Start(*mygo.Window, func(error)) error {
	return errors.New("Windows desktop required")
}
func (*desktopWallpaperHost) Stop() error                                                { return nil }
func (*desktopWallpaperHost) ReducedMotion() bool                                        { return false }
func (*desktopWallpaperHost) SetSources(wallpaperTargets)                                {}
func (*desktopWallpaperHost) SetBounds(float32, float32, float32, float32, float32)      {}
func (*desktopWallpaperHost) SetQueueBounds(float32, float32, float32, float32, float32) {}
