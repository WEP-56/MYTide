package app

import (
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"slices"
	"strings"
	"time"

	"mygo-music/internal/i18n"
	"mygo-music/internal/music"
)

// commentState is the comments of the song or episode Now Playing shows,
// loaded a page at a time as they scroll, for a source that has them.
type commentState struct {
	track   string // whose comments they are: its source and ID
	lib     *library
	id      string // its ID
	list    []music.Comment
	total   int
	more    bool
	loaded  bool
	loading bool
	err     string
	scroll  *ui.ScrollState
	draft   *ui.Signal[string] // what the listener is writing
	posting bool
	rev     *ui.Signal[int]
}

type commentListItem struct {
	id     string
	footer bool
}

func (cs *commentState) init() {
	if cs.scroll == nil {
		cs.scroll = ui.NewScrollState()
	}
	if cs.draft == nil {
		cs.draft = ui.NewSignal("")
	}
	if cs.rev == nil {
		cs.rev = ui.NewSignal(0)
	}
}

// commentsFor makes the comments those of tr, loading their first page
// once it changed: Now Playing does it as it shows, for the count on the
// pane's tab.
func (a *app) commentsFor(tr *music.Track) *commentState {
	cs := &a.comments
	cs.init()
	if key := tr.Source + "\x00" + tr.ID; cs.track != key {
		rev, draft := cs.rev, ui.NewSignal("")
		*cs = commentState{
			track:  key,
			lib:    a.trackLib(tr),
			id:     tr.ID,
			scroll: ui.NewScrollState(),
			draft:  draft,
			rev:    rev,
		}
		bump(cs.rev)
		if cs.lib.can("comments") {
			a.loadComments()
		}
	}
	return cs
}

// loadComments loads the next page of comments.
func (a *app) loadComments() {
	cs := &a.comments
	if cs.loading || cs.lib == nil {
		return
	}
	lib, track, id, offset := cs.lib, cs.track, cs.id, len(cs.list)
	cs.loading, cs.err = true, ""
	bump(cs.rev)
	go func() {
		page, err := answered(lib.src.Comments(id, offset))
		a.post(func() {
			if cs.track != track {
				return
			}
			cs.loading = false
			if err != nil {
				cs.err = a.problem(lib, err, T("Couldn't load the comments"))
				bump(cs.rev)
				return
			}
			cs.loaded = true
			// New comments shift the pages: those already shown come again.
			seen := make(map[string]bool, len(cs.list))
			for _, cm := range cs.list {
				seen[cm.ID] = true
			}
			for _, cm := range page.Comments {
				if !seen[cm.ID] {
					cs.list = append(cs.list, cm)
				}
			}
			cs.total, cs.more = page.Total, page.More && len(page.Comments) > 0
			if cs.total < len(cs.list) {
				cs.total = len(cs.list)
			}
			bump(cs.rev)
		})
	}()
}

// topComments are the comments most liked, for the quiet parts of a song.
func (cs *commentState) topComments() []*music.Comment {
	var top []*music.Comment
	for i := range cs.list {
		if cs.list[i].Likes > 0 {
			top = append(top, &cs.list[i])
		}
	}
	slices.SortStableFunc(top, func(x, y *music.Comment) int { return y.Likes - x.Likes })
	return top[:min(len(top), 10)]
}

// commentCount is the count the comments' tab shows: the last song's
// while the next one's loads, so that it rolls from one to the other.

// rollState tracks the count last shown on the comments' tab.
type rollState struct {
	n int
}

// rollCount shows the comments tab's count, rolling digits as it changes.

// count formats a count shortly, as people read it in the listener's language.
func count(n int) string { return i18n.Count(n) }

