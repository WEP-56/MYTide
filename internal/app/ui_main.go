package app

import (
	"runtime"
	"time"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"

	"mygo-music/internal/music"
)

const sidebarWidth = 240

func (a *app) sideWidth() float32 {
	if a.navCollapsed {
		return 68
	}
	return sidebarWidth
}

func (a *app) view(c *ui.Context) {
	a.lowOverheadFrame(c)
	t := *c.Theme()
	a.pal = paletteFor(&t)
	p := a.pal
	useAccent(&t, p)
	t.Selection = p.accent.Alpha(0.3)
	c.SetTheme(&t)
	if mobileShell {
		a.mobileView(c)
		return
	}

	a.shortcuts(c)
	c.OnShortcut(ui.Cmd, ui.KeyK, func() {
		a.nowPlaying, a.queueOpen = false, false
		a.searchBox.Focus(c)
	})
	c.OnShortcut(ui.Cmd, ui.KeyComma, a.openSettings)

	// Back to the front, after the listener may have changed their
	// playlists elsewhere.
	active := c.WindowActive()
	if active && a.wasBehind {
		a.freshen()
	}
	a.wasBehind = !active

	if c.Vibrancy() {
		c.Root().Background(ui.Transparent)
	}
	root := ui.Box(c).Fill()
	if !c.Focused(a.searchBox) && !c.Focused(a.libFilterBox) && !c.Focused(a.settingsSearchBox) && !c.Focused(a.community.box) {
		root.OnShortcut(0, ui.KeySpace, a.pl.TogglePlay)
		c.OnShortcut(0, ui.KeySpace, a.pl.TogglePlay)
	}
	npOpen, npSettled := a.npState(c)
	root.Children(func() {
		shell := ui.Column(c).Fill().AlignItems(ui.Stretch)
		if !c.Vibrancy() {
			shell.Background(p.sidebar)
		}
		shell.Children(func() {
			if npOpen && npSettled {
				// Covered by Now Playing: not built, keeping scroll states intact.
				return
			}
			a.titleBar(c)
			body := ui.Row(c).Grow(1).MinHeight(0).AlignItems(ui.Stretch)
			body.Children(func() {
				side := ui.Column(c.Key("sidebar")).Width(a.sideWidth()).Shrink(0)
				side.Children(func() { a.sidebar(c) })
				// Keyed, so that a popover of the sidebar opening or closing
				// keeps what the page and its bars hold, their edges' fades.
				mainBox := ui.Box(c.Key("main")).Grow(1).MinWidth(0).Radius(22, 0, 0, 0).Clip().Background(p.bg)
				shadowSoft(mainBox, p)
				mainBox.Children(func() {
					a.content(c)
					a.pageTop(c)
					a.playerBar(c)
				})
			})
		})
		a.nowPlayingLayer(c, npOpen, npSettled)
		a.queueDrawer(c)
	})
	a.toastViewport(c)
	a.signInDialog(c, a.pal)
	a.installDialog(c, a.pal)
	a.playlistNameDialog(c)
	a.deletePlaylistDialog(c)
	a.signOutDialog(c)
	if a.toast != "" {
		c.Toast(a.toast)
		a.toast = ""
	}
	a.askLikes()
	a.syncWindows()
}

func (a *app) toastViewport(c *ui.Context) {
	p := a.pal
	ui.ToastViewportBase(c, func(viewport ui.Element, toasts []ui.Toast) {
		bottomPad := float32(playerBarHeight + 16)
		if a.nowPlaying {
			bottomPad = 28
		}
		viewport.Padding(16, 16, bottomPad, 16).AlignItems(ui.Center).Gap(8)
		for _, t := range toasts {
			toast := ui.ToastBase(c, t)
			row := toast.Root.Row().Gap(10).Padding(10, 16, 10, 12).Radius(16).AlignItems(ui.Center).Background(p.text).TextColor(p.bg)
			shadowFloat(row, p)
			row.Transition(ui.ElementTransition{
				Animation: &ui.Snappy,
				Enter:     &ui.Motion{Y: 14, Scale: 0.92},
				Exit:      &ui.Motion{Y: 8, Scale: 0.95},
			})
			row.Children(func() {
				ui.Box(c).Size(24, 24).Radius(12).Center().Background(p.bg.Alpha(0.18)).Children(func() {
					ui.Icon(c, iconCheck).Size(13, 13).TextColor(p.bg)
				})
				ui.Text(c, t.Title).FontSize(13.5).FontWeight(500).TextColor(p.bg).SingleLine()
			})
		}
	})
}

