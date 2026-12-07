package plugin

import (
	"crypto/sha256"
	"debug/elf"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

// AndroidSupport extends the upstream manifest without changing its exports.
// Programs optionally maps a spawn command to a plugin .so path or a bundled helper ID.
type AndroidSupport struct {
	Version   int               `json:"version"`
	Supported bool              `json:"supported"`
	Programs  map[string]string `json:"programs,omitempty"`
}

var helperID = regexp.MustCompile(`^[a-z][a-z0-9_]{0,63}$`)
var androidRuntime = platformAndroidRuntime

func checkAndroid(m Manifest) error {
	if m.Android == nil {
		return nil
	}
	if m.Android.Version != 1 {
		return &UnsupportedPlatform{"android", "unknown Android protocol version"}
	}
	if !m.Android.Supported {
		return &UnsupportedPlatform{"android", "plugin explicitly disables Android support"}
	}
	for command, id := range m.Android.Programs {
		if command == "" || !(helperID.MatchString(id) || validLibraryName(id)) || !filepath.IsLocal(command) || strings.ContainsAny(command, `\:`) || strings.IndexByte(command, 0) >= 0 || command == "." {
			return fmt.Errorf("invalid Android program mapping: %q", command)
		}
	}
	return nil
}

// AndroidProgramsChanged makes an update's new helper targets reviewable even
// when its legacy process permission did not change.
func (p *Plugin) AndroidProgramsChanged(next Manifest) bool {
	if hostPlatform != "android" {
		return false
	}
	var before, after map[string]string
	if p.manifest.Android != nil {
		before = p.manifest.Android.Programs
	}
	if next.Android != nil {
		after = next.Android.Programs
	}
	return !maps.Equal(before, after)
}

// A desktop boolean grant cannot grant a new Android mapping. Persist the exact
// declaration separately so ZIP installs and sync cannot skip reauthorization.
func (p *Plugin) androidGrantDigest() string {
	if p.manifest.Android == nil {
		return ""
	}
	repo := ""
	if origin := p.Origin(); origin != nil {
		repo = origin.Repo
	}
	b, _ := json.Marshal(struct {
		Android *AndroidSupport
		Process Programs
		Repo    string
	}{p.manifest.Android, p.manifest.Permissions.Process, repo})
	return fmt.Sprintf("%x", sha256.Sum256(b))
}

func (p *Plugin) AndroidProgramMappings() map[string]string {
	if p.manifest.Android == nil {
		return nil
	}
	return maps.Clone(p.manifest.Android.Programs)
}

func bundledProgram(dir, id string) (string, error) {
	if dir == "" || !helperID.MatchString(id) {
		return "", fmt.Errorf("Android helper %q is not bundled with this app", id)
	}
	root, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return "", err
	}
	path, err := filepath.EvalSymlinks(filepath.Join(root, "libmytide_helper_"+id+".so"))
	if err != nil {
		return "", fmt.Errorf("Android helper %q is not bundled with this app", id)
	}
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() || filepath.Dir(path) != root {
		return "", fmt.Errorf("invalid bundled Android helper %q", id)
	}
	return path, nil
}

func validLibraryName(name string) bool {
	return filepath.IsLocal(name) && strings.HasSuffix(name, ".so") && !strings.ContainsAny(name, `\:`) && strings.IndexByte(name, 0) < 0
}

func androidABI() string {
	return map[string]string{"arm64": "arm64-v8a", "amd64": "x86_64", "arm": "armeabi-v7a"}[runtime.GOARCH]
}

