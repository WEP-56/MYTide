package app

import (
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"time"
	"unicode/utf8"

	"mygo-music/internal/lyrics"
	"mygo-music/internal/music"
)

// Through the quiet parts of a song, its intro, an interlude or its outro,
// the lyrics dim, and one of its top comments rises in where they were, down
// the lyrics pane or in the middle of the stage, with who wrote it and how
// many liked it, giving way as the singing comes back. A long quiet shows a
// few, one after another; a song without lyrics shows them all along. A click
// on one opens the comments. The listener turns them on (settings.HotComments)
// for a source with comments.

const (
	quietLeast = 8 * time.Second         // the shortest quiet a comment shows in
	quietLead  = 1200 * time.Millisecond // into the quiet before it shows
	quietTail  = 1000 * time.Millisecond // before the singing, it is gone
	quietSlot  = 10 * time.Second        // about how long each shows in a long quiet
	quietRunes = 140                     // the longest comment shown
)

// quietState is the quiet parts of the song Now Playing shows, and the
// comment shown in one, kept as it fades away.
type quietState struct {
	track  string
	lines  int // how many lines they were found among
	quiets []lyrics.Quiet
	cm     *music.Comment
}

// quietComment returns the hot comment to show at pos, nil for none, and
// how long until that changes, 0 for never.
func (a *app) quietComment(tr *music.Track, lines []lyrics.Line, loaded bool, pos time.Duration) (*music.Comment, time.Duration) {
	if !a.settings.HotComments || a.lowOverhead() {
		return nil, 0
	}
	qs := &a.quiet
	if qs.track != tr.ID || qs.lines != len(lines) || qs.quiets == nil {
		qs.track, qs.lines = tr.ID, len(lines)
		qs.quiets = lyrics.Quiets(lines, tr.Length(), quietLeast)
		if len(lines) == 0 && loaded && tr.Length() >= quietLeast {
			qs.quiets = []lyrics.Quiet{{From: 0, To: tr.Length()}}
		}
		if qs.quiets == nil {
			qs.quiets = []lyrics.Quiet{}
		}
	}
	var hot []*music.Comment
	if cs := &a.comments; cs.track == tr.Source+"\x00"+tr.ID {
		for _, cm := range cs.topComments() {
			if n := utf8.RuneCountInString(cm.Text); n > 0 && n <= quietRunes {
				hot = append(hot, cm)
			}
		}
	}
	if len(hot) == 0 {
		return nil, 0
	}
	shown := 0 // the comments the quiets before showed
	for _, q := range qs.quiets {
		from, to := q.From+quietLead, q.To-quietTail
		if pos < from {
			return nil, from - pos
		}
		// As many as fit about a slot each, sharing the quiet evenly.
		slots := max(1, int((to-from+quietSlot/2)/quietSlot))
		each := (to - from) / time.Duration(slots)
		if pos < to {
			slot := min(int((pos-from)/each), slots-1)
			next := to
			if slot+1 < slots {
				next = from + time.Duration(slot+1)*each
			}
			return hot[(shown+slot)%len(hot)], next - pos
		}
		shown += slots
	}
	return nil, 0
}

// quietView is the reactive state of a hot comment over the lyrics or stage.
type quietView struct {
	dim   *ui.Animated
	quiet *ui.Signal[bool]
	cm    *ui.Signal[*music.Comment]
}

// quietShown tracks how far a hot comment has come in over the lyrics,
// from 0 to 1, keeping it to show as it goes, and whether one shows now.
func (a *app) quietShown(tr *music.Track, linesFn func() ([]lyrics.Line, bool)) quietView {
	c := ui.Current()
	pl := a.pl
	quiet := ui.NewSignal(false).OwnedWrite()
	cmSig := ui.NewSignal[*music.Comment](nil).OwnedWrite()
	tick := ui.NewSignal(0).OwnedWrite()

	type snap struct {
		cm      *music.Comment
		next    time.Duration
		playing bool
	}
	ui.Watch(func() snap {
		lines, loaded := linesFn()
		if a.comments.rev != nil {
			a.comments.rev.Get()
		}
		a.settingsRev.Get()
		playing := a.ps.playing.Get()
		a.ps.seekRev.Get()
		tick.Get()
		cm, next := a.quietComment(tr, lines, loaded, pl.Position())
		return snap{cm: cm, next: next, playing: playing}
	}, func(st, _ snap) {
		quiet.Set(st.cm != nil)
		if st.cm != nil {
			a.quiet.cm = st.cm
			cmSig.Set(st.cm)
		}
		if st.playing && st.next > 0 {
			cancel := c.After(st.next+20*time.Millisecond, func() {
				tick.Set(tick.Peek() + 1)
			})
			ui.OnCleanup(cancel)
		}
	})

	dim := ui.AnimateTo(func() float32 {
		if quiet.Get() {
			return 1
		}
		return 0
	}, ui.Animation{Duration: 600 * time.Millisecond})

	return quietView{dim: dim, quiet: quiet, cm: cmSig}
}