func (a *app) toggleAppearance() {
	if a.pal.dark {
		a.settings.Appearance = "light"
		a.toast = T("Switched to light theme")
	} else {
		a.settings.Appearance = "dark"
		a.toast = T("Switched to dark theme")
	}
	a.changed()
}

// titleBar is the full-width top window bar from React's Desktop.tsx:
// brand logo + source switcher, back/forward history buttons, centered pill
// search box, and a quick light/dark theme toggle beside the window buttons.
func (a *app) titleBar(c *ui.Context) {
	p := a.pal
	h := topBar(c)
	leftPad := float32(16)
	if l := c.TitleBar().Left; l > 0 {
		leftPad = l + 14
	}
	rightPad := float32(16)
	if r := c.TitleBar().Right; r > 0 {
		rightPad = r + 10
	}
	bar := ui.Row(c.Key("title-bar")).Height(h).Shrink(0).Padding(0, rightPad, 0, leftPad).Gap(6).AlignItems(ui.Center).DragWindow()
	bar.Children(func() {
		ui.Row(c).Gap(9).Margin(0, 8, 0, 0).AlignItems(ui.Center).Shrink(0).Children(func() {
			tideLogo(c, 22)
			ui.Text(c, "MYTide").FontSize(13.5).FontWeight(600).TextColor(p.text).SingleLine()
		})
		a.sourceSwitcher(c)

		canBack := len(a.history) > 0 || a.nowPlaying
		back := iconButton(c.Key("back"), iconArrowLeft, 18, p.muted, T("Back")).Disabled(!canBack)
		if !canBack {
			back.Opacity(0.38)
		}
		if back.Clicked() {
			a.back()
		}
		canFwd := len(a.forward) > 0
		fwd := iconButton(c.Key("forward"), iconArrowRight, 18, p.muted, T("Forward")).Disabled(!canFwd)
		if !canFwd {
			fwd.Opacity(0.38)
		}
		if fwd.Clicked() {
			a.goForward()
		}

		ui.Row(c).Grow(1).MinWidth(0).Justify(ui.Center).PaddingX(12).Children(func() {
			if a.can("search") {
				ui.Box(c.Key("tide-top-search")).Grow(1).MaxWidth(500).Children(func() {
					a.searchField(c)
				})
			}
		})

		themeIcon := iconMoon
		if p.dark {
			themeIcon = iconSun
		}
		if iconButton(c.Key("theme-toggle"), themeIcon, 17, p.muted, T("Switch Theme")).Clicked() {
			a.toggleAppearance()
		}
		a.fullScreenButton(c, p.muted)
	})
}

func (a *app) shortcuts(c *ui.Context) {
	c.OnShortcut(ui.Alt, ui.KeyEnter, a.toggleFullScreen)
	c.OnShortcut(0, ui.KeyBack, a.back)
	c.OnShortcut(0, ui.KeyForward, a.goForward)
	c.OnShortcut(ui.Cmd, ui.KeyBracketLeft, a.back)
	c.OnShortcut(ui.Cmd, ui.KeyBracketRight, a.goForward)
	c.OnShortcut(ui.Cmd, ui.KeyF, func() {
		a.nowPlaying, a.queueOpen = false, false
		a.searchBox.Focus(c)
	})
	if a.queueOpen || a.nowPlaying || a.isFullScreen() {
		c.OnShortcut(0, ui.KeyEscape, func() {
			if a.queueOpen {
				a.queueOpen = false
			} else if a.isFullScreen() {
				a.setFullScreen(false)
			} else {
				a.nowPlaying = false
			}
		})
	}
	if a.nowPlaying && a.pl.Current() != nil {
		for i, t := range a.npTabs() {
			c.OnShortcut(ui.Cmd, ui.Key1+ui.Key(i), func() { a.choosePane(t.pane) })
		}
	}
}

