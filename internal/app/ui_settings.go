package app

import (
	"os"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mygo-music/internal/i18n"
	"mygo-music/internal/local"
	"mygo-music/internal/music"
	"mygo-music/internal/plugin"
)

// openSettings routes every entry point into the main window.
func (a *app) openSettings() {
	a.showMain()
	a.open(route{page: pageSettings})
	a.queueOpen.Set(false)
	a.measureCache()
}

// openPlugins shows the Plugins page in the main window, on its Installed tab,
// where plugins are set up.
func (a *app) openPlugins() {
	a.showMain()
	a.open(route{page: pagePlugins})
}

// changed applies the settings everywhere and keeps them.
func (a *app) changed() {
	bump(a.settingsRev)
	if a.island != nil {
		a.island.apply()
	}
	a.syncDesktopLyrics()
	a.applyLowOverhead()
	if a.win != nil {
		a.syncDisplayAwake(a.win.IsVisible() && !a.win.IsMinimized())
	}
	a.settings.save()
	a.settings.applyAppearance()
	if a.notch != nil {
		a.notch.setEnabled(a.settings.Notch)
	}
	a.redraw()
}

// systemLanguages are the languages the system prefers; tests replace it.
var systemLanguages = func() []string { return mygo.App.PreferredLanguages() }

// setLanguage speaks another language from now on: the views say it as they
// redraw; the menus, and what the sources wrote out in it, are made anew.
func (a *app) setLanguage(code string) {
	a.settings.Language = code
	i18n.SetLanguage(i18n.Resolve(code, systemLanguages()))
	a.changed()
	if a.win != nil {
		a.setMenu()
		a.refreshTray()
	}
	if lib := a.libOf(local.ID); lib != nil {
		a.libraryChanged(lib)
	}
	// A plugin's pages are in the language it was asked in.
	if lib := a.library; pluginOf(lib) != nil {
		a.libraryChanged(lib)
	}
}

// choice is a select of labels, to translate, reporting the index of the one
// chosen once it changes.
func choice(key, label string, labels []string, at int, onChange func(int)) {
	names := make([]string, len(labels))
	for i, l := range labels {
		names[i] = T(l)
	}
	if len(names) == 0 {
		return
	}
	selected := ui.NewSignal(names[min(len(names)-1, max(0, at))])
	ui.Select(selected, names).Key(key).Label(label).Style(sty.Width(170)).OnChange(func() {
		for i, n := range names {
			if n == selected.Peek() {
				onChange(i)
				return
			}
		}
	})
}

// settingsRow is a setting of the settings window: what it is, what it means,
// and its control. It shows if a search finds it.
type settingsRow func(label, desc string, control func())

// settingsBlock is anything else in the settings, which a search finds by text.
type settingsBlock func(text string, draw func())

// settingsSection is a page of the settings. Its build only says what it has
// through row and block, for a search to go through them without drawing.
type settingsSection struct {
	id, title string
	icon      *ui.SVG
	build     func(row settingsRow, block settingsBlock)
}

// settingsMatch reports whether a search, lower case, finds any of the texts.
func settingsMatch(query string, texts ...string) bool {
	for _, t := range texts {
		if strings.Contains(strings.ToLower(t), query) {
			return true
		}
	}
	return false
}

