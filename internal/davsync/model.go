// Package davsync synchronizes only plugin origins and explicitly declared
// authentication, as encrypted files in one WebDAV folder.
//
// # Files
//
// Each device publishes its own snapshot, mytide-sync-v1-<device>-<event>.json,
// and never writes another device's. An older single file, mytide-sync-v1.json,
// is read and merged but never overwritten or deleted.
//
// # Publishing one snapshot
//
// WriteSnapshot uploads to <name>.part, reads it back and compares the bytes,
// then renames it with MOVE and Overwrite: F. The order matters: a reader that
// lists the folder never sees a half-written file, because only complete ones
// carry the .json name, and a server that ignores conditional headers still
// cannot overwrite anything, since the name is fresh. Only after the rename
// succeeds are this device's earlier snapshots deleted, and only those that
// were part of this merge. A failed cleanup leaves an older valid snapshot,
// which cannot erase a newer account revision (see Merge).
//
// # Merging
//
// Merge is a union of plugin entries, per plugin ID. Authentication records
// are ordered by generation, then by whether they are a logout, then by event
// and revision; the higher wins. The effect is that a logout on one device
// outranks a token refresh on another, and only a deliberate later login, which
// starts a new generation, brings the account back.
//
// # Encryption
//
// Each snapshot is sealed with AES-256-GCM under a key derived from the WebDAV
// password by PBKDF2-SHA256, with a fresh salt and nonce per file. The
// envelope's fixed fields are authenticated, so a file that claims a different
// KDF or round count is rejected before any work is done with it.
package davsync

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

const MaxSize = 4 << 20
const MaxEntries = 256

type Auth struct {
	Generation uint64                     `json:"generation"`
	Event      string                     `json:"event"`
	Revision   uint64                     `json:"revision"`
	SignedOut  bool                       `json:"signedOut,omitempty"`
	Schema     string                     `json:"schema"`
	Values     map[string]json.RawMessage `json:"values,omitempty"`
}

type Entry struct {
	ID      string `json:"id"`
	Repo    string `json:"repo,omitempty"`
	Version string `json:"version,omitempty"`
	Auth    *Auth  `json:"auth,omitempty"`
}

type Document struct {
	Version int     `json:"version"`
	Entries []Entry `json:"plugins"`
}

func NewEvent() string { b := make([]byte, 16); rand.Read(b); return hex.EncodeToString(b) }
func Digest(v any) string {
	b, _ := json.Marshal(v)
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

var idPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,127}$`)
var repoPattern = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)

func (d Document) Validate() error {
	if d.Version != 1 || len(d.Entries) > MaxEntries {
		return errors.New("unsupported or oversized sync document")
	}
	seen := map[string]bool{}
	for _, e := range d.Entries {
		if !idPattern.MatchString(e.ID) || seen[e.ID] {
			return errors.New("invalid or duplicate plugin ID")
		}
		seen[e.ID] = true
		if e.Repo != "" && (!repoPattern.MatchString(e.Repo) || strings.Contains(e.Repo, "..") || len(e.Repo) > 200) {
			return errors.New("invalid plugin repository")
		}
		if len(e.Version) > 200 {
			return errors.New("invalid plugin version")
		}
		if a := e.Auth; a != nil {
			if e.Repo == "" || e.Version == "" || a.Generation == 0 || a.Generation > 1<<53 || a.Revision > 1<<53 || len(a.Event) != 32 || a.Schema == "" || len(a.Schema) > 128 || len(a.Values) > 32 || (a.SignedOut && len(a.Values) > 0) {
				return errors.New("invalid authentication record")
			}
			if _, err := hex.DecodeString(a.Event); err != nil {
				return errors.New("invalid authentication revision")
			}
		}
	}
	return nil
}

// Merge is a union, never an uninstall. Explicit account events outrank token
// refreshes in older generations. Concurrent logout wins over concurrent login;
// a later deliberate login advances the generation again.
func Merge(remote, local Document) (Document, error) {
	if err := remote.Validate(); err != nil {
		return Document{}, err
	}
	if err := local.Validate(); err != nil {
		return Document{}, err
	}
	out := Document{Version: 1, Entries: append([]Entry(nil), remote.Entries...)}
	for _, l := range local.Entries {
		at := -1
		for i, r := range out.Entries {
			if r.ID == l.ID {
				at = i
				break
			}
		}
		if at < 0 {
			out.Entries = append(out.Entries, l)
			continue
		}
		r := out.Entries[at]
		if !strings.EqualFold(r.Repo, l.Repo) {
			return Document{}, fmt.Errorf("plugin %s has a different repository", l.ID)
		}
		if newer(l.Auth, r.Auth) {
			out.Entries[at] = l
		}
	}
	slices.SortFunc(out.Entries, func(a, b Entry) int { return strings.Compare(a.ID, b.ID) })
	return out, out.Validate()
}

func newer(a, b *Auth) bool {
	if a == nil {
		return false
	}
	if b == nil {
		return true
	}
	if a.Generation != b.Generation {
		return a.Generation > b.Generation
	}
	if a.SignedOut != b.SignedOut {
		return a.SignedOut
	}
	if a.Event != b.Event {
		return a.Event > b.Event
	}
	if a.Revision != b.Revision {
		return a.Revision > b.Revision
	}
	return Digest(a) > Digest(b)
}
