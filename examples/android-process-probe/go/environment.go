package main

/*
#include <stdlib.h>
extern char **environ;
static char* environment_at(int index) { return environ[index]; }
*/
import "C"

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"unsafe"

	"mytide-probe-helper/envsnapshot"
)

func sdkChildCheck() error {
	cmd := exec.Command(filepath.Join(os.Getenv("MYTIDE_HELPER_DIR"), "libmytide_helper_runner_v1.so"), filepath.Join(os.Getenv("MYTIDE_PLUGIN_DIR"), "bin", "sdk.so"), "sdk-child")
	cmd.Env = os.Environ()
	out, err := cmd.CombinedOutput()
	if err != nil || string(out) != "sdk-result:41\n" {
		return fmt.Errorf("nested SDK call failed")
	}
	return nil
}

var mainVariableEnvironment = os.Environ()
var mainInitEnvironment []string

func init() { mainInitEnvironment = os.Environ() }

func environmentCheck() error {
	temp, err := os.CreateTemp("", "mytide-native-probe-")
	if err != nil {
		return fmt.Errorf("default temporary directory unavailable")
	}
	temp.Close()
	defer os.Remove(temp.Name())
	var inherited []string
	for i := 0; ; i++ {
		v := C.environment_at(C.int(i))
		if v == nil {
			break
		}
		inherited = append(inherited, C.GoString(v))
	}
	slices.Sort(inherited)
	for name, snapshot := range map[string][]string{"dependency variable": envsnapshot.Variable, "dependency init": envsnapshot.Init, "main variable": mainVariableEnvironment, "main init": mainInitEnvironment, "main": os.Environ()} {
		copy := slices.Clone(snapshot)
		slices.Sort(copy)
		if !slices.Equal(copy, inherited) {
			return fmt.Errorf("environment differs at %s", name)
		}
	}
	// Test controlled values only. Errors contain variable names, never environment contents.
	for _, key := range []string{"MYTIDE_PLUGIN_DIR", "MYTIDE_DATA_DIR", "MYTIDE_HELPER_DIR", "MYTIDE_LIBRARY_DIR", "LD_LIBRARY_PATH", "TMPDIR"} {
		if os.Getenv(key) == "" {
			return fmt.Errorf("missing %s", key)
		}
	}
	if value, present := os.LookupEnv("MYTIDE_PROBE_EMPTY"); !present || value != "" {
		return fmt.Errorf("empty variable lost")
	}
	if _, present := os.LookupEnv("MYTIDE_PROBE_ABSENT"); present {
		return fmt.Errorf("absent variable changed")
	}
	if os.Getenv("MYTIDE_PROBE_COMPLEX") != "a=b 空格" {
		return fmt.Errorf("complex variable changed")
	}
	// os.Environ must be suitable for exec.Cmd.Env, including empty and UTF-8 values.
	cmd := exec.Command("/system/bin/sh", "-c", `printf '%s\n' "$MYTIDE_PLUGIN_DIR" "$MYTIDE_DATA_DIR" "$MYTIDE_HELPER_DIR" "$LD_LIBRARY_PATH" "$TMPDIR" "$MYTIDE_PROBE_COMPLEX"; test "${MYTIDE_PROBE_EMPTY+x}" = x && test -z "$MYTIDE_PROBE_EMPTY" && test "${MYTIDE_PROBE_ABSENT+x}" != x`)
	cmd.Env = os.Environ()
	out, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("child inheritance failed")
	}
	want := ""
	for _, key := range []string{"MYTIDE_PLUGIN_DIR", "MYTIDE_DATA_DIR", "MYTIDE_HELPER_DIR", "LD_LIBRARY_PATH", "TMPDIR", "MYTIDE_PROBE_COMPLEX"} {
		want += os.Getenv(key) + "\n"
	}
	if string(out) != want {
		return fmt.Errorf("child environment differs")
	}
	key := C.CString("MYTIDE_PROBE_MUTATION")
	defer C.free(unsafe.Pointer(key))
	if err := os.Setenv("MYTIDE_PROBE_MUTATION", "changed=value"); err != nil {
		return err
	}
	if value := C.getenv(key); value == nil || C.GoString(value) != "changed=value" {
		return fmt.Errorf("Setenv did not update C")
	}
	if err := os.Unsetenv("MYTIDE_PROBE_MUTATION"); err != nil {
		return err
	}
	if C.getenv(key) != nil {
		return fmt.Errorf("Unsetenv did not update C")
	}
	if strings.Contains(strings.Join(os.Environ(), "\n"), "MYTIDE_PROBE_MUTATION=") {
		return fmt.Errorf("Unsetenv did not update Go")
	}
	return nil
}
