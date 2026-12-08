package app

import (
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"io"
	"log"
	"mygo-music/internal/diagnostics"
)

type developerState struct {
	logs    *diagnostics.Buffer
	viewing bool
	text    string
}

func (a *app) developerLogs() *diagnostics.Buffer {
	if a.developer.logs == nil {
		a.developer.logs = &diagnostics.Buffer{}
		a.developer.logs.SetEnabled(a.settings.DeveloperLogging)
	}
	return a.developer.logs
}

// Keep the existing console output while adding an opt-in session viewer.
func (a *app) installDeveloperLog() func() {
	previous := log.Writer()
	log.SetOutput(io.MultiWriter(previous, a.developerLogs()))
	return func() {
		log.SetOutput(previous)
		a.developer.logs.SetEnabled(false)
	}
}

func (a *app) developerSettings(row settingsRow, block settingsBlock) {
	row(T("Enable diagnostic logs"), T("Off by default. Keep recent app and plugin logs in memory; turning this off clears them."), func() {
		boundSwitch(&a.settings.DeveloperLogging).Key("developer-logging").Label(T("Enable diagnostic logs")).OnChange(func() {
			a.developerLogs().SetEnabled(a.settings.DeveloperLogging)
			a.developer.text = ""
			a.developer.viewing = false
			a.changed()
		})
	})
	row(T("Recent logs"), T("Logs are not saved to disk. Review before sharing: plugin output may contain personal data."), func() {
		ui.Button(T("View logs")).Key("view-logs").Disabled(func() bool { a.settingsRev.Get(); return !a.settings.DeveloperLogging }).OnClick(func() {
			a.developer.viewing = true
			defer bump(a.externalRev)
			a.developer.text = a.developerLogs().Snapshot()
			bump(a.externalRev)
		})
	})
	block(T("Recent logs"), func() {
		ui.Dynamic(func() {
			a.settingsRev.Get()
			a.externalRev.Get()
			if !a.settings.DeveloperLogging || !a.developer.viewing {
				return
			}
			ui.Column().Key("log-viewer").Style(sty.Padding(16), sty.Gap(10)).Children(func() {
				ui.Row().Style(sty.Wrap(true), sty.Gap(8)).Children(func() {
					ui.Button(T("Refresh logs")).Key("refresh-logs").OnClick(func() {
						a.developer.text = a.developerLogs().Snapshot()
						bump(a.externalRev)
					})
					ui.Button(T("Copy logs")).Key("copy-logs").Disabled(a.developer.text == "").OnClick(func() {
						if err := copyText(a.developer.text); err != nil {
							a.toast.Set(T("Couldn't copy logs"))
						} else {
							a.toast.Set(T("Logs copied"))
						}
					})
					ui.Button(T("Clear logs")).Key("clear-logs").OnClick(func() {
						a.developerLogs().Clear()
						defer bump(a.externalRev)
						a.developer.text = ""
					})
				})
				if a.developer.text == "" {
					ui.Text(T("No logs yet. Reproduce the problem, then refresh.")).Style(sty.FontSize(12), sty.TextColor(a.pal.muted))
				}
				boundTextArea(&a.developer.text).ReadOnly(true).Key("log-text").Label(T("Log contents")).Style(sty.Height(280), sty.Width(sty.Percent(100)), sty.FontSize(12))
			})
		})
	})
}