// settingsSearch is the field that finds settings across all the pages.
func (a *app) settingsSearch(p palette) {
	focused := ui.NewSignal(false)
	field := ui.Row().Style(
		sty.Height(30), sty.Radius(8), sty.Align(sty.Stretch), sty.Margin(0, 0, 10, 0),
		sty.BorderWidth(1),
		sty.Dynamic(func() sty.Attr {
			if focused.Get() {
				return sty.Of(
					sty.Background(p.bg),
					sty.Shadow(sty.BoxShadow{Spread: 3, Color: p.accent.Alpha(0.25)}),
					sty.BorderColor(p.accent),
				)
			}
			return sty.Of(
				sty.Background(p.hover),
				sty.BorderColor(p.hairline),
			)
		}),
	)
	field.Children(func() {
		// The input fills the field, under its icon, so a click anywhere on
		// the field focuses it.
		ui.TextInputBase(a.settingsQuery).
			Placeholder(func() string { a.settingsRev.Get(); return T("Search") }).
			Key("search").
			Ref(&a.settingsSearchBox).
			Style(sty.Grow(1), sty.MinWidth(0), sty.PaddingStart(29), sty.PaddingEnd(9), sty.FontSize(13)).
			Label(func() string { a.settingsRev.Get(); return T("Search Settings") }).
			OnFocus(func(f bool) { focused.Set(f) })
		ui.Icon(iconSearch).Style(sty.Width(13), sty.Height(13), sty.TextColor(p.muted), sty.Position(sty.Absolute), sty.Left(9), sty.Top(7.5)).IgnoreInput(true)
	})
}

// settingsFinds reports whether a search finds anything in a section: all of it,
// if it's what the section is called.
func (a *app) settingsFinds(sec settingsSection, query string) bool {
	if settingsMatch(query, sec.title) {
		return true
	}
	found := false
	sec.build(func(label, desc string, _ func()) {
		found = found || settingsMatch(query, label, desc)
	}, func(text string, _ func()) {
		found = found || settingsMatch(query, text)
	})
	return found
}

// settingsGroup draws a section's rows, those a search finds if there is one,
// under its title if it has one.
func (a *app) settingsGroup(p palette, sec settingsSection, title, query string) {
	if title != "" {
		ui.Text(title).Style(sty.FontSize(12), sty.FontWeight(600), sty.TextColor(p.muted), sty.Margin(14, 4, 4, 4))
	}
	all := query == "" || settingsMatch(query, sec.title)
	ui.Column().Key(sec.id).Style(sty.Radius(30), sty.Padding(8), sty.Background(tideSurface(p))).Dividers(sty.Rule{Width: 1, Color: p.hairline}).Children(func() {
		sec.build(func(label, desc string, control func()) {
			if all || settingsMatch(query, label, desc) {
				settingsRowView(p, label, desc, control)
			}
		}, func(text string, draw func()) {
			if all || settingsMatch(query, text) {
				draw()
			}
		})
	})
}

// settingsRowView is a row of the settings: what it is, said under it, and its
// control at the end.
func settingsRowView(p palette, label, desc string, control func()) {
	row := ui.Row().Style(sty.Padding(16, 16), sty.Gap(16), sty.Align(sty.Center), sty.MinHeight(48))
	if mobileShell {
		row.Style(sty.Direction(sty.Vertical)).Style(sty.Align(sty.Stretch))
	}
	row.Children(func() {
		ui.Column().Style(sty.Grow(1), sty.Shrink(1), sty.MinWidth(0), sty.Gap(3)).Children(func() {
			ui.Text(label).Style(sty.FontSize(13.5), sty.FontWeight(500))
			if desc != "" {
				ui.Text(desc).Style(sty.FontSize(12), sty.TextColor(p.muted), sty.LineHeight(1.4))
			}
		})
		control()
	})
}

