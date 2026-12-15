package app

import (
	"log"
	"runtime"
	"time"

	"github.com/egoist/mygo"
)

// Windows owns this preference, so Task Manager changes remain authoritative.
// Cache it outside UI rendering; MyGo's system calls require the app thread.
type startupControl struct {
	enabled    bool
	read       func() bool
	write      func(bool) error
	cancelTray func()
	trayEpoch  uint64
}

func (a *app) initStartup() {
	if runtime.GOOS != "windows" {
		return
	}
	a.startup = startupControl{read: mygo.App.OpenAtLogin, write: mygo.App.SetOpenAtLogin}
	a.refreshStartup()
	mygo.App.OnDidBecomeActive(a.refreshStartup)
}

func (a *app) refreshStartup() {
	if a.startup.read == nil {
		return
	}
	on := a.startup.read()
	if a.startup.enabled != on {
		a.startup.enabled = on
		bump(a.settingsRev)
	}
}

func (a *app) setStartup(enabled bool) {
	if a.startup.write == nil {
		return
	}
	err := a.startup.write(enabled)
	a.refreshStartup()
	if err != nil || a.startup.enabled != enabled {
		if err != nil {
			log.Printf("start at login: %v", err)
		}
		a.toast.Set(T("Couldn't update startup settings. Please try again."))
	}
	a.redraw()
}

// The Run entry can start before Explorer can receive a notification icon.
// Keep login quiet while Explorer catches up; never focus a fallback window.
func (a *app) installStartupTray(atLogin bool) {
	a.applyTray()
	if runtime.GOOS != "windows" {
		return
	}
	if !atLogin {
		if a.tray == nil {
			a.win.Show()
		}
		return
	}
	a.waitForStartupTray(func() bool {
		a.applyTray()
		if a.tray == nil {
			return false
		}
		return confirmStartupTray(startupTaskbarReady, a.tray.Bounds)
	}, func() {
		if a.win != nil && !a.win.IsVisible() {
			a.win.ShowInactive()
		}
	}, func(d time.Duration, f func()) func() {
		t := time.AfterFunc(d, func() { mygo.RunOnMain(f) })
		return func() { t.Stop() }
	})
}

// MyGo creates the Tray before posting its native add. Bounds can nudge that
// same icon to retry a failed add after Explorer is ready, but zero bounds
// are also expected for an icon in the closed overflow flyout. Do not pop a
// window just to make an otherwise functioning, hidden icon visible.
func confirmStartupTray(taskbarReady func() bool, bounds func() mygo.Rectangle) bool {
	if !taskbarReady() {
		return false
	}
	_ = bounds()
	return true
}

var startupTrayDelays = [...]time.Duration{250 * time.Millisecond, 500 * time.Millisecond, time.Second, 2 * time.Second, 3 * time.Second}

func (a *app) waitForStartupTray(install func() bool, revealInactive func(), after func(time.Duration, func()) func()) {
	a.cancelStartupTray()
	epoch := a.startup.trayEpoch
	var step func(int)
	step = func(at int) {
		if a.quitting || epoch != a.startup.trayEpoch {
			return
		}
		a.startup.cancelTray = nil
		if at > 0 && install() {
			return
		}
		if at == len(startupTrayDelays) {
			revealInactive()
			return
		}
		a.startup.cancelTray = after(startupTrayDelays[at], func() { step(at + 1) })
	}
	step(0)
}

func (a *app) cancelStartupTray() {
	a.startup.trayEpoch++
	if cancel := a.startup.cancelTray; cancel != nil {
		a.startup.cancelTray = nil
		cancel()
	}
}
