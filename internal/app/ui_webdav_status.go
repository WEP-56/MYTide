package app

import (
	"context"
	"github.com/egoist/mygo"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"mygo-music/internal/davsync"
)

func (a *app) webDAVSummary() {
	ui.Dynamic(func() {
		a.externalRev.Get()
		a.ps.playing.Get()
		a.ps.loading.Get()
		a.webDAVSummaryBody()
	})
}

func (a *app) webDAVSummaryBody() {
	d := &a.dav
	heading := T("Set up cloud sync")
	switch {
	case d.busy:
		heading = T("Syncing in the background")
	case d.failed:
		heading = T("Sync needs attention")
	case d.config.Secret != "":
		heading = T("Connection saved")
	}
	ui.Text(heading).Style(sty.FontSize(16), sty.FontWeight(600))
	if d.config.Secret != "" {
		ui.Text(d.config.URL).Style(sty.FontSize(12), sty.TextColor(a.pal.muted), sty.SingleLine(true))
	}
	if d.status != "" {
		ui.Text(d.status).Style(sty.FontSize(12), sty.LineHeight(1.5))
	}
	if !d.last.IsZero() {
		ui.Text(Tf("Last sync: %s", d.last.Local().Format("2006-01-02 15:04"))).Style(sty.FontSize(12), sty.TextColor(a.pal.muted))
	}
	if d.pendingListening != nil {
		ui.Text(T("A cloud playback queue is available. Restore it when you are ready; current playback stays unchanged.")).Style(sty.FontSize(12), sty.TextColor(a.pal.muted))
		ui.Button(T("Restore cloud queue and source")).Key("restore-cloud-queue").Disabled(d.busy || d.saving || a.pl.Playing() || a.pl.Loading()).OnClick(func() {
			a.restoreCloudListening()
		})
	}
}

func (a *app) cancelWebDAV() {
	d := &a.dav
	d.rerun, d.pendingManual = false, false
	d.due++
	if d.cancel != nil {
		d.cancel()
	}
}

func (a *app) setWebDAVAutomatic(on bool) {
	defer bump(a.externalRev)
	d := &a.dav
	if d.busy || d.saving {
		return
	}
	config := d.config
	config.Enabled = on
	d.saving = true
	go func() {
		err := writeDAVConfig(config)
		a.post(func() {
			d.saving = false
			if err != nil {
				d.failed = true
				d.status = T("Couldn't save automatic sync preference")
				return
			}
			d.config.Enabled, d.draft.Enabled = on, on
			if on {
				d.status = T("Automatic sync enabled")
				a.scheduleWebDAV()
			} else {
				d.due++
				d.status = T("Automatic sync paused. You can still sync manually.")
			}
		})
	}()
}

func (a *app) syncProgress(ctx context.Context, message string) {
	a.post(func() {
		if ctx.Err() == nil && a.dav.busy {
			a.dav.status = message
		}
	})
}

func (a *app) webDAVPluginList() {
	ui.Dynamic(func() {
		a.externalRev.Get()
		a.libsRev.Get()
		a.webDAVPluginListBody()
	})
}

func (a *app) webDAVPluginListBody() {
	if len(a.dav.entries) == 0 {
		return
	}
	ui.Text(T("Synchronized plugins")).Style(sty.FontSize(14), sty.FontWeight(600), sty.Margin(8, 0, 0, 0))
	for _, e := range a.dav.entries {
		installed := false
		name := e.ID
		for _, p := range a.plugins {
			if p.Info().ID == e.ID {
				installed = true
				if p.Info().Name != "" {
					name = p.Info().Name
				}
				break
			}
		}
		// Keep only pending removals visible; completed tombstones remain on disk.
		if e.Deleted() && !installed {
			continue
		}
		ui.Row().Key("sync-plugin-"+e.ID).Style(sty.Gap(10), sty.Padding(10, 0), sty.Align(sty.Center)).Children(func() {
			ui.Column().Style(sty.Grow(1), sty.MinWidth(0)).Children(func() {
				ui.Text(name).Style(sty.FontSize(13), sty.SingleLine(true))
				state := T("Waiting to install")
				if installed {
					state = T("Installed on this device")
				}
				if e.Deleted() {
					state = T("Removal pending")
				}
				if reason := a.dav.unsupported[e.ID]; reason != "" {
					state = T("Skipped on this device") + ": " + reason
				}
				ui.Text(state).Style(sty.FontSize(11), sty.TextColor(a.pal.muted))
			})
			if !installed && !e.Deleted() {
				ui.Button(T("Remove from sync")).Key("remove-sync").Disabled(a.dav.busy || a.installer.removing > 0).OnClick(func() {
					confirmCloudRemoval(a, name, func() { a.removeCloudPlugin(e) })
				})
			}
		})
	}
}

var confirmCloudRemoval = func(a *app, name string, yes func()) {
	go func() {
		result, err := mygo.Dialog.Message(mygo.MessageOptions{Parent: a.win, Type: mygo.MessageWarning,
			Message: Tf("Remove %s from synchronized devices?", name),
			Detail:  T("It will stop being installed automatically and will be removed from other devices on their next sync. Plugin data stays on each device."),
			Buttons: []string{T("Cancel"), T("Remove")}, DefaultButton: 0, DestructiveButtons: []int{1}})
		if err == nil && result.Button == 1 {
			a.post(yes)
		}
	}()
}

// Keep the stored list free of sign-in values when used by the settings UI.
func syncListMetadata(entries []davsync.Entry) []davsync.Entry {
	result := make([]davsync.Entry, len(entries))
	for i, e := range entries {
		e.Auth = nil
		result[i] = e
	}
	return result
}
