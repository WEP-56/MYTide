package app

import (
	"errors"
	"log"
	"runtime"

	"github.com/egoist/mygo"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mygo-music/internal/wallpaper"
)

// Pending crash recovery only belongs to a disabled session. An enabled
// session's host acquires its lease after the Windows desktop is ready; doing
// a separate eager recover first can mistake logon for a permanent failure.
type wallpaperRecovery struct {
	epoch   uint64
	cancel  func()
	pending bool // a prior Windows picture still needs restoration
}

func (a *app) initMusicWallpaper() {
	a.startWallpaperPreference(func() { a.setMusicWallpaper(true) }, recoverDesktopWallpaperOnReady)
}

func (a *app) startWallpaperPreference(enable func(), recoverWhenReady func(func(error)) func()) {
	if a.quitting {
		return
	}
	a.cancelWallpaperRecovery()
	if a.settings.MusicWallpaper {
		enable()
		return
	}
	epoch := a.wallpaperRecovery.epoch
	a.wallpaperRecovery.cancel = recoverWhenReady(func(err error) {
		if a.quitting || a.wallpaperRecovery.epoch != epoch || a.settings.MusicWallpaper || a.wallpaper != nil {
			return
		}
		if err != nil {
			a.wallpaperRecovery.pending = !isExternalWallpaperOverride(err)
			a.showWallpaperProblem(err)
		} else if a.wallpaperRecovery.pending {
			a.wallpaperRecovery.pending = false
			a.wallpaperNote = ""
			bump(a.settingsRev)
		}
	})
}

func (a *app) cancelWallpaperRecovery() {
	a.wallpaperRecovery.epoch++
	if cancel := a.wallpaperRecovery.cancel; cancel != nil {
		a.wallpaperRecovery.cancel = nil
		cancel()
	}
}

func (a *app) musicWallpaperSetting(row settingsRow) {
	desc := T("Temporarily change the primary Windows desktop picture. Turn off or quit to restore it. Click the cover to expand the player and again for the queue; click the title to collapse.")
	if a.wallpaperNote != "" {
		desc += "\n" + a.wallpaperNote
	}
	label := T("Replace wallpaper with MYTide")
	row(label, desc, func() {
		enabled := a.settings.MusicWallpaper
		ui.Column().Style(sty.Align(sty.End), sty.Gap(6)).Children(func() {
			boundSwitch(&enabled).Key("music-wallpaper").Label(label).Disabled(a.wallpaperPicking).OnChange(func() {
				a.setMusicWallpaper(enabled)
			})
			if enabled && a.wallpaper == nil && a.wallpaperNote != "" && !a.wallpaperPicking {
				pillButton(nil, T("Retry"), a.pal.card2, a.pal.text).OnClick(func() { a.setMusicWallpaper(true) })
			} else if !enabled && a.wallpaperRecovery.pending && !a.wallpaperPicking {
				pillButton(nil, T("Retry"), a.pal.card2, a.pal.text).OnClick(func() {
					a.startWallpaperPreference(func() {}, recoverDesktopWallpaperOnReady)
				})
			}
		})
	})
	row(T("Wallpaper image"), T("Use the original album image, or select one picture from this device. The selected picture is copied locally, not uploaded."), func() {
		album, custom := T("Original album cover"), T("Custom wallpaper")
		source := album
		if a.settings.MusicWallpaperCustom {
			source = custom
		}
		ui.Column().Style(sty.Align(sty.End), sty.Gap(6)).Children(func() {
			boundSelect(&source, []string{album, custom}).Key("music-wallpaper-source").Label(T("Wallpaper image")).Disabled(a.wallpaperPicking).OnChange(func() { a.selectWallpaperPicture(source == custom, false) })
			if a.settings.MusicWallpaperCustom && a.settings.MusicWallpaperImage != "" {
				pillButton(iconFolder, T("Change image"), a.pal.card2, a.pal.text).Disabled(a.wallpaperPicking).OnClick(func() { a.selectWallpaperPicture(true, true) })
			}
		})
	})

}

// Change only in response to the local switch or its previously saved opt-in;
// unrelated settings changes must not retry a failed or externally revoked grant.
func (a *app) setMusicWallpaper(on bool) {
	if runtime.GOOS != "windows" || a.quitting || a.wallpaperPicking {
		return
	}
	if on && a.wallpaper == nil && a.settings.MusicWallpaperCustom {
		a.wallpaperPicking = true
		path := a.wallpaperSource(nil).local
		bump(a.settingsRev)
		go func() {
			_, _, err := readWallpaperImage(path)
			a.post(func() {
				a.wallpaperPicking = false
				bump(a.settingsRev)
				if a.quitting {
					return
				}
				if err != nil {
					a.wallpaperFailed(errors.New(T("Select a valid custom wallpaper before enabling it.")))
					return
				}
				a.applyMusicWallpaper(true)
			})
		}()
		return
	}
	a.applyMusicWallpaper(on)
}

