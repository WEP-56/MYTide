package app

import (
	"image"
	"image/jpeg"
	"mygo-music/internal/i18n"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

// Choosing a style for Now Playing in the settings shows the song playing
// in it, and choosing Cover goes back to the cover.
func TestChoosePlayerStyle(t *testing.T) {
	a := newTestApp()
	old := ui.NewTester(a.embeddedSettingsPage, 780, 800)
	if old.HasText(T("Now Playing Style")) {
		t.Fatal("General still has the style picker")
	}
	a.settings.PlayerStyle = "cassette"
	a.open(route{page: pageAppearance})
	tt := ui.NewTester(a.appearancePage, 1000, 900)
	settled(tt)
	tt.Scroll(600, 700, 0, 900)
	settled(tt)
	for _, c := range []struct{ item, want string }{{"Vinyl", "vinyl"}, {"Cover", ""}, {"Cassette", "cassette"}} {
		clickSettingRole(t, tt, ui.RoleRadio, T(c.item))
		tt.Frame()
		if a.settings.PlayerStyle != c.want {
			t.Errorf("chose %s: style %q, want %q", c.item, a.settings.PlayerStyle, c.want)
		}
	}
	if dir := os.Getenv("MM_FRAMES"); dir != "" {
		i18n.SetLanguage(i18n.Chinese)
		defer i18n.SetLanguage(i18n.English)
		tt.SetDark(true)
		settled(tt)
		group, ok := tt.AccessByRole(ui.RoleRadioGroup, T("Now Playing Style"))
		if !ok {
			t.Fatal("no style group")
		}
		r := group.Bounds
		saveFrame(t, dir, "player-style-picker.png", tt.Image().SubImage(image.Rect(int(r.X)-20, int(r.Y)-62, int(r.X)+472, int(r.Y+r.H)+20)))
	}
}

// Flung to the left, a retro player flies off for the next song, as the
// cover does.
func TestFlingRetroPlayer(t *testing.T) {
	for _, style := range playerStyles[1:] {
		a, tt, r := coverApp(t)
		a.settings.PlayerStyle = style.id
		settled(tt)
		drag(tt, r, -r.W*0.8, 0)
		if id := a.pl.Current().ID; id != "3" {
			t.Errorf("%s flung left: playing %s", style.id, id)
		}
	}
}

// Set MYTIDE_PLAYER_STYLE_THUMBS to refresh the cards from the actual player UI.
func TestExportPlayerStyleStills(t *testing.T) {
	dir := os.Getenv("MYTIDE_PLAYER_STYLE_THUMBS")
	if dir == "" {
		t.Skip("thumbnail export")
	}
	a := newTestApp()
	tr := song("preview", "Sundown", "MYTide")
	pal := artPalByKind(kindHorizon)
	cover := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Draw(func(p *ui.Painter, r ui.Rect) { drawCoverArt(p, r, kindHorizon, pal, 0) })
	}, 224, 224).Image()
	art := &artwork{bmp: ui.NewBitmap(cover), tint: pal.accent}
	for _, style := range playerStyles {
		img := ui.NewTester(func(c *ui.Context) {
			ui.Box(c).Fill().Background(ui.Hex("#333640")).Center().Children(func() {
				side := float32(150)
				if style.id == "cassette" {
					side = 206
				}
				ui.Box(c).Size(side, side).Children(func() {
					if style.id == "" {
						artImage(c, art.bmp, 10, 1)
					} else {
						a.retroPlayer(c, style.id, &tr, art, side, art.tint)
					}
				})
			})
		}, 288, 176).Image()
		name := style.id
		if name == "" {
			name = "cover"
		}
		f, err := os.Create(filepath.Join(dir, name+".jpg"))
		if err != nil {
			t.Fatal(err)
		}
		err = jpeg.Encode(f, img, &jpeg.Options{Quality: 94})
		closeErr := f.Close()
		if err != nil {
			t.Fatal(err)
		}
		if closeErr != nil {
			t.Fatal(closeErr)
		}
	}
}
