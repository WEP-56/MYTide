package plugin

import (
	"encoding/binary"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// Ordinary upstream spawn names find plugin-owned .so files; no manifest map is required.
func TestAndroidPluginLibraryResolution(t *testing.T) {
	old, oldRuntime := hostPlatform, androidRuntime
	hostPlatform = "android"
	t.Cleanup(func() { hostPlatform = old; androidRuntime = oldRuntime })
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, "libmytide_helper_runner_v1.so"), []byte("runner"), 0600)
	androidRuntime = func() (string, int, error) { return root, 35, nil }
	p := load(t, `{"id":"library","permissions":{"process":["bin/helper"]},"android":{"version":1,"supported":true}}`, `export function home(){return {};}`)
	path := filepath.Join(p.dir, "bin", "helper.so")
	os.MkdirAll(filepath.Dir(path), 0700)
	b := make([]byte, 64)
	copy(b, []byte{0x7f, 'E', 'L', 'F', 2, 1, 1})
	binary.LittleEndian.PutUint16(b[16:], 3)
	machine := uint16(62)
	if runtime.GOARCH == "arm64" {
		machine = 183
	}
	binary.LittleEndian.PutUint16(b[18:], machine)
	binary.LittleEndian.PutUint32(b[20:], 1)
	binary.LittleEndian.PutUint16(b[52:], 64)
	os.WriteFile(path, b, 0600)
	// Resolution canonicalizes library paths. Windows TEMP can use an 8.3
	// alias (RUNNER~1 on hosted CI), so compare canonical expectations too.
	wantRunner, err := filepath.EvalSymlinks(filepath.Join(root, "libmytide_helper_runner_v1.so"))
	if err != nil {
		t.Fatal(err)
	}
	wantLibrary, err := filepath.EvalSymlinks(path)
	if err != nil {
		t.Fatal(err)
	}
	cmd, args, dir, err := p.androidProgram("bin/helper")
	if err != nil || cmd != wantRunner || len(args) != 2 || args[0] != wantLibrary || args[1] != "bin/helper" || dir != filepath.Dir(wantLibrary) {
		t.Fatal(cmd, args, dir, err)
	}
	if _, err := p.pluginLibrary("../escape.so"); err == nil {
		t.Fatal("escaped plugin")
	}
	binary.LittleEndian.PutUint16(b[18:], 0)
	os.WriteFile(path, b, 0600)
	if _, _, _, err := p.androidProgram("bin/helper"); err == nil {
		t.Fatal("wrong ABI accepted")
	}
}

// Reloading a changed mapping or process permission must never inherit a stale Android or desktop grant.
func TestAndroidGrantBoundToManifest(t *testing.T) {
	old := hostPlatform
	hostPlatform = "android"
	t.Cleanup(func() { hostPlatform = old })
	manifest := `{"id":"grant","permissions":{"process":["bin/helper"]},"android":{"version":1,"supported":true,"programs":{"bin/helper":"first_v1"}}}`
	dir, data := write(t, manifest, `export function home(){return {};}`)
	loadAgain := func() *Plugin {
		p, err := Load(dir, data)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(p.Close)
		return p
	}
	p := loadAgain()
	if err := p.Grant(true); err != nil {
		t.Fatal(err)
	}
	if !loadAgain().Granted() {
		t.Fatal("unchanged mapping lost grant")
	}
	var next Manifest
	json.Unmarshal([]byte(manifest), &next)
	next.Android.Programs["bin/helper"] = "second_v1"
	if !p.AndroidProgramsChanged(next) {
		t.Fatal("update failed to request mapping review")
	}
	b, _ := json.Marshal(next)
	os.WriteFile(filepath.Join(dir, "plugin.json"), b, 0600)
	if loadAgain().Granted() {
		t.Fatal("changed mapping inherited grant")
	}
	if err := loadAgain().Grant(true); err != nil {
		t.Fatal(err)
	}
	next.Permissions.Process = Programs{"*"}
	b, _ = json.Marshal(next)
	os.WriteFile(filepath.Join(dir, "plugin.json"), b, 0600)
	if loadAgain().Granted() {
		t.Fatal("expanded permission inherited grant")
	}
	os.Remove(filepath.Join(data, "grant", "android-grant.json"))
	os.WriteFile(filepath.Join(data, "grant", "granted.json"), []byte("true"), 0600)
	if loadAgain().Granted() {
		t.Fatal("legacy boolean became an Android grant")
	}
	p = loadAgain()
	if err := p.Grant(true); err != nil {
		t.Fatal(err)
	}
	if err := p.Grant(false); err != nil {
		t.Fatal(err)
	}
	if loadAgain().Granted() {
		t.Fatal("revoked Android grant returned after restart")
	}
}

