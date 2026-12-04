package app

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

const repositoryURL = "https://github.com/WEP-56/MYTide"

// MyGo embeds mygo.json's version in packaged builds on both platforms.
func appVersionLabel() string {
	if version := mygo.App.Version(); version != "" {
		return version
	}
	return T("Development build")
}

func (a *app) aboutContent(c *ui.Context) {
	p := a.pal
	ui.Column(c).Padding(18, 14).Gap(16).Children(func() {
		ui.Row(c).Gap(14).AlignItems(ui.Center).Children(func() {
			tideLogo(c, 48)
			ui.Column(c).Gap(4).Children(func() {
				ui.Text(c, "MYTide").FontSize(20).FontWeight(800).TextColor(p.text)
				ui.Text(c, Tf("Current Version %s", appVersionLabel())).FontSize(13).TextColor(p.muted)
			})
		})
		ui.Link(c, T("GitHub Repository"), repositoryURL).Height(44).FontSize(14).FontWeight(600).TextColor(p.accent)
		ui.Text(c, "GNU AGPL v3 · MyGo / mygo-music").FontSize(11.5).TextColor(p.faint)
	})
}
