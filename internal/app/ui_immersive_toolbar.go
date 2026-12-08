package app

import (
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"time"
)

const immersiveIdleDelay = 3 * time.Second

type immersiveIdle struct {
	last   time.Time
	x, y   float32
	inside bool
}

func (a *app) observeImmersiveInput(root ui.Element) *ui.Signal[bool] {
	c := ui.Current()
	shown := ui.NewSignal(true)
	var cancel func()
	wake := func() {
		a.npIdle.last = c.Now()
		shown.Set(true)
		if cancel != nil {
			cancel()
		}
		if !a.lowOverhead() {
			cancel = c.After(immersiveIdleDelay, func() { shown.Set(false) })
		}
	}
	root.OnHover(func(in bool) {
		a.npIdle.inside = in
		if in {
			wake()
		} else if !a.lowOverhead() {
			shown.Set(false)
		}
	})
	root.OnPointerMove(func(x, y float32) {
		if a.npIdle.x == x && a.npIdle.y == y {
			return
		}
		a.npIdle.x, a.npIdle.y = x, y
		wake()
	})
	root.ObserveInput(func(ev ui.InputEvent) {
		if ev.Kind == ui.InputKeyDown || ev.Kind == ui.InputPointerDown || ev.Kind == ui.InputText {
			wake()
		}
	})
	root.OnScroll(func(ui.ScrollEvent) bool { wake(); return false })
	ui.Watch(func() bool { a.settingsRev.Get(); return a.lowOverhead() }, func(_, _ bool) { wake() })
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})
	return shown
}

func (a *app) immersiveToolbar(shown *ui.Signal[bool]) {
	c := ui.Current()
	alpha := ui.AnimateTo(func() float32 { return b2f(shown.Get()) }, ui.Animation{Duration: 200 * time.Millisecond})
	bar := ui.Row().Key("immersive-toolbar").Style(sty.Position(sty.Absolute), sty.Top(0),
		sty.Left(func() float32 { return max(16, c.TitleBar().Get().Left+8) }), sty.Right(func() float32 { return max(16, c.TitleBar().Get().Right+8) }),
		sty.Height(topBar), sty.Gap(4), sty.Align(sty.Center), ui.LiveOpacity(alpha)).DragWindow().
		Hidden(func() bool { return !shown.Get() && alpha.Get() <= .001 }).
		IgnoreInput(func() bool { return !shown.Get() }).AccessHidden(func() bool { return !shown.Get() })
	bar.Children(func() {
		iconButton(iconDown, 22, white.Alpha(.7), T("Close")).Tooltip(T("Close")).OnClick(func() { a.nowPlaying.Set(false) })
		ui.Dynamic(func() { a.ps.track.Get(); a.captions.rev.Get(); a.libsRev.Get(); a.settingsRev.Get(); a.paneTabs() })
		ui.Show(func() bool { a.settingsRev.Get(); return a.effectivePane() == paneStage }, func() { a.stageStyleButton() })
		iconButton(iconQueue, 20, white.Alpha(.7), T("Playback Queue")).Tooltip(T("Playback Queue")).OnClick(func() { a.queueOpen.Set(!a.queueOpen.Peek()) })
		a.fullScreenButton(white.Alpha(.7))
	})
}