func (a *app) applyMusicWallpaper(on bool) {
	a.wallpaperNote = ""
	if on {
		if a.wallpaper != nil {
			return
		}
		a.cancelWallpaperRecovery()
		n := newWallpaperPanel(a)
		a.wallpaper = n
		n.win = mygo.NewWindow(mygo.WindowOptions{
			// MyGo's Panel flag would force this window to be topmost.
			Title: "MYTide Music Wallpaper", Hidden: true,
			DisableFocus: true, DisableMinimize: true, DisableMaximize: true,
			Frameless: true, Transparent: true, DisableShadow: true, DisableResize: true,
			SkipTaskbar: true, Width: wallpaperWidth, Height: wallpaperHeight,
			Content: ui.View(n.view),
		})
		n.win.OnClose(func(e *mygo.CloseEvent) {
			if !a.quitting && a.wallpaper == n {
				e.PreventDefault()
				n.mode.Set(wallpaperCompact)
			}
		})
		n.win.OnClosed(func() {
			if !a.quitting && a.wallpaper == n {
				a.wallpaperFailed(errors.New(T("Windows desktop unavailable.")))
			}
		})
		n.setRegions(wallpaperGeometry(0, 0))
		n.host.SetSources(a.wallpaperTargets(a.ps.track.Peek()))
		if err := n.host.Start(n.win, func(err error) {
			if a.wallpaper == n && !a.quitting {
				a.wallpaperFailed(err)
			}
		}); err != nil {
			a.wallpaperFailed(err)
			return
		}
		n.started = true
		a.wallpaperRecovery.pending = false
		a.rememberWallpaper(true)
	} else {
		a.disableMusicWallpaper(a.stopMusicWallpaper)
	}
}

func (a *app) disableMusicWallpaper(stop func() error) {
	// Commit explicit opt-out even if Windows cannot return the original
	// immediately. Its journal remains for recovery, not a new takeover.
	a.rememberWallpaper(false)
	if err := stop(); err != nil {
		a.wallpaperRecovery.pending = !isExternalWallpaperOverride(err)
		a.showWallpaperProblem(err)
	} else if a.wallpaperRecovery.pending {
		a.wallpaperRecovery.pending = false
		bump(a.settingsRev)
	}
}

func (a *app) rememberWallpaper(on bool) {
	if a.settings.MusicWallpaper != on {
		a.settings.MusicWallpaper = on
		if err := a.settings.save(); err != nil {
			a.wallpaperNote = T("Could not save the wallpaper preference.")
			a.toast.Set(a.wallpaperNote)
		}
	}
	bump(a.settingsRev)
}

// Called by both the switch and shutdown; quitting keeps the saved preference.
func (a *app) stopMusicWallpaper() error {
	n := a.wallpaper
	if n == nil {
		return nil
	}
	a.wallpaper = nil
	n.started = false
	err := n.host.Stop()
	if err != nil {
		log.Printf("music wallpaper: %v", err)
	}
	if n.win != nil && !n.win.IsDestroyed() {
		n.win.Destroy()
	}
	return err
}

func (a *app) showWallpaperProblem(err error) {
	a.wallpaperNote = err.Error()
	a.toast.Set(a.wallpaperNote)
	bump(a.settingsRev)
}

func isExternalWallpaperOverride(err error) bool {
	// During a move the lease anticipates a new primary; that is not the
	// listener replacing their background in Windows Settings.
	return errors.Is(err, wallpaper.ErrChanged) && !errors.Is(err, wallpaper.ErrPrimaryChanged)
}

func (a *app) wallpaperFailed(err error) {
	a.finishWallpaperFailure(err, a.stopMusicWallpaper())
}

func (a *app) finishWallpaperFailure(err, restore error) {
	if err == nil {
		err = errors.New(T("Could not start the Windows wallpaper."))
	}
	transient := errors.Is(err, errWallpaperTransient) && !isExternalWallpaperOverride(err)
	if restore != nil {
		changed := isExternalWallpaperOverride(restore)
		a.wallpaperRecovery.pending = !changed
		err = restore
		// A verified external change wins even when we were stopping
		// because Explorer was still starting. A merely pending restore
		// cannot turn a missing monitor into an opt-out, though.
		transient = transient && !changed
	}
	a.showWallpaperProblem(err)
	if !transient {
		a.rememberWallpaper(false)
	}
}
