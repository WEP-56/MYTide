package plugin

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"mygo-music/internal/davsync"
)

// AuthSync is an explicit declaration, bound to the installed origin. Unknown
// plugins without it contribute only their manifest to synchronization.
type AuthSync struct {
	Repo   string   `json:"repo"`
	Schema string   `json:"schema"`
	Keys   []string `json:"keys"`
}

type authMetadata struct {
	davsync.Auth
	Digest string `json:"digest"`
}

func (p *Plugin) authSpec() *AuthSync {
	o := p.Origin()
	if o == nil || o.Repo == "" {
		return nil
	}
	var keys []string
	switch strings.ToLower(o.Repo) + ":" + p.manifest.ID {
	case "sogud/mygo-music-netease:netease":
		keys = []string{"session"}
	case "lane128/mygo-music-qishui:qishui-app-login":
		keys = []string{"session"}
	case "gentlem4dman/mygo-music-bilibili:bilibili":
		keys = []string{"cookie", "account", "refreshToken"}
	}
	if keys != nil {
		return &AuthSync{Repo: o.Repo, Schema: "mytide-auth-v1", Keys: keys}
	}
	s := p.manifest.AuthSync
	if s == nil || !strings.EqualFold(s.Repo, o.Repo) || s.Schema == "" || len(s.Schema) > 128 || len(s.Keys) == 0 || len(s.Keys) > 32 {
		return nil
	}
	for _, k := range s.Keys {
		if k == "" || len(k) > 128 {
			return nil
		}
	}
	return s
}

func (p *Plugin) authValues(s *AuthSync) map[string]json.RawMessage {
	v := map[string]json.RawMessage{}
	for _, k := range s.Keys {
		if b, ok := p.storage[k]; ok && string(b) != "null" && string(b) != `""` {
			v[k] = slices.Clone(b)
		}
	}
	// Built-in session envelopes contain only the documented authentication fields.
	if fields := p.sessionFields(); fields != nil {
		if raw, ok := v["session"]; ok {
			var obj map[string]json.RawMessage
			if json.Unmarshal(raw, &obj) == nil {
				for k := range obj {
					if !slices.Contains(fields, k) {
						delete(obj, k)
					}
				}
				v["session"], _ = json.Marshal(obj)
			}
		}
	}
	if p.manifest.ID == "bilibili" && s.Schema == "mytide-auth-v1" && len(v["cookie"]) == 0 {
		return map[string]json.RawMessage{}
	}
	return v
}

func (p *Plugin) sessionFields() []string {
	o := p.Origin()
	if o == nil {
		return nil
	}
	switch strings.ToLower(o.Repo) + ":" + p.manifest.ID {
	case "sogud/mygo-music-netease:netease":
		return []string{"cookies", "profile"}
	case "lane128/mygo-music-qishui:qishui-app-login":
		return []string{"version", "deviceID", "installID", "cookies", "account"}
	}
	return nil
}

func (p *Plugin) readAuthMetadata() (authMetadata, error) {
	var m authMetadata
	b, err := os.ReadFile(filepath.Join(p.data, "auth-sync.json"))
	if errors.Is(err, os.ErrNotExist) {
		return m, nil
	}
	if err != nil {
		return m, err
	}
	err = json.Unmarshal(b, &m)
	return m, err
}

