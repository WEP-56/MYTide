package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"mygo-music/internal/davsync"
	"mygo-music/internal/music"
	"mygo-music/internal/plugin"
)

type webDAVConfig struct {
	SyncSearchHistory bool      `json:"syncSearchHistory,omitempty"`
	PluginOnly        bool      `json:"pluginOnly,omitempty"`
	LastSync          time.Time `json:"lastSync,omitzero"`
	URL               string    `json:"url"`
	Username          string    `json:"username"`
	Enabled           bool      `json:"enabled"`
	Secret            string    `json:"secret"`
	Device            string    `json:"device"`
}
type webDAVCredentials struct {
	Password string `json:"password"`
}
type webDAVState struct {
	unsupported                   map[string]string
	pendingListening              *davsync.Listening
	listeningHistory              listeningHistory
	listeningFile                 string
	editing, failed               bool
	entries                       []davsync.Entry
	config, draft                 webDAVConfig
	password                      string
	loaded, loading, busy, saving bool
	rerun, pendingManual          bool
	status                        string
	last                          time.Time
	due                           uint64
	cancel                        context.CancelFunc
}

var davSecretGet = mygo.Secrets.Get
var davSecretSet = mygo.Secrets.Set
var davSecretDelete = mygo.Secrets.Delete
var syncFetchVersion = plugin.FetchVersion

var davConfigPath = func() string { return userDataDir("webdav.json") }

func writeDAVConfig(c webDAVConfig) error {
	b, err := json.Marshal(c)
	if err != nil {
		return err
	}
	path := davConfigPath()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	if err := os.WriteFile(path+".part", b, 0600); err != nil {
		return err
	}
	return os.Rename(path+".part", path)
}

func (a *app) initWebDAV() {
	d := &a.dav
	if d.loaded || d.loading {
		return
	}
	d.loading = true
	go func() {
		var config webDAVConfig
		b, err := os.ReadFile(davConfigPath())
		if err == nil {
			err = json.Unmarshal(b, &config)
		} else if errors.Is(err, os.ErrNotExist) {
			err = nil
		}
		if err == nil && config.Device == "" {
			config.Device = davsync.NewEvent()
			if config.Secret != "" {
				err = writeDAVConfig(config)
			}
		}
		// An address saved by an older build may carry an invisible key code
		// from a paste. Keep it as it will be parsed, and save the clean form.
		if err == nil && config.URL != "" {
			if cleaned := davsync.CleanAddress(config.URL); cleaned != config.URL {
				config.URL = cleaned
				if config.Secret != "" {
					err = writeDAVConfig(config)
				}
			}
		}
		inventory, _ := a.syncInventory().Snapshot()
		a.post(func() {
			d.loading = false
			d.loaded = true
			if err != nil {
				d.status = T("Couldn't read WebDAV settings")
				return
			}
			d.config = config
			d.draft = config
			d.last = config.LastSync
			d.entries = inventory.Entries
			if config.Secret == "" {
				d.draft.Enabled = true
			}
			a.runWebDAV(false)
			a.pollWebDAV()
		})
	}()
}

func (a *app) pollWebDAV() {
	if a.quitting {
		return
	}
	time.AfterFunc(5*time.Minute, func() { a.post(func() { a.runWebDAV(false); a.pollWebDAV() }) })
}
func (a *app) scheduleWebDAV() {
	if !a.dav.loaded || !a.dav.config.Enabled {
		return
	}
	a.deferWebDAV(false)
}

func (a *app) deferWebDAV(manual bool) {
	a.dav.pendingManual = a.dav.pendingManual || manual
	a.dav.due++
	generation := a.dav.due
	time.AfterFunc(2*time.Second, func() {
		a.post(func() {
			if a.dav.due == generation {
				manual := a.dav.pendingManual
				a.dav.pendingManual = false
				a.runWebDAV(manual)
			}
		})
	})
}

