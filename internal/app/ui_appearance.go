package app

import (
	"github.com/egoist/mygo/ui"
)

// The Appearance page holds what the listener sees rather than what the app
// does: the effects around Now Playing, and the stage's default style. Each
// group is a titled surface of rows, as the settings are; the stage's styles
// are cards, each with a small sketch of how it sets a line, so the choice
// shows what it is rather than says it. More backgrounds and stage
// animations will join these groups.
func (a *app) appearancePage(c *ui.Context) {
	theme := *c.Theme()
	a.pal = paletteFor(&theme)
	useAccent(&theme, a.pal)
	c.SetTheme(&theme)
	a.scrollPage(c, func() {
		if !mobileShell {
			a.heading(c, T("Appearance"), "MYTide")
		}
		a.appearanceTheme(c)
		if a.lowOverhead() {
			ui.Text(c, T("Low overhead mode is on. These appearance choices will return when it is turned off in Settings.")).FontSize(13).TextColor(a.pal.muted).Padding(12)
			return
		}
		a.appearanceStage(c)
		a.appearanceBackdrops(c)
		a.appearancePlayerStyles(c)
		a.appearanceEffects(c)
	})
}

// appearanceTheme shares the persisted theme with the shell's quick toggle.
func (a *app) appearanceTheme(c *ui.Context) {
	a.appearanceGroup(c, "theme", T("Theme"), "", func() {
		ui.Box(c).Padding(12).Children(func() {
			modes := []string{"system", "light", "dark"}
			selected := 0
			for i, mode := range modes {
				if a.settings.Appearance == mode {
					selected = i
				}
			}
			if segmented(c.Key("appearance-theme"), &selected, T("Follow System"), T("Light"), T("Dark")) {
				a.settings.Appearance = modes[selected]
				a.changed()
			}
		})
	})
}

// appearanceEffects are the effects around Now Playing, each on or off.
func (a *app) appearanceEffects(c *ui.Context) {
	p, s := a.pal, &a.settings
	a.appearanceGroup(c, "effects", T("Playback Effects"), T("Moving with the music; each uses a little more power"), func() {
		settingsRowView(c, p, T("Progress Wave"), T("The entire played section pulses with the music."), func() {
			if ui.Switch(c.Key("progress-wave"), &s.ProgressWave).Label(T("Progress Wave")).Changed() {
				a.changed()
			}
		})
	})
}

// appearanceStage edits the persisted style also used by the playback menu.
func (a *app) appearanceStage(c *ui.Context) {
	p, s := a.pal, &a.settings
	a.appearanceGroup(c, "stage", T("Stage"), T("How the stage sets each line by default; the toolbar's menu still changes it while playing"), func() {
		ui.Box(c).Padding(12, 12).Children(func() {
			ui.Row(c).Gap(10).Wrap().AlignItems(ui.Stretch).Children(func() {
				for _, style := range stageStyles {
					if !stageStyleAvailable(style.id) {
						continue
					}
					a.stageStyleCard(c, style.id, T(style.label), stageStyleNote(style.id))
				}
			})
		})
		settingsRowView(c, p, T("Sparks"), T("Each word throws sparks off its edge as it is sung, whatever the style."), func() {
			if ui.Switch(c.Key("stage-sparks"), &s.StageSparks).Label(T("Sparks")).Changed() {
				a.changed()
			}
		})
	})
}

// stageStyleNote is a line on what a stage style does.
func stageStyleNote(id string) string {
	switch id {
	case "claddagh":
		return T("Characters orbit into focus as they are sung.")
	case "fume":
		return T("The camera follows the words across a manuscript.")
	case "sonnet":
		return T("Each line becomes a new typographic poster.")
	case "tempera":
		return T("Words stamp into color blocks with trails of ink.")
	case "partita":
		return T("Staggered rows, each springing in as it is sung.")
	case "tilt":
		return T("A few large lines, one leaning, its characters swelling.")
	default:
		return T("Lines follow the song, word by word.")
	}
}