// Authentication synchronization keeps three things apart, and the locks
// below are easiest to read with them in mind:
//
//   - storage.json holds every key the plugin saves. Only the keys named by
//     authSpec leave this device; the others never do.
//   - auth-sync.json holds, per plugin, the generation and revision of the
//     last explicit account event (login or logout) and the digest of the
//     values exported then. It contains no credentials.
//   - p.storage in memory must agree with storage.json, and a running VM
//     must not write a stale key over an import.
//
// The locks:
//
//   - authSession serializes the explicit account events (SignIn, SignOut,
//     ImportAuth) against each other. A QR sign-in holds it for minutes, so
//     nothing else in this file takes it for long.
//   - authGate is read-held by every plugin call (callWithin) and write-held
//     by ImportAuth and by the tail of SignIn/SignOut while they commit. A
//     call in flight during an import finishes first; one starting after it
//     sees the new storage.
//   - storageEpoch is bumped by resetAuthVM before the old VM is closed. The
//     VM's host.storage.set and remove refuse a write from a VM whose epoch
//     is stale, so a timer in the old code cannot put a replaced token back.
//
// ExportAuth is a read that may write. It compares the current values with the
// last exported digest and, if the plugin refreshed a token since, records the
// new revision before returning it. Call it only where a small write to the
// plugin's data folder is acceptable; it never touches storage.json.
//
// ExportAuth never reads settings, playback data, or arbitrary storage keys.
func (p *Plugin) ExportAuth() (*davsync.Auth, error) {
	p.authSession.Lock()
	defer p.authSession.Unlock()
	p.authGate.Lock()
	defer p.authGate.Unlock()
	s := p.authSpec()
	if s == nil {
		return nil, nil
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	m, err := p.readAuthMetadata()
	if err != nil {
		return nil, err
	}
	v := p.authValues(s)
	if m.Generation == 0 && len(v) == 0 {
		return nil, nil
	}
	if m.Generation == 0 {
		m.Auth = davsync.Auth{Generation: 1, Event: davsync.NewEvent(), Schema: s.Schema}
	}
	if m.SignedOut {
		v = nil
	}
	h := davsync.Digest(v)
	if m.Digest != h {
		m.Revision++
		m.Digest = h
		if err := p.writeJSON("auth-sync.json", m); err != nil {
			return nil, err
		}
	}
	a := m.Auth
	a.Values = v
	return &a, nil
}

// recordAuthEvent is called with authSession and authGate held exclusively.
// A logout first removes the declared keys from storage.json, so a plugin's
// own signOut that forgets a refresh token leaves nothing behind. Its
// generation is durable even when WebDAV is disabled or offline, so a later
// sync cannot resurrect the account.
func (p *Plugin) recordAuthEvent(out bool) error {
	s := p.authSpec()
	if s == nil {
		return nil
	}
	p.resetAuthVM()
	p.mu.Lock()
	defer p.mu.Unlock()
	m, err := p.readAuthMetadata()
	if err != nil {
		return err
	}
	if out {
		next := maps.Clone(p.storage)
		for _, k := range s.Keys {
			delete(next, k)
		}
		if err := p.writeJSON("storage.json", next); err != nil {
			return err
		}
		p.storage = next
	}
	m = authMetadata{Auth: davsync.Auth{Generation: m.Generation + 1, Event: davsync.NewEvent(), Schema: s.Schema, SignedOut: out}}
	if out {
		m.Digest = davsync.Digest(nil)
	} else {
		m.Digest = davsync.Digest(p.authValues(s))
	}
	return p.writeJSON("auth-sync.json", m)
}

func (p *Plugin) ValidateAuth(a *davsync.Auth) error {
	s := p.authSpec()
	if s == nil || a == nil || a.Schema != s.Schema {
		return errors.New("plugin authentication schema is unsupported")
	}
	if a.SignedOut && len(a.Values) > 0 {
		return errors.New("logout record contains credentials")
	}
	for k, b := range a.Values {
		if !slices.Contains(s.Keys, k) || !json.Valid(b) || len(b) > 256<<10 {
			return fmt.Errorf("authentication field %s is not allowed", k)
		}
		if k == "session" {
			if fields := p.sessionFields(); fields != nil {
				var obj map[string]json.RawMessage
				if err := json.Unmarshal(b, &obj); err != nil {
					return errors.New("invalid authentication session")
				}
				for field := range obj {
					if !slices.Contains(fields, field) {
						return errors.New("unexpected session field")
					}
				}
			}
		}
	}
	return nil
}

// ImportAuth replaces the declared keys with a's values, keeping every other
// storage key. expected is what the caller exported earlier: if the plugin has
// had an account event since, ErrConflict is returned and nothing changes, so
// a login made during a network request is never overwritten. The old VM is
// stopped first, which drains its host callbacks before the new storage is
// visible, and its epoch is bumped so any still-pending callback is refused.
func (p *Plugin) ImportAuth(a *davsync.Auth, expected *davsync.Auth) error {
	if err := p.ValidateAuth(a); err != nil {
		return err
	}
	p.authSession.Lock()
	defer p.authSession.Unlock()
	p.authGate.Lock()
	defer p.authGate.Unlock()
	p.resetAuthVM()
	p.mu.Lock()
	defer p.mu.Unlock()
	m, err := p.readAuthMetadata()
	if err != nil {
		return err
	}
	s := p.authSpec()
	v := p.authValues(s)
	if m.SignedOut {
		v = nil
	}
	if expected == nil {
		if m.Generation != 0 || len(v) != 0 {
			return davsync.ErrConflict
		}
	} else {
		if m.Generation != expected.Generation || m.Event != expected.Event || m.SignedOut != expected.SignedOut || davsync.Digest(v) != davsync.Digest(expected.Values) {
			return davsync.ErrConflict
		}
	}
	next := maps.Clone(p.storage)
	for _, k := range s.Keys {
		delete(next, k)
	}
	for k, v := range a.Values {
		next[k] = slices.Clone(v)
	}
	if err := p.writeJSON("storage.json", next); err != nil {
		return err
	}
	p.storage = next
	meta := authMetadata{Auth: *a, Digest: davsync.Digest(a.Values)}
	meta.Values = nil
	return p.writeJSON("auth-sync.json", meta)
}

func (p *Plugin) resetAuthVM() {
	p.mu.Lock()
	p.storageEpoch++
	p.mu.Unlock()
	p.Close()
}