func (a *app) componentsPage() {
	a.scrollPage(func() {
		a.heading(T("Components"), "MYTide")
		ui.Dynamic(func() {
			a.settingsRev.Get()
			a.externalRev.Get()
			s := &a.settings
			add := func(id, title string, icon *ui.SVG, build func(row settingsRow, block settingsBlock)) {
				a.settingsGroup(a.pal, settingsSection{id, title, icon, build}, title, "")
			}
			add("desktop-lyrics", T("Desktop Lyrics"), iconLyrics, func(row settingsRow, block settingsBlock) { a.desktopLyricsSettings(row, block) })

			if runtime.GOOS == "windows" {
				add("music-island", T("Music Island"), iconLaptop, func(row settingsRow, block settingsBlock) {
					a.musicIslandSettings(row)
				})
			}
			// Only on macOS, the one with a notch player.
			if a.notch != nil {
				add("notch", T("Notch Player"), iconLaptop, func(row settingsRow, block settingsBlock) {
					row(T("Show the Notch Player"), T("A small player at the notch on top of the screen, which opens as the pointer rests on it"), func() {
						boundSwitch(
							&s.Notch).Key("notch").Label(T("Show the Notch Player")).OnChange(func() {
							a.changed()
						})
					})
					row(T("Show Activity While Playing"), T("The cover and levels beside the notch, which can cover menu bar icons there"), func() {
						boundSwitch(
							&s.NotchActivity).Key("activity").Label(T("Show Activity While Playing")).Disabled(!s.Notch).OnChange(func() {
							a.changed()
						})
					})
					row(T("Keep It Showing Without a Notch"), T("When off, move the pointer to the top center of the screen to bring it up, without covering the menu bar"), func() {
						boundSwitch(
							&s.NotchVirtual).Key("virtual").Label(T("Keep It Showing Without a Notch")).Disabled(!s.Notch).OnChange(func() {
							a.changed()
						})
					})
				})
			}

			if runtime.GOOS == "windows" {
				add("desktop-wallpaper", T("Desktop Wallpaper"), iconLaptop, func(row settingsRow, block settingsBlock) {
					a.musicWallpaperSetting(row)
				})
			}
		})
	})
}

