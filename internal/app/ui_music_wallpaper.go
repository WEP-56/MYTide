package app

import (
	"github.com/egoist/mygo"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mygo-music/internal/music"
)

// A fixed, transparent window anchored to the work area's bottom right. Only
// the drawn controls receive input. There is no mouse polling, timer to close,
// always-on-top window, or second player/session.
const (
	wallpaperWidth  = 408
	wallpaperHeight = 238
)

type wallpaperMode int

const (
	wallpaperCompact wallpaperMode = iota
	wallpaperCover
	wallpaperQueue
)

type musicWallpaper struct {
	a       *app
	win     *mygo.Window
	host    desktopWallpaperHost
	started bool
	mode    *ui.Signal[wallpaperMode]
	layout  wallpaperLayout
}

func newWallpaperPanel(a *app) *musicWallpaper {
	return &musicWallpaper{a: a, mode: ui.NewSignal(wallpaperCompact)}
}

type wallpaperLayout struct {
	player, queue      ui.Rect
	cover, title, play ui.Rect
	expanded, revealed float32
}

// Move one shared cover, title and play button instead of crossfading three
// copies. The cover rises before it grows, clearing the text as it passes.
// The queue has its own spring: it cannot displace controls under the pointer.
func wallpaperGeometry(open, reveal float32) wallpaperLayout {
	t := min(1, max(0, open))
	q := min(t, max(0, reveal))
	rise := t * (2 - t)
	cover := ui.Rect{X: 208 + 20*t, Y: 185 - 171*rise, W: 34 + 122*t*t, H: 34 + 76*t}
	title := ui.Rect{X: 252 - 24*t, Y: 182 - 56*t, W: 96 + 60*t, H: 40}
	play := ui.Rect{X: 348 - 60*t, Y: 184 + 4*t, W: 36, H: 36}
	// The beginning of the expansion retains the entire compact click target.
	left, top := cover.X, min(180, cover.Y)
	frame := wallpaperLayout{
		player: ui.Rect{X: left, Y: top, W: 384 - left, H: 224 - top},
		cover:  cover, title: title, play: play,
		expanded: t, revealed: q,
	}
	if q > 0 {
		frame.queue = ui.Rect{X: 200 - 188*q, Y: 68, W: 188 * q, H: 156}
	}
	return frame
}

func (n *musicWallpaper) setRegions(r wallpaperLayout) {
	n.layout = r
	if n.win != nil {
		q, p := r.queue, r.player
		n.host.SetQueueBounds(q.X, q.Y, q.W, q.H, 7)
		n.host.SetBounds(p.X, p.Y, p.W, p.H, 6)
	}
}

func (n *musicWallpaper) coverClick() {
	switch n.mode.Peek() {
	case wallpaperCover:
		n.mode.Set(wallpaperQueue)
	default:
		n.mode.Set(wallpaperCover)
	}
}

func (n *musicWallpaper) titleClick() {
	if n.mode.Peek() == wallpaperCompact {
		n.mode.Set(wallpaperCover)
	} else {
		n.mode.Set(wallpaperCompact)
	}
}

