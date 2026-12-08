package app

import (
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *app) tideBrand() {
	ui.Row().Style(sty.Height(56), sty.Gap(10), sty.Padding(0, 8, 0, 8), sty.Align(sty.Center)).Children(func() {
		ui.Box().Style(sty.Width(34), sty.Height(34), sty.Radius(12), sty.Background(a.pal.accent), sty.Align(sty.Center), sty.Justify(sty.Center)).Children(func() {
			ui.Icon(iconNote).Style(sty.Width(22), sty.Height(22), sty.TextColor(white))
		})
		ui.Text("MYTide").Style(sty.FontSize(23), sty.FontWeight(sty.Bold), sty.LetterSpacing(-0.8), sty.TextColor(a.pal.text))
	})
}

// The first launch uses real import/install actions, never fabricated songs.
func (a *app) tideWelcome() {
	if mobileShell {
		a.tideMobileWelcome()
		return
	}
	c := ui.Current()
	top, bottom := a.insets()
	ui.ScrollView().Key("tide-welcome").TrackScroll(a.pageScroll).Style(sty.Grow(1), sty.Padding(top+24, pagePad, bottom+32, pagePad)).Children(func() {
		a.homeHello(c.Now())
		a.tideActions()
		a.section(T("Continue listening"))
		ui.Column().Style(sty.Radius(24), sty.Background(a.pal.sidebar.Alpha(0.5)), sty.Padding(24), sty.Gap(8)).Children(func() {
			ui.Text(T("Your music starts here")).Style(sty.FontSize(18), sty.FontWeight(sty.Bold))
			ui.Text(T("Add a music folder or install a music plugin. Your listening history will appear here.")).Style(sty.FontSize(14), sty.TextColor(a.pal.muted), sty.LineHeight(1.6))
		})
		a.section(T("Your music, your way"))
		ui.Box().Style(sty.Columns(sty.Repeat(3, sty.Fr(1))), sty.Gap(16)).Children(func() {
			for _, item := range []struct{ title, body string }{
				{T("Local music"), T("MP3 · FLAC · Ogg · WAV · M4A\nTags, cover artwork and LRC lyrics")},
				{T("Plugin sources"), T("The mygo-music plugin community\nInstall from folders, ZIP or GitHub")},
				{T("Immersive listening"), T("Queue, favorites and synced lyrics\nNative rendering, made for music")},
			} {
				ui.Column().Style(sty.Radius(22), sty.Background(a.pal.sidebar.Alpha(0.4)), sty.Padding(22), sty.Gap(10)).Children(func() {
					ui.Text(item.title).Style(sty.FontSize(16), sty.FontWeight(sty.Bold))
					ui.Text(item.body).Style(sty.FontSize(12), sty.TextColor(a.pal.muted), sty.LineHeight(1.7))
				})
			}
		})
	})
}

