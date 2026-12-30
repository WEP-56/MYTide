# MYTide changes

## 0.6.3 — Windows transparency and desktop title bar

- Toggle Windows Acrylic in Appearance and adjust transparency separately for the frame, main content, lyrics and queue panel, and player bar.
- Reduce cover tint by default when transparency is active and let listeners adjust its strength.
- Update the desktop wordmark for light and dark themes and give the search field a soft inset shadow.
- See [release notes](docs/releases/v0.6.3.md).

## 0.6.2 — Windows playback controls and lyrics sidebar

- Use a full-width playback bar with three layouts for different window widths.
- Follow lyrics, seek to a line, or manage the queue in a collapsible sidebar while browsing.
- Tint the Windows frame, main content, sidebar and playback bar from the current cover in both light and dark themes.
- See [release notes](docs/releases/v0.6.2.md).

## 0.6.1 — Desktop components and Music Island sizing

- Move desktop lyrics, the Windows Music Island and wallpaper, and the macOS notch player to Components in the app menu.
- Replace expanded width with 80%–150% scaling for both compact and expanded Music Island views.
- See [release notes](docs/releases/v0.6.1.md).

## 0.6.0 — Windows music wallpaper

- Use album artwork or a local picture as the primary desktop wallpaper and control playback from the desktop.
- Restore the original picture on exit and respect wallpaper changes made outside MYTide.
- Wait for the Windows desktop and tray at login and skip inactive displays when finding the primary monitor.
- See [release notes](docs/releases/v0.6.0.md).

## 0.5.1 — Batch queue editing

- Select songs to play next or append in list order, or queue a whole playlist or album.
- Remove multiple upcoming songs without interrupting playback. Reset the selection when the queue changes.
- Skip unavailable songs and duplicate additions. Play Next moves existing songs into place.
- See [release notes](docs/releases/v0.5.1.md).

## 0.5.0 — MyGo 1.0 migration and scrolling fixes

- Migrate the desktop and Android interfaces to MyGo 1.0's retained UI, with local playback, lyrics and settings updates.
- Pin the upstream Windows wheel fix to prevent lost notches and backward jumps while frames wait for the display.
- Fix overlapping browse cards and list headers, and restore the centered desktop search field.
- Virtualize desktop comments while preserving pagination, likes, drafts and scroll position.
- Reduce repeated artwork work and audio visualization allocations; stop unnecessary animation work while paused or in low overhead mode.
- Preserve mobile navigation, source switching, WebDAV forms, queue updates and auxiliary player windows through the migration.
- Include the contributor's macOS desktop/notch lyric placement options, lyric transitions and app icon.
- See [release notes](docs/releases/v0.5.0.md) and the [migration record](docs/mygo-1.0-migration.md) for validation details.

## 0.4.1 — Windows music island and Android plugin helpers

- Add the Windows music island with attached or floating layouts, single-line lyrics, playback controls, solid color themes and explicit click-through behavior.
- Add optional Windows start at login, launching into the tray and respecting the system startup setting.
- Add Android shared-library plugin helpers, capability discovery, scoped permissions and helper packaging support.
- Bring low overhead mode to Android while preserving lyrics, playback controls and appearance preferences.
- Retry Android release builds up to three times when dependency servers return HTTP 429.

- Allow plugins with optional process permissions on Android; deny external program execution when requested instead of rejecting the whole plugin.
- Apply the same compatibility rule to community listings, installation, loading and WebDAV restoration.
- Add Android proxy settings, Android system proxy resolution, artwork cache capacity and artwork cache clearing.
- Retry interrupted plugin downloads up to three times and shorten connection errors without signed download URLs.
- See [release notes](docs/releases/v0.4.1.md) for upgrade details.

## 0.3.1 — Android stage controls, live progress waveform and macOS

- Add a macOS universal DMG build and release job, including architecture, version and ad-hoc signature verification; not notarized.

- Hide Claddagh, Fume and Sonnet on Android; old selections fall back to Flow. Desktop keeps all seven styles.
- Add all six player backgrounds to Android's stage star menu, with previews and an independent saved selection.
- Replace progress smoke with a live audio waveform, stabilized and drawn with smooth curves, a soft gradient and a breathing playhead.
- See [release notes](docs/releases/v0.3.1.md) for downloads.