// open opens a page, remembering the one before for the back button, and
// closes Now Playing over it, though it is the page open. A page of another
// source makes that source the active one.
func (a *app) open(r route) {
	wasMobilePage := a.mobilePage
	if mobileShell {
		a.mobilePage, a.mobileNav = true, false
		a.mobile.sheetOpen = false
	}
	a.manageMenuOpen = false
	a.nowPlaying = false
	if r.src == "" {
		r.src = a.route.src
	}
	if r == a.route {
		return
	}
	if mobileShell && !wasMobilePage {
		a.history, a.forward = nil, nil
	} else {
		a.history, a.forward = append(a.history, a.route), nil
	}
	a.show(r)
}

// show shows the page of r.
func (a *app) show(r route) {
	if r.src == "" {
		r.src = a.route.src
	}
	a.installer.marked = "" // a plugin just installed is marked until the listener leaves
	lib := a.libOf(r.src)
	if lib == nil {
		// Its source went away since: the active one's Home instead.
		r = route{page: pageHome, src: a.library.id}
		lib = a.library
		if mobileShell {
			a.mobileHomeReturn()
		}
	}
	a.activate(lib)
	a.route = r
	if r.page == pageSearch {
		a.query, a.searched = r.query, r
	}
	a.load(r)
}

// load loads what the page of r shows, unless it has.
func (a *app) load(r route) {
	lib := a.libOf(r.src)
	if lib == nil {
		return
	}
	switch r.page {
	case pageHome, pageExplore:
		if lib.home == nil && !lib.homeLoading && lib.can("home") {
			a.loadHome(lib)
		} else {
			a.freshenHome()
		}
	case pageLibrary:
		if !lib.likedPaged.loaded && lib.can("liked") {
			a.loadLikedPage(lib)
		} else if lib.can("liked") {
			a.freshenLiked(lib)
		}
		if !lib.savedAlbumsPaged.loaded && lib.can("savedAlbums") {
			a.loadSavedAlbums(lib)
		}
		if lib.can("browse") && lib.id == "local" {
			a.loadBrowse(lib, "songs", false)
			a.loadBrowse(lib, "albums", false)
			a.loadBrowse(lib, "artists", false)
		}
	case pageSettings:
		a.measureCache()
	case pagePlaylist:
		a.loadPlaylist(lib, r.id, false)
	case pageSearch:
		a.loadSearch(r, false)
	case pageArtist:
		a.loadArtist(lib, r.id)
	case pageAlbum:
		a.loadAlbum(lib, r.id)
	case pageShow:
		a.loadShow(lib, r.id)
	case pageShows:
		a.loadSubscribed(lib)
	case pageStations:
		a.loadStations(lib)
	case pageLiked:
		if !lib.likedPaged.loaded {
			a.loadLikedPage(lib)
		} else {
			a.freshenLiked(lib)
		}
	case pageSavedAlbums:
		if !lib.savedAlbumsPaged.loaded {
			a.loadSavedAlbums(lib)
		}
	case pageBrowse:
		a.loadBrowse(lib, r.id, false)
	case pageSection:
		if r.id != "" {
			a.loadBrowse(lib, r.id, false)
		}
	case pagePlugins:
		if r.id == communityTab {
			a.loadCommunity()
		}
	}
}

// back goes to the page before, as the back button of a mouse does, or
// closes Now Playing, which covers the pages.
func (a *app) back() {
	if a.nowPlaying {
		a.nowPlaying = false
		return
	}
	if len(a.history) == 0 {
		return
	}
	a.forward = append(a.forward, a.route)
	r := a.history[len(a.history)-1]
	a.history = a.history[:len(a.history)-1]
	a.show(r)
}

// goForward goes to the page back left, as the forward button of a mouse
// does.
func (a *app) goForward() {
	if len(a.forward) == 0 {
		return
	}
	a.history = append(a.history, a.route)
	r := a.forward[len(a.forward)-1]
	a.forward = a.forward[:len(a.forward)-1]
	a.nowPlaying = false
	a.show(r)
}

