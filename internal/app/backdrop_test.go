package app

import (
	"bytes"
	"encoding/json"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"image"
	"image/draw"
	"image/jpeg"
	"os"
	"path/filepath"
	"testing"
	"time"

	"mygo-music/internal/player"
)

// The drift eases in as the music plays and glides to a stop as it
// pauses; the bass swells and settles.
func TestBackdropDrifts(t *testing.T) {
	var bd backdropCache
	now := time.Unix(0, 0)
	var quiet [player.Bands]float32
	for range 120 {
		now = now.Add(backdropFrame)
		bd.step(now, true, quiet, true)
	}
	if bd.speed != 1 || bd.drift <= 0 {
		t.Fatalf("playing: speed %v, drift %v", bd.speed, bd.drift)
	}
	var loud [player.Bands]float32
	for i := range loud {
		loud[i] = 1
	}
	now = now.Add(backdropFrame)
	bd.step(now, true, loud, true)
	if bd.level.group(0, 6) <= 0.2 {
		t.Errorf("bass %v on a beat", bd.level.group(0, 6))
	}
	moving := true
	for range 120 {
		now = now.Add(backdropFrame)
		moving = bd.step(now, false, quiet, false)
	}
	if moving || bd.speed != 0 {
		t.Errorf("paused: still moving, speed %v", bd.speed)
	}
	at := bd.drift
	now = now.Add(time.Second)
	bd.step(now, false, quiet, false)
	if bd.drift != at {
		t.Error("drifted while paused")
	}
}

// With MM_FRAMES set, saves the fog of a few covers' colors as it drifts,
// and on a beat, one row a color.
func TestBackdropDriftFrames(t *testing.T) {
	dir := os.Getenv("MM_FRAMES")
	if dir == "" {
		t.Skip()
	}
	const w, h = 300, 420
	var rows []*image.RGBA
	for _, tint := range []sty.Color{sty.RGB(220, 120, 160), sty.RGB(90, 140, 220), sty.RGB(240, 200, 110)} {
		shots := []struct{ drift, bass float32 }{{0, 0}, {2, 0}, {4, 0}, {4, 0.9}}
		row := image.NewRGBA(image.Rect(0, 0, w*len(shots), h))
		for i, s := range shots {
			tt := ui.NewTester(func() {
				ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Draw(func(p *ui.Painter, r ui.Rect) { drawFog(p, r, tint, s.drift, s.bass) })
			}, float32(w), float32(h))
			tt.Frame()
			shot := tt.Image()
			draw.Draw(row, image.Rect(i*w, 0, (i+1)*w, h), shot, shot.Bounds().Min, draw.Src)
		}
		rows = append(rows, row)
	}
	out := image.NewRGBA(image.Rect(0, 0, rows[0].Bounds().Dx(), h*len(rows)))
	for i, r := range rows {
		draw.Draw(out, image.Rect(0, i*h, r.Bounds().Dx(), (i+1)*h), r, image.Point{}, draw.Src)
	}
	saveFrame(t, dir, "drift.png", out)
}

// The explicit picker wins over legacy settings. Unknown styles never reach the shader renderer.
func TestBackdropPreferences(t *testing.T) {
	for _, tc := range []struct{ saved, want string }{
		{`{}`, "default"}, {`{"fog":true}`, "fog"}, {`{"fog":true,"backdrop":"default"}`, "default"}, {`{"fog":true,"backdrop":"nebula"}`, "nebula"}, {`{"backdrop":"unknown"}`, "default"},
	} {
		var s settings
		if err := json.Unmarshal([]byte(tc.saved), &s); err != nil {
			t.Fatal(err)
		}
		if got := backdropStyles[s.backdropIndex()].id; got != tc.want {
			t.Errorf("%s: got %s, want %s", tc.saved, got, tc.want)
		}
	}
}

func TestBackdropPrograms(t *testing.T) {
	for _, style := range backdropStyles[2:] {
		t.Run(style.id, func(t *testing.T) {
			paint := func(drift float32) *image.RGBA {
				return ui.NewTester(func() {
					ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Draw(func(p *ui.Painter, r ui.Rect) { style.draw(p, r, sty.RGB(56, 127, 191), drift, 0.4, 0.3, 0.2) })
				}, float32(40), float32(24)).Image()
			}
			a, b := paint(1), paint(4)
			if bytes.Equal(a.Pix, b.Pix) {
				t.Fatal("background produced identical frames")
			}
		})
	}
}

// Set MYTIDE_BACKDROP_THUMBS to the thumbnail asset directory to refresh the stills.
func TestExportBackdropThumbnails(t *testing.T) {
	dir := os.Getenv("MYTIDE_BACKDROP_THUMBS")
	if dir == "" {
		t.Skip("thumbnail export")
	}
	samples := map[string]sty.Color{
		"default": sty.Hex("#78859b"), "fog": sty.Hex("#719fcd"), "caustics": sty.Hex("#389fba"),
		"aurora": sty.Hex("#52bf9e"), "nebula": sty.Hex("#9a70d1"), "horizon": sty.Hex("#b77b9b"),
	}
	for _, style := range backdropStyles {
		tint, ok := samples[style.id]
		if !ok {
			t.Fatalf("missing sample tint for %s", style.id)
		}
		img := ui.NewTester(func() {
			ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Draw(func(p *ui.Painter, r ui.Rect) {
				if style.id != "default" {
					style.draw(p, r, tint, 4.5, 0.38, 0.28, 0.18)
					return
				}
				// The desktop backdrop's two soft highlights, at thumbnail scale.
				p.Fill(r, tint.Mix(sty.Hex("#1d1c19"), 0.72), 0)
				k := r.W / 960
				p.Fill(ui.Rect{X: -130 * k, Y: -160 * k, W: 560 * k, H: 560 * k}, white.Alpha(.045), 280*k)
				p.Fill(ui.Rect{X: r.W - 520*k, Y: r.H - 430*k, W: 640 * k, H: 640 * k}, white.Alpha(.065), 320*k)
			})
		}, float32(288), float32(144)).Image()
		f, err := os.Create(filepath.Join(dir, style.id+".jpg"))
		if err != nil {
			t.Fatal(err)
		}
		err = jpeg.Encode(f, img, &jpeg.Options{Quality: 92})
		closeErr := f.Close()
		if err != nil {
			t.Fatal(err)
		}
		if closeErr != nil {
			t.Fatal(closeErr)
		}
	}
}
