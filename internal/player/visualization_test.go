package player

import (
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"

	"mygo-music/internal/music"
)

type visualizationFileSource struct {
	music.Source
	path string
}

func (s visualizationFileSource) Stream(string, string) (*music.Stream, error) {
	return &music.Stream{URL: music.FileURL(s.path)}, nil
}

// A settings change must reach a decoder that is already running and leave
// decoded samples and seeking identical to normal playback.
func TestVisualizationToggleLeavesAudioUnchanged(t *testing.T) {
	for _, name := range []string{"seek.mp3", "seek.flac", "seek.ogg"} {
		t.Run(name, func(t *testing.T) {
			data, err := os.ReadFile("testdata/" + name)
			if err != nil {
				t.Fatal(err)
			}
			baseline, err := openStream(downloaded(data), 600000)
			if err != nil {
				t.Fatal(err)
			}
			defer baseline.Close()
			path, err := filepath.Abs("testdata/" + name)
			if err != nil {
				t.Fatal(err)
			}
			p := New(func(func()) {})
			_, stream, err := p.open(visualizationFileSource{path: path}, music.Track{Duration: 600000}, "high", nil)
			if err != nil {
				t.Fatal(err)
			}
			defer stream.Close()
			_, spec := stream.source()
			b1, b2 := make([]float32, 8192), make([]float32, 8192)
			for _, on := range []bool{true, false, true} {
				p.SetVisualizationEnabled(on)
				before := slices.Clone(spec.ring)
				n1, e1 := baseline.Read(b1)
				n2, e2 := stream.Read(b2)
				if e1 != e2 || n1 != n2 || !slices.Equal(b1[:n1], b2[:n2]) {
					t.Fatal("toggle changed decoded audio")
				}
				if on == slices.Equal(before, spec.ring) {
					t.Fatalf("analysis enabled=%v, but ring updates disagree", on)
				}
			}
			p.SetVisualizationEnabled(false)
			if err := stream.SetPosition(0); err != nil {
				t.Fatal(err)
			}
			if err := baseline.SetPosition(0); err != nil {
				t.Fatal(err)
			}
			n1, _ := baseline.Read(b1)
			n2, _ := stream.Read(b2)
			if n1 != n2 || !slices.Equal(b1[:n1], b2[:n2]) {
				t.Fatal("disabled analysis changed seek")
			}
			if _, ok := spec.at(0); ok {
				t.Fatal("disabled analysis exposed stale levels")
			}
			if _, ok := spec.waveformAt(0); ok {
				t.Fatal("disabled analysis exposed stale waveform")
			}
		})
	}
}

func TestVisualizationConcurrentToggle(t *testing.T) {
	p := New(func(func()) {})
	s := newSpectrum(48000)
	s.disabled = &p.visualizationDisabled
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := range 500 {
			p.SetVisualizationEnabled(i%2 == 0)
		}
	}()
	pcm := make([]float32, 2048)
	for i := range 500 {
		s.feed(int64(i*1024), pcm)
	}
	wg.Wait()
	p.SetVisualizationEnabled(false)
	before := slices.Clone(s.ring)
	s.feed(600*1024, pcm)
	if !slices.Equal(before, s.ring) {
		t.Fatal("analysis did not stop")
	}
}
