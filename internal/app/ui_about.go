package app

import (
	"github.com/egoist/mygo"
	sty "github.com/egoist/mygo/style"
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

func (a *app) aboutContent() {
	p := a.pal
	ui.Column().Style(sty.Padding(18, 14), sty.Gap(16)).Children(func() {
		ui.Row().Style(sty.Gap(14), sty.Align(sty.Center)).Children(func() {
			tideLogo(48)
			ui.Column().Style(sty.Gap(4)).Children(func() {
				ui.Text("MYTide").Style(sty.FontSize(20), sty.FontWeight(800), sty.TextColor(p.text))
				ui.Text(Tf("Current Version %s", appVersionLabel())).Style(sty.FontSize(13), sty.TextColor(p.muted))
			})
		})
		ui.Link(T("GitHub Repository"), repositoryURL).Style(sty.Height(44), sty.FontSize(14), sty.FontWeight(600), sty.TextColor(p.accent))
		ui.Text("GNU AGPL v3 · MyGo / mygo-music").Style(sty.FontSize(11.5), sty.TextColor(p.faint))
	})
}
