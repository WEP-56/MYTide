package app

import (
	"fmt"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"time"

	"mygo-music/internal/lyrics"
	"mygo-music/internal/music"
	"mygo-music/internal/speech"
)

// captionsPane shows the episode playing's captions as lyrics show, in
// Now Playing: written down on the device as it plays. Without the model,
// it offers to download it.
func (a *app) captionsPane(tr *music.Track) {
	c := ui.Current()
	size := c.Size()
	cs := &a.captions
	key := captionKey(tr)

	mode := ui.NewMemo(func() int {
		if cs.rev != nil {
			cs.rev.Get()
		}
		a.settingsRev.Get()
		if !a.modelReady() {
			return 0
		}
		if !a.settings.Captions {
			return 1
		}
		if cs.program != key || len(cs.lines) == 0 {
			return 2
		}
		return 3
	})

	ui.DynamicOn(mode.Get, func(m int) {
		switch m {
		case 0:
			a.modelCard()
		case 1:
			a.captionsNote(func() string { return T("Captions are off") }, T("Turn On Captions"), func() {
				a.settings.Captions = true
				a.settings.save()
				bump(a.settingsRev)
				a.syncCaptions()
			})
		case 2:
			a.captionsNote(func() string {
				if cs.rev != nil {
					cs.rev.Get()
				}
				switch {
				case cs.program != key:
					return T("Recognizing…")
				case cs.failed == cs.program:
					return T("Couldn't make captions")
				case a.captionsWritten():
					return T("No speech found in this episode")
				default:
					return T("Recognizing…")
				}
			}, "", nil)
		case 3:
			if a.lyricTrack != tr.ID {
				a.lyricTrack, a.lyricAt = tr.ID, -2
				a.lyricScroll.ScrollTo(0, 0)
			}
			linesFn := func() []lyrics.Line {
				if cs.rev != nil {
					cs.rev.Get()
				}
				if cs.program == key {
					return cs.lines
				}
				return nil
			}
			cur := a.watchTimedIndex(linesFn, func(lines []lyrics.Line, pos time.Duration, i int) int {
				// A line stays lit through a pause, but not where nothing is written
				// down yet: after a seek ahead, until the words there are.
				if i >= 0 && pos >= lines[i].End && a.captionsWriting(pos) {
					return -1
				}
				return i
			})
			scroll := ui.ScrollView().Key("captions").Style(
				sty.Grow(1),
				sty.PaddingTop(0),
				sty.PaddingRight(8),
				sty.PaddingLeft(0),
				sty.PaddingBottom(func() float32 { return size.Get().Height * 0.5 }),
			).TrackScroll(a.lyricScroll)
			a.timedLines(scroll, linesFn, cur.Get, linesStyle{size: 24, weight: 700, lineHeight: 1.4}, nil, func() {
				ui.Show(func() bool {
					if cs.rev != nil {
						cs.rev.Get()
					}
					return cs.work != nil
				}, func() {
					ui.Text(T("Recognizing…")).Style(sty.FontSize(14), sty.FontWeight(600), sty.TextColor(white.Alpha(0.35)), sty.Padding(16, 12))
				})
			})
		}
	})
}

// captionsNote says how the captions are, in the middle of the pane, with
// a button if there is something to do.
func (a *app) captionsNote(text func() string, button string, act func()) {
	ui.Column().Style(sty.Grow(1), sty.Align(sty.Center), sty.Justify(sty.Center), sty.Gap(18)).Children(func() {
		ui.Text(text).Style(sty.FontSize(22), sty.FontWeight(700), sty.TextColor(white.Alpha(0.4)))
		if button != "" {
			pillButton(nil, button, white.Alpha(0.14), white).OnClick(act)
		}
	})
}