// pluginLibrary resolves only code owned by this installed plugin. No PATH lookup
// and no absolute paths outside its directory are accepted.
func (p *Plugin) pluginLibrary(name string) (string, error) {
	name = strings.NewReplacer("{abi}", androidABI(), "{arch}", runtime.GOARCH).Replace(name)
	root, err := filepath.EvalSymlinks(p.dir)
	if err != nil {
		return "", err
	}
	if filepath.IsAbs(name) {
		rel, e := filepath.Rel(root, name)
		if e != nil {
			return "", e
		}
		name = rel
	}
	if !validLibraryName(name) {
		return "", fmt.Errorf("invalid Android library path %q", name)
	}
	path, err := filepath.EvalSymlinks(filepath.Join(root, name))
	if err != nil {
		return "", fmt.Errorf("Android helper library %q is unavailable: %w", name, err)
	}
	rel, err := filepath.Rel(root, path)
	if err != nil || !filepath.IsLocal(rel) {
		return "", fmt.Errorf("Android library escapes plugin directory")
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("Android library is not a regular file")
	}
	f, err := elf.Open(path)
	if err != nil {
		return "", fmt.Errorf("Android helper is not an ELF shared library: %w", err)
	}
	defer f.Close()
	machine := map[string]elf.Machine{"arm64": elf.EM_AARCH64, "amd64": elf.EM_X86_64, "arm": elf.EM_ARM}[runtime.GOARCH]
	if f.Machine != machine || f.Type != elf.ET_DYN || f.Data != elf.ELFDATA2LSB {
		return "", fmt.Errorf("Android helper library has the wrong ABI or ELF type")
	}
	wantClass := elf.ELFCLASS64
	if runtime.GOARCH == "arm" {
		wantClass = elf.ELFCLASS32
	}
	if f.Class != wantClass {
		return "", fmt.Errorf("Android helper has wrong ELF class")
	}
	for _, prog := range f.Progs {
		if prog.Type == elf.PT_INTERP {
			return "", fmt.Errorf("Android helper must be built as a shared library, not an executable")
		}
		if prog.Type == elf.PT_LOAD && (prog.Align < 16384 || prog.Vaddr%16384 != prog.Off%16384) {
			return "", fmt.Errorf("Android helper must support 16 KB page alignment")
		}
	}
	return path, nil
}

func (p *Plugin) androidProgram(command string) (executable string, prefix []string, libraryDir string, err error) {
	if p.manifest.Android == nil || !p.manifest.Android.Supported {
		return "", nil, "", fmt.Errorf("external programs are unavailable on Android without Android support declaration")
	}
	target, mapped := p.manifest.Android.Programs[command]
	dir, _, err := androidRuntime()
	if err != nil {
		return "", nil, "", err
	}
	if mapped && helperID.MatchString(target) {
		executable, err = bundledProgram(dir, target)
		return executable, nil, dir, err
	}
	if !mapped {
		target = command
		if !strings.HasSuffix(target, ".so") {
			target += ".so"
		}
	}
	library, err := p.pluginLibrary(target)
	if err != nil {
		return "", nil, "", err
	}
	executable, err = bundledProgram(dir, "runner_v1")
	if err != nil {
		return "", nil, "", err
	}
	return executable, []string{library, command}, filepath.Dir(library), nil
}

// AndroidPrograms reports declarations, not availability or permission grants.
func (p *Plugin) AndroidPrograms() bool {
	return p.manifest.Android != nil && p.manifest.Android.Supported
}

func (p *Plugin) capabilities(requested string) map[string]any {
	mode := "native"
	available := map[string]bool{}
	var sdk int
	if hostPlatform == "android" {
		mode = "plugin-library"
		_, level, err := androidRuntime()
		sdk = level
		commands := map[string]bool{}
		if p.manifest.Android != nil {
			for command := range p.manifest.Android.Programs {
				commands[command] = true
			}
		}
		for _, command := range p.manifest.Permissions.Process {
			if !strings.ContainsAny(command, "*?[") {
				commands[command] = true
			}
		}
		if requested != "" {
			commands[requested] = true
		}
		for command := range commands {
			_, _, _, resolveErr := p.androidProgram(command)
			available[command] = err == nil && resolveErr == nil && p.manifest.Permissions.Process.Allows(p.dir, resolveCommand(p.dir, command))
		}
	}
	return map[string]any{"androidProtocol": 1, "platform": hostPlatform, "arch": runtime.GOARCH, "androidSdk": sdk,
		"process": map[string]any{"mode": mode, "granted": p.Granted(), "programs": available}}
}

func resolveCommand(dir, command string) string {
	if !filepath.IsAbs(command) && (filepath.Base(command) != command) {
		return filepath.Join(dir, command)
	}
	return command
}
