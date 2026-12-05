package app

import (
	"math"
	"mygo-music/internal/player"
	"time"
)

const scopeKnots = 48
const maxProgressPoints = scopeKnots + 2

type progressScope struct {
	line [scopeKnots]float32
	peak float32
	last time.Time
}

// Trigger on a rising crossing, preferring the one most like the previous
// displayed trace. This moves the sampling window, never the playhead. A
// broad impulse is kept, but a different guitar overtone needn't move the
// whole trace sideways on every update.
func (s *progressScope) update(trace player.Waveform, now time.Time) {
	var smooth [len(trace)]float32
	var mean float32
	for _, v := range trace {
		mean += float32(v)
	}
	mean /= float32(len(trace))
	for i, v := range trace {
		prev, next := trace[max(0, i-1)], trace[min(len(trace)-1, i+1)]
		smooth[i] = ((float32(prev)+2*float32(v)+float32(next))*.25 - mean) / 127
	}
	const stride = 2
	best := float32(-math.MaxFloat32)
	start := 0
	for i := 1; i <= len(trace)-scopeKnots*stride; i++ {
		if smooth[i-1] > 0 || smooth[i] <= 0 {
			continue
		}
		var dot, power float32
		for j, old := range s.line {
			v := smooth[i+j*stride]
			dot += old * v
			power += v * v
		}
		score := dot / float32(math.Sqrt(float64(power+.0001)))
		if score > best {
			best = score
			start = i
		}
	}
	dt := float32(now.Sub(s.last).Seconds())
	if s.last.IsZero() {
		dt = 1.0 / 30
	}
	dt = bounded(dt, 0, .08)
	s.last = now
	s.peak = 0
	for i, old := range s.line {
		v := (smooth[start+i*stride] + smooth[start+i*stride+1]) * .5
		v = bounded(v, -1, 1)
		v *= 1.55 - .55*abs32(v)
		// Fast attack, slower release, and a slew limit on reversals: even two
		// unrelated PCM windows can't fling a crest across the whole track.
		rate := float32(12)
		if old*v >= 0 && abs32(v) > abs32(old) {
			rate = 23
		}
		delta := (v - old) * min(1, dt*rate)
		s.line[i] = old + bounded(delta, -dt*11, dt*11)
		s.peak = max(s.peak, abs32(s.line[i]))
	}
}
