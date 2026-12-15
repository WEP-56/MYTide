package wallpaper

import (
	"context"
	"errors"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

type fakeDesktop struct {
	p                             Picture
	writes                        []string
	missing, failAfterWrite, deny bool
	primary                       string
}

func (d *fakeDesktop) Read(device string) (Picture, error) {
	if d.missing || device != "" && device != d.p.Device {
		return Picture{}, errors.New("monitor missing")
	}
	if device == "" && d.primary != "" {
		return Picture{Device: d.primary}, nil
	}
	return d.p, nil
}

func (d *fakeDesktop) Set(device, path string) error {
	if d.deny || d.p.Device != device || device == "" {
		return errors.New("denied")
	}
	d.writes = append(d.writes, path)
	d.p.Path = path
	if d.failAfterWrite {
		return errors.New("interrupted")
	}
	return nil
}

func fixture(t *testing.T) (string, *fakeDesktop) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "original.jpg")
	if err := os.WriteFile(path, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	return filepath.Join(t.TempDir(), "wallpaper"), &fakeDesktop{p: Picture{Device: "display-A", Position: 4, Path: path}}
}

func beginTest(t *testing.T, dir string, desk Desktop) *Lease {
	t.Helper()
	l, err := Begin(dir, desk)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func sendFrame(t *testing.T, l *Lease, d *fakeDesktop) error {
	t.Helper()
	path, err := l.Stage(image.NewRGBA(image.Rect(0, 0, 12, 8)))
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(path)
	return l.Apply(d, path)
}

func TestRecoverySurvivesFrameRotationAndRestart(t *testing.T) {
	dir, d := fixture(t)
	before := d.p
	l := beginTest(t, dir, d)
	if len(d.writes) != 0 {
		t.Fatal("switched before a frame was ready")
	}
	for i := 0; i < 7; i++ {
		if err := sendFrame(t, l, d); err != nil {
			t.Fatal(err)
		}
		if got := d.p.Path; got != l.slot(i%2) {
			t.Fatalf("frame %d: %s", i, got)
		}
	}
	f, err := os.Open(d.p.Path)
	if err != nil {
		t.Fatal(err)
	}
	config, err := png.DecodeConfig(f)
	f.Close()
	if err != nil || config.Width != 12 || config.Height != 8 {
		t.Fatalf("bad frame %+v %v", config, err)
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 3 {
		t.Fatalf("unbounded files %v: %v", entries, err)
	}
	// A fresh process knows only the journal location.
	if err := Recover(dir, d); err != nil {
		t.Fatal(err)
	}
	if err := Recover(dir, d); err != nil {
		t.Fatal(err)
	}
	if d.p != before || len(d.writes) != 8 {
		t.Fatalf("restore %+v", d.writes)
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 0 {
		t.Fatalf("leaked %v: %v", entries, err)
	}
}

func TestRejectUnrecoverableBackgrounds(t *testing.T) {
	for _, edit := range []func(*Picture){
		func(p *Picture) { p.Dynamic = true },
		func(p *Picture) { p.Position = 5 },
		func(p *Picture) { p.Position = 0 },
		func(p *Picture) { p.Position = 1 },
		func(p *Picture) { p.Path = "" },
		func(p *Picture) { p.Path += ".missing" },
		func(p *Picture) { p.Device = "" },
	} {
		dir, d := fixture(t)
		edit(&d.p)
		if _, err := Begin(dir, d); !errors.Is(err, ErrUnsupported) {
			t.Fatalf("accepted %+v: %v", d.p, err)
		}
		if len(d.writes) != 0 {
			t.Fatal("overwrote unsupported wallpaper")
		}
	}
}

func TestExternalSettingsWinEvenAfterCrash(t *testing.T) {
	for _, edit := range []func(*Picture){
		func(p *Picture) { p.Path += ".external" },
		func(p *Picture) { p.Position = 2 },
		func(p *Picture) { p.Dynamic = true },
	} {
		dir, d := fixture(t)
		l := beginTest(t, dir, d)
		if err := sendFrame(t, l, d); err != nil {
			t.Fatal(err)
		}
		edit(&d.p)
		wanted := d.p
		if err := sendFrame(t, l, d); !errors.Is(err, ErrChanged) {
			t.Fatalf("external settings ignored: %v", err)
		}
		if err := Recover(dir, d); !errors.Is(err, ErrChanged) {
			t.Fatalf("startup would take control again: %v", err)
		}
		if d.p != wanted || len(d.writes) != 1 {
			t.Fatalf("overwrote external choice: %+v", d.writes)
		}
		if wanted.Path == l.current {
			if _, err := os.Stat(wanted.Path); err != nil {
				t.Fatal("deleted externally selected wallpaper")
			}
		}
	}
}

func TestRecoverFailedWriteAndDisconnectedDisplay(t *testing.T) {
	dir, d := fixture(t)
	before := d.p
	l := beginTest(t, dir, d)
	d.failAfterWrite = true
	if err := sendFrame(t, l, d); err == nil {
		t.Fatal("ignored interrupted write")
	}
	d.failAfterWrite = false
	d.missing = true
	if err := Recover(dir, d); !errors.Is(err, ErrRestore) {
		t.Fatal(err)
	}
	d.missing = false
	d.deny = true
	if err := Recover(dir, d); !errors.Is(err, ErrRestore) {
		t.Fatal(err)
	}
	d.deny = false
	d.primary = "display-B"
	if err := Recover(dir, d); err != nil || d.p != before {
		t.Fatalf("did not restore original monitor: %+v %v", d.p, err)
	}
}

func TestDoNotRetargetWhenPrimaryChanges(t *testing.T) {
	dir, d := fixture(t)
	l := beginTest(t, dir, d)
	d.primary = "display-B"
	if err := sendFrame(t, l, d); !errors.Is(err, ErrPrimaryChanged) {
		t.Fatalf("changed primary ignored: %v", err)
	}
	if len(d.writes) != 0 {
		t.Fatal("unexpected desktop modification")
	}
}

func TestNeverWriteWithoutKnownOriginal(t *testing.T) {
	dir, d := fixture(t)
	l := beginTest(t, dir, d)
	l.InFlight = true
	if err := l.save(); err != nil {
		t.Fatal(err)
	}
	if err := Recover(dir, d); err != nil || len(d.writes) != 0 {
		t.Fatal("rollback before first write changed the system")
	}
	if err := os.WriteFile(filepath.Join(dir, record), []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Begin(dir, d); !errors.Is(err, ErrRestore) {
		t.Fatal("corrupt journal ignored")
	}
	if len(d.writes) != 0 {
		t.Fatal("wrote on top of corrupt journal")
	}
}

func TestReapplyingOlderPictureCountsAsOverride(t *testing.T) {
	dir, d := fixture(t)
	l := beginTest(t, dir, d)
	for i := 0; i < 2; i++ {
		if err := sendFrame(t, l, d); err != nil {
			t.Fatal(err)
		}
	}
	d.p.Path = d.writes[0]
	if err := Recover(dir, d); !errors.Is(err, ErrChanged) {
		t.Fatalf("older selection overridden: %v", err)
	}
	if len(d.writes) != 2 {
		t.Fatal("replaced explicit settings choice")
	}
	if _, err := os.Stat(d.p.Path); err != nil {
		t.Fatal("deleted selected image")
	}
}

func TestRecoverWhenSetFailsBeforeChange(t *testing.T) {
	dir, d := fixture(t)
	before := d.p
	l := beginTest(t, dir, d)
	if err := sendFrame(t, l, d); err != nil {
		t.Fatal(err)
	}
	d.deny = true
	if err := sendFrame(t, l, d); err == nil {
		t.Fatal("expected second update failure")
	}
	d.deny = false
	if err := Recover(dir, d); err != nil || d.p != before {
		t.Fatalf("previous active slot not restored: %+v %v", d.p, err)
	}
}

func TestWallpaperLeaseCancelsStageAndCleansInterruptedWarmFrame(t *testing.T) {
	dir, d := fixture(t)
	l := beginTest(t, dir, d)
	background := d.p.Path
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if path, err := l.StageContext(ctx, image.NewRGBA(image.Rect(0, 0, 80, 80))); path != "" || !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled stage: %s %v", path, err)
	}
	orphan, err := l.Stage(image.NewRGBA(image.Rect(0, 0, 22, 33)))
	if err != nil {
		t.Fatal(err)
	}
	beginTest(t, dir, d)
	if _, err := os.Stat(orphan); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("new lease retained unreferenced speculative file")
	}
	if d.p.Path != background || len(d.writes) != 0 {
		t.Fatal("speculative stage changed Windows settings")
	}
}
