package app

import (
	"github.com/egoist/mygo"
	sty "github.com/egoist/mygo/style"
)

// MyGo owns the actual window bounds and restores them when leaving full screen.
type fullscreenWindow interface {
	IsFullScreen() bool
	SetFullScreen(bool)
}

func (a *app) isFullScreen() bool { return a.screen != nil && a.screen.IsFullScreen() }
func (a *app) setFullScreen(on bool) {
	if !mobileShell && a.screen != nil {
		a.screen.SetFullScreen(on)
		a.redraw()
	}
}
func (a *app) toggleFullScreen() { a.setFullScreen(!a.isFullScreen()) }

var iconFullScreen = strokeIcon(`<path d="M8 3H3v5m13-5h5v5M3 16v5h5m13-5v5h-5"/>`)
var iconLeaveFullScreen = strokeIcon(`<path d="M3 8h5V3m13 5h-5V3M8 21v-5H3m13 5v-5h5"/>`)

func (a *app) fullScreenButton(color sty.Color) {
	icon, label := iconFullScreen, T("Enter full screen")
	if a.isFullScreen() {
		icon, label = iconLeaveFullScreen, T("Leave full screen")
	}
	iconButton(icon, 18, color, label).Tooltip(label + " · Alt+Enter").OnClick(func() {
		a.toggleFullScreen()
	})
}

var keepDisplayAwake = func() func() { return mygo.Power.KeepAwake("MYTide visible player", true) }

func (a *app) syncDisplayAwake(visible bool) {
	if mobileShell || !a.settings.KeepDisplayAwake || !visible || a.quitting {
		a.releaseDisplay()
		return
	}
	if a.displayRelease == nil {
		a.displayRelease = keepDisplayAwake()
	}
}
func (a *app) releaseDisplay() {
	if a.displayRelease != nil {
		a.displayRelease()
		a.displayRelease = nil
	}
}