func (a *app) sidebar(c *ui.Context) {
	collapsed := a.navCollapsed
	padX := float32(12)
	if collapsed {
		padX = 10
	}
	ui.Column(c).Fill().Padding(4, padX, 12, padX).Gap(4).DragWindow().Children(func() {
		toggleBtn := ui.ButtonBase(c.Key("nav-collapse")).Size(44, 40).Radius(12).Center().FocusRing(false).Label(T("Toggle Sidebar"))
		if toggleBtn.Hovered() {
			toggleBtn.Background(a.pal.hover)
		}
		toggleBtn.Children(func() {
			ui.Icon(c, iconMenu).Size(19, 19).TextColor(a.pal.muted)
		})
		if toggleBtn.Clicked() {
			a.navCollapsed = !a.navCollapsed
		}

		items := a.sidebarItems()
		ui.Scroll(c.Key("nav")).TrackScroll(&a.navScroll).Grow(1).Margin(0, -4).Padding(0, 4).Gap(3).Children(func() {
			for _, n := range items {
				a.navItem(c, n.icon, n.label, n.route)
			}
			if a.searched.query != "" && a.searched.src == a.id {
				a.navItem(c, iconSearch, T("Search Results"), a.searched)
			}
			if a.can("playlists") && !collapsed {
				a.myPlaylists(c, T("My Playlists"), a.mine, true, &a.mineCollapsed)
				a.myPlaylists(c, T("Saved Playlists"), a.saved, false, &a.savedCollapsed)
			}
		})

		a.accountRow(c)
	})
}

func (a *app) navItem(c *ui.Context, icon *ui.SVG, label string, r route) {
	p := a.pal
	collapsed := a.navCollapsed
	selected := a.route.page == r.page && !a.nowPlaying && (r.page != pageBrowse || a.route.id == r.id)
	b := ui.ButtonBase(c.Key(label)).Height(42).Radius(12).AlignItems(ui.Center).FocusRing(false).Label(label)
	if collapsed {
		b.Justify(ui.Center)
	} else {
		b.PaddingX(12).Gap(13).Justify(ui.Start)
	}
	bg := ui.Transparent
	switch {
	case selected:
		bg = p.card
		shadowSoft(b, p)
	case b.Hovered():
		bg = p.hover
	}
	b.Background(b.AnimateColor("bg", bg, ui.Animation{Duration: 140 * time.Millisecond}))
	iconCol, textCol := p.muted, p.muted
	if selected {
		iconCol, textCol = p.accent, p.text
	} else if b.Hovered() {
		iconCol, textCol = p.text, p.text
	}
	b.Children(func() {
		ui.Icon(c, icon).Size(19, 19).TextColor(iconCol).Shrink(0)
		if !collapsed {
			ui.Text(c, label).FontSize(14.5).FontWeight(500).TextColor(textCol).SingleLine().Shrink(1).MinWidth(0)
		}
	})
	if b.Clicked() {
		a.open(r)
	}
}

// clearSearch empties the field and returns to the platform's home surface.
func (a *app) clearSearch() {
	a.searched, a.query = route{}, ""
	a.dismissSuggestions()
	if a.route.page == pageSearch && !a.nowPlaying {
		if mobileShell {
			a.mobileHomeReturn()
		} else {
			a.open(route{page: pageHome})
		}
	}
}

// The phone's home is the listening surface; pageHome is plugin content.
func (a *app) mobileHomeReturn() {
	a.mobilePage, a.mobileNav, a.mobileSources = false, false, false
	a.queueOpen, a.mobile.sheetOpen, a.manageMenuOpen = false, false, false
	a.history, a.forward = nil, nil
	a.nowPlaying = true
	a.dismissSuggestions()
}

// playerBarHeight is the room reserved along the foot of the pages for the
// floating player bar.
const playerBarHeight = 104

// pageGap is the room between the top of the main surface and its content.
const pageGap = 12

// insets returns the room at the top and bottom of the rounded main surface.
func (a *app) insets(c *ui.Context) (top, bottom float32) {
	if mobileShell {
		return 8, 8
	}
	return 14, playerBarHeight
}

// topEdgePad is the room above/below the caption strip.
const topEdgePad = 6

// buttonsHeight is the height of the window title bar off macOS.
const buttonsHeight = topBarHeight + topEdgePad

// topBar returns the height of the full-width header strip along the top of
// the window.
func topBar(c *ui.Context) float32 {
	if runtime.GOOS != "darwin" {
		return buttonsHeight
	}
	return max(c.TitleBar().Height, buttonsHeight)
}

