// androidhelpers validates and stages APK helpers before Gradle merges JNI files.
package main

import (
	"bytes"
	"crypto/sha256"
	"debug/elf"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

type binary struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}
type entry struct {
	ID       string            `json:"id,omitempty"`
	Name     string            `json:"name,omitempty"`
	Binaries map[string]binary `json:"binaries"`
}
type manifest struct {
	Version   int     `json:"version"`
	Helpers   []entry `json:"helpers"`
	Libraries []entry `json:"libraries"`
}

var idPattern = regexp.MustCompile(`^[a-z][a-z0-9_]{0,63}$`)
var libraryPattern = regexp.MustCompile(`^lib[a-zA-Z0-9_+.-]+\.so$`)
var machines = map[string]elf.Machine{"arm64-v8a": elf.EM_AARCH64, "x86_64": elf.EM_X86_64, "armeabi-v7a": elf.EM_ARM}
var runnerNDK string

func main() {
	abis := flag.String("abis", "", "comma-separated APK ABIs: arm64-v8a,x86_64,armeabi-v7a")
	flag.StringVar(&runnerNDK, "ndk", "", "Android NDK directory (build the generic plugin runner)")
	flag.Parse()
	if runnerNDK == "" {
		fmt.Fprintln(os.Stderr, "-ndk is required to build the plugin runner")
		os.Exit(1)
	}
	if err := prepare(".", strings.Split(*abis, ",")); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// validate checks the bytes that will be packaged, not a filename or host executable.
func validate(b []byte, abi string, executable bool) error {
	f, err := elf.NewFile(bytes.NewReader(b))
	if err != nil {
		return err
	}
	defer f.Close()
	machine, ok := machines[abi]
	if !ok {
		return fmt.Errorf("unsupported ABI %q", abi)
	}
	if f.Machine != machine || f.Data != elf.ELFDATA2LSB || f.Type != elf.ET_DYN {
		return fmt.Errorf("expected little-endian PIE/shared ELF for %s", abi)
	}
	wantClass := elf.ELFCLASS64
	if abi == "armeabi-v7a" {
		wantClass = elf.ELFCLASS32
	}
	if f.Class != wantClass {
		return fmt.Errorf("wrong ELF class for %s", abi)
	}
	interpreter, loads := false, 0
	for _, p := range f.Progs {
		if p.Type == elf.PT_LOAD {
			loads++
			if p.Align < 16384 || p.Vaddr%16384 != p.Off%16384 {
				return fmt.Errorf("ELF segment is not aligned for 16 KB pages")
			}
		}
		if p.Type == elf.PT_INTERP {
			data, err := io.ReadAll(io.LimitReader(p.Open(), 256))
			if err != nil {
				return err
			}
			want := "/system/bin/linker64\x00"
			if abi == "armeabi-v7a" {
				want = "/system/bin/linker\x00"
			}
			if string(data) != want {
				return fmt.Errorf("ELF is not linked for the Android system linker")
			}
			interpreter = true
		}
	}
	if loads == 0 || executable && (!interpreter || f.Entry == 0) {
		return fmt.Errorf("helper must be an Android PIE executable with an entry point and interpreter")
	}
	if !executable && interpreter {
		return fmt.Errorf("dependency library must not be an executable")
	}
	return nil
}

func prepare(root string, abis []string) error {
	root, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	raw, err := os.ReadFile(filepath.Join(root, "android-helpers.json"))
	if err != nil {
		return err
	}
	var m manifest
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if err = d.Decode(&m); err != nil {
		return err
	}
	if d.Decode(new(any)) != io.EOF {
		return fmt.Errorf("trailing manifest data")
	}
	if m.Version != 1 {
		return fmt.Errorf("unsupported helper manifest version %d", m.Version)
	}
	seenABI := map[string]bool{}
	for _, abi := range abis {
		if _, ok := machines[abi]; !ok || seenABI[abi] {
			return fmt.Errorf("invalid or duplicate ABI %q", abi)
		}
		seenABI[abi] = true
	}
	if len(abis) == 0 {
		return fmt.Errorf("at least one ABI is required")
	}
	// Validate supplied binaries before changing staged outputs. Compile the
	// business-independent runner separately below; never download helper code.
	files := map[string][]byte{}
	names := map[string]bool{"libmygoapp.so": true, "libmytide_helper_runner_v1.so": true}
	all := append(append([]entry{}, m.Helpers...), m.Libraries...)
	for i, e := range all {
		executable := i < len(m.Helpers)
		name := e.Name
		if executable {
			if !idPattern.MatchString(e.ID) || e.Name != "" {
				return fmt.Errorf("invalid helper ID %q", e.ID)
			}
			name = "libmytide_helper_" + e.ID + ".so"
		} else {
			if e.ID != "" || !libraryPattern.MatchString(name) || strings.HasPrefix(name, "libmytide_helper_") {
				return fmt.Errorf("invalid dependency name %q", name)
			}
		}
		if names[name] {
			return fmt.Errorf("duplicate or reserved library %s", name)
		}
		names[name] = true
		for _, abi := range abis {
			spec, ok := e.Binaries[abi]
			if !ok {
				return fmt.Errorf("%s has no %s binary", name, abi)
			}
			if !filepath.IsLocal(spec.Path) {
				return fmt.Errorf("binary path must be relative to the repository: %q", spec.Path)
			}
			path, err := filepath.EvalSymlinks(filepath.Join(root, spec.Path))
			if err != nil {
				return err
			}
			realRoot, err := filepath.EvalSymlinks(root)
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(realRoot, path)
			if err != nil || !filepath.IsLocal(rel) {
				return fmt.Errorf("binary escapes repository: %s", spec.Path)
			}
			info, err := os.Stat(path)
			if err != nil {
				return err
			}
			if !info.Mode().IsRegular() || info.Size() > 256<<20 {
				return fmt.Errorf("invalid or oversized binary %s", spec.Path)
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			digest, err := hex.DecodeString(spec.SHA256)
			sum := sha256.Sum256(data)
			if err != nil || len(digest) != 32 || !bytes.Equal(digest, sum[:]) {
				return fmt.Errorf("SHA-256 mismatch for %s", spec.Path)
			}
			if err := validate(data, abi, executable); err != nil {
				return fmt.Errorf("%s: %w", spec.Path, err)
			}
			files[filepath.Join(abi, name)] = data
		}
	}
	// Only this dedicated generated directory is replaced. Refuse symlink parents.
	relative := "internal/androidhelpers/kotlin/build/mytide-helpers"
	cursor := root
	for _, part := range strings.Split(relative, "/") {
		cursor = filepath.Join(cursor, part)
		if info, err := os.Lstat(cursor); err == nil && info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("staging path contains a symlink: %s", cursor)
		} else if err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	target := filepath.Join(root, filepath.FromSlash(relative))
	if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
		return err
	}
	temp, err := os.MkdirTemp(filepath.Dir(target), ".helpers-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	if runnerNDK != "" {
		for _, abi := range abis {
			out := filepath.Join(temp, abi, "libmytide_helper_runner_v1.so")
			if err := os.MkdirAll(filepath.Dir(out), 0755); err != nil {
				return err
			}
			host := map[string]string{"windows": "windows-x86_64", "linux": "linux-x86_64", "darwin": "darwin-x86_64"}[runtime.GOOS]
			triple := map[string]string{"arm64-v8a": "aarch64-linux-android28", "x86_64": "x86_64-linux-android28", "armeabi-v7a": "armv7a-linux-androideabi28"}[abi]
			suffix := ""
			if runtime.GOOS == "windows" {
				suffix = ".exe"
			}
			compiler := filepath.Join(runnerNDK, "toolchains/llvm/prebuilt", host, "bin", "clang"+suffix)
			cmd := exec.Command(compiler, "--target="+triple, "-fPIE", "-pie", "-Wl,-z,max-page-size=16384", filepath.Join(root, "internal/androidhelpers/runner/runner.c"), "-ldl", "-o", out)
			if b, err := cmd.CombinedOutput(); err != nil {
				return fmt.Errorf("runner compilation: %w: %s", err, b)
			}
			b, err := os.ReadFile(out)
			if err != nil {
				return err
			}
			if err := validate(b, abi, true); err != nil {
				return err
			}
		}
	}
	for name, data := range files {
		p := filepath.Join(temp, name)
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			return err
		}
		if err := os.WriteFile(p, data, 0755); err != nil {
			return err
		}
	}
	if err := os.RemoveAll(target); err != nil {
		return err
	}
	if err := os.Rename(temp, target); err != nil {
		return err
	}
	fmt.Printf("Prepared %d Android native files for %s\n", len(files), strings.Join(abis, ","))
	return nil
}