func readDAVCredentials(c webDAVConfig) (webDAVCredentials, error) {
	var credentials webDAVCredentials
	if c.Secret == "" {
		return credentials, errors.New("WebDAV credentials have not been saved")
	}
	b, err := davSecretGet(c.Secret)
	if err != nil {
		return credentials, errors.New("could not read the system credential store")
	}
	if err = json.Unmarshal(b, &credentials); err != nil {
		return credentials, errors.New("invalid WebDAV credentials")
	}
	return credentials, nil
}

func (a *app) saveWebDAV() {
	defer bump(a.externalRev)
	d := &a.dav
	if d.busy || d.saving || a.installer.removing > 0 {
		return
	}
	config := d.draft
	if config.Device == "" {
		config.Device = davsync.NewEvent()
	}
	// Keep the address as it will be parsed, so a paste that left an invisible
	// key code in the field (Ctrl+V on Windows) does not sit in the saved
	// settings and the form showing it.
	config.URL = davsync.CleanAddress(config.URL)
	config.Username = strings.TrimSpace(config.Username)
	if config.URL == "" {
		d.status = T("Enter the WebDAV server address")
		return
	}
	if config.Username == "" {
		d.status = T("Enter the WebDAV username")
		return
	}
	password := d.password
	old := d.config
	if !davsync.SameAccountEndpoint(old.URL, config.URL) || old.Username != config.Username {
		config.LastSync = time.Time{}
	}
	if _, err := davsync.NewClient(config.URL, config.Username, "validate-address"); err != nil {
		d.status = T("Enter a valid WebDAV address")
		d.failed = true
		return
	}
	if password == "" && (old.Secret == "" || !davsync.SameAccountEndpoint(old.URL, config.URL) || old.Username != config.Username) {
		d.status = T("Enter the WebDAV password for this connection")
		return
	}
	d.saving = true
	go func() {
		credentials := webDAVCredentials{Password: password}
		var err error
		if old.Secret != "" && password == "" {
			var previous webDAVCredentials
			previous, err = readDAVCredentials(old)
			credentials.Password = previous.Password
		}
		if err == nil {
			config.Secret = "mytide-webdav-" + davsync.NewEvent()
			var b []byte
			b, err = json.Marshal(credentials)
			if err == nil {
				err = davSecretSet(config.Secret, b)
			}
			if err == nil {
				err = writeDAVConfig(config)
				if err != nil {
					_ = davSecretDelete(config.Secret)
				}
			}
		}
		if err == nil && old.Secret != "" {
			_ = davSecretDelete(old.Secret)
		}
		a.post(func() {
			d.saving = false
			if err != nil {
				d.status = Tf("Couldn't save WebDAV settings: %s", err.Error())
				return
			}
			d.config = config
			d.draft = config
			d.last = config.LastSync
			d.editing = false
			d.pendingListening = nil
			d.password = ""
			d.status = T("WebDAV settings saved")
			a.runWebDAV(true)
		})
	}()
}

func (a *app) webDAVSettings() {
	a.initWebDAV()
	type formState struct {
		config                        webDAVConfig
		loaded, busy, saving, editing bool
	}
	// Keep text fields mounted across unrelated background updates. Drafts
	// remain local until saving, while connection transitions rebuild the form.
	ui.DynamicOn(func() formState {
		a.externalRev.Get()
		d := &a.dav
		return formState{d.config, d.loaded, d.busy, d.saving, d.editing}
	}, func(formState) { a.webDAVForm() })
}