// settingsSections are the pages of the settings, those that apply here.
func (a *app) settingsSections(p palette) []settingsSection {
	s := &a.settings
	var sections []settingsSection
	add := func(id, title string, icon *ui.SVG, build func(row settingsRow, block settingsBlock)) {
		sections = append(sections, settingsSection{id, title, icon, build})
	}

	add("general", T("General"), iconSettings, func(row settingsRow, block settingsBlock) {
		if runtime.GOOS == "windows" {
			row(T("Start with Windows"), T("Start in the system tray after signing in. Move the app first, then enable this setting."), func() {
				enabled := a.startup.enabled
				boundSwitch(
					&enabled).Key("start-with-windows").Label(T("Start with Windows")).Disabled(a.startup.write == nil).OnChange(func() {
					a.setStartup(enabled)
				})
			})
		}
		row(T("Low overhead mode"), T("Keep playback and loading; turn off stage, backgrounds, visualizers and decorative motion. Your appearance choices are kept."), func() {
			boundSwitch(
				&s.LowOverhead).Key("low-overhead").Label(T("Low overhead mode")).OnChange(func() {
				a.changed()
			})
		})
		if !mobileShell {
			row(T("Full screen"), T("Alt + Enter toggles full screen. Escape closes overlays first, then leaves full screen."), func() {
				on := a.isFullScreen()
				boundSwitch(
					&on).Key("fullscreen").Label(T("Full screen")).Disabled(a.screen == nil).OnChange(func() {
					a.setFullScreen(on)
				})
			})
			row(T("Keep display awake"), T("Prevent idle screen sleep while the main window is visible, even when paused. Hiding or closing the window releases it."), func() {
				boundSwitch(
					&s.KeepDisplayAwake).Key("keep-display-awake").Label(T("Keep display awake")).OnChange(func() {
					a.changed()
				})
			})
		}
		row(T("Language"), "", func() {
			follow := T("Follow System")
			names := []string{follow}
			chosen := follow
			for _, l := range i18n.Languages {
				names = append(names, l.Name)
				if l.Code == s.Language {
					chosen = l.Name
				}
			}
			boundSelect(
				&chosen, names).Key("language").Label(T("Language")).Style(sty.Width(170)).OnChange(func() {
				code := i18n.System
				for _, l := range i18n.Languages {
					if l.Name == chosen {
						code = l.Code
					}
				}
				a.setLanguage(code)
			})
		})
		// Only on macOS: elsewhere the icon is always in the notification
		// area.
		if runtime.GOOS == "darwin" {
			row(T("App Icon"), T("Shown in the menu bar, it opens the window again after you close it"), func() {
				labels := make([]string, len(appIcons))
				at := 0
				for i, ic := range appIcons {
					labels[i] = ic.label
					if ic.id == s.AppIcon {
						at = i
					}
				}
				choice("app-icon", T("App Icon"), labels, at, func(i int) {
					s.AppIcon = appIcons[i].id
					a.changed()
					a.changeAppIcon()
				})

			})
		}
	})

	add("playback", T("Playback"), iconVolume, func(row settingsRow, block settingsBlock) {
		row(T("Quality"), T("What's asked of plugins that have a choice, from the next song on"), func() {
			labels := make([]string, len(qualityLevels))
			at := 1
			for i, q := range qualityLevels {
				labels[i] = q.label
				if q.level == s.Quality {
					at = i
				}
			}
			choice("quality", T("Quality"), labels, at, func(i int) {
				s.Quality = qualityLevels[i].level
				a.changed()
			})

		})
		if a.anyCan("comments") {
			row(T("Top Comments in Quiet Parts"), T("In intros, breaks and outros, a song's top comments show in place of the lyrics"), func() {
				boundSwitch(
					&s.HotComments).Key("hot-comments").Label(T("Top Comments in Quiet Parts")).OnChange(func() {
					a.changed()
				})
			})
		}
		row(T("Even Out Loudness"), T("Adjust each song's volume by what its plugin measured of it, for them to sound as loud as each other"), func() {
			boundSwitch(
				&s.Normalize).Key("normalize").Label(T("Even Out Loudness")).OnChange(func() {
				a.pl.SetVolume(a.volume.Get())
				a.changed()
			})
		})
	})

	if !mobileShell {
		add("network", T("Network"), iconSettings, func(row settingsRow, block settingsBlock) { a.proxySettings(row) })
	}
	if hotkeysAvailable() {
		add("hotkeys", T("Global shortcuts"), iconSettings, func(row settingsRow, block settingsBlock) { a.hotkeySettingsView(row, block) })
	}
	add("cache", T("Cache"), iconDatabase, func(row settingsRow, block settingsBlock) {
		row(T("Song Cache"), Tf("Songs from elsewhere are kept here to play again at once, without the network. %s", a.cacheUsage()), func() {
			labels := make([]string, len(cacheLimits))
			at := 2
			for i, l := range cacheLimits {
				labels[i] = l.label
				if l.mb == s.CacheMB {
					at = i
				}
			}
			choice("cache", T("Song Cache"), labels, at, func(i int) {
				s.CacheMB = cacheLimits[i].mb
				a.changed()
				a.applyCacheLimit()
			})

		})
		row(T("Clear the Cache"), T("Delete all the songs kept here"), func() {
			ui.Button(T("Clear")).Key("clear-cache").Disabled(a.cacheUsed.Get() <= 0).OnClick(func() {
				a.clearCache()
			})
		})
		row(T("Artwork Cache"), Tf("Covers are kept on disk to load again across restarts. %s", cacheSizeUsage(a.imageCacheUsed)), func() {
			labels := make([]string, len(imageCacheLimits))
			at := 0
			for i, l := range imageCacheLimits {
				labels[i] = T(l.label)
				if l.mb == s.ArtworkCacheMB {
					at = i
				}
			}
			choice("artwork-cache", T("Artwork Cache"), labels, at, func(i int) {
				s.ArtworkCacheMB = imageCacheLimits[i].mb
				a.changed()
				a.applyImageCacheLimit()
			})

		})
		row(T("Clear Artwork Cache"), T("Delete pictures kept on disk; displayed covers stay visible. Songs are not removed."), func() {
			ui.Button(T("Clear")).Key("clear-artwork-cache").Disabled(a.imageCacheUsed <= 0).OnClick(func() {
				a.clearImageCache()
			})
		})
	})

	if a.captionsShown() && a.anyCan("shows") {
		add("podcasts", T("Podcasts"), iconPodcast, func(row settingsRow, block settingsBlock) { a.captionSettings(row) })
	}

	if a.updates {
		add("updates", T("Updates"), iconRefresh, func(row settingsRow, block settingsBlock) {
			desc := T("Check for a new version once a day")
			if t := lastUpdateCheck(); !t.IsZero() {
				desc = Tf("Check for a new version once a day. Last checked: %s", i18n.Ago(t, time.Now()))
			}
			row(T("Check for Updates Automatically"), desc, func() {
				on := updateChecks()
				boundSwitch(
					&on).Key("update-checks").Label(T("Check for Updates Automatically")).OnChange(func() {
					setUpdateChecks(on)
					bump(a.updaterRev)
				})
			})
			row(T("Download and Install Automatically"), T("Download new versions in the background, to take effect the next time the app opens"), func() {
				on := updateDownloads()
				boundSwitch(
					&on).Key("update-downloads").Label(T("Download and Install Automatically")).Disabled(!updateChecks()).OnChange(func() {
					setUpdateDownloads(on)
					bump(a.updaterRev)
				})
			})
			row(Tf("Current Version %s", mygo.App.Version()), "", func() {
				ui.Button(T("Check for Updates")).Key("check-updates").OnClick(func() {
					checkForUpdates()
				})
			})
		})
	}
	add("developer", T("Developer"), iconInfo, func(row settingsRow, block settingsBlock) {
		a.developerSettings(row, block)
	})
	add("about", T("About MYTide"), iconInfo, func(row settingsRow, block settingsBlock) {
		block("MYTide "+T("Current Version %s")+" "+T("GitHub Repository"), func() { a.aboutContent() })
	})
	return sections
}

