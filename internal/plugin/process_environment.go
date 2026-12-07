package plugin

import (
	"os"
	"path/filepath"
)

// Each Android helper gets writable scratch space and explicit resource paths.
// It must not rely on desktop /tmp or os.Executable pointing into its plugin.
func (p *Plugin) androidProcessEnvironment(executable, libraryDir string) ([]string, error) {
	scratch := filepath.Join(p.data, "native-tmp")
	if err := os.MkdirAll(scratch, 0700); err != nil {
		return nil, err
	}
	return append(os.Environ(),
		"MYTIDE_PLUGIN_DIR="+p.dir, "MYTIDE_DATA_DIR="+p.data,
		"MYTIDE_HELPER_DIR="+filepath.Dir(executable), "MYTIDE_LIBRARY_DIR="+libraryDir,
		"TMPDIR="+scratch, "LD_LIBRARY_PATH="+libraryDir+":"+filepath.Dir(executable)), nil
}