func (a *app) webDAVForm() {
	d := &a.dav
	ui.Column().Key("webdav-form").Style(sty.Padding(16), sty.Gap(12)).Children(func() {
		a.webDAVSummary()
		ui.Text(T("Sync plugins, sign-ins and optional playback state in the background. Deletions sync across devices. Incompatible plugins are skipped locally; your current playback is never replaced automatically.")).Style(sty.FontSize(12), sty.TextColor(a.pal.muted), sty.LineHeight(1.5))
		connected := d.config.Secret != ""
		if connected {
			ui.Row().Style(sty.Gap(10), sty.Wrap(true)).Children(func() {
				label := T("Sync now")
				if d.failed {
					label = T("Retry sync")
				}
				ui.Button(label).Key("dav-run").Disabled(d.busy || d.saving).OnClick(func() {
					a.runWebDAV(true)
				})
				if d.busy {
					ui.Button(T("Cancel sync")).Key("dav-cancel").OnClick(a.cancelWebDAV)
				}
				ui.Button(T("Connection settings")).Key("dav-edit").Disabled(d.busy || d.saving).OnClick(func() {
					d.editing = !d.editing
					bump(a.externalRev)
				})
			})
			ui.Row().Style(sty.Gap(12), sty.Align(sty.Center)).Children(func() {
				ui.Text(T("Automatic sync")).Style(sty.FontSize(13), sty.Grow(1))
				on := d.config.Enabled
				boundSwitch(&on).Key("dav-auto").Label(T("Automatic sync")).Disabled(d.busy || d.saving).OnChange(func() {
					a.setWebDAVAutomatic(on)
				})
			})
		}
		if connected && !d.editing {
			a.webDAVPluginList()
			return
		}
		ui.Row().Style(sty.Gap(12), sty.Align(sty.Center)).Children(func() {
			ui.Text(T("Sync playback queue, position and music source")).Style(sty.FontSize(13), sty.Grow(1))
			on := !d.draft.PluginOnly
			boundSwitch(&on).Key("dav-listening").Label(T("Sync playback queue, position and music source")).Disabled(d.busy || d.saving).OnChange(func() {
				d.draft.PluginOnly = !on
			})
		})
		ui.Row().Style(sty.Gap(12), sty.Align(sty.Center)).Children(func() {
			ui.Text(T("Sync search history (optional)")).Style(sty.FontSize(13), sty.Grow(1))
			boundSwitch(&d.draft.SyncSearchHistory).Key("dav-search-history").Label(T("Sync search history (optional)")).Disabled(d.busy || d.saving)
		})
		ui.Text(T("Off by default. When enabled, merge the latest 20 searches; clearing history also clears it on synchronized devices.")).Style(sty.FontSize(12), sty.TextColor(a.pal.muted))
		field := func(key, label string, value *string, secret bool) {
			// Connection drafts never mutate the active account until saved.
			ui.Text(T(label)).Style(sty.FontSize(12), sty.FontWeight(600))
			f := boundText(value)
			f.Key(key).Label(T(label)).Style(sty.Width(sty.Percent(100))).Disabled(!d.loaded || d.busy || d.saving)
			if mobileShell {
				f.Style(sty.MinHeight(44))
			}
			if key == "dav-url" {
				f.Placeholder("https://example.com/dav")
			}
			if secret {
				f.Password(true)
				if d.config.Secret != "" {
					f.Placeholder(T("Leave blank to keep saved value"))
				}
			}
		}
		field("dav-url", "WebDAV server address", &d.draft.URL, false)
		field("dav-user", "WebDAV username", &d.draft.Username, false)
		field("dav-password", "WebDAV password", &d.password, true)
		if !connected {
			ui.Row().Style(sty.Gap(12), sty.Align(sty.Center)).Children(func() {
				ui.Text(T("Automatic sync")).Style(sty.FontSize(13), sty.Grow(1))
				boundSwitch(&d.draft.Enabled).Key("dav-enabled").Label(T("Automatic sync")).Disabled(!d.loaded || d.busy || d.saving)
			})
		}
		ui.Row().Style(sty.Gap(10), sty.Wrap(true)).Children(func() {
			ui.Button(T("Save and sync")).Key("dav-save").Disabled(!d.loaded || d.busy || d.saving).OnClick(func() {
				a.saveWebDAV()
			})
			if !connected {
				ui.Button(T("Sync now")).Key("dav-run-form").Disabled(!d.loaded || d.busy || d.saving || d.config.Secret == "").OnClick(func() { a.runWebDAV(true) })
			}
			if !connected && d.busy {
				ui.Button(T("Cancel sync")).Key("dav-cancel").OnClick(a.cancelWebDAV)
			}
		})
		a.webDAVPluginList()
	})
}

