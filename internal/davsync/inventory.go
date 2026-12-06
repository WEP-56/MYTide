package davsync

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"sync"
)

// Inventory survives uninstalls and restarts. It contains origins and presence
// events only, never authentication values. An empty path is an in-memory store.
type Inventory struct {
	mu     sync.Mutex
	path   string
	loaded bool
	doc    Document
}

func NewInventory(path string) *Inventory { return &Inventory{path: path, doc: Document{Version: 1}} }
func (i *Inventory) load() error {
	if i.loaded {
		return nil
	}
	if i.path != "" {
		b, err := os.ReadFile(i.path)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		if err == nil {
			if err = json.Unmarshal(b, &i.doc); err != nil {
				return err
			}
			if err = i.doc.Validate(); err != nil {
				return err
			}
		}
	}
	i.loaded = true
	return nil
}
func metadata(d Document) Document {
	d.SearchHistory = nil
	d.Listening = nil // playback bookmarks have a separate per-connection store
	d.Entries = slices.Clone(d.Entries)
	for at, e := range d.Entries {
		e.Auth = nil
		if e.Presence != nil {
			p := *e.Presence
			e.Presence = &p
		}
		d.Entries[at] = e
	}
	return d
}
func (i *Inventory) Snapshot() (Document, error) {
	i.mu.Lock()
	defer i.mu.Unlock()
	if err := i.load(); err != nil {
		return Document{}, err
	}
	return metadata(i.doc), nil
}
func (i *Inventory) save(d Document) error {
	if err := d.Validate(); err != nil {
		return err
	}
	if i.path != "" {
		b, err := json.Marshal(d)
		if err != nil {
			return err
		}
		if err = os.MkdirAll(filepath.Dir(i.path), 0700); err != nil {
			return err
		}
		f, err := os.CreateTemp(filepath.Dir(i.path), "plugin-sync-*.part")
		if err != nil {
			return err
		}
		name := f.Name()
		defer os.Remove(name)
		if _, err = f.Write(b); err != nil {
			f.Close()
			return err
		}
		if err = f.Close(); err != nil {
			return err
		}
		if err = os.Rename(name, i.path); err != nil {
			return err
		}
	}
	i.doc = d
	return nil
}
func (i *Inventory) Remember(d Document) error {
	i.mu.Lock()
	defer i.mu.Unlock()
	if err := i.load(); err != nil {
		return err
	}
	merged, err := Merge(i.doc, metadata(d))
	if err != nil {
		return err
	}
	return i.save(metadata(merged))
}

// Mark persists intention before filesystem changes. Failed removal can be
// retried; only a deliberate install after it reverses the removal record.
func (i *Inventory) Mark(e Entry, deleted bool) error {
	i.mu.Lock()
	defer i.mu.Unlock()
	if err := i.load(); err != nil {
		return err
	}
	d := metadata(i.doc)
	at := slices.IndexFunc(d.Entries, func(old Entry) bool { return old.ID == e.ID })
	var before *Presence
	if at >= 0 {
		before = d.Entries[at].Presence
	}
	if !deleted && at >= 0 && !d.Entries[at].Deleted() {
		// A routine plugin update does not override an unseen remote deletion.
		e.Presence = before
	} else {
		generation := presenceGeneration(before) + 1
		if generation > 1<<53 {
			return errors.New("plugin presence generation exhausted")
		}
		e.Presence = &Presence{Generation: generation, Event: NewEvent(), Deleted: deleted}
	}
	e.Auth = nil
	if e.Presence != nil {
		d.Version = 2
	}
	if at < 0 {
		d.Entries = append(d.Entries, e)
	} else {
		d.Entries[at] = e
	}
	slices.SortFunc(d.Entries, func(a, b Entry) int {
		if a.ID < b.ID {
			return -1
		}
		if a.ID > b.ID {
			return 1
		}
		return 0
	})
	return i.save(d)
}
