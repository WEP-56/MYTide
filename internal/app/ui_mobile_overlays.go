//go:build android || mytide_mobile

package app

import (
	"github.com/egoist/mygo/ui"
	"time"
)

func (a *app) mobileOverlayProgress(c *ui.Context, s *mobileOverlayMotion, open bool) float32 {
	if s.open != open {
		s.from = s.progress
		s.at = c.Now()
		s.open = open
	}
	target := b2f(open)
	if a.lowOverhead() || c.Preferences().ReduceMotion {
		s.progress = target
		return target
	}
	t := clamp01(float32(c.Now().Sub(s.at)) / float32(400*time.Millisecond))
	s.progress = lerp(s.from, target, easeOutCubic(t))
	if t < 1 {
		c.AnimationFrame()
	}
	return s.progress
}

// One app-styled sheet; its content stays present through dismissal. The
// header owns pull-to-close while the body keeps normal list scrolling.
func (a *app) mobileSheet(c *ui.Context, height float32, content func()) {
	m := &a.mobile
	s := &m.sheetMotion
	progress := a.mobileOverlayProgress(c, s, m.sheetOpen)
	if !m.sheetOpen && progress <= 0 {
		return
	}
	_, h := c.Size()
	_, _, bottom, _ := c.SafeArea()
	height = min(h*.86, height*h)
	ui.Overlay(c, func() {
		back := ui.Box(c.Key("mytide-sheet-scrim")).Absolute().Top(0).Bottom(0).Left(0).Right(0).Modal().Background(ui.RGBA(0, 0, 0, .52*progress))
		if back.Clicked() || back.OverlayShortcut(0, ui.KeyEscape) {
			m.sheetOpen = false
		}
		back.Children(func() {
			panel := ui.Column(c.Key("mytide-sheet")).Absolute().Bottom(0).Left(0).Right(0).Height(height).Radius(28, 28, 0, 0).Clip().Background(a.pal.bg).TextColor(a.pal.text).Shadow(0, -12, 44, 0, ui.RGBA(0, 0, 0, .28))
			panel.Clicked()
			pull := panel.AnimateTo("pull", s.pull, ui.Animation{Duration: 300 * time.Millisecond})
			panel.Translate(0, height*(1-progress)+pull)
			panel.Children(func() {
				handle := ui.Box(c.Key("sheet-grabber")).Height(24).Shrink(0).Center().Label(T("Close"))

				a.mobileSheetPull(c, handle)
				handle.Children(func() { ui.Box(c).Size(36, 4).Radius(2).Background(a.pal.faint.Alpha(.55)) })
				ui.Column(c.Key(m.sheet)).Grow(1).MinHeight(0).Padding(0, 0, bottom, 0).Children(content)
			})
		})
	})
}

func (a *app) mobileSheetPull(c *ui.Context, handle ui.Element) {
	s := &a.mobile.sheetMotion
	handle.Draggable(nil, ui.DraggableOptions{Axis: ui.Vertical, Bounds: &ui.Rect{}, Rigid: true})
	_, dy, held := handle.Dragged()
	if held {
		s.pull = max(float32(0), s.pull+dy)
		c.AnimationFrame()
	}
	if _, _, ended := handle.DragEnded(); ended {
		if s.pull > 80 {
			a.mobile.sheetOpen = false
		}
		s.pull = 0
		c.AnimationFrame()
	}
	if handle.PressCanceled() {
		s.pull = 0
		c.AnimationFrame()
	}
}
