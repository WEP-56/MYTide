package app

import (
	"github.com/egoist/mygo/ui"
	"time"
)

// positionClock belongs to the mounted surface. Pausing or unmounting cancels
// its timer; hidden auxiliary windows need not keep updating lyric colors.
func (a *app) positionClock(interval time.Duration, active func() bool) *ui.Signal[time.Duration] {
	c := ui.Current()
	pos := ui.NewSignal(a.pl.Position()).OwnedWrite()
	tick := ui.NewSignal(0).OwnedWrite()
	type state struct {
		playing, active bool
		seek, tick      int
	}
	ui.Watch(func() state { return state{a.ps.playing.Get(), active(), a.ps.seekRev.Get(), tick.Get()} }, func(s, _ state) {
		pos.Set(a.pl.Position())
		if !s.playing || !s.active {
			return
		}
		ui.OnCleanup(c.After(interval, func() { bump(tick) }))
	})
	return pos
}