func (a *app) cloudSyncPage() {
	ui.ScrollView().Key("cloud-sync-page").Style(sty.Grow(1), sty.MinHeight(0)).TrackScroll(a.pageScroll).Children(func() {
		ui.Column().Style(sty.Padding(20, 20, playerBarHeight+32, 20), sty.Gap(18), sty.MaxWidth(720), sty.Width(sty.Percent(100))).Children(func() {
			if !mobileShell {
				ui.Row().Style(sty.Gap(10), sty.Align(sty.Center)).Children(func() {
					ui.Icon(iconCloud).Style(sty.Width(24), sty.Height(24), sty.TextColor(a.pal.accent))
					ui.Text(T("Cloud Sync")).Style(sty.FontSize(24), sty.FontWeight(700))
				})
			}
			ui.Column().Style(sty.Radius(22), sty.Background(a.pal.card)).Children(func() { a.webDAVSettings() })
		})
	})
}

func (a *app) runWebDAV(manual bool) {
	defer bump(a.externalRev)
	d := &a.dav
	if d.busy {
		d.rerun = true
		d.pendingManual = d.pendingManual || manual
		return
	}
	if !d.loaded || d.saving || (!manual && !d.config.Enabled) {
		return
	}
	if a.quitting || d.config.Secret == "" {
		return
	}
	if a.installer.busy || len(a.installer.updating) > 0 || a.installer.removing > 0 {
		d.status = T("Waiting for plugin installation")
		a.deferWebDAV(manual)
		return
	}
	d.busy = true
	d.failed = false
	d.status = T("Reading cloud changes…")
	config := d.config
	plugins := slices.Clone(a.plugins)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	d.cancel = cancel
	go func() {
		defer cancel()
		issues, err := a.syncWebDAV(ctx, config, plugins)
		// A throttling server names a wait. Hold this sync for that long once,
		// within the cancel and timeout the listener already has, rather than
		// failing and waiting for the next five-minute poll.
		var refused *davsync.StatusError
		if errors.As(err, &refused) && refused.Throttled() && refused.RetryAfter > 0 {
			a.post(func() { d.status = Tf("Server asked to wait %s; retrying", refused.RetryAfter.Round(time.Second)) })
			select {
			case <-time.After(refused.RetryAfter):
				issues, err = a.syncWebDAV(ctx, config, plugins)
			case <-ctx.Done():
				err = ctx.Err()
			}
		}
		finished := time.Now()
		if err == nil {
			config.LastSync = finished
			if saveErr := writeDAVConfig(config); saveErr != nil {
				issues = append(issues, T("Sync finished, but its time could not be saved"))
			}
		}
		a.post(func() {
			d.busy = false
			d.cancel = nil
			if errors.Is(err, context.Canceled) {
				d.status = T("Sync cancelled. Completed changes are kept; you can sync again.")
			} else if err != nil {
				d.failed = true
				d.status = Tf("Sync couldn't finish. Local content is still available. %s", err.Error())
			} else {
				d.last = finished
				d.config.LastSync, d.draft.LastSync = finished, finished
				d.status = T("Cloud sync complete")
				if len(issues) > 0 {
					d.failed = true
					d.status = T("Cloud changes saved; some items need attention")
				}
			}
			if len(issues) > 0 {
				d.status += "\n" + strings.Join(issues, "\n")
			}
			if d.rerun {
				d.rerun = false
				a.deferWebDAV(d.pendingManual)
			}
		})
	}()
}

// onSyncUI is a synchronous handoff; the closure is skipped if cancelled before
// execution. Worker code never touches app state directly.
func (a *app) onSyncUI(ctx context.Context, fn func() error) error {
	done := make(chan error, 1)
	var state atomic.Int32 // queued, executing, or cancelled before execution
	a.post(func() {
		if !state.CompareAndSwap(0, 1) {
			return
		}
		if err := ctx.Err(); err != nil {
			done <- err
		} else {
			done <- fn()
		}
	})
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		if state.CompareAndSwap(0, 2) {
			return ctx.Err()
		}
		return <-done // let an already-started local commit finish before cleanup
	}
}

