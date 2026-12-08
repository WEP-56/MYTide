package app

import (
	"embed"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"image/jpeg"
	"strings"
	"sync"
)

// The settings page shows captured stills rather than starting six renderers.
//
//go:embed backdrops/thumbnails/*.jpg playerstyles/thumbnails/*.jpg
var thumbnailFiles embed.FS

func thumbnailSet(dir string) func() map[string]*ui.Bitmap {
	return sync.OnceValue(func() map[string]*ui.Bitmap {
		entries, err := thumbnailFiles.ReadDir(dir)
		if err != nil {
			panic(err)
		}
		images := make(map[string]*ui.Bitmap, len(entries))
		for _, e := range entries {
			f, err := thumbnailFiles.Open(dir + "/" + e.Name())
			if err != nil {
				panic(err)
			}
			img, err := jpeg.Decode(f)
			f.Close()
			if err != nil {
				panic(err)
			}
			images[strings.TrimSuffix(e.Name(), ".jpg")] = ui.NewBitmap(img)
		}
		return images
	})
}

var backdropThumbnails = thumbnailSet("backdrops/thumbnails")
var playerThumbnails = thumbnailSet("playerstyles/thumbnails")

func (a *app) appearanceBackdrops() {
	a.appearanceGroup("backdrops", T("Player Background"), T("Choose a look for the player. Its colors follow the album cover."), func() {
		ui.Box().Style(sty.Padding(12)).Children(func() {
			ui.Row().Role(ui.RoleRadioGroup).Label(T("Player Background")).Style(sty.Gap(10), sty.Wrap(true), sty.Align(sty.Stretch)).Children(func() {
				for i, style := range backdropStyles {
					a.previewCard(T(style.label), func() bool { a.settingsRev.Get(); return a.settings.backdropIndex() == i }, backdropThumbnails()[style.id], 62).OnClick(func() { a.selectBackdrop(i) })
				}
			})
		})
	})
}

func (a *app) appearancePlayerStyles() {
	title := T("Now Playing Style")
	a.appearanceGroup("player-styles", title, T("Show the song playing as its cover, or as a record or a cassette turning as it plays"), func() {
		ui.Box().Style(sty.Padding(12)).Children(func() {
			ui.Row().Role(ui.RoleRadioGroup).Label(title).Style(sty.Gap(10), sty.Wrap(true)).Children(func() {
				for _, style := range playerStyles {
					key := style.id
					if key == "" {
						key = "cover"
					}
					a.previewCard(T(style.label), func() bool { a.settingsRev.Get(); return a.settings.PlayerStyle == style.id }, playerThumbnails()[key], 76).OnClick(func() {
						a.settings.PlayerStyle = style.id
						a.changed()
						if style.id == "vinyl" {
							go vinylBitmaps()
						}
						if style.id == "cassette" {
							go cassetteBitmaps()
						}
					})
				}
			})
		})
	})
}
func (a *app) previewCard(label string, chosen func() bool, bmp *ui.Bitmap, height float32) ui.Element {
	p := a.pal
	card := ui.ButtonBase().Style(sty.Direction(sty.Vertical), sty.Width(142), sty.Padding(8), sty.Gap(7), sty.Radius(16), sty.Align(sty.Stretch), sty.Justify(sty.Start)).Label(label).Role(ui.RoleRadio).Checked(chosen)
	card.Style(sty.BorderWidth(1), sty.BorderColor(func() sty.Color {
		if chosen() {
			return p.tint
		}
		return p.hairline
	}), sty.Background(func() sty.Color {
		if chosen() {
			return p.tint.Alpha(.12)
		}
		return p.card
	}), sty.Dynamic(func() sty.Attr {
		color := p.hover
		if chosen() {
			color = p.tint.Alpha(.12)
		}
		return sty.Hover(sty.Background(color))
	}))
	card.Children(func() {
		ui.Image(bmp).Fit(ui.Cover).Style(sty.Width(sty.Percent(100)), sty.Height(height), sty.Radius(10)).AccessHidden(true)
		ui.Text(label).Style(sty.FontSize(13), sty.FontWeight(700), sty.Margin(0, 3, 2, 3))
	})
	return card
}
