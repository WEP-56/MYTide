package plugin

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"mygo-music/internal/davsync"
)

func authPlugin(t *testing.T) *Plugin {
	t.Helper()
	p := load(t, `{"id":"x","authSync":{"repo":"owner/test","schema":"v1","keys":["cookie","account","refreshToken"]}}`, `
let cached = host.storage.get("cookie");
export function account(){return cached ? {id:cached,name:cached}:null;}
export function signIn(){host.storage.set("cookie","new-login");return {id:"new-login",name:"New"};}
export function signOut(){host.storage.remove("cookie");}
export async function delayed(){await new Promise(r=>setTimeout(r,80));host.storage.set("cookie","stale-timer");}
`)
	b, _ := json.Marshal(Origin{Repo: "owner/test", Version: "v1"})
	if err := os.WriteFile(filepath.Join(p.dir, originFile), b, 0600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestAuthImportPreservesStorageAndRestartsVM(t *testing.T) {
	p := authPlugin(t)
	p.storage["cookie"] = json.RawMessage(`"old"`)
	p.storage["lastPlayed"] = json.RawMessage(`"keep"`)
	p.settings["quality"] = "lossless"
	acc, err := p.Account()
	if err != nil || acc.ID != "old" {
		t.Fatal("setup", err)
	}
	before, err := p.ExportAuth()
	if err != nil {
		t.Fatal(err)
	}
	after := *before
	after.Generation++
	after.Event = davsync.NewEvent()
	after.Values = map[string]json.RawMessage{"cookie": json.RawMessage(`"restored"`)}
	if err := p.ImportAuth(&after, before); err != nil {
		t.Fatal(err)
	}
	acc, err = p.Account()
	if err != nil || acc.ID != "restored" {
		t.Fatal("cached old runtime survived", err)
	}
	if string(p.storage["lastPlayed"]) != `"keep"` || p.settings["quality"] != "lossless" {
		t.Fatal("non-authentication data changed")
	}
	b, err := os.ReadFile(filepath.Join(p.data, "auth-sync.json"))
	if err != nil || strings.Contains(string(b), "restored") {
		t.Fatal("metadata contains credentials")
	}
	if err := p.ImportAuth(&after, before); !errors.Is(err, davsync.ErrConflict) {
		t.Fatal("snapshot precondition ignored", err)
	}
}

func TestAuthRejectsUnexpectedFieldsAndOrigins(t *testing.T) {
	p := authPlugin(t)
	p.storage["cookie"] = json.RawMessage(`"original"`)
	before, _ := p.ExportAuth()
	bad := *before
	bad.Values = map[string]json.RawMessage{"lastPlayed": json.RawMessage(`"overwrite"`)}
	if err := p.ImportAuth(&bad, before); err == nil {
		t.Fatal("accepted undeclared storage")
	}
	b, _ := json.Marshal(Origin{Repo: "someone/else", Version: "v1"})
	os.WriteFile(filepath.Join(p.dir, originFile), b, 0600)
	if a, err := p.ExportAuth(); err != nil || a != nil {
		t.Fatal("exported to different origin")
	}
	if err := p.ImportAuth(before, before); err == nil {
		t.Fatal("imported from different origin")
	}
}

func TestAuthLogoutSurvivesRefreshAndRestart(t *testing.T) {
	p := authPlugin(t)
	p.storage["cookie"] = json.RawMessage(`"original"`)
	p.storage["refreshToken"] = json.RawMessage(`"left-behind"`)
	before, _ := p.ExportAuth()
	if err := p.SignOut(); err != nil {
		t.Fatal(err)
	}
	a, err := p.ExportAuth()
	if err != nil || !a.SignedOut || a.Generation <= before.Generation || len(a.Values) > 0 {
		t.Fatal("logout not durable", err)
	}
	if _, exists := p.storage["refreshToken"]; exists {
		t.Fatal("refresh token survived logout")
	}
	q, err := Load(p.dir, filepath.Dir(p.data))
	if err != nil {
		t.Fatal(err)
	}
	defer q.Close()
	a, err = q.ExportAuth()
	if err != nil || !a.SignedOut {
		t.Fatal("logout lost on restart", err)
	}
	if _, err := q.SignIn(); err != nil {
		t.Fatal(err)
	}
	login, err := q.ExportAuth()
	if err != nil || login.SignedOut || login.Generation <= a.Generation {
		t.Fatal("new login did not advance generation")
	}
}

func TestAuthImportStopsTimedOutCallbacks(t *testing.T) {
	p := authPlugin(t)
	p.storage["cookie"] = json.RawMessage(`"original"`)
	before, _ := p.ExportAuth()
	if err := p.callWithin(time.Millisecond, "delayed", nil, nil); err == nil {
		t.Fatal("expected timeout")
	}
	a := *before
	a.Generation++
	a.Values = map[string]json.RawMessage{"cookie": json.RawMessage(`"restored"`)}
	if err := p.ImportAuth(&a, before); err != nil {
		t.Fatal(err)
	}
	time.Sleep(100 * time.Millisecond)
	acc, err := p.Account()
	if err != nil || acc.ID != "restored" {
		t.Fatal("old callback overwrote restored auth")
	}
}

func TestKnownAuthExcludesCacheAndAnonymousIdentity(t *testing.T) {
	p := load(t, `{"id":"bilibili"}`, `export function account(){return null}`)
	b, _ := json.Marshal(Origin{Repo: "GentleM4dman/mygo-music-bilibili", Version: "v1"})
	os.WriteFile(filepath.Join(p.dir, originFile), b, 0600)
	p.storage = map[string]json.RawMessage{"cookie": json.RawMessage(`"auth"`), "visitor": json.RawMessage(`"visitor"`), "lastPlayed": json.RawMessage(`"song"`)}
	a, err := p.ExportAuth()
	if err != nil || len(a.Values) != 1 || a.Values["cookie"] == nil {
		t.Fatal("unexpected exported data", err)
	}
}
