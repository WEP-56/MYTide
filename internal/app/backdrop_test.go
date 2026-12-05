package app

import (
	"bytes"
	"encoding/json"
	"image"
	"image/draw"
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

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
	for _, tint := range []ui.Color{ui.RGB(220, 120, 160), ui.RGB(90, 140, 220), ui.RGB(240, 200, 110)} {
		shots := []struct{ drift, bass float32 }{{0, 0}, {2, 0}, {4, 0}, {4, 0.9}}
		row := image.NewRGBA(image.Rect(0, 0, w*len(shots), h))
		for i, s := range shots {
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Box(c).Fill().Draw(func(p *ui.Painter, r ui.Rect) { drawFog(p, r, tint, s.drift, s.bass) })
			}, w, h)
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
				return ui.NewTester(func(c *ui.Context) {
					ui.Box(c).Fill().Draw(func(p *ui.Painter, r ui.Rect) { style.draw(p, r, ui.RGB(56, 127, 191), drift, 0.4, 0.3, 0.2) })
				}, 40, 24).Image()
			}
			a, b := paint(1), paint(4)
			if bytes.Equal(a.Pix, b.Pix) {
				t.Fatal("background produced identical frames")
			}
		})
	}
}
