package wallpaper

import (
	"errors"
	"image"
	"os"
	"path/filepath"
	"testing"
)

type monitorDesk struct {
	primary  string
	pictures map[string]Picture
	detached map[string]bool
	failRead map[string]error
	writes   []Picture
}

func (d *monitorDesk) Read(device string) (Picture, error) {
	if device == "" {
		device = d.primary
	}
	if err := d.failRead[device]; err != nil {
		return Picture{}, err
	}
	if d.detached[device] {
		return Picture{}, ErrDetached
	}
	p, ok := d.pictures[device]
	if !ok {
		return Picture{}, ErrNotReady
	}
	return p, nil
}
func (d *monitorDesk) Set(device, path string) error {
	p, err := d.Read(device)
	if device == "" || err != nil {
		return errors.New("must write exact attached monitor")
	}
	p.Path = path
	d.writes = append(d.writes, p)
	d.pictures[device] = p
	return nil
}
func monitorFixture(t *testing.T) (string, *monitorDesk) {
	t.Helper()
	root := t.TempDir()
	d := &monitorDesk{primary: "A", pictures: map[string]Picture{}, detached: map[string]bool{}, failRead: map[string]error{}}
	for _, device := range []string{"A", "B"} {
		path := filepath.Join(root, device+".jpg")
		if err := os.WriteFile(path, []byte(device), 0600); err != nil {
			t.Fatal(err)
		}
		d.pictures[device] = Picture{Device: device, Path: path, Position: 4}
	}
	return filepath.Join(root, "managed"), d
}
func takeMonitor(t *testing.T, dir string, d *monitorDesk) *Lease {
	t.Helper()
	l := beginTest(t, dir, d)
	if err := sendToDesktop(t, l, d); err != nil {
		t.Fatal(err)
	}
	return l
}
func sendToDesktop(t *testing.T, l *Lease, d Desktop) error {
	t.Helper()
	path, err := l.Stage(image.NewRGBA(image.Rect(0, 0, 12, 8)))
	if err != nil {
		return err
	}
	defer os.Remove(path)
	return l.Apply(d, path)
}
func TestLeaseFollowsAttachedPrimaryA_B_A(t *testing.T) {
	dir, d := monitorFixture(t)
	a, b := d.pictures["A"], d.pictures["B"]
	l := takeMonitor(t, dir, d)
	d.primary = "B"
	if err := sendToDesktop(t, l, d); !errors.Is(err, ErrPrimaryChanged) {
		t.Fatalf("allowed stale stage to retarget: %v", err)
	}
	if d.pictures["B"] != b || len(d.writes) != 1 {
		t.Fatal("staged old-frame touched new primary")
	}
	takeMonitor(t, dir, d)
	if d.pictures["A"] != a || d.writes[1].Device != "A" || d.writes[2].Device != "B" {
		t.Fatalf("did not restore A before B: %+v", d.writes)
	}
	d.primary = "A"
	takeMonitor(t, dir, d)
	if d.pictures["B"] != b || d.writes[3].Device != "B" {
		t.Fatalf("B not restored upon primary return: %+v", d.writes)
	}
	if err := Recover(dir, d); err != nil || d.pictures["A"] != a || d.pictures["B"] != b {
		t.Fatalf("exit did not restore both: %v", err)
	}
}
func TestLeaseUnplugAndReconnectSecondary(t *testing.T) {
	dir, d := monitorFixture(t)
	a, b := d.pictures["A"], d.pictures["B"]
	l := takeMonitor(t, dir, d)
	active := d.pictures["A"].Path
	d.primary = "B"
	d.detached["A"] = true
	takeMonitor(t, dir, d)
	if _, err := os.Stat(filepath.Join(dir, parkedName(a.Device))); err != nil {
		t.Fatalf("old lease not parked: %v", err)
	}
	if !same(active, l.current) {
		t.Fatal("wrong lease")
	}
	if _, err := os.Stat(active); err != nil {
		t.Fatal("removed detached monitor's selected file")
	}
	if len(d.writes) != 2 || d.writes[1].Device != "B" {
		t.Fatal("wrote to detached display or all displays")
	}
	d.detached["A"] = false
	if err := RecoverParked(dir, d); err != nil {
		t.Fatal(err)
	}
	if d.pictures["A"] != a || d.pictures["B"] == b || d.writes[2].Device != "A" {
		t.Fatal("reattach touched the active primary")
	}
	if err := Recover(dir, d); err != nil || d.pictures["B"] != b {
		t.Fatal(err)
	}
}
func TestLeaseUnplugThenDisabledStartupAndUserOverride(t *testing.T) {
	dir, d := monitorFixture(t)
	l := takeMonitor(t, dir, d)
	a := d.pictures["A"]
	d.primary = "B"
	d.detached["A"] = true
	if err := Recover(dir, d); err != nil {
		t.Fatal(err)
	} // quits with old display absent
	d.detached["A"] = false
	a.Path = filepath.Join(dir, "user.png")
	d.pictures["A"] = a
	if err := Recover(dir, d); err != nil {
		t.Fatal(err)
	} // starts even though disabled
	if len(d.writes) != 1 || d.pictures["A"] != a {
		t.Fatal("overwrote external choice on reconnected monitor")
	}
	if _, err := os.Stat(filepath.Join(dir, parkedName(l.Original.Device))); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("left obsolete lease")
	}
}
func TestLeaseCannotParkTransientOrRecaptureMissingOriginal(t *testing.T) {
	dir, d := monitorFixture(t)
	l := takeMonitor(t, dir, d)
	d.primary = "B"
	d.failRead["A"] = ErrNotReady
	if _, err := Begin(dir, d); !errors.Is(err, ErrNotReady) {
		t.Fatalf("allowed B while A uncertain: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, record)); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, parkedName("A"))); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("parked on generic transient COM error")
	}
	delete(d.failRead, "A")
	d.detached["A"] = true
	takeMonitor(t, dir, d)
	d.detached["A"] = false
	d.primary = "A"
	if err := os.Remove(l.Original.Path); err != nil {
		t.Fatal(err)
	}
	if _, err := Begin(dir, d); !errors.Is(err, ErrRestore) {
		t.Fatalf("reacquired a managed A picture as original: %v", err)
	}
	if len(d.writes) != 3 || !same(d.pictures["A"].Path, l.current) {
		t.Fatal("unsafe A recovery")
	}
	if _, err := os.Stat(filepath.Join(dir, parkedName("A"))); err != nil {
		t.Fatal("discarded pending recovery")
	}
}

func TestLeaseRejectsAnInheritedManagedImageAsOriginal(t *testing.T) {
	dir, d := monitorFixture(t)
	l := takeMonitor(t, dir, d)
	d.primary = "B"
	d.detached["A"] = true
	b := d.pictures["B"]
	b.Path = l.current
	d.pictures["B"] = b
	if _, err := Begin(dir, d); !errors.Is(err, ErrRestore) {
		t.Fatalf("adopted an inherited lease image: %v", err)
	}
	if len(d.writes) != 1 {
		t.Fatal("wrote to a display whose original could not be verified")
	}
}