// topBarHeight is the base height of the strip along the top.
const topBarHeight = 42

// startMark marks where a page's content starts, first in what scrolls:
// once it has moved up inside mainBox (which sits below topBar), content is
// under the top scroll edge.
func (a *app) startMark(c *ui.Context) {
	b := ui.Box(c.Key("start-mark")).Height(0).Bounds()
	if b.W > 0 {
		top, _ := a.insets(c)
		a.underTop = b.Y < topBar(c)+top+pageGap-0.5
	}
}

// endMark marks where a page's content ends, last in what scrolls: while it
// is below the top of the player zone, content is under the player.
func (a *app) endMark(c *ui.Context) {
	b := ui.Box(c.Key("end-mark")).Height(0).Bounds()
	if b.W > 0 {
		_, h := c.Size()
		_, bottom := a.insets(c)
		a.underBottom = b.Y > h-bottom+0.5
	}
}

// edgeShown returns how much of a scroll edge shows over el.
func edgeShown(el ui.Element, under bool) float32 {
	target := float32(0)
	if under {
		target = 1
	}
	return el.AnimateTo("shown", target, ui.Animation{Duration: 180 * time.Millisecond})
}

// pageTop draws a subtle frosted scroll edge at the top of the rounded main
// surface once content scrolls under it.
func (a *app) pageTop(c *ui.Context) {
	top, _ := a.insets(c)
	edge := ui.Box(c.Key("top-edge")).Absolute().Top(0).Left(0).Right(0).Height(top).PassThrough().
		Material(glass.ScrollEdge{Hard: false, Background: a.pal.bg})
	edge.Opacity(edgeShown(edge, a.underTop))
}

func (a *app) content(c *ui.Context) {
	// A new page starts at its top. Not as it is opened: a control in a
	// list, as a page's tabs in its header, opens it as the list builds.
	if a.scrolled != a.route {
		a.trackList, a.pageScroll, a.scrolled = ui.ListState{}, ui.ScrollState{}, a.route
	}
	a.underTop, a.underBottom = false, false
	switch a.route.page {
	case pageHome:
		a.homePage(c)
	case pageExplore:
		a.explorePage(c)
	case pageLibrary:
		a.libraryPage(c)
	case pageSettings:
		a.embeddedSettingsPage(c)
	case pageAppearance:
		a.appearancePage(c)
	case pageCloudSync:
		a.cloudSyncPage(c)
	case pagePlaylist:
		a.playlistPage(c)
	case pageSearch:
		a.searchPage(c)
	case pageStations:
		a.stationsPage(c)
	case pageArtist:
		a.artistPage(c)
	case pageAlbum:
		a.albumPage(c)
	case pageShow:
		a.showPage(c)
	case pageShows:
		a.showsPage(c)
	case pageLiked:
		a.likedPage(c)
	case pageSavedAlbums:
		a.savedAlbumsPage(c)
	case pageBrowse:
		a.browsePage(c)
	case pageSection:
		a.sectionPage(c)
	case pagePlugins:
		a.pluginsPage(c)
	}
}

// centered shows a message, with a retry button if retry is set: what a
// page shows in place of what failed to load. Where the source wants the
// listener to sign in or set it up, it offers that.
func (a *app) centered(c *ui.Context, err string, retry func()) {
	top, bottom := a.insets(c)
	ui.Column(c).Grow(1).Padding(top, 32, bottom, 32).Center().Children(func() {
		a.emptyStateCard(c, kindRings, T("Something went wrong"), err, func() {
			a.remedy(c)
			if retry != nil && pillButton(c.Key("retry"), iconRefresh, T("Retry"), a.pal.card2, a.pal.text).Clicked() {
				retry()
			}
		})
	})
}

// remedy is a button that takes the listener where the source's error can be
// fixed, if it said one.
func (a *app) remedy(c *ui.Context) {
	lib := a.library
	switch {
	case lib.needsSignIn && lib.signedOut():
		if pillButton(c.Key("sign-in"), iconUser, T("Sign In"), a.pal.accent, a.pal.onAccent).Clicked() {
			a.promptSignIn(lib)
		}
	case lib.needsSetup:
		if pillButton(c.Key("setup"), iconPlug, T("Open Plugins"), a.pal.accent, a.pal.onAccent).Clicked() {
			a.openPlugins()
		}
	}
}