// commentsPane lists the comments of tr, which load on as they scroll into
// view, under a place to write one, if the source takes them.
func (a *app) commentsPane(tr *music.Track) {
	c := ui.Current()
	cs := &a.comments
	cs.init()
	if a.trackLib(tr).can("postComment") {
		a.commentBox(cs)
	}

	mode := ui.NewMemo(func() int {
		cs.rev.Get()
		if len(cs.list) > 0 {
			return 3
		}
		if cs.loading || !cs.loaded && cs.err == "" {
			return 0
		}
		if cs.err != "" {
			return 1
		}
		return 2
	})

	ui.DynamicOn(mode.Get, func(m int) {
		switch m {
		case 0:
			ui.Column().Style(sty.Grow(1), sty.Padding(4, 8, 0, 0), sty.Gap(2)).Children(func() {
				s := npShimmer()
				s.text(13, 1.3).Style(sty.Width(56), sty.Margin(18, 12, 6, 12))
				commentSkeleton(s, 6)
			})
		case 1:
			ui.Column().Style(sty.Grow(1), sty.Align(sty.Center), sty.Justify(sty.Center), sty.Gap(14)).Children(func() {
				ui.Text(func() string { cs.rev.Get(); return cs.err }).Style(sty.FontSize(15), sty.TextColor(white.Alpha(0.5)))
				pillButton(iconComment, T("Retry"), white.Alpha(0.14), white).OnClick(func() {
					a.loadComments()
				})
			})
		case 2:
			ui.Column().Style(sty.Grow(1), sty.Align(sty.Center), sty.Justify(sty.Center), sty.Gap(14)).Children(func() {
				ui.Icon(iconComment).Style(sty.Width(40), sty.Height(40), sty.TextColor(white.Alpha(0.3)))
				ui.Text(T("No comments yet")).Style(sty.FontSize(17), sty.FontWeight(600), sty.TextColor(white.Alpha(0.45)))
			})
		case 3:
			now := c.Now()
			items := ui.NewMemoFunc(func() []commentListItem {
				cs.rev.Get()
				out := make([]commentListItem, len(cs.list)+1)
				for i := range cs.list {
					out[i].id = cs.list[i].ID
				}
				out[len(cs.list)].footer = true
				return out
			}, slices.Equal)
			list := ui.List(items, func(it commentListItem) commentListItem { return it }, func(it commentListItem, _ ui.ListRow) {
				if !it.footer {
					if cm := cs.find(it.id); cm != nil {
						a.commentRow(*cm, now)
					}
					return
				}
				ui.Column().Children(func() {
					ui.Show(func() bool { cs.rev.Get(); return cs.loading }, func() {
						commentSkeleton(npShimmer(), 2)
					})
					foot := ui.Row().Key("foot").Style(sty.Height(56), sty.Align(sty.Center), sty.Justify(sty.Center))
					foot.Children(func() {
						footMode := ui.NewMemo(func() int {
							cs.rev.Get()
							switch {
							case cs.loading:
								return 0
							case cs.err != "":
								return 1
							case !cs.more:
								return 2
							default:
								return 0
							}
						})
						ui.DynamicOn(footMode.Get, func(fm int) {
							switch fm {
							case 1:
								retry := ui.ButtonBase().Key("retry").Style(sty.Padding(6, 14), sty.Radius(999), sty.Background(white.Alpha(0.1))).Label(T("Retry"))
								retry.Children(func() {
									ui.Text(T("Couldn't load. Click to try again.")).Style(sty.FontSize(12.5), sty.TextColor(white.Alpha(0.7)))
								})
								retry.OnClick(func() {
									a.loadComments()
								})
							case 2:
								ui.Text(T("That's all the comments")).Style(sty.FontSize(12), sty.TextColor(white.Alpha(0.35)))
							}
						})
					})
					inView := foot.InView(ui.InViewOptions{Margin: sty.Pad(800, 0, 800, 0)})
					ui.Watch(func() bool {
						cs.rev.Get()
						return inView.Get() && cs.more && !cs.loading && cs.err == ""
					}, func(want, _ bool) {
						if want {
							a.loadComments()
						}
					})
				})
			}).EstimatedRowHeight(96).Overscan(4).
				RowStyle(sty.Of(sty.Width(sty.Fill), sty.Margin(0, 0, 2, 0))).
				Style(sty.Grow(1), sty.MinHeight(0), sty.Padding(4, 8, 48, 0))
			list.Key("comments").TrackScroll(cs.scroll)
		}
	})
}

// commentBox is where the listener writes a comment.
func (a *app) commentBox(cs *commentState) {
	ui.Row().Key("comment-box").Style(sty.Gap(8), sty.Align(sty.Center), sty.Margin(0, 8, 8, 0)).Children(func() {
		in := ui.TextInput(cs.draft).Placeholder(T("Write a comment…")).OnSubmit(func() {
			a.postComment(cs)
		})
		in.Key("draft").Label(T("Write a comment…")).Style(sty.FontSize(13.5), sty.Grow(1), sty.Shrink(1), sty.MinWidth(0))
		disabled := ui.NewMemo(func() bool {
			cs.rev.Get()
			return strings.TrimSpace(cs.draft.Get()) == "" || cs.posting
		})
		send := pillButton(nil, T("Post"), white.Alpha(0.14), white).
			Disabled(disabled.Get).
			Style(sty.Opacity(func() float32 {
				if disabled.Get() {
					return 0.5
				}
				return 1
			}))
		send.OnClick(func() {
			a.postComment(cs)
		})
	})
}

// postComment posts what the listener wrote, showing it first of the comments
// once the source took it.
func (a *app) postComment(cs *commentState) {
	cs.init()
	text := strings.TrimSpace(cs.draft.Peek())
	lib, track, id := cs.lib, cs.track, cs.id
	if text == "" || cs.posting || lib == nil {
		return
	}
	if lib.signedOut() {
		a.promptSignIn(lib)
		return
	}
	cs.posting = true
	bump(cs.rev)
	go func() {
		cm, err := lib.src.PostComment(id, text)
		a.post(func() {
			if cs.track != track {
				return
			}
			cs.posting = false
			if err != nil {
				bump(cs.rev)
				a.actionFailed(lib, err, T("Couldn't post your comment. Try again later."))
				return
			}
			cs.draft.Set("")
			if cm != nil {
				cs.list = append([]music.Comment{*cm}, cs.list...)
				cs.total++
			}
			bump(cs.rev)
		})
	}()
}