// anyCan reports whether any source does what's named.
func (a *app) anyCan(what string) bool {
	for _, lib := range a.libs {
		if lib.can(what) {
			return true
		}
	}
	return false
}

// revealFolder shows a folder in the file manager, making it if need be;
// tests replace it.
var revealFolder = func(dir string) {
	os.MkdirAll(dir, 0o755)
	mygo.Shell.OpenPath(dir)
}

// setupNotice says what a plugin that needs setting up wants: what it said, or
// else the settings still empty, or else only that it does. A plugin may need
// something no field holds, such as a program installed or allowed, so the
// fields alone aren't the answer.
func setupNotice(lib *library, info music.Info) string {
	if lib.setupReason != "" {
		return lib.setupReason
	}
	var empty []string
	for _, st := range info.Settings {
		if strings.TrimSpace(lib.src.Setting(st.Key)) == "" {
			empty = append(empty, st.Label)
		}
	}
	if len(empty) > 0 {
		return Tf("Fill in %s for it to work", strings.Join(empty, ", "))
	}
	return Tf("%s needs setting up first", lib.name())
}

// pluginEnabled reports whether a plugin is on.
func (a *app) pluginEnabled(lib *library) bool { return slices.Contains(a.libs, lib) }

// pluginSwitch turns a plugin on or off; the last one on stays.
func (a *app) pluginSwitch(lib *library) {
	on := a.pluginEnabled(lib)
	last := on && len(a.libs) == 1
	boundSwitch(
		&on).Key("enabled").Label(Tf("Enable %s", lib.name())).Disabled(last).OnChange(func() {
		a.setPluginEnabled(lib, on)
	})
}

// guarded is a source with permissions: a plugin.
type guarded interface {
	Permissions() plugin.Permissions
	Granted() bool
	Grant(on bool) error
}

// programsWarning says which programs a plugin wants to start, before the
// listener lets it.
func programsWarning(programs plugin.Programs) string {
	if programs.Any() {
		return T("This plugin wants to start programs, which can do anything you can. Only allow it if you trust it.")
	}
	return Tf("This plugin wants to start %s, which can do anything you can. Only allow it if you trust it.", strings.Join(programs, ", "))
}

