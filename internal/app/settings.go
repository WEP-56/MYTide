package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/egoist/mygo"

	"mygo-music/internal/davsync"
	"mygo-music/internal/i18n"
)

// settings are the listener's choices, kept in settings.json in the user
// data directory.
type settings struct {
	// Language is what the app speaks: i18n.English or i18n.Chinese, or
	// i18n.System for the system's.
	Language string `json:"language"`
	// Source is the ID of the source last used.
	Source string `json:"source,omitempty"`
	// Captions writes down episodes as they play, for their captions, on this
	// device, once the listener has the model.
	Captions bool `json:"captions"`
	// DisabledPlugins are the IDs of the plugins turned off. All are on until
	// then, the built-in one included.
	DisabledPlugins []string `json:"disabledPlugins,omitempty"`
	// PluginsChecked is when plugins were last checked for new versions, once a
	// day, and PluginUpdates the versions found, by plugin.
	PluginsChecked time.Time         `json:"pluginsChecked,omitzero"`
	PluginUpdates  map[string]string `json:"pluginUpdates,omitempty"`
	// Notch shows the quick player around the notch: the listener turns
	// it on.
	Notch  bool           `json:"notch"`
	Island islandSettings `json:"island"`
	// Windows only. A local opt-in, separate from both existing overlays.
	MusicWallpaper       bool   `json:"musicWallpaper,omitempty"`
	MusicWallpaperCustom bool   `json:"musicWallpaperCustom,omitempty"`
	MusicWallpaperImage  string `json:"musicWallpaperImage,omitempty"`
	// DesktopLyrics shows a bar of the song's lyrics over the taskbar: the
	// listener turns it on. The rest say how that bar looks and where it
	// sits, their zero values keeping it as it began: floating above the
	// taskbar, two lines, the theme's accent sung and the rest white.
	DesktopLyrics         bool    `json:"desktopLyrics"`
	DesktopLyricsTaskbar  bool    `json:"desktopLyricsTaskbar,omitempty"`  // over the taskbar itself, one line tall as it is
	DesktopLyricsSingle   bool    `json:"desktopLyricsSingle,omitempty"`   // one line, without the translation under it
	DesktopLyricsFont     string  `json:"desktopLyricsFont,omitempty"`     // a font family, "" for the theme's
	DesktopLyricsSize     int     `json:"desktopLyricsSize,omitempty"`     // of the sung line, 0 for 22
	DesktopLyricsWeight   int     `json:"desktopLyricsWeight,omitempty"`   // 0 for bold, 400 for regular
	DesktopLyricsAlign    string  `json:"desktopLyricsAlign,omitempty"`    // "left" to start at the left, "" to center
	DesktopLyricsPlayed   string  `json:"desktopLyricsPlayed,omitempty"`   // hex of what's sung, "" for the accent
	DesktopLyricsPending  string  `json:"desktopLyricsPending,omitempty"`  // hex of what's yet to be sung, "" for white 55%
	DesktopLyricsBg       bool    `json:"desktopLyricsBg,omitempty"`       // a background behind the words
	DesktopLyricsBgColor  string  `json:"desktopLyricsBgColor,omitempty"`  // hex of it, "" for black 60%
	DesktopLyricsOpacity  float64 `json:"desktopLyricsOpacity,omitempty"`  // of that background, 0 for 0.6
	DesktopLyricsUnlocked bool    `json:"desktopLyricsUnlocked,omitempty"` // the bar takes the pointer, to move and resize it
	DesktopLyricsX        int     `json:"desktopLyricsX,omitempty"`        // where the listener left the bar, 0 to place it anew
	DesktopLyricsY        int     `json:"desktopLyricsY,omitempty"`
	DesktopLyricsW        int     `json:"desktopLyricsW,omitempty"`
	DesktopLyricsH        int     `json:"desktopLyricsH,omitempty"`
	// LyricSurface is where those words show: "desktop" for the bar,
	// "notch" for the quick player around the notch, "both" for the two.
	// Empty, as settings saved before the choice show, is the bar.
	LyricSurface string `json:"lyricSurface,omitempty"`
	// NotchActivity shows the cover and the music's levels beside the
	// notch while music plays, which hides the menu bar there.
	NotchActivity bool `json:"notchActivity"`
	// NotchVirtual keeps a notch of the app's own showing at the top of a
	// display without one; else it shows only while the pointer asks.
	NotchVirtual bool `json:"notchVirtual"`
	// NotchGreeted says the notch showed itself, once, as the first song
	// played (greet).
	NotchGreeted bool `json:"notchGreeted"`
	// Quality is what's asked of sources: standard, high or lossless. A source
	// may ignore it.
	Quality string `json:"quality"`
	// Appearance is light, dark, or system to follow the system.
	Appearance  string      `json:"appearance"`
	WindowGlass windowGlass `json:"windowGlass"`
	// ProgressWave animates the entire played section, using live spectrum levels.
	ProgressWave bool `json:"progressWave"`
	// LyricsStage shows lyrics on the stage, Folia's style, in Now
	// Playing, rather than scrolling.
	LyricsStage bool `json:"lyricsStage"`
	// StageStyle is how the stage sets its lyrics (stageStyles): empty for
	// Folia's classic, or the id of another of its visualizers.
	StageStyle string `json:"stageStyle,omitempty"`
	// PlayerStyle is how Now Playing shows the song playing
	// (playerStyles): empty for its cover, or a retro player's id.
	PlayerStyle string `json:"playerStyle,omitempty"`
	// StageSparks throws sparks off each word on the stage as it is sung,
	// whatever its style.
	StageSparks bool `json:"stageSparks,omitempty"`
	// Volume is where the volume was left, from 0 to 1.
	Volume float64 `json:"volume"`
	// Normalize evens out the loudness of tracks, by what their source
	// measured of each.
	Normalize bool `json:"normalize"`
	// HotComments shows a song's top comments in its quiet parts, in place of
	// the lyrics (quietComment), for a source with comments: the listener
	// turns it on.
	HotComments bool `json:"hotComments"`
	// Fog reads the legacy smoke-background switch when no style was saved.
	Fog      bool   `json:"fog,omitempty"`
	Backdrop string `json:"backdrop,omitempty"`
	// AppIcon is where the app's icon shows on macOS (appIcons); elsewhere
	// it is always in the notification area.
	AppIcon string `json:"appIcon"`
	// CacheMB is how many megabytes the songs kept on disk may take; 0
	// keeps none.
	CacheMB int `json:"cacheMB"`
	// ArtworkCacheMB bounds compressed cover data independently of songs.
	ArtworkCacheMB int `json:"artworkCacheMB"`
	// DeveloperLogging enables a bounded, in-memory log for this session.
	DeveloperLogging bool `json:"developerLogging,omitempty"`
	LowOverhead      bool `json:"lowOverhead,omitempty"`
	KeepDisplayAwake bool `json:"keepDisplayAwake,omitempty"`
	// SearchHistory keeps submitted keywords, most recent first.
	SearchHistoryState *davsync.SearchHistory `json:"searchHistoryState,omitempty"`
	SearchHistory      []string               `json:"searchHistory,omitempty"`
	Hotkeys            hotkeySettings         `json:"hotkeys,omitzero"`
	ProxyMode          string                 `json:"proxyMode,omitempty"`
	ProxyURL           string                 `json:"proxyURL,omitempty"`

	path string // where they were loaded from, and are saved to
}