// Loading what the pages show.

// homeFresh is how long what Home shows stays good.
const homeFresh = time.Hour

// loadHome loads what the Home of a source shows: its own page if it makes one
// up, else what it played lately, the playlists being the sidebar's.
func (a *app) loadHome(lib *library) {
	lib.homeLoading, lib.homeErr = true, ""
	at := time.Now()
	go func() {
		var home *music.Browse
		var recent []music.Track
		var homeErr, recentErr error
		if lib.can("home") {
			home, homeErr = lib.src.Home()
		}
		if home == nil || len(home.Sections) == 0 {
			home = nil
			if lib.can("recent") {
				recent, recentErr = lib.src.Recent()
			}
		}
		a.post(func() {
			lib.homeLoading = false
			lib.home, lib.recent = home, recent
			lib.homeAt = at
			switch {
			case homeErr != nil:
				lib.homeErr = a.problem(lib, homeErr, T("Couldn't load this page"))
			case recentErr != nil:
				lib.homeErr = a.problem(lib, recentErr, T("Couldn't load this page"))
			}
		})
	}()
}

// freshenHome loads the home page again a while after it last did.
func (a *app) freshenHome() {
	lib := a.library
	if !lib.homeLoading && !lib.homeAt.IsZero() && time.Since(lib.homeAt) > homeFresh {
		a.loadHome(lib)
	}
}

const listsFresh = 30 * time.Second

// loadPlaylist loads a playlist's page, and plays it once it has, if thenPlay.
func (a *app) loadPlaylist(lib *library, id string, thenPlay bool) {
	if pl := lib.playlists[id]; pl != nil {
		if thenPlay {
			a.pl.PlayQueue(pl.Tracks, firstPlayable(pl.Tracks))
			a.pl.SetOrigin(pl.Name)
		}
		if !lib.freshPl[id] && time.Since(lib.plAt[id]) > listsFresh {
			a.freshenPlaylist(lib, id)
		}
		return
	}
	if lib.loadingPl[id] {
		return
	}
	lib.loadingPl[id] = true
	delete(lib.plErr, id)
	at := time.Now()
	go func() {
		pl, err := answered(lib.src.Playlist(id))
		a.post(func() {
			delete(lib.loadingPl, id)
			if err != nil {
				lib.plErr[id] = a.problem(lib, err, T("Couldn't load this playlist"))
				return
			}
			lib.playlists[id], lib.plAt[id] = pl, at
			if thenPlay {
				a.pl.PlayQueue(pl.Tracks, firstPlayable(pl.Tracks))
				a.pl.SetOrigin(pl.Name)
			}
		})
	}()
}

// freshenPlaylist asks for a loaded playlist anew.
func (a *app) freshenPlaylist(lib *library, id string) {
	was := lib.playlists[id]
	before := *was
	lib.freshPl[id] = true
	at := time.Now()
	go func() {
		pl, err := answered(lib.src.Playlist(id))
		a.post(func() {
			delete(lib.freshPl, id)
			if err != nil || lib.playlists[id] != was || !sameList(was.Tracks, before.Tracks) ||
				was.Name != before.Name || was.Saved != before.Saved {
				return
			}
			lib.playlists[id], lib.plAt[id] = pl, at
		})
	}()
}

func sameList(x, y []music.Track) bool {
	return len(x) == len(y) && (len(x) == 0 || &x[0] == &y[0])
}

func (a *app) freshen() {
	lib := a.library
	if lib == nil || !lib.started {
		return
	}
	if time.Since(lib.mineAt) > listsFresh {
		a.loadMine(lib)
	}
	if r := a.route; r.src == lib.id && (r.page == pagePlaylist || r.page == pageLiked || r.page == pageLibrary) {
		a.load(r)
	}
}

func firstPlayable(tracks []music.Track) int {
	for i := range tracks {
		if !tracks[i].Unavailable {
			return i
		}
	}
	return 0
}

// sidebarItem is an entry of the sidebar.
type sidebarItem struct {
	icon  *ui.SVG
	label string
	route route
}

