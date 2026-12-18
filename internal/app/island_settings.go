package app

import (
	"fmt"
	"slices"

	"github.com/egoist/mygo"
)

type islandSettings struct {
	Enabled        bool   `json:"enabled"`
	Attached       bool   `json:"attached"`
	Theme          string `json:"theme"`
	Content        string `json:"content"`
	Visualizer     bool   `json:"visualizer"`
	Size           int    `json:"size"`
	Top            int    `json:"top"`
	Display        int64  `json:"display"`
	DisplayKey     string `json:"displayKey,omitempty"`
	ClickToExpand  bool   `json:"clickToExpand"`
	ClickThrough   bool   `json:"clickThrough"`
	ShowIdle       bool   `json:"showIdle"`
	HideFullscreen bool   `json:"hideFullscreen"`
}

var islandSizes = [...]int{80, 90, 100, 110, 120, 130, 140, 150}

func (s islandSettings) zoom() float32 {
	return float32(s.normalized().Size) / 100
}

func defaultIslandSettings() islandSettings {
	return islandSettings{Attached: true, Theme: "dark", Content: "lyrics", Visualizer: true, Size: 100, Top: 10, ShowIdle: true}
}

func (s islandSettings) normalized() islandSettings {
	if !slices.Contains([]string{"system", "light", "dark", "cover"}, s.Theme) {
		s.Theme = "system"
	}
	if !slices.Contains([]string{"lyrics", "title", "none"}, s.Content) {
		s.Content = "lyrics"
	}
	if !slices.Contains(islandSizes[:], s.Size) {
		s.Size = 100
	}
	s.Top = max(0, min(80, s.Top))
	return s
}

func (a *app) musicIslandSettings(row settingsRow) {
	s := &a.settings.Island
	toggle := func(key, title, hint string, value *bool) {
		row(title, hint, func() {
			boundSwitch(value).Key(key).Label(title).OnChange(func() {
				a.changed()
			})
		})
	}
	toggle("island-enabled", T("Show Music Island"), T("A compact music player at the top of your screen"), &s.Enabled)
	toggle("island-attached", T("Attach to Screen Top"), T("Join the screen edge with curved shoulders; expand downward"), &s.Attached)
	selectString := func(key, title, hint string, value *string, keys, labels []string) {
		row(title, hint, func() {
			choice(key, title, labels, max(0, slices.Index(keys, *value)), func(i int) {
				*value = keys[i]
				a.changed()
			})

		})
	}
	selectString("island-theme", T("Island Background"), T("Solid colors with readable controls"), &s.Theme,
		[]string{"system", "light", "dark", "cover"}, []string{T("Follow System"), T("Light"), T("Dark"), T("Album Color")})
	selectString("island-content", T("Compact Content"), T("Lyrics fall back to the song title when unavailable"), &s.Content,
		[]string{"lyrics", "title", "none"}, []string{T("Lyrics"), T("Song Title"), T("Cover Only")})
	toggle("island-spectrum", T("Show Spectrum"), T("Animate the island using the music being played"), &s.Visualizer)
	row(T("Island Size"), T("Scale both the compact and expanded island"), func() {
		labels := make([]string, len(islandSizes))
		for i, size := range islandSizes {
			labels[i] = fmt.Sprintf("%d%%", size)
		}
		choice("island-size", T("Island Size"), labels, slices.Index(islandSizes[:], s.normalized().Size), func(i int) {
			s.Size = islandSizes[i]
			a.changed()
		})
	})
	if !s.Attached {
		row(T("Top Spacing"), T("Distance from the top edge in logical pixels"), func() {
			values := []int{0, 10, 24, 40, 64}
			choice("island-top", T("Top Spacing"), []string{"0", "10", "24", "40", "64"}, max(0, slices.Index(values, s.Top)), func(i int) {
				s.Top = values[i]
				a.changed()
			})

		})
	}
	row(T("Island Display"), T("Falls back to the primary display when disconnected"), func() {
		ids, labels := []int64{0}, []string{T("Primary Display")}
		keys := []string{""}
		var displays []mygo.Display
		if a.island != nil {
			displays = a.island.displays
		}
		for i, d := range displays {
			ids = append(ids, d.ID)
			keys = append(keys, a.island.displayKeys[i])
			labels = append(labels, fmt.Sprintf("%d · %s", i+1, d.Label))
		}
		at := slices.Index(ids, s.Display)
		if s.DisplayKey != "" {
			at = slices.Index(keys, s.DisplayKey)
		}
		choice("island-display", T("Island Display"), labels, max(0, at), func(i int) {
			s.Display = ids[i]
			s.DisplayKey = keys[i]
			a.changed()
		})

	})
	toggle("island-click", T("Click to Expand"), T("Otherwise hover for 100 ms; leaving closes after 300 ms"), &s.ClickToExpand)
	toggle("island-through", T("Click Through Island"), T("Pass all mouse input through the island and disable hover expansion. Turn this off here to use playback controls."), &s.ClickThrough)
	toggle("island-idle", T("Show While Idle"), T("Keep a small entry to MYTide when no track is loaded"), &s.ShowIdle)
	toggle("island-fullscreen", T("Hide Over Fullscreen Apps"), T("Hide while a fullscreen app occupies the island display"), &s.HideFullscreen)
}
