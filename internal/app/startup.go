package app

import (
	"log"
	"runtime"

	"github.com/egoist/mygo"
)

// Windows owns this preference, so Task Manager changes remain authoritative.
// Cache it outside UI rendering; MyGo's system calls require the app thread.
type startupControl struct {
	enabled bool
	read    func() bool
	write   func(bool) error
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
	a.startup.enabled = a.startup.read()
	if a.win != nil {
		a.win.Invalidate()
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