// modelCard offers to download the model that writes captions, and shows
// how far its download is.
func (a *app) modelCard() {
	cs := &a.captions
	m := &cs.model
	downloading := ui.NewMemo(func() bool {
		if cs.rev != nil {
			cs.rev.Get()
		}
		return m.downloading
	})
	ui.Column().Style(sty.Grow(1), sty.Justify(sty.Center), sty.Gap(14), sty.Padding(0, 12, 48, 12), sty.MaxWidth(440)).Children(func() {
		ui.Text(T("Captions for Podcasts")).Style(sty.FontSize(24), sty.FontWeight(800), sty.LetterSpacing(-0.3))
		ui.Text(Tf("Download the speech recognition model, about %s, and episodes are written down on this device as they play, scrolling like lyrics. Click a line to go there. The audio is never uploaded.", megabytes(speech.ModelSize()))).
			Style(sty.FontSize(14), sty.LineHeight(1.6), sty.TextColor(white.Alpha(0.6)))
		ui.Show(downloading.Get, func() {
			ui.Box().Style(sty.Height(6), sty.Radius(3), sty.Background(white.Alpha(0.14)), sty.Margin(6, 0, 0, 0)).Children(func() {
				ui.Box().Style(sty.Height(6), sty.Radius(3), sty.Width(func() sty.Length {
					if cs.rev != nil {
						cs.rev.Get()
					}
					if m.total > 0 {
						return sty.Percent(float32(m.done) / float32(m.total) * 100)
					}
					return 0
				}), sty.Background(white.Alpha(0.85)))
			})
			ui.Row().Style(sty.Align(sty.Center)).Children(func() {
				ui.Text(func() string {
					if cs.rev != nil {
						cs.rev.Get()
					}
					return Tf("Downloading %s / %s", megabytes(m.done), megabytes(m.total))
				}).Style(sty.FontSize(12.5), sty.FontFeatures("tnum"), sty.TextColor(white.Alpha(0.5)))
				ui.Spacer()
				pillButton(nil, T("Cancel"), white.Alpha(0.14), white).OnClick(func() {
					a.cancelModelDownload()
				})
			})
		}, func() {
			ui.Show(func() bool {
				if cs.rev != nil {
					cs.rev.Get()
				}
				return m.err != ""
			}, func() {
				ui.Text(func() string {
					if cs.rev != nil {
						cs.rev.Get()
					}
					return m.err
				}).Style(sty.FontSize(13), sty.TextColor(sty.Hex("#ff8a80")))
			})
			ui.Row().Style(sty.Margin(6, 0, 0, 0)).Children(func() {
				pillButtonDyn(nil, func() string {
					if cs.rev != nil {
						cs.rev.Get()
					}
					if m.err != "" {
						return T("Retry")
					}
					return T("Download Model")
				}, white, sty.Hex("#141416")).OnClick(func() {
					a.startModelDownload()
				})
			})
		})
	})
}

// megabytes says n bytes in megabytes, or gigabytes once there are many.
func megabytes(n int64) string {
	if n >= 1<<30 {
		return fmt.Sprintf("%.2f GB", float64(n)/(1<<30))
	}
	return fmt.Sprintf("%d MB", n>>20)
}

// captionSettings are the settings' rows for captions.
func (a *app) captionSettings(row func(label, desc string, control func())) {
	cs := &a.captions
	m := &cs.model
	s := &a.settings
	row(T("Podcast Captions"), T("Writes down episodes on this device as they play, into captions that scroll. Uses a little more power."), func() {
		on := ui.NewSignal(s.Captions)
		ui.Watch(func() bool { a.settingsRev.Get(); return s.Captions }, func(v, _ bool) { on.Set(v) })
		ui.Switch(on, "").Key("captions").Label(T("Podcast Captions")).Disabled(func() bool {
			if cs.rev != nil {
				cs.rev.Get()
			}
			return !a.modelReady()
		}).OnChange(func() {
			s.Captions = on.Peek()
			a.changed()
			a.syncCaptions()
		})
	})
	var desc string
	switch {
	case m.downloading:
		desc = Tf("Downloading %s / %s", megabytes(m.done), megabytes(m.total))
	case a.modelReady():
		desc = Tf("Qwen3-ASR, downloaded, taking %s", megabytes(speech.ModelSize()))
	default:
		desc = Tf("Qwen3-ASR, about %s, which captions need", megabytes(speech.ModelSize()))
	}
	row(T("Speech Recognition Model"), desc, func() {
		state := ui.NewMemo(func() int {
			if cs.rev != nil {
				cs.rev.Get()
			}
			switch {
			case m.downloading:
				return 1
			case a.modelReady():
				return 2
			default:
				return 0
			}
		})
		ui.DynamicOn(state.Get, func(st int) {
			switch st {
			case 1:
				ui.Button(T("Cancel")).Key("model").OnClick(func() {
					a.cancelModelDownload()
				})
			case 2:
				ui.Button(T("Delete")).Key("model").OnClick(func() {
					a.deleteModel()
				})
			default:
				ui.Button(T("Download")).Key("model").OnClick(func() {
					a.startModelDownload()
				})
			}
		})
	})
}
