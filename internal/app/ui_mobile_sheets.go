//go:build android || mytide_mobile

package app

import (
	"fmt"
	"github.com/egoist/mygo/ui"

	"mygo-music/internal/i18n"
	"mygo-music/internal/local"
	"mygo-music/internal/music"
	"time"
)

func (a *app) mobileOpen(kind string) {
	mobileHaptic()
	a.mobile.sheet = kind
	a.mobile.sheetOpen = true
	a.mobileNav = false
	a.queueOpen = false
	a.mobileSources = false
}
func (a *app) mobileOpenSong(kind string, tr *music.Track) {
	copy := *tr
	a.mobile.song = &copy
	a.mobileOpen(kind)
}
func (a *app) mobileChoose(title string, options []string, selected string, pick func(string)) {
	a.mobile.title = title
	a.mobile.options = options
	a.mobile.selected = selected
	a.mobile.pick = pick
	a.mobileOpen("options")
}
func (a *app) mobileSheetTitle() string {
	switch a.mobile.sheet {
	case "queue":
		return T("Playback Queue")
	case "song":
		if a.mobile.song != nil {
			return a.mobile.song.Name
		}
	case "comments":
		return T("Comments")
	case "stage":
		return T("Stage Style")
	case "sources":
		return T("Music Source")
	case "manage":
		return T("App Menu")
	case "playlists":
		return T("Playlists")
	case "sleep":
		return T("Sleep Timer")
	case "install":
		return T("Install a Plugin")
	case "proxy":
		return T("Proxy")
	case "options":
		return a.mobile.title
	}
	return "MYTide"
}
func (a *app) mobileSheets(c *ui.Context) {
	if a.queueOpen {
		a.mobileOpen("queue")
	}
	if a.mobileSources {
		a.mobileOpen("sources")
	}
	kind := a.mobile.sheet
	p := a.pal
	height := float32(.76)
	switch kind {
	case "manage":
		height = .44 // four entries: plugins, settings, appearance, cloud sync
	case "sleep", "install", "options":
		height = .52
	}
	a.mobileSheet(c, height, func() {
		head := ui.Row(c).Padding(6, 20, 12, 20).Gap(8).AlignItems(ui.Center)
		a.mobileSheetPull(c, head)
		head.Children(func() {
			ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
				ui.Text(c, a.mobileSheetTitle()).FontSize(18).FontWeight(800).TextColor(p.text).SingleLine()
				if kind == "queue" {
					ui.Text(c, a.pl.Origin()).FontSize(12.5).TextColor(p.muted).SingleLine()
				} else if (kind == "song" || kind == "comments") && a.mobile.song != nil {
					ui.Text(c, a.mobile.song.ArtistNames()).FontSize(12.5).TextColor(p.muted).SingleLine()
				}
			})
			if kind == "queue" {
				if segmented(c, &a.queueTab, T("Pending"), T("Recommended")) {
					a.drawerList = ui.ListState{}
				}
			} else {
				if iconButton(c, iconX, 18, p.muted, T("Close")).Size(40, 40).Clicked() {
					a.mobile.sheetOpen = false
				}
			}
		})
		switch kind {
		case "queue":
			a.mobileQueueBody(c)
		case "comments":
			a.mobileComments(c)
		default:
			ui.Scroll(c.Key(kind)).Grow(1).MinHeight(0).Children(func() {
				ui.Column(c).Padding(0, 8, 20, 8).Children(func() {
					switch kind {
					case "song":
						a.mobileSongActions(c)
					case "stage":
						a.mobileStageOptions(c)
					case "sources":
						a.mobileSourceOptions(c)
					case "manage":
						if a.mobileAction(c, iconPlug, T("Plugins"), "", false).Clicked() {
							a.open(route{page: pagePlugins})
							a.history = nil
						}
						if a.mobileAction(c, iconSettings, T("Settings"), "", false).Clicked() {
							a.open(route{page: pageSettings})
							a.history = nil
						}
						if a.mobileAction(c, iconPalette, T("Appearance"), "", false).Clicked() {
							a.open(route{page: pageAppearance})
							a.history = nil
						}
						if a.mobileAction(c, iconCloud, T("Cloud Sync"), "", false).Clicked() {
							a.open(route{page: pageCloudSync})
							a.history = nil
						}
					case "playlists":
						a.mobilePlaylists(c)
					case "sleep":
						a.mobileSleepOptions(c)
					case "install":
						a.mobileInstallOptions(c)
					case "proxy":
						a.mobileProxySettings(c)
					case "options":
						for _, option := range a.mobile.options {
							if a.mobileAction(c.Key(option), nil, option, "", option == a.mobile.selected).Clicked() {
								pick := a.mobile.pick
								a.mobile.sheetOpen = false
								if pick != nil {
									pick(option)
								}
							}
						}
					}
				})
			})
		}
	})
}
func (a *app) mobileAction(c *ui.Context, icon *ui.SVG, label, sub string, selected bool) ui.Element {
	p := a.pal
	b := ui.ButtonBase(c).MinHeight(54).Padding(8, 12).Gap(14).AlignItems(ui.Center).Label(label).TextColor(p.text)
	if b.Pressed() {
		b.Background(p.press)
	}
	b.Children(func() {
		if icon != nil {
			ui.Icon(c, icon).Size(21, 21).TextColor(p.muted)
		}
		ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
			ui.Text(c, label).FontSize(15).FontWeight(600).SingleLine()
			if sub != "" {
				ui.Text(c, sub).FontSize(12.5).TextColor(p.muted)
			}
		})
		if selected {
			ui.Icon(c, iconCheck).Size(20, 20).TextColor(p.accent)
		}
	})
	return b
}
func (a *app) mobileSongActions(c *ui.Context) {
	tr := a.mobile.song
	if tr == nil {
		return
	}
	lib := a.trackLib(tr)
	if lib == nil {
		return
	}
	action := func(icon *ui.SVG, label string, fn func()) {
		if a.mobileAction(c.Key(label), icon, label, "", false).Clicked() {
			a.mobile.sheetOpen = false
			fn()
		}
	}
	if !tr.Unavailable {
		action(iconNext, T("Play Next"), func() { a.playNextTrack(*tr) })
		action(iconQueue, T("Add to Queue"), func() { a.enqueueTrack(*tr) })
	}
	if lib.can("addToPlaylist") {
		action(iconPlus, T("Add to Playlist"), func() { a.mobile.addSong = tr; a.mobileOpen("playlists") })
	}
	if lib.can("comments") {
		action(iconComment, T("Comments"), func() { a.mobileOpenSong("comments", tr) })
	}
	for _, ar := range tr.Artists {
		if ar.ID != "" && lib.can("artist") {
			ar := ar
			action(iconUser, Tf("Go to Artist: %s", ar.Name), func() { a.openArtist(lib.id, ar.ID) })
		}
	}
	if tr.Album.ID != "" && lib.can("album") {
		action(iconAlbum, Tf("Go to Album: %s", tr.Album.Name), func() { a.open(route{page: pageAlbum, src: lib.id, id: tr.Album.ID}) })
	}
	action(iconClock, T("Sleep Timer"), func() { a.mobileOpen("sleep") })
	action(iconNote, T("Copy Title and Artists"), func() {
		if copyText(tr.Name+" - "+tr.ArtistNames()) == nil {
			a.toast = T("Copied")
		}
	})
	if a.canDownload(tr) {
		action(iconDownload, T("Download…"), func() { a.download(*tr) })
	}
}
func (a *app) mobileQueueBody(c *ui.Context) {
	order, at := a.pl.PlayOrder()
	q := a.pl.Queue()
	if len(order) == 0 {
		a.mobileEmpty(c, T("Nothing in the queue yet"))
		return
	}
	indices := []int{}
	for r := range order {
		if a.queueTab == 0 && r >= at || a.queueTab == 1 && r != at {
			indices = append(indices, r)
		}
	}
	if len(indices) == 0 {
		a.mobileEmpty(c, T("No recommendations"))
		return
	}
	ui.List(c.Key(a.queueTab), &a.drawerList, len(indices), func(i int) {
		r := indices[i]
		qi := order[r]
		if qi < 0 || qi >= len(q) {
			return
		}
		tr := &q[qi]
		a.mobileSongRow(c, tr, func() {
			if r == at {
				a.pl.TogglePlay()
			} else {
				a.pl.Jump(qi)
			}
		}, func() {
			if r == at {
				ui.Text(c, T("Now Playing")).FontSize(11).TextColor(a.pal.accent)
			} else if a.queueTab == 0 {
				if iconButton(c, iconX, 18, a.pal.muted, T("Remove from Queue")).Size(44, 44).Clicked() {
					a.pl.RemoveOrder(r)
				}
			} else {
				if iconButton(c, iconPlus, 20, a.pal.muted, T("Add to Queue")).Size(44, 44).Clicked() {
					a.enqueueTrack(*tr)
				}
			}
		})
	}).Grow(1).MinHeight(0)
}
func (a *app) mobileSongRow(c *ui.Context, tr *music.Track, play func(), trail func()) {
	ui.Row(c).Height(64).Padding(6, 8, 6, 20).Gap(8).AlignItems(ui.Center).Children(func() {
		row := ui.ButtonBase(c).Grow(1).MinWidth(0).Height(52).Gap(14).AlignItems(ui.Center).Label(tr.Name).Disabled(tr.Unavailable)
		row.Children(func() {
			a.coverSeeded(c, tr.Album.ImageURL, tr.ID, 128, 46, 13)
			ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
				fg := a.pal.text
				if sameTrack(a.pl.Current(), tr) {
					fg = a.pal.accent
				}
				ui.Text(c, tr.Name).FontSize(15).FontWeight(600).TextColor(fg).SingleLine()
				ui.Text(c, tr.ArtistNames()+" · "+tr.Album.Name).FontSize(12.5).TextColor(a.pal.muted).SingleLine()
			})
		})
		if row.Clicked() {
			play()
		}
		if trail != nil {
			trail()
		} else if iconButton(c, iconMore, 20, a.pal.muted, T("More")).Size(44, 44).Clicked() {
			a.mobileOpenSong("song", tr)
		}
	})
}
func (a *app) mobileEmpty(c *ui.Context, label string) {
	ui.Column(c).Grow(1).Padding(28).Center().Gap(16).Children(func() {
		a.coverSeeded(c, "", label, 100, 84, 24)
		ui.Text(c, label).FontSize(15).FontWeight(700).TextColor(a.pal.muted).TextAlign(ui.Center)
	})
}
func (a *app) mobileStageOptions(c *ui.Context) {
	ui.Grid(c).Columns(3).Gap(10).Padding(8, 12, 16, 12).Children(func() {
		for _, style := range stageStyles {
			if !stageStyleAvailable(style.id) {
				continue
			}
			selected := a.settings.stageStyle() == style.id
			bg, fg := a.pal.card2, a.pal.text
			if selected {
				bg, fg = a.pal.text, a.pal.bg
			}
			b := ui.ButtonBase(c.Key(style.id)).Column().Padding(12).Gap(12).Radius(20).Background(bg).TextColor(fg).Label(T(style.label))
			b.Children(func() {
				ui.Box(c).Height(36).WidthPercent(100).Draw(func(p *ui.Painter, r ui.Rect) { drawStageSketch(p, r, style.id, fg) })
				ui.Text(c, T(style.label)).FontSize(15).FontWeight(800)
			})
			if b.Clicked() {
				a.settings.StageStyle = style.id
				a.choosePane(paneStage)
				a.settings.save()
			}
		}
	})
	a.mobileToggle(c, T("Sparks"), "", &a.settings.StageSparks)
	ui.Text(c, T("Player Background")).FontSize(15).FontWeight(700).Padding(16, 12, 8, 12)
	ui.Grid(c.Key("stage-backgrounds")).Columns(2).Gap(10).Padding(8, 12, 16, 12).Role(ui.RoleRadioGroup).Label(T("Player Background")).Children(func() {
		for i, style := range backdropStyles {
			selected := i == a.settings.backdropIndex()
			bg, border := a.pal.card2, a.pal.hairline
			if selected {
				bg, border = a.pal.tint.Alpha(.12), a.pal.tint
			}
			b := ui.ButtonBase(c.Key(style.id)).Column().MinWidth(0).Padding(8).Gap(6).Radius(16).Background(bg).Border(1, border).Role(ui.RoleRadio).Checked(selected).Label(T(style.label))
			b.Children(func() {
				ui.Image(c, backdropThumbnails()[style.id]).WidthPercent(100).Height(42).Fit(ui.Cover).Radius(8).AccessHidden(true)
				ui.Text(c, T(style.label)).FontSize(12).FontWeight(700).SingleLine()
			})
			if b.Clicked() {
				a.selectBackdrop(i)
			}
		}
	})
}
func (a *app) mobileSourceOptions(c *ui.Context) {
	for _, lib := range a.libs {
		sub := T("Not Signed In")
		if lib.account != nil {
			sub = lib.account.Name
		} else if lib.id == local.ID {
			sub = T("Local music")
		}
		if a.mobileAction(c.Key(lib.id), iconNote, lib.name(), sub, lib == a.library).Clicked() {
			a.mobile.sheetOpen = false
			a.switchSource(lib.id)
		}
	}
}
func (a *app) mobilePlaylists(c *ui.Context) {
	lib := a.library
	if tr := a.mobile.addSong; tr != nil {
		lib = a.trackLib(tr)
	}
	if lib == nil {
		return
	}
	if a.mobile.addSong == nil {
		ui.Box(c).Padding(12).Children(func() { segmented(c, &a.mobile.listTab, T("My Playlists"), T("Saved Playlists")) })
	}
	list := lib.mine
	if a.mobile.listTab == 1 && a.mobile.addSong == nil {
		list = lib.saved
	}
	if len(list) == 0 {
		a.mobileEmpty(c, T("Your music starts here"))
	}
	for _, pl := range list {
		if a.mobile.addSong != nil && pl.Fixed {
			continue
		}
		if a.mobileAction(c.Key(pl.ID), iconPlaylist, pl.Name, "", false).Clicked() {
			a.mobile.sheetOpen = false
			if a.mobile.addSong != nil {
				a.addTo(lib, pl.ID, a.mobile.addSong)
				a.mobile.addSong = nil
			} else {
				a.open(route{page: pagePlaylist, src: lib.id, id: pl.ID})
			}
		}
	}
}
func (a *app) mobileComments(c *ui.Context) {
	tr := a.mobile.song
	if tr == nil {
		return
	}
	lib := a.trackLib(tr)
	if lib == nil || !lib.can("comments") {
		a.mobileEmpty(c, T("No comments yet"))
		return
	}
	cs := a.commentsFor(tr)
	ui.Scroll(c).Grow(1).MinHeight(0).TrackScroll(&cs.scroll).Children(func() {
		ui.Column(c).Padding(0, 20, 24, 20).Gap(18).Children(func() {
			for _, cm := range cs.list {
				ui.Column(c.Key(cm.ID)).Gap(7).Children(func() {
					ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
						a.avatar(c, cm.AvatarURL, 32, a.pal.card2)
						ui.Text(c, cm.Author).FontSize(13).TextColor(a.pal.muted).SingleLine().Grow(1).MinWidth(0)
						if cs.lib.can("likeComment") {
							fg := a.pal.muted
							if cm.Liked {
								fg = a.pal.accent
							}
							if iconButton(c, iconThumb, 16, fg, T("Like")).Size(36, 36).Clicked() {
								a.toggleCommentLike(cm.ID)
							}
						}
						ui.Text(c, fmt.Sprint(cm.Likes)).FontSize(11).TextColor(a.pal.faint)
					})
					ui.Text(c, cm.Text).FontSize(14).LineHeight(1.55).TextColor(a.pal.text)
				})
			}
			if cs.loading {
				ui.Text(c, T("Loading…")).TextColor(a.pal.muted)
			} else if cs.err != "" {
				ui.Text(c, cs.err).TextColor(a.pal.muted)
				if pillButton(c, nil, T("Retry"), a.pal.card2, a.pal.text).Clicked() {
					a.loadComments()
				}
			} else if cs.more {
				if pillButton(c, nil, T("Load More"), a.pal.card2, a.pal.text).Clicked() {
					a.loadComments()
				}
			} else if len(cs.list) == 0 {
				a.mobileEmpty(c, T("No comments yet"))
			}
		})
	})
	if lib.can("postComment") {
		ui.Row(c).Padding(8, 20).Gap(8).Children(func() {
			ui.TextInput(c, &cs.draft).Grow(1).MinWidth(0).Placeholder(T("Write a comment…"))
			if pillButton(c, nil, T("Post"), a.pal.tint, a.pal.onTint).Disabled(cs.posting).Clicked() {
				a.postComment(cs)
			}
		})
	}
}
func (a *app) mobileSleepOptions(c *ui.Context) {
	for _, minutes := range []int{0, 15, 30, 45, 60, -1} {
		label := T("Off")
		if minutes == -1 {
			label = T("After Current Song")
		}
		if minutes > 0 {
			label = Tf("%d minutes", minutes)
		}
		if a.mobileAction(c.Key(minutes), iconClock, label, "", minutes == 0 && a.mobile.sleepUntil.IsZero()).Clicked() {
			a.pl.StopAfterCurrent = minutes == -1
			a.mobile.sleepGeneration++
			gen := a.mobile.sleepGeneration
			a.mobile.sleepUntil = time.Time{}
			a.mobile.sheetOpen = false
			if minutes > 0 {
				a.mobile.sleepUntil = time.Now().Add(time.Duration(minutes) * time.Minute)
				sessionAfter(time.Duration(minutes)*time.Minute, func() {
					if a.mobile.sleepGeneration != gen {
						return
					}
					a.mobile.sleepUntil = time.Time{}
					if a.pl.Playing() {
						a.pl.TogglePlay()
					}
					a.saveBackgroundState()
				})
			}
		}
	}
}
func (a *app) mobileInstallOptions(c *ui.Context) {
	for _, entry := range []struct {
		label string
		fn    func()
	}{{T("From GitHub…"), a.askForRepo}, {T("From a Zip…"), func() { a.installFromDisk(false) }}, {T("From a Folder…"), func() { a.installFromDisk(true) }}} {
		if a.mobileAction(c.Key(entry.label), iconPlus, entry.label, "", false).Disabled(a.installer.busy).Clicked() {
			a.mobile.sheetOpen = false
			entry.fn()
		}
	}
}
func (a *app) mobileToggle(c *ui.Context, label, hint string, value *bool) {
	ui.Row(c).Padding(14, 16).Gap(14).AlignItems(ui.Center).Children(func() {
		ui.Column(c).Grow(1).MinWidth(0).Gap(4).Children(func() {
			ui.Text(c, label).FontSize(14.5).FontWeight(600)
			if hint != "" {
				ui.Text(c, hint).FontSize(12).TextColor(a.pal.muted)
			}
		})
		b := ui.ButtonBase(c).Size(46, 28).Shrink(0).Radius(14).Label(label)
		bg := a.pal.faint
		if *value {
			bg = a.pal.accent
		}
		b.Background(bg)
		b.Children(func() {
			x := float32(3)
			if *value {
				x = 21
			}
			ui.Box(c).Absolute().Left(b.AnimateTo("knob", x, ui.Snappy)).Top(3).Size(22, 22).Radius(11).Background(white)
		})
		if b.Clicked() {
			*value = !*value
			a.changed()
		}
	})
}
func (a *app) mobileSettings(c *ui.Context) {
	s := &a.settings
	p := a.pal
	choose := func(c *ui.Context, label, value string, options []string, fn func(string)) {
		if a.mobileSettingChoice(c, label, value).Clicked() {
			a.mobileChoose(label, options, value, fn)
		}
	}
	group := func(title string, icon *ui.SVG, body func()) {
		ui.Row(c).Gap(8).Padding(10, 4).AlignItems(ui.Center).Children(func() {
			ui.Icon(c, icon).Size(16, 16).TextColor(p.muted)
			ui.Text(c, title).FontSize(12).FontWeight(700).TextColor(p.muted)
		})
		ui.Column(c).Radius(22).Background(p.card).Padding(0, 4).Children(body)
	}
	ui.Scroll(c).Grow(1).TrackScroll(&a.pageScroll).Children(func() {
		ui.Column(c).Padding(8, 20, 24, 20).Gap(10).Children(func() {
			group(T("General"), iconSettings, func() {
				a.mobileToggle(c, T("Low overhead mode"), T("Keep playback and loading; turn off stage, backgrounds, visualizers and decorative motion. Your appearance choices are kept."), &s.LowOverhead)
				names := []string{T("Follow System"), i18n.Languages[1].Name, "English"}
				codes := []string{i18n.System, i18n.Chinese, i18n.English}
				value := names[0]
				for i, code := range codes {
					if s.Language == code {
						value = names[i]
					}
				}
				choose(c, T("Language"), value, names, func(v string) {
					for i, n := range names {
						if n == v {
							a.setLanguage(codes[i])
						}
					}
				})
			})
			group(T("Playback"), iconVolume, func() {
				labels := []string{T("Standard"), T("High"), T("Lossless")}
				qualities := []string{"standard", "high", "lossless"}
				value := labels[1]
				for i, q := range qualities {
					if s.Quality == q {
						value = labels[i]
					}
				}
				choose(c, T("Quality"), value, labels, func(v string) {
					for i, n := range labels {
						if n == v {
							s.Quality = qualities[i]
							a.changed()
						}
					}
				})
				value = T("Off")
				if a.pl.StopAfterCurrent {
					value = T("After Current Song")
				}
				if !a.mobile.sleepUntil.IsZero() {
					value = a.mobile.sleepUntil.Format("15:04")
				}
				if a.mobileAction(c, nil, T("Sleep Timer"), value, false).Clicked() {
					a.mobileOpen("sleep")
				}
				a.mobileToggle(c, T("Top Comments in Quiet Parts"), "", &s.HotComments)
				a.mobileToggle(c, T("Volume Normalization"), "", &s.Normalize)
			})
			group(T("Cache"), iconFolder, func() {
				labels := []string{T("Off"), "1 GB", "2 GB", "5 GB"}
				sizes := []int{0, 1024, 2048, 5120}
				value := fmt.Sprintf("%d MB", s.CacheMB)
				for i, size := range sizes {
					if s.CacheMB == size {
						value = labels[i]
					}
				}
				choose(c, T("Song Cache"), value, labels, func(v string) {
					for i, n := range labels {
						if n == v {
							s.CacheMB = sizes[i]
							a.changed()
							a.applyCacheLimit()
						}
					}
				})
				if a.mobileAction(c, nil, T("Clear Cache"), a.cacheUsage(), false).Clicked() {
					a.mobileChoose(T("Clear Cache"), []string{T("Clear"), T("Cancel")}, "", func(v string) {
						if v == T("Clear") {
							a.clearCache()
						}
					})
				}
				labels = make([]string, len(imageCacheLimits))
				value = fmt.Sprintf("%d MB", s.ArtworkCacheMB)
				for i, limit := range imageCacheLimits {
					labels[i] = T(limit.label)
					if s.ArtworkCacheMB == limit.mb {
						value = labels[i]
					}
				}
				choose(c, T("Artwork Cache"), value, labels, func(v string) {
					for _, limit := range imageCacheLimits {
						if v == T(limit.label) {
							s.ArtworkCacheMB = limit.mb
							a.changed()
							a.applyImageCacheLimit()
						}
					}
				})
				if a.mobileAction(c, nil, T("Clear Artwork Cache"), cacheSizeUsage(a.imageCacheUsed), false).Clicked() {
					a.mobileChoose(T("Clear Artwork Cache"), []string{T("Clear"), T("Cancel")}, "", func(v string) {
						if v == T("Clear") {
							a.clearImageCache()
						}
					})
				}
			})
			group(T("Network"), iconSettings, func() {
				labels := map[string]string{"system": T("System Proxy"), "none": T("No Proxy"), "custom": T("Custom Proxy")}
				if a.mobileAction(c, nil, T("Proxy"), labels[proxyMode(*s)], false).Clicked() {
					a.proxyEdit = &proxyDraft{proxyMode(*s), s.ProxyURL}
					a.mobileOpen("proxy")
				}
			})
			group(T("About MYTide"), iconInfo, func() { a.aboutContent(c) })
		})
	})
}

func (a *app) mobileProxySettings(c *ui.Context) {
	a.proxySettings(c, func(label, desc string, control func()) {
		settingsRowView(c, a.pal, label, desc, control)
	})
}

func (a *app) mobileSettingChoice(c *ui.Context, label, value string) ui.Element {
	b := ui.ButtonBase(c).MinHeight(54).Padding(12, 12).Gap(12).AlignItems(ui.Center).Label(label).TextColor(a.pal.text)
	if b.Pressed() {
		b.Background(a.pal.press)
	}
	b.Children(func() {
		ui.Text(c, label).FontSize(14.5).FontWeight(600).Grow(1).MinWidth(0)
		ui.Text(c, value).FontSize(12.5).TextColor(a.pal.muted).MaxWidthPercent(45).SingleLine()
		ui.Icon(c, iconArrowRight).Size(14, 14).TextColor(a.pal.faint)
	})
	return b
}
