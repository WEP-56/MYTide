package app

import "github.com/egoist/mygo/ui"

func (a *app) lowOverhead() bool { return a.settings.LowOverhead }

func (a *app) applyLowOverhead() {
	defer bump(a.settingsRev)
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
	}
}

func (a *app) effectivePane() int {
	if a.lowOverhead() && a.npPane.Get() == paneStage {
		return paneLyrics
	}
	return a.npPane.Get()
}

func (a *app) lowOverheadFrame() {
	c := ui.Current()
	if a.lowOverhead() {
		c.DisableAnimations()
	}
}