// stageStyleCard is one stage style to choose: a sketch of a line set its
// way, its name and a line on it, lit while it is the one chosen. Narrow,
// as a phone is, the cards share the row; wide, each is a fixed width.
func (a *app) stageStyleCard(c *ui.Context, id, label, note string) {
	p := a.pal
	chosen := a.settings.stageStyle() == id
	bg, border, ink := p.card, p.hairline, p.text
	if chosen {
		bg, border, ink = p.tint.Alpha(0.12), p.tint, p.text
	}
	card := ui.ButtonBase(c.Key("stage-style-"+id)).Column().Gap(10).Padding(12).MinHeight(140).
		Radius(20).Background(bg).Border(1, border).AlignItems(ui.Start).Justify(ui.Start).Label(label)
	if mobileShell {
		card.Grow(1).Basis(98).MinWidth(94).MaxWidth(158)
	} else {
		card.Width(140)
	}
	if !chosen && card.Hovered() {
		card.Background(p.hover)
	}
	if card.Clicked() {
		a.settings.StageStyle = id
		a.changed()
	}
	card.Children(func() {
		sketch := ui.Box(c.Key("sketch")).Height(46).WidthPercent(100).Radius(12).Background(ink.Alpha(0.05))
		if mobileShell {
			sketch.Height(36)
		}
		sketch.Draw(func(dr *ui.Painter, r ui.Rect) { drawStageSketch(dr, r, id, ink) })
		ui.Text(c, label).FontSize(13).FontWeight(700)
		ui.Text(c, note).FontSize(11).TextColor(p.muted).LineHeight(1.35)
	})
}

// drawStageSketch draws, in r, a still of how id sets a line: rounded bars
// standing for words, placed as the style does, the one sung lit. The
// sketch is laid out for a box 104 wide and scales down into a narrower one.
func drawStageSketch(p *ui.Painter, r ui.Rect, id string, ink ui.Color) {
	dim, lit := ink.Alpha(0.2), ink.Alpha(0.95)
	s := min(1, (r.W-4)/112, (r.H-4)/40)
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	// bar draws a word at x, y in sketch units from the centre, w by h.
	bar := func(x, y, w, h float32, color ui.Color) {
		p.Fill(ui.Rect{X: cx + x*s, Y: cy + y*s, W: w * s, H: h * s}, color, h*s/2)
	}
	switch id {
	case "claddagh":
		p.Transform(ui.Rotation(-22), cx, cy, func() {
			p.Stroke(ui.Rect{X: cx - 42*s, Y: cy - 7*s, W: 84 * s, H: 14 * s}, dim, 7*s, s)
			bar(-34, -6, 12, 5, dim)
			bar(-18, 1, 13, 6, dim)
			bar(-1, 2, 20, 8, lit)
			bar(24, -1, 11, 5, dim)
		})
	case "fume":
		bar(-36, -16, 65, 4, dim)
		bar(-48, -5, 35, 10, dim)
		bar(-9, -5, 44, 10, lit)
		bar(-29, 12, 74, 4, dim)
	case "sonnet":
		bar(-25, -16, 45, 4, dim)
		bar(-32, -6, 46, 13, lit)
		bar(19, -4, 15, 7, dim)
		bar(-13, 12, 42, 4, dim)
	case "tempera":
		p.Fill(ui.Rect{X: cx - 45*s, Y: cy - 9*s, W: 57 * s, H: 20 * s}, dim, 2*s)
		bar(-39, -4, 43, 9, lit)
		bar(18, 1, 25, 7, dim)
		bar(-21, 15, 53, 3, dim)
	case "partita":
		// Staggered rows, some left, some right, of varied size.
		bar(-50, -17, 34, 7, dim)
		bar(4, -14, 44, 8, lit)
		bar(-56, -3, 52, 9, dim)
		bar(6, 2, 30, 6, dim)
		bar(-34, 10, 62, 10, dim)
	case "tilt":
		// A few lines, one of them leaning and lit.
		bar(-46, -17, 76, 7, dim)
		p.Transform(ui.Rotation(-6), cx+20*s, cy+1*s, func() { bar(-2, -4, 44, 10, lit) })
		bar(-42, 9, 86, 7, dim)
	default:
		// Flow: one line of words, the one sung larger.
		x := float32(-52)
		for i, w := range []float32{14, 10, 18, 12, 16, 10} {
			h, color := float32(8), dim
			if i == 2 {
				h, color = 13, lit
			}
			bar(x, -h/2, w, h, color)
			x += w + 6
		}
	}
}

// appearanceGroup is a titled surface of rows on the Appearance page.
func (a *app) appearanceGroup(c *ui.Context, key, title, note string, build func()) {
	p := a.pal
	ui.Text(c, title).FontSize(12).FontWeight(600).TextColor(p.muted).Margin(14, 4, 4, 4)
	if note != "" {
		ui.Text(c, note).FontSize(11.5).TextColor(p.faint).Margin(0, 4, 6, 4)
	}
	ui.Column(c.Key(key)).Radius(30).Padding(8).Background(tideSurface(p)).Dividers(1, p.hairline).Children(build)
}
