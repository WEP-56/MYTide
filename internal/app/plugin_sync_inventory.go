package app

import (
	"context"
	"fmt"
	"mygo-music/internal/davsync"
	"mygo-music/internal/plugin"
	"slices"
)

func (a *app) syncInventory() *davsync.Inventory {
	if a.pluginInventory == nil {
		a.pluginInventory = davsync.NewInventory(userDataDir("plugin-sync-inventory.json"))
	}
	return a.pluginInventory
}
func pluginEntry(p *plugin.Plugin) davsync.Entry {
	e := davsync.Entry{ID: p.Info().ID}
	e.Platforms = p.Platforms()
	e.RequiresProcess = len(p.Permissions().Process) > 0
	if o := p.Origin(); o != nil {
		e.Repo, e.Version = o.Repo, o.Version
	}
	return e
}

var removePluginFiles = func(p *plugin.Plugin) error { return p.Remove(trashItem) }

func (a *app) detachPlugin(lib *library, p *plugin.Plugin) {
	a.allLibs = slices.DeleteFunc(slices.Clone(a.allLibs), func(l *library) bool { return l == lib })
	a.plugins = slices.DeleteFunc(a.plugins, func(q *plugin.Plugin) bool { return q == p })
	a.enabledChanged()
	if a.library == lib && len(a.libs) > 0 {
		if a.route.Get().page == pageCloudSync || a.route.Get().page == pageSettings || a.route.Get().page == pagePlugins {
			a.activate(a.libs[0])
			a.route.Update(func(r route) route { r.src = a.library.id; return r })
			a.scrolled = a.route.Get()
		} else {
			a.leaveSource()
		}
	}
	delete(a.settings.PluginUpdates, lib.id)
	delete(a.installer.found, lib.id)
	a.settings.save()
}

func (a *app) removeSyncedPlugins(plan *syncPlan) {
	for _, e := range plan.merged.Entries {
		if !e.Deleted() {
			continue
		}
		p := plan.byID[e.ID]
		if p == nil {
			continue
		}
		if plan.ctx.Err() != nil {
			return
		}
		deferRemoval := false
		if err := a.onSyncUI(plan.ctx, func() error {
			tr := a.pl.Current()
			deferRemoval = tr != nil && tr.Source == e.ID && (a.pl.Playing() || a.pl.Loading())
			return nil
		}); err != nil {
			return
		}
		if deferRemoval {
			plan.issues = append(plan.issues, Tf("%s: removal waits until playback stops", e.ID))
			continue
		}
		if err := removePluginFiles(p); err != nil {
			plan.issues = append(plan.issues, Tf("%s: plugin removal failed; will retry", e.ID))
			continue
		}
		if err := a.onSyncUI(plan.ctx, func() error {
			for _, lib := range a.allLibs {
				if pluginOf(lib) == p {
					a.detachPlugin(lib, p)
					break
				}
			}
			return nil
		}); err != nil {
			return
		}
		delete(plan.byID, e.ID)
	}
}

// Failed remote installations remain removable from the desired plugin list.
func (a *app) removeCloudPlugin(e davsync.Entry) {
	if a.dav.busy || a.installer.removing > 0 {
		return
	}
	a.installer.removing++
	go func() {
		err := a.syncInventory().Mark(e, true)
		a.post(func() {
			a.installer.removing--
			if err != nil {
				a.dav.status = Tf("Couldn't record plugin removal: %s", err.Error())
				return
			}
			a.dav.entries = slices.DeleteFunc(a.dav.entries, func(item davsync.Entry) bool { return item.ID == e.ID })
			a.runWebDAV(true)
		})
	}()
}

func (a *app) rememberSyncInventory(ctx context.Context, plan *syncPlan) error {
	if err := a.syncInventory().Remember(plan.merged); err != nil {
		return fmt.Errorf("saving plugin sync state: %w", err)
	}
	return a.onSyncUI(ctx, func() error { a.dav.entries = syncListMetadata(plan.merged.Entries); return nil })
}
