package app

import (
	"embed"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
	"math"
	"sync"
)

//go:embed backdrops/*.kage
var backdropSources embed.FS

type backdropStyle struct {
	id, label string
	program   func() *shader.Shader
}

// Compile only the background that is actually opened, never all of them on launch.
func backdropProgram(id string) func() *shader.Shader {
	return sync.OnceValue(func() *shader.Shader {
		read := func(name string) string {
			b, err := backdropSources.ReadFile("backdrops/" + name + ".kage")
			if err != nil {
				panic(err)
			}
			return string(b)
		}
		return shader.MustCompile(read("common") + "\n" + read(id))
	})
}

var backdropStyles = []backdropStyle{
	{"default", N("Default Background"), nil},
	{"fog", N("Fog Backdrop"), nil},
	{"caustics", N("Tidal Caustics"), backdropProgram("caustics")},
	{"aurora", N("Aurora Silk"), backdropProgram("aurora")},
	{"nebula", N("Nebula Drift"), backdropProgram("nebula")},
	{"horizon", N("Velvet Horizon"), backdropProgram("horizon")},
}

func (s *settings) backdropIndex() int {
	// Before the picker, Fog was the only opt-in style.
	if s.Backdrop == "" && s.Fog {
		return 1
	}
	for i, style := range backdropStyles {
		if s.Backdrop == style.id {
			return i
		}
	}
	return 0
}

func (a *app) selectBackdrop(i int) {
	if i == a.settings.backdropIndex() {
		return
	}
	a.settings.Backdrop, a.settings.Fog = backdropStyles[i].id, false
	if i == 0 {
		a.backdropCache = backdropCache{}
	}
	a.changed()
}

func (style backdropStyle) draw(p *ui.Painter, r ui.Rect, tint sty.Color, drift, bass, mid, treble float32) {
	if style.id == "fog" {
		drawFog(p, r, tint, drift, bass)
		return
	}
	deep, fog := fogColors(tint)
	h, s, _ := hsv(float64(tint.R)/255, float64(tint.G)/255, float64(tint.B)/255)
	a, b, glow := hsvColor(h, s*0.5, 0.76), hsvColor(h, s*0.5, 0.52), sty.RGB(230, 235, 245)
	if s > 0.12 {
		s = min(max(s*1.3, 0.6), 0.85)
		a = hsvColor(math.Mod(h+26, 360), min(s*0.78, 0.82), 0.78)
		b = hsvColor(math.Mod(h+330, 360), min(s*0.85, 0.86), 0.56)
		glow = hsvColor(math.Mod(h+12, 360), min(s*0.36, 0.42), 0.96)
	}
	style.program().Draw(p, r, shader.Options{Uniforms: map[string]any{
		"Time": drift, "Bass": min(bass, 1), "Mid": min(mid, 1), "Treble": min(treble, 1),
		"Deep": deep, "Fog": fog, "ShiftA": a, "ShiftB": b, "Glow": glow,
	}})
}