// syncPlan carries one synchronization's state between its steps, so each
// step is small enough to read on its own. The steps run in this order, and
// any error stops the rest:
//
//  1. readRemote:      read and decrypt every snapshot on the server
//  2. buildLocal:      snapshot what this device has: plugin list and sign-ins
//  3. merge:           reconcile presence and account events, rejecting fields before
//     anything is uploaded or changed locally
//  4. publish:         upload the merged result if it differs from the server
//  5. installMissing:  silently fetch plugins the server has and this lacks
//  6. restoreAuth:     apply sign-ins that are newer than what is here
type syncPlan struct {
	syncSearch       bool
	listeningHistory listeningHistory
	listeningFile    string
	listeningBefore  listeningContent
	inventory        *davsync.Inventory
	ctx              context.Context
	client           *davsync.Client
	password         string // the WebDAV password, which also derives the file key
	device           string
	plugins          []*plugin.Plugin // what this device had when the sync began
	byID             map[string]*plugin.Plugin
	local            davsync.Document
	snapshots        map[string]*davsync.Auth // each local plugin's auth as exported
	remote           davsync.Document
	remoteFiles      []string
	merged           davsync.Document
	issues           []string // shown to the listener; none of these is a failure
}

func (a *app) syncWebDAV(ctx context.Context, config webDAVConfig, plugins []*plugin.Plugin) ([]string, error) {
	credentials, err := readDAVCredentials(config)
	if err != nil {
		return nil, err
	}
	client, err := davsync.NewClient(config.URL, config.Username, credentials.Password)
	if err != nil {
		return nil, err
	}
	plan := &syncPlan{ctx: ctx, client: client, password: credentials.Password, device: config.Device, plugins: plugins, inventory: a.syncInventory()}
	if err := plan.readRemote(); err != nil {
		return plan.issues, err
	}
	a.syncProgress(ctx, T("Comparing plugin and sign-in changes…"))
	if err := plan.buildLocal(); err != nil {
		return plan.issues, err
	}
	if err := a.prepareListening(plan, config); err != nil {
		return plan.issues, err
	}
	if err := a.prepareSearchHistory(plan, config); err != nil {
		return plan.issues, err
	}
	if err := plan.merge(); err != nil {
		return plan.issues, err
	}
	if err := a.rememberSyncInventory(ctx, plan); err != nil {
		return plan.issues, err
	}
	a.syncProgress(ctx, T("Saving cloud changes…"))
	if err := plan.publish(); err != nil {
		return plan.issues, err
	}
	a.syncProgress(ctx, T("Applying plugin removals…"))
	a.removeSyncedPlugins(plan)
	a.installMissing(plan)
	a.syncProgress(ctx, T("Restoring sign-ins…"))
	a.restoreAuth(plan)
	a.finishListening(plan)
	a.finishSearchHistory(plan)
	return plan.issues, ctx.Err()
}

func (p *syncPlan) readRemote() error {
	set, err := p.client.ReadSnapshots(p.ctx, p.password)
	if err != nil {
		return err
	}
	p.remote, p.remoteFiles = set.Document, set.Files
	return nil
}

func (p *syncPlan) buildLocal() error {
	p.byID = map[string]*plugin.Plugin{}
	p.snapshots = map[string]*davsync.Auth{}
	p.local = davsync.Document{Version: 1}
	if p.inventory != nil {
		d, err := p.inventory.Snapshot()
		if err != nil {
			return err
		}
		p.local = d
	}
	for _, installed := range p.plugins {
		id := installed.Info().ID
		entry := pluginEntry(installed)
		p.byID[id] = installed
		at := slices.IndexFunc(p.local.Entries, func(e davsync.Entry) bool { return e.ID == id })
		if at >= 0 {
			known := p.local.Entries[at]
			if known.Deleted() {
				continue
			}
			entry.Presence = known.Presence
		}
		if o := installed.Origin(); o != nil {
			entry.Repo, entry.Version = o.Repo, o.Version
		}
		if entry.Repo == "" || entry.Version == "" {
			p.issues = append(p.issues, Tf("%s: local plugin cannot be installed on other devices", id))
		} else {
			auth, err := installed.ExportAuth() // also records a fresh revision; see its doc
			if err != nil {
				return fmt.Errorf("%s: authentication snapshot failed", id)
			}
			entry.Auth = auth
		}
		p.snapshots[id] = entry.Auth
		if at >= 0 {
			p.local.Entries[at] = entry
		} else {
			p.local.Entries = append(p.local.Entries, entry)
		}
	}
	return nil
}