func (n *musicWallpaper) view() {
	a := n.a
	c := ui.Current()
	c.Root().Style(sty.Background(sty.Transparent))
	motion := ui.Animation{Spring: ui.SpringOptions{Mass: 1, Stiffness: 420, Damping: 38}}
	open := ui.NewAnimated(0, motion)
	queue := ui.NewAnimated(0, motion)
	ui.Watch(n.mode.Get, func(mode, _ wallpaperMode) {
		toCover, toQueue := b2f(mode >= wallpaperCover), b2f(mode == wallpaperQueue)
		if a.lowOverhead() || (n.started && n.host.ReducedMotion()) {
			open.Jump(toCover)
			queue.Jump(toQueue)
			return
		}
		open.Set(toCover)
		queue.Set(toQueue)
	})
	layout := ui.NewMemo(func() wallpaperLayout {
		r := wallpaperGeometry(open.Get(), queue.Get())
		if r.revealed > 0 {
			// Do not reserve three invisible rows over files on the desktop
			// when there are only one or two songs left.
			a.ps.queueRev.Get()
			order, at := a.pl.PlayOrder()
			r.queue.H = 30 + 42*float32(min(3, max(1, len(order)-at-1)))
			r.queue.Y = 224 - r.queue.H
		}
		return r
	})
	ui.Watch(layout.Get, func(r, _ wallpaperLayout) { n.setRegions(r) })
	art := ui.NewMemo(func() *artwork {
		tr := a.ps.track.Get()
		if tr == nil || tr.Album.ImageURL == "" {
			return nil
		}
		return a.art.watch(sized(tr.Album.ImageURL, 600), false)
	})
	ui.Watch(func() wallpaperTargets {
		a.settingsRev.Get()
		a.ps.queueRev.Get()
		a.ps.repeat.Get()
		return a.wallpaperTargets(a.ps.track.Get())
	}, func(targets, _ wallpaperTargets) {
		if n.started {
			n.host.SetSources(targets)
		}
	})
	ui.Watch(a.ps.track.Get, func(tr, _ *music.Track) {
		if tr == nil {
			n.mode.Set(wallpaperCompact)
		}
	})
	ui.Shortcut(0, ui.KeyEscape, func() {
		if mode := n.mode.Peek(); mode > wallpaperCompact {
			n.mode.Set(mode - 1)
		}
	})
	ui.Dynamic(func() {
		a.settingsRev.Get()
		tr := a.ps.track.Get()
		if tr == nil {
			ui.ButtonBase().Key("wallpaper-idle").Label(T("Open")).Style(
				sty.Position(sty.Absolute), sty.Left(208), sty.Top(180), sty.Width(176), sty.Height(44),
				sty.Align(sty.Center), sty.Gap(10), sty.Cursor(sty.CursorPointer),
			).OnClick(a.showMain).Children(func() {
				ui.Icon(iconNote).Style(sty.Width(34), sty.Height(24), sty.TextColor(white.Alpha(.8)))
				wallpaperText("MYTide", T("Not Playing"), 13)
			})
			return
		}
		n.controls(tr, layout, art)
	})
}

// A narrow text halo keeps controls legible on bright photos without altering
// a single wallpaper pixel or putting the idle player in a card.
var wallpaperTextHalo = ui.TextShadow(0, 1, 2.5, sty.RGBA(0, 0, 0, .9))

func wallpaperText(title, artist string, size float32) {
	ui.Column().Style(sty.Grow(1), sty.MinWidth(0), sty.Gap(2)).Children(func() {
		ui.Text(title).Style(sty.SingleLine(true), sty.FontSize(size), sty.FontWeight(500), sty.TextColor(white.Alpha(.96)), wallpaperTextHalo)
		ui.Text(artist).Style(sty.SingleLine(true), sty.FontSize(size-1.5), sty.TextColor(white.Alpha(.76)), wallpaperTextHalo)
	})
}

