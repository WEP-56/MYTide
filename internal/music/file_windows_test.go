//go:build windows

package music

import "testing"

// Plugins with drive letters in the URL authority used to lose the drive.
func TestWindowsPluginFileURLs(t *testing.T) {
	for input, want := range map[string]string{
		"file:///C:/Music/a%20b.mp3":      `C:\Music\a b.mp3`,
		"file://C:/Music/a.mp3":           `C:\Music\a.mp3`,
		"file://server/share/a.mp3":       `\\server\share\a.mp3`,
		"file://localhost/C:/Music/a.mp3": `C:\Music\a.mp3`,
	} {
		got, ok := PathOf(input)
		if !ok || got != want {
			t.Errorf("PathOf(%q) = %q, %v; want %q", input, got, ok, want)
		}
	}
}
