package main

import (
	"crypto/sha256"
	endian "encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// Build-time validation must reject a desktop ELF, wrong ABI, or incompatible page alignment.
func TestValidateELF(t *testing.T) {
	good := fixture()
	for _, tc := range []struct {
		name string
		edit func([]byte)
		abi  string
		fail bool
	}{
		{"android", func([]byte) {}, "x86_64", false},
		{"wrong ABI", func([]byte) {}, "arm64-v8a", true},
		{"desktop linker", func(b []byte) { copy(b[180:], "/lib64/ld-linux-x86-64.so.2\x00") }, "x86_64", true},
		{"4k alignment", func(b []byte) { endian.LittleEndian.PutUint64(b[112:], 4096) }, "x86_64", true},
		{"not PIE", func(b []byte) { endian.LittleEndian.PutUint16(b[16:], 2) }, "x86_64", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := append([]byte{}, good...)
			tc.edit(b)
			if err := validate(b, tc.abi, true); (err != nil) != tc.fail {
				t.Fatal(err)
			}
		})
	}
}

func fixture() []byte {
	b := make([]byte, 256)
	copy(b, []byte{0x7f, 'E', 'L', 'F', 2, 1, 1})
	endian.LittleEndian.PutUint16(b[16:], 3)
	endian.LittleEndian.PutUint16(b[18:], 62)
	endian.LittleEndian.PutUint32(b[20:], 1)
	endian.LittleEndian.PutUint64(b[24:], 0x1000)
	endian.LittleEndian.PutUint64(b[32:], 64)
	endian.LittleEndian.PutUint16(b[52:], 64)
	endian.LittleEndian.PutUint16(b[54:], 56)
	endian.LittleEndian.PutUint16(b[56:], 2)
	endian.LittleEndian.PutUint32(b[64:], 1)
	endian.LittleEndian.PutUint64(b[96:], 256)
	endian.LittleEndian.PutUint64(b[104:], 256)
	endian.LittleEndian.PutUint64(b[112:], 16384)
	endian.LittleEndian.PutUint32(b[120:], 3)
	endian.LittleEndian.PutUint64(b[128:], 180)
	endian.LittleEndian.PutUint64(b[152:], 21)
	copy(b[180:], "/system/bin/linker64\x00")
	// Include only the NUL-terminated interpreter bytes.
	endian.LittleEndian.PutUint64(b[152:], uint64(len("/system/bin/linker64\x00")))
	return b
}

// A missing ABI/hash mismatch must not stage a partial bundle, and an empty manifest removes stale helpers.
func TestPrepareBundle(t *testing.T) {
	root := t.TempDir()
	b := fixture()
	os.WriteFile(filepath.Join(root, "echo.so"), b, 0600)
	sum := fmt.Sprintf("%x", sha256.Sum256(b))
	m := manifest{Version: 1, Helpers: []entry{{ID: "echo_v1", Binaries: map[string]binary{"x86_64": {Path: "echo.so", SHA256: sum}}}}}
	save := func() {
		b, _ := json.Marshal(m)
		if err := os.WriteFile(filepath.Join(root, "android-helpers.json"), b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	save()
	if err := prepare(root, []string{"x86_64"}); err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(root, "internal/androidhelpers/kotlin/build/mytide-helpers/x86_64/libmytide_helper_echo_v1.so")
	if _, err := os.Stat(output); err != nil {
		t.Fatal(err)
	}
	if err := prepare(root, []string{"arm64-v8a"}); err == nil {
		t.Fatal("missing ABI accepted")
	}
	m.Helpers[0].Binaries["x86_64"] = binary{Path: "echo.so", SHA256: "00"}
	save()
	if err := prepare(root, []string{"x86_64"}); err == nil {
		t.Fatal("wrong hash accepted")
	}
	if _, err := os.Stat(output); err != nil {
		t.Fatal("failed validation damaged prior staging")
	}
	m.Helpers = nil
	save()
	if err := prepare(root, []string{"x86_64"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(output); !os.IsNotExist(err) {
		t.Fatal("stale helper retained", err)
	}
}
