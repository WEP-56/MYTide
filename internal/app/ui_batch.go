package app

import (
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"mygo-music/internal/music"
)

// Selection belongs to one list snapshot. Indices distinguish repeated entries.
type songSelection struct {
	active *ui.Signal[bool]
	count  *ui.Signal[int]
	picked map[int]bool
}

func newSongSelection() *songSelection {
	return &songSelection{ui.NewSignal(false), ui.NewSignal(0), make(map[int]bool)}
}

func (s *songSelection) close() {
	clear(s.picked)
	s.count.Set(0)
	s.active.Set(false)
}

func (s *songSelection) toggle(i int) {
	if s.picked[i] {
		delete(s.picked, i)
	} else {
		s.picked[i] = true
	}
	s.count.Set(len(s.picked))
}

func (a *app) selectSong(s *songSelection, i int, tr *music.Track, normal func()) {
	ui.Show(s.active, func() {
		p := a.pal
		selected := func() bool { s.count.Get(); return s.picked[i] }
		row := ui.ButtonBase().Label(tr.Name).Style(sty.Height(54), sty.Padding(0, 12, 0, 12), sty.Align(sty.Center), sty.Gap(12), sty.Radius(10), sty.Background(func() sty.Color {
			if selected() {
				return p.accent.Alpha(.12)
			}
			return sty.Transparent
		}), sty.Hover(sty.Background(p.hover)))
		row.Children(func() {
			ui.Box().Style(sty.Width(21), sty.Height(21), sty.Radius(11), sty.BorderWidth(1), sty.BorderColor(p.muted), sty.Align(sty.Center), sty.Justify(sty.Center)).Children(func() {
				ui.Show(selected, func() { ui.Icon(iconCheck).Style(sty.Width(15), sty.Height(15), sty.TextColor(p.accent)) })
			})
			ui.Column().Style(sty.Grow(1), sty.MinWidth(0), sty.Gap(3)).Children(func() {
				ui.Text(tr.Name).Style(sty.FontSize(14), sty.SingleLine(true), sty.TextColor(p.text))
				ui.Text(tr.ArtistNames()).Style(sty.FontSize(12), sty.SingleLine(true), sty.TextColor(p.muted))
			})
		})
		row.OnClick(func() { s.toggle(i) })
	}, normal)
}

func (a *app) batchButton(label string, primary bool) ui.Element {
	bg, fg := a.pal.card2, a.pal.text
	if primary {
		bg, fg = a.pal.accent, a.pal.onAccent
	}
	return pillButton(nil, label, bg, fg).Label(label).Style(sty.Padding(0, 10, 0, 10), sty.Height(40))
}

func (a *app) queueSongs(tracks []music.Track, next bool) {
	var n int
	message := "%d added to queue"
	if next {
		n = a.pl.PlayNextBatch(tracks)
		message = "%d queued next"
	} else {
		n = a.pl.EnqueueBatch(tracks)
	}
	if n == 0 {
		a.toast.Set(T("No new playable songs"))
		return
	}
	a.toast.Set(Tf(message, n))
}

// The action bar stays outside the virtual list while scrolling.
func (a *app) selectionBar(s *songSelection, eligible func() []int, apply func(bool), remove bool) {
	ui.Show(s.active, func() {
		indices := eligible()
		ui.Column().Style(sty.NoShrink(true), sty.Padding(6, 10, 6, 10), sty.Gap(4)).Children(func() {
			ui.Row().Style(sty.Gap(6), sty.Align(sty.Center)).Children(func() {
				ui.Text(func() string { return Tf("%d selected", s.count.Get()) }).Style(sty.Grow(1), sty.MinWidth(0), sty.SingleLine(true), sty.FontSize(13), sty.TextColor(a.pal.text))
				ui.Dynamic(func() {
					all := s.count.Get() == len(indices)
					label := T("Select All")
					if all {
						label = T("Deselect all")
					}
					a.batchButton(label, false).OnClick(func() {
						clear(s.picked)
						if !all {
							for _, i := range indices {
								s.picked[i] = true
							}
						}
						s.count.Set(len(s.picked))
					})
				})
				a.batchButton(T("Cancel"), false).OnClick(s.close)
			})
			ui.Row().Style(sty.Gap(6)).Children(func() {
				disabled := func() bool { return s.count.Get() == 0 }
				if remove {
					a.batchButton(T("Remove selected"), true).Disabled(disabled).OnClick(func() { apply(false) })
				} else {
					a.batchButton(T("Play Next"), false).Disabled(disabled).OnClick(func() { apply(true) })
					a.batchButton(T("Queue selected"), true).Disabled(disabled).OnClick(func() { apply(false) })
				}
			})
		})
	})
}

func (a *app) trackSelection(s *songSelection, tracks []music.Track) {
	eligible := func() []int {
		indices := make([]int, 0, len(tracks))
		for i := range tracks {
			if !tracks[i].Unavailable {
				indices = append(indices, i)
			}
		}
		return indices
	}
	a.selectionBar(s, eligible, func(next bool) {
		chosen := make([]music.Track, 0, len(s.picked))
		for i := range tracks {
			if s.picked[i] {
				chosen = append(chosen, tracks[i])
			}
		}
		s.close()
		a.queueSongs(chosen, next)
	}, false)
}

func (a *app) trackActions(s *songSelection, tracks []music.Track) {
	if len(tracks) == 0 {
		return
	}
	page := a.route.Peek().page
	ui.Show(func() bool { return !s.active.Get() }, func() {
		ui.Row().Style(sty.Gap(6), sty.Padding(0, 4, 8, 4), sty.Wrap(true)).Children(func() {
			a.batchButton(T("Select songs"), false).OnClick(func() { s.active.Set(true) })
			if page == pagePlaylist || page == pageAlbum {
				a.batchButton(T("Play all next"), false).OnClick(func() { a.queueSongs(tracks, true) })
				a.batchButton(T("Queue all"), false).OnClick(func() { a.queueSongs(tracks, false) })
			}
		})
	})
}

func (a *app) queueSelection(s *songSelection) {
	ui.Watch(a.ps.queueRev.Get, func(int, int) { s.close() })
	ui.Watch(a.queueTab.Get, func(int, int) { s.close() })
	ui.Dynamic(func() {
		rev := a.ps.queueRev.Get()
		order, at := a.pl.PlayOrder()
		if a.queueTab.Get() != 0 || at < 0 || at+1 >= len(order) {
			return
		}
		eligible := func() []int {
			indices := make([]int, 0, len(order)-at-1)
			for i := at + 1; i < len(order); i++ {
				indices = append(indices, i)
			}
			return indices
		}
		a.selectionBar(s, eligible, func(bool) {
			if a.ps.queueRev.Peek() != rev {
				return
			}
			positions := make([]int, 0, len(s.picked))
			for i := range s.picked {
				positions = append(positions, i)
			}
			s.close()
			n := a.pl.RemoveOrders(positions)
			a.toast.Set(Tf("%d removed from queue", n))
		}, true)
		ui.Show(func() bool { return !s.active.Get() }, func() {
			ui.Row().Style(sty.Padding(0, 16, 6, 16)).Children(func() {
				a.batchButton(T("Remove selected"), false).OnClick(func() { s.active.Set(true) })
			})
		})
	})
}
