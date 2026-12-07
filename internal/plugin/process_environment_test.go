package plugin

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// SDK helpers need plugin-owned scratch and an ordered dependency path; inherited environment survives.
func TestAndroidNativeEnvironment(t *testing.T) {
	// Unix TempDir honors TMPDIR. Create the fixture before deliberately
	// poisoning the inherited scratch path that the helper must override.
	p := &Plugin{dir: filepath.Join(t.TempDir(), "plugin"), data: filepath.Join(t.TempDir(), "data")}
	bin := filepath.Join(t.TempDir(), "runner.so")
	libs := filepath.Join(p.dir, "native")
	t.Setenv("MYTIDE_ENV_TEST", "preserved")
	t.Setenv("TMPDIR", "/unusable-desktop-tmp")
	values, err := p.androidProcessEnvironment(bin, libs)
	if err != nil {
		t.Fatal(err)
	}
	env := map[string]string{}
	for _, value := range values {
		k, v, ok := strings.Cut(value, "=")
		if ok {
			env[k] = v
		}
	}
	if env["MYTIDE_ENV_TEST"] != "preserved" || env["MYTIDE_LIBRARY_DIR"] != libs || env["LD_LIBRARY_PATH"] != libs+":"+filepath.Dir(bin) || env["TMPDIR"] != filepath.Join(p.data, "native-tmp") {
		t.Fatal("incorrect native environment")
	}
	file, err := os.CreateTemp(env["TMPDIR"], "check-")
	if err != nil {
		t.Fatal(err)
	}
	file.Close()
}
