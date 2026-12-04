package app

import "github.com/egoist/mygo/ui"

func (a *app) tideBrand(c *ui.Context) {
	ui.Row(c).Height(56).Gap(10).PaddingX(8).AlignItems(ui.Center).Children(func() {
		ui.Box(c).Size(34, 34).Radius(12).Background(a.pal.accent).Center().Children(func() {
			ui.Icon(c, iconNote).Size(22, 22).TextColor(white)
		})
		ui.Text(c, "MYTide").FontSize(23).Bold().LetterSpacing(-0.8).TextColor(a.pal.text)
	})
}

// The first launch uses real import/install actions, never fabricated songs.
func (a *app) tideWelcome(c *ui.Context) {
	top, bottom := a.insets(c)
	ui.Scroll(c.Key("tide-welcome")).TrackScroll(&a.pageScroll).Grow(1).
		Padding(top+24, pagePad, bottom+32, pagePad).Children(func() {
		a.homeHello(c, c.Now())
		a.tideActions(c)
		a.section(c, T("Continue listening"))
		ui.Column(c).Radius(24).Background(a.pal.sidebar.Alpha(0.5)).Padding(24).Gap(8).Children(func() {
			ui.Text(c, T("Your music starts here")).FontSize(18).Bold()
			ui.Text(c, T("Add a music folder or install a music plugin. Your listening history will appear here.")).FontSize(14).TextColor(a.pal.muted).LineHeight(1.6)
		})
		a.section(c, T("Your music, your way"))
		ui.Grid(c).Columns(3).Gap(16).Children(func() {
			for _, item := range []struct{ title, body string }{
				{T("Local music"), T("MP3 · FLAC · Ogg · WAV · M4A\nTags, cover artwork and LRC lyrics")},
				{T("Plugin sources"), T("The mygo-music plugin community\nInstall from folders, ZIP or GitHub")},
				{T("Immersive listening"), T("Queue, favorites and synced lyrics\nNative rendering, made for music")},
			} {
				ui.Column(c).Radius(22).Background(a.pal.sidebar.Alpha(0.4)).Padding(22).Gap(10).Children(func() {
					ui.Text(c, item.title).FontSize(16).Bold()
					ui.Text(c, item.body).FontSize(12).TextColor(a.pal.muted).LineHeight(1.7)
				})
			}
		})
	})
}

func (a *app) tideActions(c *ui.Context) {
	width, _ := c.Size()
	ui.Row(c).Height(300).Gap(20).Margin(4, 0, 18, 0).Children(func() {
		ui.Box(c).Grow(7).Basis(0).Radius(36).Clip().Background(ui.Hex("#f2b84b")).Children(func() {
			if width >= 1120 {
				ui.Box(c).Absolute().Right(-65).Top(20).Size(280, 280).Radius(140).Background(ui.Hex("#dfa335")).Children(func() {
					ui.Box(c).Absolute().Left(45).Top(60).Size(180, 180).Radius(90).Background(ui.Hex("#282722")).Center().Children(func() {
						ui.Box(c).Size(68, 68).Radius(34).Background(ui.Hex("#ea4f27")).Center().Children(func() {
							ui.Box(c).Size(12, 12).Radius(6).Background(ui.Hex("#f2b84b"))
						})
					})
				})
			}
			ui.Column(c).Fill().Padding(32).Gap(12).Children(func() {
				ui.Text(c, T("MYTide · Feel the music")).FontSize(12).Bold().TextColor(ui.Hex("#59471f"))
				ui.Text(c, T("Today sounds\nlike you")).FontSize(34).Bold().LineHeight(1.2).TextColor(ui.Hex("#282722"))
				ui.Text(c, T("Keep your favorite sounds close.")).FontSize(14).TextColor(ui.Hex("#59471f"))
				ui.Box(c).Grow(1)
				if pillButton(c.Key("tide-import"), iconPlus, T("Add a Music Folder"), ui.Hex("#282722"), white).AlignSelf(ui.Start).Height(44).Clicked() {
					a.addMusicFolder()
				}
			})
		})
		ui.Column(c).Grow(4).Basis(0).Gap(20).Children(func() {
			b := ui.ButtonBase(c.Key("tide-plugins")).Grow(1).Radius(30).Background(a.pal.accent).Padding(24).Label(T("Explore music plugins"))
			b.Children(func() {
				ui.Column(c).Gap(10).Children(func() {
					ui.Icon(c, iconPlug).Size(22, 22).TextColor(white)
					ui.Text(c, T("Explore music plugins")).FontSize(23).Bold().TextColor(white)
					ui.Text(c, T("Connect your music world  →")).FontSize(13).TextColor(white.Alpha(0.85))
				})
			})
			if b.Clicked() {
				a.open(route{page: pagePlugins, id: communityTab})
			}
			b = ui.ButtonBase(c.Key("tide-liked")).Grow(1).Radius(30).Background(a.pal.sidebar.Alpha(0.65)).Padding(24).Label(T("My favorite music"))
			b.Children(func() {
				ui.Column(c).Gap(10).Children(func() {
					ui.Text(c, T("My favorite music")).FontSize(22).Bold().TextColor(a.pal.text)
					ui.Text(c, T("Keep the songs you love  →")).FontSize(13).TextColor(a.pal.muted)
				})
			})
			if b.Clicked() {
				a.open(route{page: pageLiked})
			}
		})
	})
}