func (a *app) tideActions() {
	if mobileShell {
		a.tideMobileActions()
		return
	}
	ui.Dynamic(func() {
		c := ui.Current()
		width := c.Size().Get().Width
		ui.Row().Style(sty.Height(300), sty.Gap(20), sty.Margin(4, 0, 18, 0)).Children(func() {
			ui.Box().Style(sty.Grow(7), sty.Basis(0), sty.Radius(36), sty.Overflow(sty.Clip), sty.Background(sty.Hex("#f2b84b"))).Children(func() {
				if width >= 1120 {
					ui.Box().Style(sty.Position(sty.Absolute), sty.Right(-65), sty.Top(20), sty.Width(280), sty.Height(280), sty.Radius(140), sty.Background(sty.Hex("#dfa335"))).Children(func() {
						ui.Box().Style(sty.Position(sty.Absolute), sty.Left(45), sty.Top(60), sty.Width(180), sty.Height(180), sty.Radius(90), sty.Background(sty.Hex("#282722")), sty.Align(sty.Center), sty.Justify(sty.Center)).Children(func() {
							ui.Box().Style(sty.Width(68), sty.Height(68), sty.Radius(34), sty.Background(sty.Hex("#ea4f27")), sty.Align(sty.Center), sty.Justify(sty.Center)).Children(func() {
								ui.Box().Style(sty.Width(12), sty.Height(12), sty.Radius(6), sty.Background(sty.Hex("#f2b84b")))
							})
						})
					})
				}
				ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(32), sty.Gap(12)).Children(func() {
					ui.Text(T("MYTide · Feel the music")).Style(sty.FontSize(12), sty.FontWeight(sty.Bold), sty.TextColor(sty.Hex("#59471f")))
					ui.Text(T("Today sounds\nlike you")).Style(sty.FontSize(34), sty.FontWeight(sty.Bold), sty.LineHeight(1.2), sty.TextColor(sty.Hex("#282722")))
					ui.Text(T("Keep your favorite sounds close.")).Style(sty.FontSize(14), sty.TextColor(sty.Hex("#59471f")))
					ui.Box().Style(sty.Grow(1))
					pillButton(iconPlus, T("Add a Music Folder"), sty.Hex("#282722"), white).Style(sty.AlignSelf(sty.Start), sty.Height(44)).OnClick(func() {
						a.addMusicFolder()
					})
				})
			})
			ui.Column().Style(sty.Grow(4), sty.Basis(0), sty.Gap(20)).Children(func() {
				b := ui.ButtonBase().Key("tide-plugins").Style(sty.Grow(1), sty.Radius(30), sty.Background(a.pal.accent), sty.Padding(24)).Label(T("Explore music plugins"))
				b.Children(func() {
					ui.Column().Style(sty.Gap(10)).Children(func() {
						ui.Icon(iconPlug).Style(sty.Width(22), sty.Height(22), sty.TextColor(white))
						ui.Text(T("Explore music plugins")).Style(sty.FontSize(23), sty.FontWeight(sty.Bold), sty.TextColor(white))
						ui.Text(T("Connect your music world  →")).Style(sty.FontSize(13), sty.TextColor(white.Alpha(0.85)))
					})
				})
				b.OnClick(func() {
					a.open(route{page: pagePlugins, id: communityTab})
				})
				b = ui.ButtonBase().Key("tide-liked").Style(sty.Grow(1), sty.Radius(30), sty.Background(a.pal.sidebar.Alpha(0.65)), sty.Padding(24)).Label(T("My favorite music"))
				b.Children(func() {
					ui.Column().Style(sty.Gap(10)).Children(func() {
						ui.Text(T("My favorite music")).Style(sty.FontSize(22), sty.FontWeight(sty.Bold), sty.TextColor(a.pal.text))
						ui.Text(T("Keep the songs you love  →")).Style(sty.FontSize(13), sty.TextColor(a.pal.muted))
					})
				})
				b.OnClick(func() {
					a.open(route{page: pageLiked})
				})
			})
		})
	})
}

func (a *app) tideMobileWelcome() {
	c := ui.Current()
	top, bottom := a.insets()
	ui.ScrollView().Key("tide-welcome").TrackScroll(a.pageScroll).Style(sty.Grow(1), sty.MinHeight(0)).Children(func() {
		// Keep one natural-height flow in the scroller. The heading and cards
		// must not shrink against the viewport when their text wraps.
		ui.Column().Style(sty.NoShrink(true), sty.Padding(top+16, pagePad, bottom+24, pagePad)).Children(func() {
			a.homeHello(c.Now())
			a.tideMobileActions()
			a.section(T("Continue listening"))
			ui.Column().Style(sty.Radius(24), sty.Background(a.pal.sidebar.Alpha(0.5)), sty.Padding(20), sty.Gap(8)).Children(func() {
				ui.Text(T("Your music starts here")).Style(sty.FontSize(18), sty.FontWeight(sty.Bold))
				ui.Text(T("Add a music folder or install a music plugin. Your listening history will appear here.")).Style(sty.FontSize(14), sty.TextColor(a.pal.muted), sty.LineHeight(1.6))
			})
			a.section(T("Your music, your way"))
			ui.Column().Style(sty.Gap(12)).Children(func() {
				for _, item := range []struct{ title, body string }{
					{T("Local music"), T("MP3 · FLAC · Ogg · WAV · M4A\nTags, cover artwork and LRC lyrics")},
					{T("Plugin sources"), T("The mygo-music plugin community\nInstall from folders, ZIP or GitHub")},
					{T("Immersive listening"), T("Queue, favorites and synced lyrics\nNative rendering, made for music")},
				} {
					ui.Column().Style(sty.Radius(22), sty.Background(a.pal.sidebar.Alpha(0.4)), sty.Padding(20), sty.Gap(8)).Children(func() {
						ui.Text(item.title).Style(sty.FontSize(16), sty.FontWeight(sty.Bold))
						ui.Text(item.body).Style(sty.FontSize(12), sty.TextColor(a.pal.muted), sty.LineHeight(1.7))
					})
				}
			})
		})
	})
}