func (p *syncPlan) merge() error {
	merged, err := davsync.Merge(p.remote, p.local)
	if err != nil {
		return err
	}
	// Reject incoming fields before uploading anything or changing local state.
	for _, e := range merged.Entries {
		installed := p.byID[e.ID]
		if e.Deleted() || installed == nil || e.Auth == nil || davsync.Digest(e.Auth) == davsync.Digest(p.snapshots[e.ID]) {
			continue
		}
		if err := installed.ValidateAuth(e.Auth); err != nil {
			return fmt.Errorf("%s: %w", e.ID, err)
		}
	}
	p.merged = merged
	return nil
}

func (p *syncPlan) publish() error {
	if davsync.Digest(p.merged) == davsync.Digest(p.remote) && len(p.remoteFiles) > 0 {
		return nil
	}
	sealed, err := davsync.Seal(p.merged, p.password)
	if err != nil {
		return err
	}
	_, err = p.client.WriteSnapshot(p.ctx, p.device, sealed, p.remoteFiles)
	return err
}

// installMissing fetches, at the recorded version, each plugin the server
// lists and this device lacks. Failures become issues for a later retry;
// none stops the sync. A plugin just installed may still hold sign-in data of
// its own from an earlier installation: that is left for the next merge
// rather than overwritten here.
func (a *app) installMissing(plan *syncPlan) {
	for _, e := range plan.merged.Entries {
		if e.Deleted() {
			continue
		}
		platform := plugin.HostPlatform()
		if mobileShell {
			platform = "android"
		}
		manifest := plugin.Manifest{Platforms: e.Platforms}
		if e.RequiresProcess {
			manifest.Permissions.Process = plugin.Programs{"*"}
		}
		if err := plugin.CheckCompatibility(manifest, platform); err != nil {
			_ = a.onSyncUI(plan.ctx, func() error {
				if a.dav.unsupported == nil {
					a.dav.unsupported = map[string]string{}
				}
				a.dav.unsupported[e.ID] = installError(err)
				return nil
			})
			continue
		}
		if plan.byID[e.ID] != nil {
			continue
		}
		if e.Repo == "" || e.Version == "" {
			plan.issues = append(plan.issues, Tf("%s: local plugin cannot be installed on other devices", e.ID))
			continue
		}
		installed, err := a.installRecorded(plan.ctx, e)
		if err != nil {
			if blocked, ok := errors.AsType[*plugin.UnsupportedPlatform](err); ok {
				_ = a.onSyncUI(plan.ctx, func() error {
					if a.dav.unsupported == nil {
						a.dav.unsupported = map[string]string{}
					}
					a.dav.unsupported[e.ID] = T(blocked.Reason)
					return nil
				})
				continue
			}
			plan.issues = append(plan.issues, Tf("%s: installation needs attention: %s", e.ID, installError(err)))
			continue
		}
		plan.byID[e.ID] = installed
		existing, err := installed.ExportAuth()
		if err != nil || existing != nil {
			plan.issues = append(plan.issues, Tf("%s: retained local sign-in will merge on the next sync", e.ID))
			continue
		}
		plan.snapshots[e.ID] = nil
	}
}

