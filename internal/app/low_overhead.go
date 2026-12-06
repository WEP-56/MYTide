package app

import "github.com/egoist/mygo/ui"

// Desktop first: mobile keeps its existing presentation until adapted.
func (a *app) lowOverhead() bool { return !mobileShell && a.settings.LowOverhead }

func (a *app) applyLowOverhead() {
	on := a.lowOverhead()
	if a.pl != nil {
		a.pl.SetVisualizationEnabled(!on)
	}
	if a.art != nil {
		a.art.plain = on
	}
	if on {
		a.backdropCache = backdropCache{}
		a.npCoverState = coverState{}
		a.dailySpin = spinState{}
		a.lyricGlide = lyricGlide{}
	}
}

func (a *app) effectivePane() int {
	if a.lowOverhead() && a.npPane == paneStage {
		return paneLyrics
	}
	return a.npPane
}

func (a *app) lowOverheadFrame(c *ui.Context) {
	if a.lowOverhead() {
		c.DisableAnimations()
	}
}