func defaultSettings() settings {
	return settings{WindowGlass: defaultWindowGlass(), Island: defaultIslandSettings(), Language: i18n.Chinese, NotchActivity: true, Quality: "high", Appearance: "system", Volume: 0.8, Normalize: true, ProgressWave: true, AppIcon: "dock-and-menubar", CacheMB: 2048, ArtworkCacheMB: 512}
}

func settingsPath() (string, error) {
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "settings.json"), nil
}

// loadSettings reads the settings, or returns the defaults.
func loadSettings() settings {
	s := defaultSettings()
	if path, err := settingsPath(); err == nil {
		if b, err := os.ReadFile(path); err == nil {
			json.Unmarshal(b, &s)
		}
		s.path = path
	}
	s.StageStyle = s.stageStyle()
	return s
}

// save keeps the settings where they were loaded from; defaults that were
// never loaded, as in tests, are not saved.
func (s settings) save() error {
	path := s.path
	if path == "" {
		return nil
	}
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o600)
}

// applyAppearance makes the windows light, dark, or follow the system. Only
// a new one: it repaints every window, waiting for the main thread, and any
// setting changed applies it.
func (s settings) applyAppearance() {
	src := mygo.ThemeSystem
	switch s.Appearance {
	case "light":
		src = mygo.ThemeLight
	case "dark":
		src = mygo.ThemeDark
	}
	if src != mygo.Theme.Source() {
		mygo.Theme.SetSource(src)
	}
}

// qualityLevels are what can be asked of sources, by what they sound like.
var qualityLevels = []struct{ level, label string }{
	{"standard", N("Standard")},
	{"high", N("High")},
	{"lossless", N("Lossless")},
}

// cacheLimits are the sizes the song cache may take, in megabytes.
var cacheLimits = []struct {
	mb    int
	label string
}{
	{0, N("Off")},
	{1024, N("1 GB")},
	{2048, N("2 GB")},
	{5120, N("5 GB")},
	{10240, N("10 GB")},
}

var imageCacheLimits = []struct {
	mb    int
	label string
}{
	{0, N("Off")}, {128, N("128 MB")}, {256, N("256 MB")}, {512, N("512 MB")}, {1024, N("1 GB")},
}