// quietFaded is how much of the lyrics shows under a hot comment.
const quietFaded = 0.06

// quietUnder fades e, the lyrics, under a hot comment as far in as dim,
// and hides it once the comment is all in.
func quietUnder(e ui.Element, dim *ui.Animated) ui.Element {
	return e.Style(
		sty.Invisible(func() bool { return dim.Get() > 0.98 }),
		ui.LiveOpacity(func() float32 {
			d := dim.Get()
			if d <= 0.01 {
				return 1
			}
			return 1 - (1-quietFaded)*d
		}),
	)
}

// quietCard shows the hot comment kept, top down the pane, as far in as
// dim.
func (a *app) quietCard(q quietView, top func() sty.Length) {
	a.hotCard(q, func() float32 { return 22 }, func(card ui.Element) {
		card.Style(sty.Position(sty.Absolute), sty.Top(top), sty.Left(0), sty.Right(24))
	})
}

// stageQuiet shows the hot comment kept in the middle of the stage, w
// wide, its lines sung at f, as far in as dim.
func (a *app) stageQuiet(q quietView, f, w func() float32) {
	ui.Show(func() bool { return q.dim.Get() > 0.01 && q.cm.Get() != nil }, func() {
		ui.Column().Key("quiet-stage").Style(sty.Position(sty.Absolute), sty.Top(0), sty.Left(0), sty.Right(0), sty.Bottom(0), sty.Align(sty.Center), sty.Justify(sty.Center)).PassThrough(true).Children(func() {
			a.hotCard(q, func() float32 { return min(34, max(24, f()*0.55)) }, func(card ui.Element) {
				card.Style(sty.Width(func() sty.Length { return sty.Length(min(760, w()*0.6)) }))
			})
		})
	})
}

// hotCard shows the hot comment kept, its words at size, as far in as dim;
// place puts it where it goes.
func (a *app) hotCard(q quietView, size func() float32, place func(ui.Element)) {
	ui.Show(func() bool { return q.dim.Get() > 0.01 && q.cm.Get() != nil }, func() {
		// Each comment rises in on its own as it takes the last one's place.
		in := ui.NewAnimated(0, ui.Animation{Spring: ui.SpringOptions{Duration: 700 * time.Millisecond, Bounce: 0.1}})
		ui.Watch(func() string {
			if cm := q.cm.Get(); cm != nil {
				return cm.ID
			}
			return ""
		}, func(id, _ string) {
			if id != "" {
				in.Jump(0)
				in.Set(1)
			}
		})
		card := ui.ButtonBase().Key("quiet").Style(
			sty.Direction(sty.Vertical), sty.Align(sty.Start), sty.Padding(16, 12), sty.Gap(14), sty.Radius(14),
			sty.Hover(sty.Background(white.Alpha(0.06))),
			ui.LiveOpacity(func() float32 { return min(q.dim.Get(), max(0, in.Get())) }),
			ui.LivePose(func() sty.Transform { return sty.Transform{Y: (1 - in.Get()) * 16} }),
		).FocusRing(false).Label(T("View Comments"))
		place(card)
		card.Children(func() {
			ui.Row().Style(sty.Gap(6), sty.Align(sty.Center), sty.TextColor(white.Alpha(0.5))).Children(func() {
				ui.Icon(iconComment).Style(sty.Width(14), sty.Height(14))
				ui.Text(T("Top Comment")).Style(sty.FontSize(12.5), sty.FontWeight(700), sty.LetterSpacing(0.6))
			})
			ui.DynamicOn(func() *music.Comment { return q.cm.Get() }, func(cm *music.Comment) {
				if cm == nil {
					return
				}
				ui.Text(cm.Text).Style(sty.FontSize(size), sty.FontWeight(600), sty.LineHeight(1.5), sty.TextColor(white.Alpha(0.92)), sty.MaxLines(6))
				ui.Row().Style(sty.Gap(8), sty.Align(sty.Center)).Children(func() {
					a.avatar(cm.AvatarURL, 22, white.Alpha(0.1))
					ui.Text(cm.Author).Style(sty.FontSize(13), sty.TextColor(white.Alpha(0.6)), sty.SingleLine(true), sty.Shrink(1), sty.MinWidth(0))
					if cm.Likes > 0 {
						ui.Row().Style(sty.Gap(4), sty.Align(sty.Center), sty.Margin(0, 0, 0, 6), sty.TextColor(white.Alpha(0.45))).Children(func() {
							ui.Icon(iconThumb).Style(sty.Width(13), sty.Height(13))
							ui.Text(count(cm.Likes)).Style(sty.FontSize(12), sty.FontFeatures("tnum"))
						})
					}
				})
			})
		})
		card.OnClick(func() {
			a.npPane.Set(paneComments)
		})
	})
}
