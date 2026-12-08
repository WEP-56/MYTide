package app

import (
	"bytes"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"mygo-music/internal/lyrics"
	"os"
	"testing"
	"time"
)

// Render through the real stage, not standalone sketches. Seeking away and
// back must recover the same composition, even across a line transition.
func TestKineticStageSeek(t *testing.T) {
	a, _, _ := playingApp()
	tr := song("kinetic", "Tender Grace")
	lines := lyrics.Build("[00:00.00]Follow the tide\n[00:04.00]A humble thank you for a\n[00:09.00]Beyond the horizon", "")
	a.pl.SetLyrics(lines)
	a.settings.StageSparks = true
	for _, style := range []string{"claddagh", "fume", "sonnet", "tempera"} {
		t.Run(style, func(t *testing.T) {
			if !stageStyleAvailable(style) {
				t.Skip("hidden on mobile")
			}
			a.settings.StageStyle = style

			for _, width := range []int{960, 390} {
				wide := width == 960
				height := 520
				if !wide {
					height = 620
				}
				tt := ui.NewTester(func() {
					ui.Column().Style(sty.Grow(1), sty.Background(sty.Hex("#302828"))).Children(func() { a.stage(&tr, func() sty.Color { return sty.Hex("#edb27a") }) })
				}, float32(width), float32(height))
				render := func(ms int) []byte {
					a.pl.Hold(time.Duration(ms) * time.Millisecond)
					settled(tt)
					return bytes.Clone(tt.Image().Pix)
				}
				frame := render(7060)
				if bytes.Equal(frame, render(7580)) {
					t.Fatal("time did not change the rendered stage")
				}
				render(9400)
				// The shadow rasterizer can round an antialiased edge one level differently.
				back := render(7060)
				for i, v := range frame {
					if abs32(float32(v)-float32(back[i])) > 1 {
						t.Fatalf("%dpx: seek changed channel %d: %d -> %d", width, i, v, back[i])
					}
				}
				if dir := os.Getenv("MM_FRAMES"); wide && dir != "" {
					saveFrame(t, dir, style+".png", tt.Image())
				}
			}
		})
	}
}
func TestStageGraphemeTiming(t *testing.T) {
	gs := graphemes("か\u3099👩‍🎤é")
	if len(gs) != 3 || gs[0] != "か\u3099" || gs[1] != "👩‍🎤" {
		t.Fatalf("split user-perceived characters: %q", gs)
	}
}