// installRecorded downloads one plugin, checks that what arrived is what was
// recorded, and registers it on the UI thread without leaving the page.
func (a *app) installRecorded(ctx context.Context, e davsync.Entry) (*plugin.Plugin, error) {
	pending, err := syncFetchVersion(ctx, e.Repo, e.Version, pluginsDir())
	if err != nil {
		return nil, err
	}
	defer pending.Discard()
	platform := plugin.HostPlatform()
	if mobileShell {
		platform = "android"
	}
	if err := plugin.CheckCompatibility(pending.Manifest, platform); err != nil {
		return nil, err
	}
	if pending.Manifest.ID != e.ID || !strings.EqualFold(pending.Repo, e.Repo) || pending.Version != e.Version {
		return nil, errors.New("downloaded plugin identity does not match")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	var installed *plugin.Plugin
	err = a.onSyncUI(ctx, func() error {
		if err := pending.Install(pluginsDir()); err != nil {
			return err
		}
		if err := a.registerPlugin(e.ID, false); err != nil {
			return err
		}
		for _, candidate := range a.plugins {
			if candidate.Info().ID == e.ID {
				installed = candidate
				return nil
			}
		}
		return errors.New("installed plugin was not registered")
	})
	return installed, err
}

// restoreAuth applies each sign-in newer than this device's own. A plugin
// whose installed version differs from the recorded one is skipped, so old
// credentials are never injected into unknown newer code; a sign-out is
// still honoured, as it removes rather than adds.
func (a *app) restoreAuth(plan *syncPlan) {
	for _, e := range plan.merged.Entries {
		if e.Deleted() {
			continue
		}
		if err := plan.ctx.Err(); err != nil {
			return
		}
		installed := plan.byID[e.ID]
		if installed == nil || e.Auth == nil || davsync.Digest(e.Auth) == davsync.Digest(plan.snapshots[e.ID]) {
			continue
		}
		o := installed.Origin()
		if o == nil || !strings.EqualFold(o.Repo, e.Repo) || (o.Version != e.Version && !e.Auth.SignedOut) {
			plan.issues = append(plan.issues, Tf("%s: sign-in skipped because plugin versions differ", e.ID))
			continue
		}
		var view *library
		var accountEpoch uint64
		if err := a.onSyncUI(plan.ctx, func() error {
			for _, lib := range a.allLibs {
				if pluginOf(lib) == installed {
					view, accountEpoch = lib, lib.accountEpoch
					break
				}
			}
			return nil
		}); err != nil {
			return
		}
		if err := installed.ImportAuth(e.Auth, plan.snapshots[e.ID]); err != nil {
			plan.issues = append(plan.issues, Tf("%s: sign-in restore failed; will retry", e.ID))
			continue
		}
		account, err := a.verifiedAccount(installed, e.Auth.SignedOut)
		if e.Auth.SignedOut == false && err != nil {
			plan.issues = append(plan.issues, Tf("%s: sign in again to verify this account", e.ID))
		}
		if err := a.onSyncUI(plan.ctx, func() error { a.syncAccountRestored(installed, account, view, accountEpoch); return nil }); err != nil {
			return
		}
	}
}

// verifiedAccount asks the plugin who is signed in after an import. A plugin
// may answer from a cache, so this is not proof the server still accepts the
// credentials; it only shows the plugin took them.
func (a *app) verifiedAccount(installed *plugin.Plugin, signedOut bool) (*music.Account, error) {
	if signedOut {
		return nil, nil
	}
	return installed.Account()
}

// Replace the view model so late account/personal-data callbacks belong to the
// old model. Keep the route, active source, player, queue and presentation intact.
func (a *app) syncAccountRestored(p *plugin.Plugin, account *music.Account, view *library, epoch uint64) {
	for i, old := range a.allLibs {
		if pluginOf(old) == p {
			if old != view || old.accountEpoch != epoch {
				return
			}
			lib := newLibrary(p)
			lib.account = account
			lib.accountAsked = true
			lib.needsSignIn = account == nil
			a.allLibs[i] = lib
			if a.library == old {
				a.library = lib
			}
			a.enabledChanged()
			if account != nil {
				a.loadMine(lib)
				a.loadHome(lib)
				if a.route.Get().src == lib.id {
					a.load(a.route.Get())
				}
			}
			return
		}
	}
}

func (a *app) webDAVBlocksPluginChange() bool {
	if !a.dav.busy {
		return false
	}
	a.toast.Set(T("Wait for WebDAV sync to finish, or cancel it in Cloud Sync"))
	return true
}