func (a *app) tideMobileActions() {
	ui.Column().Style(sty.Gap(12), sty.Margin(4, 0, 0, 0), sty.NoShrink(true)).Children(func() {
		ui.Column().Style(sty.Radius(28), sty.Background(sty.Hex("#f2b84b")), sty.Padding(22), sty.Gap(12)).Children(func() {
			ui.Text(T("MYTide · Feel the music")).Style(sty.FontSize(12), sty.FontWeight(sty.Bold), sty.TextColor(sty.Hex("#59471f")))
			ui.Text(T("Today sounds\nlike you")).Style(sty.FontSize(30), sty.FontWeight(sty.Bold), sty.LineHeight(1.2), sty.TextColor(sty.Hex("#282722")))
			ui.Text(T("Keep your favorite sounds close.")).Style(sty.FontSize(14), sty.TextColor(sty.Hex("#59471f")), sty.LineHeight(1.5))
			pillButton(iconPlus, T("Add a Music Folder"), sty.Hex("#282722"), white).Style(sty.AlignSelf(sty.Start), sty.Height(44), sty.MarginTop(4)).OnClick(a.addMusicFolder)
		})
		b := ui.ButtonBase().Key("tide-plugins").Style(sty.Radius(24), sty.Background(a.pal.accent), sty.Padding(20), sty.Gap(14), sty.Align(sty.Center)).Label(T("Explore music plugins"))
		b.Children(func() {
			ui.Icon(iconPlug).Style(sty.Width(24), sty.Height(24), sty.NoShrink(true), sty.TextColor(white))
			ui.Column().Style(sty.Grow(1), sty.MinWidth(0), sty.Gap(5)).Children(func() {
				ui.Text(T("Explore music plugins")).Style(sty.FontSize(20), sty.FontWeight(sty.Bold), sty.TextColor(white))
				ui.Text(T("Connect your music world  →")).Style(sty.FontSize(13), sty.TextColor(white.Alpha(0.85)), sty.LineHeight(1.45))
			})
		})
		b.OnClick(func() { a.open(route{page: pagePlugins, id: communityTab}) })
		b = ui.ButtonBase().Key("tide-liked").Style(sty.Radius(24), sty.Background(a.pal.sidebar.Alpha(0.65)), sty.Padding(20), sty.Gap(14), sty.Align(sty.Center)).Label(T("My favorite music"))
		b.Children(func() {
			ui.Icon(iconHeart).Style(sty.Width(24), sty.Height(24), sty.NoShrink(true), sty.TextColor(a.pal.muted))
			ui.Column().Style(sty.Grow(1), sty.MinWidth(0), sty.Gap(5)).Children(func() {
				ui.Text(T("My favorite music")).Style(sty.FontSize(18), sty.FontWeight(sty.Bold), sty.TextColor(a.pal.text))
				ui.Text(T("Keep the songs you love  →")).Style(sty.FontSize(13), sty.TextColor(a.pal.muted), sty.LineHeight(1.45))
			})
		})
		b.OnClick(func() { a.open(route{page: pageLiked}) })
	})
}
