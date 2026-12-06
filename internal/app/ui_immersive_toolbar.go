package app

import (
	"time"

	"github.com/egoist/mygo/ui"
)

const immersiveIdleDelay = 3 * time.Second

type immersiveIdle struct {
	last   time.Time
	x, y   float32
	inside bool
}

func (a *app) observeImmersiveInput(c *ui.Context, root ui.Element) bool {
	if a.lowOverhead() {
		return true
	}
	s := &a.npIdle
	now := c.Now()
	x, y, inside := root.PointerPosition()
	if s.last.IsZero() || inside && (!s.inside || x != s.x || y != s.y) {
		s.last = now
	}
	s.x, s.y, s.inside = x, y, inside
	root.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputKeyDown, ui.InputPointerDown, ui.InputScroll:
			s.last = c.Now()
		}
	})
	remaining := immersiveIdleDelay - now.Sub(s.last)
	if remaining > 0 {
		c.After(remaining)
	}
	return inside && remaining > 0
}

func (a *app) immersiveToolbar(c *ui.Context, shown bool) {
	bar := ui.Row(c.Key("immersive-toolbar")).Absolute().Top(0).Left(max(16, c.TitleBar().Left+8)).Right(max(16, c.TitleBar().Right+8)).Height(topBar(c)).Gap(4).AlignItems(ui.Center).DragWindow()
	// Input refreshes the idle deadline.
	bar.ObserveInput(func(ui.InputEvent) { a.npIdle.last = c.Now() })
	alpha := bar.AnimateTo("shown", b2f(shown), ui.Animation{Duration: 200 * time.Millisecond})
	if c.Preferences().ReduceMotion {
		alpha = bar.Jump("shown", b2f(shown))
	}
	bar.Opacity(alpha)
	if !shown {
		bar.IgnoreInput(true).AccessHidden(true)
	}
	if !shown && alpha <= 0.001 {
		return
	}
	bar.Children(func() {
		if iconButton(c.Key("close"), iconDown, 22, white.Alpha(0.7), T("Close")).Tooltip(T("Close")).Clicked() {
			a.nowPlaying = false
		}
		a.paneTabs(c)
		if a.effectivePane() == paneStage {
			a.stageStyleButton(c)
		}
		if iconButton(c.Key("queue"), iconQueue, 20, white.Alpha(0.7), T("Playback Queue")).Tooltip(T("Playback Queue")).Clicked() {
			a.queueOpen = !a.queueOpen
		}
		a.fullScreenButton(c, white.Alpha(0.7))
	})
}