// Android declarations never reject unchanged upstream plugins or desktop hosts.
func TestAndroidDeclaration(t *testing.T) {
	for _, tc := range []struct {
		json, platform string
		fail           bool
	}{
		{`{"id":"x"}`, "android", false},
		{`{"id":"x","android":{"version":1,"supported":false}}`, "android", true},
		{`{"id":"x","android":{"version":99,"supported":true}}`, "android", true},
		{`{"id":"x","android":{"version":99,"supported":false}}`, "windows", false},
		{`{"id":"x","android":{"version":1,"supported":true,"programs":{"bin/helper":"../escape"}}}`, "android", true},
	} {
		old := hostPlatform
		hostPlatform = tc.platform
		dir, data := write(t, tc.json, `export function home() { return {}; }`)
		p, err := Load(dir, data)
		hostPlatform = old
		if p != nil {
			p.Close()
		}
		if (err != nil) != tc.fail {
			t.Fatalf("%s %s: %v", tc.platform, tc.json, err)
		}
	}
}

// The Android resolver executes an APK helper only after the original permission and grant checks.
func TestAndroidMappedProcess(t *testing.T) {
	old, oldRuntime := hostPlatform, androidRuntime
	hostPlatform = "android"
	t.Cleanup(func() { hostPlatform, androidRuntime = old, oldRuntime })
	dir := t.TempDir()
	exe, _ := os.Executable()
	b, err := os.ReadFile(exe)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "libmytide_helper_echo_v1.so"), b, 0700); err != nil {
		t.Fatal(err)
	}
	androidRuntime = func() (string, int, error) { return dir, 36, nil }
	t.Setenv(echoEnv, "1")
	p := load(t, `{"id":"mapped","permissions":{"process":["bin/echo"]},"android":{"version":1,"supported":true,"programs":{"bin/echo":"echo_v1"}}}`, `
export async function suggest({query}) {
 if (query === "caps") return [host.platform, host.capabilities().process.mode, String(host.capabilities().process.programs["bin/echo"])];
 const child = host.spawn(query, []);
 child.write("hello\n"); child.closeStdin();
 const line = await child.readLine(); const end = await child.readLine();
 const code = await child.wait(); const again = await child.wait();
 return [line, String(end), String(code), String(again)];
}`)
	if _, err := p.Suggest("bin/echo"); err == nil {
		t.Fatal("ungranted helper executed")
	}
	if err := p.Grant(true); err != nil {
		t.Fatal(err)
	}
	got, err := p.Suggest("caps")
	if err != nil || strings.Join(got, ",") != "android,plugin-library,true" {
		t.Fatal(got, err)
	}
	got, err = p.Suggest("bin/echo")
	if err != nil || strings.Join(got, ",") != "echo:hello,null,0,0" {
		t.Fatal(got, err)
	}
	if _, err := p.Suggest("bin/other"); err == nil {
		t.Fatal("undeclared helper executed")
	}
	// A declared helper missing from this APK must not fall back to PATH or the plugin folder.
	before := androidRuntime
	androidRuntime = func() (string, int, error) { return t.TempDir(), 36, nil }
	if _, err := p.Suggest("bin/echo"); err == nil {
		t.Fatal("missing helper executed")
	}
	androidRuntime = before
	t.Setenv(echoEnv, "fail")
	got, err = p.Suggest("bin/echo")
	if err != nil || len(got) != 4 || got[2] != "1" || got[3] != "1" {
		t.Fatal("exit status lost", got, err)
	}
	if err := p.Grant(false); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Suggest("bin/echo"); err == nil {
		t.Fatal("revoked helper executed")
	}
}

// Platform and ABI aliases select the right package, before a generic fallback.
func TestAssetABIAliases(t *testing.T) {
	for _, tc := range []struct{ os, arch, asset string }{
		{"android", "amd64", "plugin-android-x86_64.zip"},
		{"android", "arm64", "plugin-android-arm64-v8a.zip"},
		{"android", "arm", "plugin-android-armeabi-v7a.zip"},
		{"android", "arm64", "plugin-android.zip"},
		{"windows", "amd64", "plugin-windows-x64.zip"},
		{"darwin", "arm64", "plugin-macos-aarch64.zip"},
	} {
		if got := pickAsset([]string{"plugin.zip", tc.asset}, tc.os, tc.arch); got != 1 {
			t.Fatal(tc, got)
		}
	}
	if got := pickAsset([]string{"plugin-android-arm64.zip"}, "android", "amd64"); got != -1 {
		t.Fatal(got)
	}
}

// Installing the resolved release cannot be blocked by unrelated default-branch metadata.
func TestAndroidInstallUsesArchiveManifest(t *testing.T) {
	old := hostPlatform
	hostPlatform = "android"
	t.Cleanup(func() { hostPlatform = old })
	g := &github{tag: "v1", archive: makeZip(t, zipped{"plugin.json", `{"id":"x","android":{"version":1,"supported":true}}`, 0}, zipped{"index.js", `export function home(){return {};}`, 0})}
	g.start(t)
	p, err := Fetch("owner/repo", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	p.Discard()
	for _, req := range g.got {
		if strings.Contains(req.path, "/contents/") {
			t.Fatal("unrelated manifest preflight", req.path)
		}
	}
}