## 0.3.0 — Lyrics take the stage

- Add Claddagh, Fume, Sonnet and Tempera lyric performances on Windows and Android.
- Pair the seven lyric styles with independent player backgrounds from the Appearance gallery; simplify the stage controls.
- Sync plugin lists and supported sign-ins across devices using WebDAV.
- Keep the Android navigation drawer on the selected plugin instead of injecting a shortcut to local music.
- See [release notes](docs/releases/v0.3.0.md) for the platform packages.

## 0.2.1 — Android preview and automated releases

- Add the native Android listening surface, gestures, source navigation, sheets and compact player.
- Add isolated plugin sign-in, media notification, foreground playback and system media commands.
- Restore account actions, correct circular progress and mobile home navigation, adapt system bar colors.
- Add Settings → About using packaged version metadata and a link to the project repository.
- Build Windows x64 Setup and release-signed Android ARM64/x64 APKs on matching version tags.
- See [release notes](docs/releases/v0.2.1.md) for downloads and known device-test limitations.

## Open-source preparation

- Use public/icon.png for executable resources, taskbar, tray and in-app branding.
- Build Windows packages with the pinned MyGo tool; use mygo.json so Node.js is unnecessary.
- Rewrite the README for users and contributors, add design previews and upstream acknowledgements.
- Remove the obsolete test that expected all web sign-in to be rejected; cookie handling remains covered.

## Immersive controls and unified playback queue

- Long duration labels reserve their full width and stay on one line in all player-bar sizes.
- Immersive lyrics, stage, comments and stage effects use labeled icon buttons in the top strip.
  The strip fades out after three idle seconds or when the pointer leaves, and wakes on movement.
- Removed the standalone queue and cover-wall pages. All queue controls use the floating drawer,
  with Pending for upcoming tracks and Recommended for the former cover-wall selection.
- Preserved drag-to-close, keyboard pane shortcuts, queue selection, and reduced-motion behavior.

## App menu in the account card

- Moved Plugins and Settings into an upward-opening menu on the card's left.
  The source sidebar now contains only its music navigation and playlists.
- The app menu remains available while signed out, loading an account, using
  local music, or collapsing the sidebar. Escape dismisses it.
- The red sign-out action remains separate on the right with confirmation;
  Settings continues to open inside the main window.

## Account card and embedded settings

- Removed the account popover. Signed-in accounts have a fixed red sign-out
  button; clicking the account itself opens its page when the source provides one.
- Sign-out from the account card or plugin management requires confirmation.
  Cancel/Escape preserves the session; stale account confirmations are dismissed.
- Removed the separate settings window and its refresh/title/lifecycle hooks.
  Settings menu actions and Ctrl+, now route to settings inside the main window.
- Confirmation, cancellation, account replacement and settings-route regression tests added.

## Windows player bar and navigation fix

- Player layout now uses available pill width: full at 720 DIPs or above,
  narrow at 480–719 DIPs, compact/mobile shape below 480 DIPs.
- Full layout keeps transport above a centered progress row; narrow and
  compact shapes place progress across the bottom and progressively hide tools.
- Stable keyed controls animate position, size and visibility over 240 ms;
  reduced-motion preference skips these transitions. Resizing preserves playback.
- Minimum window width is 720 DIPs, allowing the compact shape on Windows.
- Sidebar follows plugin navigation and capabilities without injected Explore
  and Library pages. Added missing translations from the window-shell changes.
- Plugin web sign-in remains a separate authentication window; the main UI is native.

## 0.1.1 — Windows preview

- Plugin home: real song recommendations in a yellow hero with cover stack,
  orange shuffle action and clickable song picks.
- Recent listening: cover tiles that start a song in the visible queue.
- Now Playing: geometric cover-tinted background, rounded artwork, larger
  primary transport, persistent tabs, queue shortcut and compact layout.
- Settings: rounded surface groups, larger navigation targets and warm theme.
- A real JavaScript plugin integration test now covers search, stream URL
  resolution, MP3 decoding, playback readiness and seeking.
- Added compact-player interaction checks and native screen captures at
  1280×860 and 880×580. Audio tests are muted.

This remains a development preview. Long-duration playback, audio-device
changes, sleep/resume and external plugin accounts have not been certified.