func (n *musicWallpaper) controls(tr *music.Track, layout *ui.Memo[wallpaperLayout], art *ui.Memo[*artwork]) {
	a := n.a
	pl := a.pl
	position := func(get func(wallpaperLayout) ui.Rect) sty.Attr {
		return sty.Of(sty.Position(sty.Absolute),
			sty.Left(func() float32 { return get(layout.Get()).X }),
			sty.Top(func() float32 { return get(layout.Get()).Y }),
			sty.Width(func() float32 { return get(layout.Get()).W }),
			sty.Height(func() float32 { return get(layout.Get()).H }))
	}
	// The single gradient uses the GPU mask path. No per-frame cover decode.
	cover := ui.ButtonBase().Key("wallpaper-cover").Style(position(func(r wallpaperLayout) ui.Rect { return r.cover }),
		sty.Cursor(sty.CursorPointer), sty.Overflow(sty.Clip), sty.Radius(7),
		sty.Pressed(sty.Scale(.98)), roundBtnTransition).Label(func() string {
		switch n.mode.Get() {
		case wallpaperCompact:
			return T("Expand wallpaper player")
		case wallpaperQueue:
			return T("Close Queue")
		default:
			return T("Playback Queue")
		}
	}).OnClick(n.coverClick)
	over := ui.NewSignal(false)
	cover.OnHover(over.Set)
	cover.Children(func() {
		box := ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill))
		ui.Watch(func() float32 { return layout.Get().expanded }, func(fade, _ float32) {
			if fade == 0 {
				box.Mask()
				return
			}
			box.Mask(ui.Mask{Image: ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
				{At: 0, Color: white}, {At: .62, Color: white}, {At: .78, Color: white.Alpha(1 - .22*fade)},
				{At: .91, Color: white.Alpha(1 - .8*fade)}, {At: 1, Color: white.Alpha(1 - fade)},
			}}})
		})
		box.Children(func() {
			ui.Show(func() bool { return bitmap(art.Get()) != nil }, func() {
				ui.Image(func() ui.ImageSource { return bitmap(art.Get()) }).Fit(ui.Cover).Style(sty.Width(sty.Fill), sty.Height(sty.Fill))
			}, func() {
				pal := artPalFor(tr.Album.ID + tr.Album.Name + tr.Name + tr.ID)
				ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Draw(func(p *ui.Painter, r ui.Rect) { drawCoverArt(p, r, pal.kind, pal, 7) })
			})
		})
		ui.Show(func() bool { return over.Get() && layout.Get().expanded > .9 }, func() {
			ui.Box().IgnoreInput(true).Style(sty.Position(sty.Absolute), sty.Right(6), sty.Top(6), sty.Width(25), sty.Height(25), sty.Radius(13),
				sty.Background(sty.RGBA(4, 12, 20, .55)), sty.Align(sty.Center), sty.Justify(sty.Center)).Children(func() {
				ui.Icon(func() *ui.SVG {
					if n.mode.Get() == wallpaperQueue {
						return iconX
					}
					return iconQueue
				}).Style(sty.Width(15), sty.Height(15), sty.TextColor(white))
			})
		})
	})
	title := ui.ButtonBase().Key("wallpaper-track").Style(
		position(func(r wallpaperLayout) ui.Rect { return r.title }), sty.Align(sty.Center), sty.Cursor(sty.CursorPointer)).Label(func() string {
		if n.mode.Get() == wallpaperCompact {
			return tr.Name
		}
		return T("Collapse wallpaper player")
	}).OnClick(n.titleClick)
	titleOver := ui.NewSignal(false)
	title.OnHover(titleOver.Set).Children(func() {
		wallpaperText(tr.Name, tr.ArtistNames(), 13.5)
		ui.Show(func() bool { return titleOver.Get() && layout.Get().expanded > .9 }, func() {
			ui.Icon(iconDown).IgnoreInput(true).Style(sty.Width(16), sty.Height(16), sty.TextColor(white.Alpha(.76)))
		})
	})

	ui.Show(func() bool { return layout.Get().expanded > .57 }, func() {
		a.watchPlaybackClock()
		t := func() float32 { return min(1, (layout.Get().expanded-.57)/.43) }
		controls := ui.Box().Key("wallpaper-transport").Style(sty.Position(sty.Absolute), sty.Left(228), sty.Top(168), sty.Width(156), sty.Height(56),
			ui.LiveOpacity(t), ui.LivePose(func() sty.Transform { return sty.Transform{Y: (1 - t()) * 6} }))
		controls.IgnoreInput(func() bool { return layout.Get().expanded < .9 }).Children(func() {
			a.scrubberTrack(&scrubState{}, white.Alpha(.21), sty.Hex("#8DD9E8"), 20, false, 3).Style(sty.Width(sty.Fill))
			ui.Row().Style(sty.Height(36), sty.Align(sty.Center), sty.Justify(sty.SpaceBetween), sty.Padding(0, 7)).Children(func() {
				iconButton(iconPrev, 15, white.Alpha(.82), T("Previous")).Key("wallpaper-prev").OnClick(pl.Prev)
				iconButton(iconNext, 15, white.Alpha(.82), T("Next")).Key("wallpaper-next").OnClick(pl.Next)
			})
		})
	})
	playButton(a.ps.playing.Get, 21, white.Alpha(.91)).Key("wallpaper-play").Style(
		position(func(r wallpaperLayout) ui.Rect { return r.play })).OnClick(pl.TogglePlay)
	ui.Show(func() bool { return layout.Get().revealed > 0 }, func() {
		n.queue(layout)
	})
}

