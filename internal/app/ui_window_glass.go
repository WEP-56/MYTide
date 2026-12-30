package app

import (
	"strconv"
	"time"

	"github.com/egoist/mygo"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type windowGlass struct {
	Enabled bool `json:"enabled"`
	Frame   int  `json:"frame"`
	Page    int  `json:"page"`
	Panel   int  `json:"panel"`
	Bar     int  `json:"bar"`
	Tint    int  `json:"tint"`
}

func defaultWindowGlass() windowGlass {
	return windowGlass{Enabled: true, Frame: 85, Page: 60, Panel: 25, Bar: 20, Tint: 35}
}

func clampPercent(n int) int { return min(100, max(0, n)) }

func glassColor(bg sty.Color, transparency int) sty.Color {
	return bg.Alpha(float32(100-clampPercent(transparency)) / 100)
}

func (a *app) windowGlassControls() {
	g := &a.settings.WindowGlass
	c := ui.Current()
	expanded := ui.NewSignal(false)
	settingsRowView(a.pal, T("Window transparency"), "Windows 11 Acrylic", func() {
		if g.Enabled {
			ui.Button(func() string {
				if expanded.Get() {
					return T("Hide adjustments")
				}
				return T("Fine-tune")
			}).Key("glass-adjust").OnClick(func() { expanded.Set(!expanded.Peek()) })
		}
		boundSwitch(&g.Enabled).Key("glass-enabled").Label(T("Window transparency")).OnChange(func() {
			if a.win != nil {
				material := mygo.VibrancyNone
				if g.Enabled {
					material = mygo.VibrancyAcrylic
				}
				a.win.SetVibrancy(material)
			}
			bump(a.glassRev)
			bump(a.settingsRev)
			a.settings.save()
		})
	})
	if !g.Enabled {
		return
	}
	ui.Show(expanded.Get, func() {
		// Keep the slider mounted during drags and coalesce disk writes.
		var cancel func()
		save := func() { cancel = nil; a.settings.save() }
		ui.OnCleanup(func() {
			if cancel != nil {
				cancel()
				save()
			}
		})
		for _, item := range []struct {
			key, label string
			value      *int
		}{
			{"glass-frame", T("Title bar and sidebar"), &g.Frame},
			{"glass-page", T("Main content"), &g.Page},
			{"glass-panel", T("Lyrics and queue"), &g.Panel},
			{"glass-bar", T("Bottom player"), &g.Bar},
			{"glass-tint", T("Cover color intensity"), &g.Tint},
		} {
			settingsRowView(a.pal, item.label, "", func() {
				value := ui.NewSignal(float64(clampPercent(*item.value)))
				ui.StepSlider(value, 0, 100, 1).Key(item.key).Label(item.label).Style(sty.Width(144)).OnChange(func() {
					*item.value = int(value.Peek())
					bump(a.glassRev)
					if cancel != nil {
						cancel()
					}
					cancel = c.After(300*time.Millisecond, save)
				})
				ui.Text(func() string { return strconv.Itoa(int(value.Get())) + "%" }).Style(sty.Width(40), sty.FontSize(12), sty.TextColor(a.pal.muted))
			})
		}
		ui.Row().Style(sty.Justify(sty.End), sty.Padding(10)).Children(func() {
			ui.Button(T("Restore defaults")).Key("glass-reset").OnClick(func() {
				*g = defaultWindowGlass()
				bump(a.glassRev)
				bump(a.settingsRev)
				a.settings.save()
			})
		})
	})
}
