package app

import (
	"embed"
	"image/jpeg"
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"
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

func (a *app) appearanceBackdrops(c *ui.Context) {
	a.appearanceGroup(c, "backdrops", T("Player Background"), T("Choose a look for the player. Its colors follow the album cover."), func() {
		ui.Box(c).Padding(12).Children(func() {
			ui.Row(c).Role(ui.RoleRadioGroup).Label(T("Player Background")).Gap(10).Wrap().AlignItems(ui.Stretch).Children(func() {
				for i, style := range backdropStyles {
					if a.previewCard(c.Key(style.id), T(style.label), a.settings.backdropIndex() == i, backdropThumbnails()[style.id], 62) {
						a.selectBackdrop(i)
					}
				}
			})
		})
	})
}

func (a *app) appearancePlayerStyles(c *ui.Context) {
	title := T("Now Playing Style")
	a.appearanceGroup(c, "player-styles", title, T("Show the song playing as its cover, or as a record or a cassette turning as it plays"), func() {
		ui.Box(c).Padding(12).Children(func() {
			ui.Row(c).Role(ui.RoleRadioGroup).Label(title).Gap(10).Wrap().Children(func() {
				for _, style := range playerStyles {
					key := style.id
					if key == "" {
						key = "cover"
					}
					selected := a.settings.PlayerStyle == style.id
					if a.previewCard(c.Key(key), T(style.label), selected, playerThumbnails()[key], 76) && !selected {
						a.settings.PlayerStyle = style.id
						a.changed()
						if style.id != "" {
							go retroBitmaps()
						}
					}
				}
			})
		})
	})
}
func (a *app) previewCard(c *ui.Context, label string, chosen bool, bmp *ui.Bitmap, height float32) bool {
	p := a.pal
	card := ui.ButtonBase(c).Column().Width(142).Padding(8).Gap(7).Radius(16).AlignItems(ui.Stretch).Justify(ui.Start).Label(label).Role(ui.RoleRadio).Checked(chosen)
	switch {
	case chosen:
		card.Background(p.tint.Alpha(.12)).Border(1, p.tint)
	case card.Hovered():
		card.Background(p.hover).Border(1, p.hairline)
	default:
		card.Background(p.card).Border(1, p.hairline)
	}
	card.Children(func() {
		ui.Image(c, bmp).WidthPercent(100).Height(height).Fit(ui.Cover).Radius(10).AccessHidden(true)
		ui.Text(c, label).FontSize(13).FontWeight(700).Margin(0, 3, 2, 3)
	})
	return card.Clicked()
}