// Three rows fit at rest; virtualize the rest in the same footprint. Rebuild
// on actual play-order changes, not on playback ticks or animation frames.
func (n *musicWallpaper) queue(layout *ui.Memo[wallpaperLayout]) {
	a := n.a
	ui.Box().Style(sty.Position(sty.Absolute), sty.Left(12), sty.Top(func() float32 { return layout.Get().queue.Y }), sty.Width(188), sty.Height(func() float32 { return layout.Get().queue.H }), sty.Overflow(sty.Clip)).
		IgnoreInput(func() bool { return layout.Get().revealed < .9 }).Children(func() {
		ui.Column().Key("wallpaper-queue").Style(sty.Position(sty.Absolute), sty.Left(func() float32 { return layout.Get().queue.X - 12 }),
			sty.Top(0), sty.Width(188), sty.Height(sty.Fill), ui.LiveOpacity(func() float32 { return layout.Get().revealed })).Children(func() {
			ui.Row().Style(sty.Height(30), sty.Align(sty.Center), sty.Justify(sty.SpaceBetween), sty.Padding(0, 0, 0, 4)).Children(func() {
				ui.Text(T("Up Next")).Style(sty.FontSize(13), sty.FontWeight(500), sty.TextColor(white.Alpha(.88)), wallpaperTextHalo)
				iconButton(iconX, 13, white.Alpha(.68), T("Close Queue")).Key("wallpaper-close-queue").OnClick(func() { n.mode.Set(wallpaperCover) })
			})
			ui.Dynamic(func() {
				a.ps.queueRev.Get()
				order, at := a.pl.PlayOrder()
				tracks := a.pl.Queue()
				next := order[min(len(order), max(0, at+1)):]
				if len(next) == 0 {
					ui.Text(T("No upcoming songs")).Style(sty.Padding(8, 4), sty.FontSize(12), sty.TextColor(white.Alpha(.68)), wallpaperTextHalo)
					return
				}
				ui.List(next, func(index int) int { return index }, func(index int, _ ui.ListRow) {
					if index < 0 || index >= len(tracks) {
						return
					}
					tr := &tracks[index]
					row := ui.ButtonBase().Key(index).Label(tr.Name).Disabled(tr.Unavailable).Style(
						sty.Height(42), sty.Padding(0, 4), sty.Gap(10), sty.Align(sty.Center), sty.Radius(8),
						sty.Hover(sty.Background(white.Alpha(.1))), sty.Pressed(sty.Background(white.Alpha(.15))), hoverColor100)
					if tr.Unavailable {
						row.Style(ui.LiveOpacity(.5))
					}
					row.Children(func() {
						a.coverSeeded(tr.Album.ImageURL, tr.Album.ID+tr.Album.Name+tr.Name+tr.ID, 96, 32, 5)
						wallpaperText(tr.Name, tr.ArtistNames(), 12.5)
					})
					row.OnClick(func() {
						q := a.pl.Queue()
						if index < len(q) && sameTrack(&q[index], tr) && !q[index].Unavailable {
							a.pl.Jump(index)
						}
					})
				}).RowHeight(42).Key("wallpaper-upcoming").Style(sty.Grow(1), sty.MinHeight(0))
			})
		})
	})
}
