package davsync

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRemovalSurvivesStaleSnapshotsAndReinstall(t *testing.T) {
	old := fixture()
	inv := NewInventory(filepath.Join(t.TempDir(), "inventory.json"))
	if err := inv.Remember(old); err != nil {
		t.Fatal(err)
	}
	if err := inv.Mark(old.Entries[0], true); err != nil {
		t.Fatal(err)
	}
	removed, err := inv.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	old.Entries[0].Auth.Generation = 999
	for _, pair := range [][2]Document{{old, removed}, {removed, old}} {
		m, err := Merge(pair[0], pair[1])
		if err != nil || !m.Entries[0].Deleted() || m.Entries[0].Auth != nil {
			t.Fatal("stale snapshot revived deletion", m, err)
		}
	}
	reopened := NewInventory(inv.path)
	persisted, err := reopened.Snapshot()
	if err != nil || !persisted.Entries[0].Deleted() {
		t.Fatal("restart forgot deletion", err)
	}
	bytes, _ := os.ReadFile(inv.path)
	if strings.Contains(string(bytes), "private-session") {
		t.Fatal("inventory contains credentials")
	}
	if err := reopened.Mark(old.Entries[0], false); err != nil {
		t.Fatal(err)
	}
	installed, _ := reopened.Snapshot()
	m, err := Merge(removed, installed)
	if err != nil || m.Entries[0].Deleted() || m.Entries[0].Presence.Generation != 2 {
		t.Fatal("explicit reinstall did not win", err)
	}
	m, err = Merge(m, old)
	if err != nil || m.Entries[0].Auth != nil || m.Entries[0].Deleted() {
		t.Fatal("old incarnation's account returned", err)
	}
	empty, err := Merge(m, Document{Version: 1})
	if err != nil || len(empty.Entries) != 1 || empty.Entries[0].Deleted() {
		t.Fatal("empty device became deletion", err)
	}
}

func TestConcurrentRemovalWinsAndMergeConverges(t *testing.T) {
	a, b := NewInventory(""), NewInventory("")
	e := Entry{ID: "p", Repo: "owner/p", Version: "v1"}
	a.Mark(e, true)
	b.Mark(e, false)
	removed, _ := a.Snapshot()
	installed, _ := b.Snapshot()
	legacy := Document{Version: 1, Entries: []Entry{e}}
	var digest string
	for _, order := range [][]Document{{legacy, removed, installed}, {removed, installed, legacy}, {installed, legacy, removed}} {
		state := Document{Version: 1}
		for _, d := range order {
			var err error
			state, err = Merge(state, d)
			if err != nil {
				t.Fatal(err)
			}
		}
		if !state.Entries[0].Deleted() {
			t.Fatal("concurrent install overrode removal")
		}
		if digest != "" && Digest(state) != digest {
			t.Fatal("merge depends on snapshot order")
		}
		digest = Digest(state)
	}
}

func TestInventoryWriteFailureDoesNotForgetPriorState(t *testing.T) {
	path := filepath.Join(t.TempDir(), "inventory.json")
	i := NewInventory(path)
	e := Entry{ID: "p", Repo: "owner/p", Version: "v1"}
	if err := i.Mark(e, false); err != nil {
		t.Fatal(err)
	}
	i.path = t.TempDir() // cannot replace a directory with a state file
	if err := i.Mark(e, true); err == nil {
		t.Fatal("write failure was ignored")
	}
	d, err := i.Snapshot()
	if err != nil || d.Entries[0].Deleted() {
		t.Fatal("failed write mutated state")
	}
	reopened := NewInventory(path)
	d, err = reopened.Snapshot()
	if err != nil || d.Entries[0].Deleted() {
		t.Fatal("failed write changed disk")
	}
}

func TestRemovalRequiresNewDocumentVersion(t *testing.T) {
	d := Document{Version: 1, Entries: []Entry{{ID: "p", Presence: &Presence{Generation: 1, Event: NewEvent(), Deleted: true}}}}
	if d.Validate() == nil {
		t.Fatal("old clients would ignore a deletion")
	}
	d.Version = 2
	sealed, err := Seal(d, "pass")
	if err != nil {
		t.Fatal(err)
	}
	restored, err := Open(sealed, "pass")
	if err != nil || !restored.Entries[0].Deleted() {
		t.Fatal("deletion did not round trip", err)
	}
}