// grantPrograms changes the choice off the main thread, as the plugin starts
// over for it, and has the source load again with what it can do now.
func (a *app) grantPrograms(lib *library, g guarded, on bool) {
	go func() {
		err := g.Grant(on)
		a.post(func() {
			if err != nil {
				a.actionFailed(lib, err, T("Couldn't change that"))
				return
			}
			// Starting programs may be what it needed setting up for.
			lib.needsSetup, lib.askedSetup, lib.setupReason = false, false, ""
			a.libraryChanged(lib)
		})
	}()
}

// sourceSetting draws the control a source asks for, falling back to a text
// field saved on submission or blur for legacy or unsupported metadata.
func (a *app) sourceSetting(lib *library, st music.Setting, p palette) {
	if a.typedSourceSetting(lib, st, p) {
		return
	}
	key := lib.id + "\x00" + st.Key
	text := a.settingText[key]
	if text == nil {
		v := lib.src.Setting(st.Key)
		text = ui.NewSignal(v)
		a.settingText[key] = text
	}
	ui.Column().Style(sty.Gap(4)).Children(func() {
		ui.Text(st.Label).Style(sty.FontSize(12.5), sty.FontWeight(500))
		in := ui.TextInput(text)
		in.Key("value").Style(sty.AlignSelf(sty.Start), sty.Width(320), sty.MaxWidth(sty.Percent(100)), sty.FontSize(13)).Label(st.Label)
		save := func() { a.keepSetting(lib, st.Key, text.Get()) }
		in.OnSubmit(save).OnFocusLeave(save)
		if st.Help != "" {
			ui.Text(st.Help).Style(sty.FontSize(11.5), sty.TextColor(p.muted), sty.LineHeight(1.4))
		}
		if st.Link != "" {
			ui.RichText(func() { ui.Link(st.Link, st.Link) }).Style(sty.FontSize(11.5))
		}
	})
}

// keepSetting gives a source a setting, off the main thread, and loads anew
// what it may now be able to show.
func (a *app) keepSetting(lib *library, key, value string) {
	a.saveSetting(lib, key, value, nil)
}

type settingWrite struct{ value string }

// pendingSetting includes a queued edit, even before the source starts saving it.
func (a *app) pendingSetting(lib *library, key string) string {
	if pending := a.settingPending[lib.id+"\x00"+key]; pending != nil {
		return pending.value
	}
	return lib.src.Setting(key)
}

// saveSetting runs completion on the main thread. Typed controls suppress
// duplicate writes themselves and must be able to retry a failed persistence
// or plugin callback even if SetSetting already changed the in-memory value.
func (a *app) saveSetting(lib *library, key, value string, done func(error)) {
	if done == nil && a.pendingSetting(lib, key) == value {
		return
	}
	if a.settingPending == nil {
		a.settingPending = map[string]*settingWrite{}
	}
	pendingKey := lib.id + "\x00" + key
	pending := &settingWrite{value: value}
	a.settingPending[pendingKey] = pending
	// SetSetting persists the whole source map. Keep UI writes in initiation
	// order so controls cannot race the same settings.json temporary file.
	if a.settingSaves == nil {
		a.settingSaves = map[*library]<-chan struct{}{}
	}
	previous := a.settingSaves[lib]
	finished := make(chan struct{})
	a.settingSaves[lib] = finished
	go func() {
		if previous != nil {
			<-previous
		}
		err := lib.src.SetSetting(key, value)
		close(finished)
		a.post(func() {
			if a.settingSaves[lib] == finished {
				delete(a.settingSaves, lib)
			}
			if a.settingPending[pendingKey] == pending {
				delete(a.settingPending, pendingKey)
			}
			if done != nil {
				done(err)
			}
			if err != nil {
				a.toast.Set(Tf("Couldn't keep the setting: %s", err.Error()))
				return
			}
			lib.needsSetup, lib.askedSetup, lib.setupReason = false, false, ""
			a.libraryChanged(lib)
			a.loadAccount(lib)
		})
	}()
}