// commentRow is a comment: who wrote it, what, when, and how many liked it,
// with a thumb to like it too.
func (a *app) commentRow(cm music.Comment, now time.Time) {
	ui.Row().Style(sty.Padding(12), sty.Gap(12), sty.Radius(12), sty.Align(sty.Start)).Children(func() {
		a.avatar(cm.AvatarURL, 34, white.Alpha(0.1))
		ui.Column().Style(sty.Grow(1), sty.Shrink(1), sty.MinWidth(0), sty.Gap(6)).Children(func() {
			ui.Row().Style(sty.Gap(8), sty.Align(sty.Center)).Children(func() {
				ui.Text(cm.Author).Style(sty.FontSize(13), sty.FontWeight(600), sty.TextColor(white.Alpha(0.6)), sty.SingleLine(true), sty.Shrink(1), sty.MinWidth(0))
				ui.Spacer()
				a.commentLike(cm.ID)
			})
			ui.Text(cm.Text).Style(sty.FontSize(15), sty.LineHeight(1.55), sty.TextColor(white.Alpha(0.92)))
			if cm.Time > 0 {
				ui.Text(i18n.Ago(time.UnixMilli(cm.Time), now)).Style(sty.FontSize(11.5), sty.TextColor(white.Alpha(0.38)))
			}
		})
	})
}

// commentLike is a comment's thumb, with how many liked it, which likes it
// or unlikes it, if the source lets it: in red once liked.
func (a *app) commentLike(id string) {
	cs := &a.comments
	can := cs.lib.can("likeComment")
	state := ui.NewMemo(func() struct {
		liked bool
		likes int
	} {
		cs.rev.Get()
		if cm := cs.find(id); cm != nil {
			return struct {
				liked bool
				likes int
			}{cm.Liked, cm.Likes}
		}
		return struct {
			liked bool
			likes int
		}{}
	})
	if !can && state.Peek().likes == 0 {
		return
	}
	hovered := ui.NewSignal(false)
	fg := ui.AnimateColorTo(func() sty.Color {
		st := state.Get()
		if st.liked {
			return a.pal.accent
		}
		if hovered.Get() && can {
			return white.Alpha(0.75)
		}
		return white.Alpha(0.42)
	}, ui.Animation{Duration: 120 * time.Millisecond})
	b := ui.ButtonBase().Style(
		sty.Gap(4), sty.Padding(3, 6), sty.Margin(-3, -6), sty.Radius(999), sty.Align(sty.Center),
		sty.TextColor(fg.Get),
	).FocusRing(false).Label(func() string {
		if state.Get().liked {
			return T("Unlike")
		}
		return T("Like")
	}).Disabled(!can).OnHover(func(in bool) { hovered.Set(in) })
	b.Children(func() {
		ui.Icon(func() *ui.SVG {
			if state.Get().liked {
				return iconThumbFill
			}
			return iconThumb
		}).Style(sty.Width(13), sty.Height(13))
		ui.Show(func() bool { return state.Get().likes > 0 }, func() {
			ui.Text(func() string { return count(state.Get().likes) }).Style(sty.FontSize(12), sty.FontFeatures("tnum"))
		})
	})
	b.OnClick(func() {
		a.toggleCommentLike(id)
	})
}

// toggleCommentLike likes a comment, or unlikes it, at once in the app and
// then with the source, which may refuse: it goes back then. Signed out, it
// asks the listener to sign in.
func (a *app) toggleCommentLike(id string) {
	cs := &a.comments
	lib := cs.lib
	if lib.signedOut() {
		a.promptSignIn(lib)
		return
	}
	track, trackID, like := cs.track, cs.id, true
	if cm := cs.find(id); cm != nil {
		like = !cm.Liked
	}
	cs.setLiked(id, like)
	bump(cs.rev)
	go func() {
		err := lib.src.LikeComment(trackID, id, like)
		a.post(func() {
			if err != nil && cs.track == track {
				cs.setLiked(id, !like)
				bump(cs.rev)
				a.actionFailed(lib, err, T("That didn't work. Try again later."))
			}
		})
	}()
}

// find returns the comment id, or nil.
func (cs *commentState) find(id string) *music.Comment {
	for i := range cs.list {
		if cs.list[i].ID == id {
			return &cs.list[i]
		}
	}
	return nil
}

// setLiked marks the comment id liked, or not, counting the listener in or
// out.
func (cs *commentState) setLiked(id string, like bool) {
	if cm := cs.find(id); cm != nil && cm.Liked != like {
		cm.Liked = like
		if like {
			cm.Likes++
		} else {
			cm.Likes = max(cm.Likes-1, 0)
		}
	}
}
