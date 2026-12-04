package app

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

// suggestDelay is how long typing pauses before suggestions are asked for.
const suggestDelay = 220 * time.Millisecond

// suggestState is what a search may be after, as its query is typed.
type suggestState struct {
	query   string   // what they are for
	items   []string // what the source says it may be after
	loading bool
	failed  bool
	timer   *time.Timer // waiting for typing to pause
}

// suggest asks the source for suggestions for q, once typing pauses, if it has
// any to give.
func (a *app) suggest(q string) {
	s := &a.suggestions
	if q == s.query {
		return
	}
	a.dismissSuggestions()
	s.query = q
	lib := a.library
	if !lib.can("suggest") {
		return
	}
	s.loading = true
	s.timer = time.AfterFunc(suggestDelay, func() {
		items, err := lib.src.Suggest(q)
		a.post(func() {
			// Typed on, or searched since.
			if q != s.query {
				return
			}
			s.timer, s.loading, s.failed = nil, false, err != nil
			s.items = items[:min(len(items), 10)]
		})
	})
}

func (a *app) dismissSuggestions() {
	s := &a.suggestions
	if s.timer != nil {
		s.timer.Stop()
	}
	*s = suggestState{}
}

// searchField is the centered pill search box in the top title bar, matching
// React's Desktop.tsx SearchBox: translucent card at rest, lifted card on
// focus, Ctrl+K hint when empty, and a floating rounded suggestion popover.
func (a *app) searchField(c *ui.Context) {
	p := a.pal
	focused := c.Focused(a.searchBox)
	field := ui.Row(c).Height(36).Radius(999).AlignItems(ui.Stretch)
	if mobileShell {
		field.Height(44)
	}
	switch {
	case focused:
		field.Background(p.card)
		shadowLift(field, p)
	case field.Hovered():
		field.Background(p.card)
		shadowSoft(field, p)
	default:
		field.Background(p.card.Alpha(0.75))
		shadowSoft(field, p)
	}
	field.Children(func() {
		clearable := a.query != "" || a.searched.query != "" && a.searched.src == a.id
		end := float32(14)
		if clearable {
			end = 34
		} else if !focused && !mobileShell {
			end = 56
		}
		cb := ui.ComboboxBase(c.Key("search"), &a.query)
		in := cb.Input.Bind(&a.searchBox).Grow(1).MinWidth(0).PaddingStart(36).PaddingEnd(end).
			Placeholder(T("Search songs, albums, artists")).FontSize(13.5).Label(T("Search"))
		iconCol := p.muted
		if focused {
			iconCol = p.text
		}
		icon := ui.Icon(c, iconSearch).Size(15, 15).TextColor(iconCol).Absolute().Left(13).Top(10.5).IgnoreInput(true)
		if mobileShell {
			icon.Top(14.5)
			mobileSearchInput(in)
		}
		if clearable {
			x := ui.ButtonBase(c.Key("clear-search")).Size(24, 24).Center().Absolute().Right(6).Top(6).
				KeepFocus().FocusRing(false).Label(T("Clear Search"))
			if mobileShell {
				x.Size(40, 40).Top(2).Right(2)
			}
			fill := p.text.Alpha(0.12)
			if x.Hovered() {
				fill = p.text.Alpha(0.22)
			}
			x.Children(func() {
				ui.Box(c).Size(18, 18).Radius(9).Center().Background(fill).Children(func() {
					ui.Icon(c, iconX).Size(10, 10).TextColor(p.muted)
				})
			})
			if x.Clicked() {
				cb.SetOpen(false)
				if mobileShell {
					x.Focus() // Release the text editor and Android's editing toolbar.
				}
				a.clearSearch()
			}
		} else if !focused && !mobileShell {
			ui.Box(c).Absolute().Right(10).Top(8).Height(20).PaddingX(6).Radius(6).Center().
				Background(p.text.Alpha(0.07)).PassThrough().Children(func() {
				ui.Text(c, "Ctrl K").FontSize(10.5).FontWeight(500).TextColor(p.faint).SingleLine()
			})
		}

		q := strings.TrimSpace(a.query)
		s := &a.suggestions
		switch {
		case in.Focused() && cb.Open() && q != "":
			a.suggest(q)
		case s.query != "":
			a.dismissSuggestions()
		}
		// Empty, it lists the searches before, if any.
		if q == "" && len(a.settings.SearchHistory) == 0 {
			cb.SetOpen(false)
		}
		cb.Popup(func(panel ui.Element) {
			panel.AttachTo(field, ui.AnchorBottomStart, ui.AnchorTopStart).
				Margin(8, 0, 0, 0).Padding(8).Gap(2).
				Radius(24).Background(p.card).Border(0.5, p.hairline)
			shadowFloat(panel, p)
			if w := field.Bounds().W; w > 0 {
				panel.MinWidth(w).MaxWidth(max(w, 420))
			} else {
				panel.MinWidth(320).MaxWidth(500)
			}
			header := func(icon *ui.SVG, label string) {
				ui.Row(c).Gap(6).Padding(4, 10, 4, 10).AlignItems(ui.Center).Children(func() {
					if icon != nil {
						ui.Icon(c, icon).Size(13, 13).TextColor(p.faint)
					}
					ui.Text(c, label).FontSize(11.5).FontWeight(600).TextColor(p.faint).SingleLine()
				})
			}
			option := func(key, label string, weight int, lead, trail *ui.SVG) {
				row := cb.Item(key).Height(34).PaddingX(10).Gap(10).Radius(11).AlignItems(ui.Center).Label(label)
				if row.Highlighted() {
					row.Background(p.hover)
				}
				row.Children(func() {
					if lead != nil {
						ui.Icon(c, lead).Size(14, 14).TextColor(p.muted).Shrink(0)
					}
					ui.Text(c, label).FontSize(13.5).FontWeight(weight).TextColor(p.text).SingleLine().Grow(1).Shrink(1).MinWidth(0)
					if trail != nil {
						ui.Icon(c, trail).Size(14, 14).TextColor(p.faint).Shrink(0)
					}
				})
			}
			if q == "" {
				panel.Label(T("Recent Searches"))
				header(iconHistory, T("Recent Searches"))
				for _, h := range a.settings.SearchHistory {
					option("history:"+h, h, 400, iconHistory, nil)
				}
				ui.Box(c).Height(0.5).Margin(4, 10).Background(p.hairline)
				option("clear", T("Clear Recent Searches"), 400, iconX, nil)
				return
			}
			panel.Label(T("Suggestions"))
			option("query", Tf("Search for “%s”", q), 600, iconSearch, iconArrowRight)
			if s.query == q && len(s.items) > 0 {
				ui.Box(c).Height(0.5).Margin(4, 10).Background(p.hairline)
				for _, item := range s.items {
					option("suggest:"+item, item, 400, iconSearch, nil)
				}
			}
		})
		if key, ok := cb.Chosen(); ok {
			cb.SetOpen(false)
			a.choose(key, q)
		} else if in.Submitted() && q != "" {
			cb.SetOpen(false)
			a.search(q)
		}
	})
}

// choose goes where the option chosen in the search field's popup goes.
func (a *app) choose(key, q string) {
	if key == "clear" {
		a.clearSearchHistory()
		return
	}
	if h, ok := strings.CutPrefix(key, "history:"); ok {
		a.query = h
		a.search(h)
		return
	}
	if key == "query" {
		a.search(q)
		return
	}
	if item, ok := strings.CutPrefix(key, "suggest:"); ok {
		a.query = item
		a.search(item)
	}
}