// builtinPages are the app's pages a source's sidebar can have, each with what
// it needs the source to do, and how it's called and looks by default.
var builtinPages = map[string]struct {
	page  pageKind
	needs string
	label string
	icon  func() *ui.SVG
}{
	"home":        {pageHome, "", "Home", func() *ui.SVG { return iconHome }},
	"liked":       {pageLiked, "liked", "Liked Songs", func() *ui.SVG { return iconHeart }},
	"savedAlbums": {pageSavedAlbums, "savedAlbums", "Saved Albums", func() *ui.SVG { return iconAlbum }},
	"stations":    {pageStations, "stations", "Radio", func() *ui.SVG { return iconRadio }},
	"shows":       {pageShows, "shows", "Podcasts", func() *ui.SVG { return iconPodcast }},
}

// sidebarItems is what the source's Navigation says the sidebar has, or else an
// entry for each of the app's pages it can do.
func (a *app) sidebarItems() []sidebarItem {
	var items []sidebarItem
	nav := a.src.Info().Navigation
	if len(nav) == 0 {
		for _, name := range []string{"home", "liked", "savedAlbums", "stations", "shows"} {
			nav = append(nav, music.NavItem{Builtin: name})
		}
	}
	for _, n := range nav {
		if n.Builtin == "" {
			if a.can("browse") {
				items = append(items, sidebarItem{navIcon(n.Icon), n.Title, route{page: pageBrowse, id: n.Page}})
			}
			continue
		}
		b, ok := builtinPages[n.Builtin]
		if !ok || b.needs != "" && !a.can(b.needs) {
			continue
		}
		item := sidebarItem{b.icon(), n.Title, route{page: b.page}}
		if item.label == "" {
			item.label = T(b.label)
		}
		if n.Icon != "" {
			item.icon = navIcon(n.Icon)
		}
		items = append(items, item)
	}
	return items
}

// builtinTitle is what the source calls one of the app's pages, or else what the
// app does.
func (a *app) builtinTitle(name string) string {
	for _, n := range a.src.Info().Navigation {
		if n.Builtin == name && n.Title != "" {
			return n.Title
		}
	}
	return T(builtinPages[name].label)
}

// sourceSwitcher chooses the active source in the top title bar once there is
// more than one source enabled.
func (a *app) sourceSwitcher(c *ui.Context) {
	if len(a.libs) < 2 {
		return
	}
	p := a.pal
	chosen := a.library.id
	sel := ui.SelectBase(c.Key("source"), &chosen)
	b := sel.Trigger.Height(28).PaddingX(10).Gap(5).Radius(999).AlignItems(ui.Center).
		MaxWidth(164).FocusRing(false).Label(T("Plugin"))
	bg := p.card.Alpha(0.65)
	color := p.muted
	if b.Hovered() || sel.Open() {
		bg = p.card
		color = p.text
		shadowLift(b, p)
	} else {
		shadowSoft(b, p)
	}
	b.Background(bg)
	b.Children(func() {
		ui.Text(c, a.name()).FontSize(12.5).FontWeight(600).TextColor(color).SingleLine().Shrink(1).MinWidth(0)
		ui.Icon(c, iconUpDown).Size(12, 12).TextColor(p.faint).Shrink(0)
	})
	sel.Popup(func(panel ui.Element) {
		panel.Margin(6, 0, 0, 0).Padding(6).Gap(2).MinWidth(196).MaxWidth(280).
			Radius(18).Background(p.card).Border(0.5, p.hairline)
		shadowFloat(panel, p)
		for _, lib := range a.libs {
			name := lib.name()
			item := sel.Item(lib.id).Label(name).Height(34).PaddingX(10).Gap(8).Radius(11).AlignItems(ui.Center)
			if item.Highlighted() {
				item.Background(p.hover)
			}
			item.Children(func() {
				check := ui.Icon(c, iconCheck).Size(14, 14).TextColor(p.accent).Shrink(0)
				if lib != a.library {
					check.Opacity(0)
				}
				ui.Text(c, name).FontSize(13.5).FontWeight(500).TextColor(p.text).SingleLine().Shrink(1).MinWidth(0)
			})
		}
	})
	if b.Changed() {
		a.switchSource(chosen)
	}
}
