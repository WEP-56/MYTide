package app

import (
	"io"
	"log"

	"github.com/egoist/mygo/ui"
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

func (a *app) developerSettings(c *ui.Context, row settingsRow, block settingsBlock) {
	row(T("Enable diagnostic logs"), T("Off by default. Keep recent app and plugin logs in memory; turning this off clears them."), func() {
		if ui.Switch(c.Key("developer-logging"), &a.settings.DeveloperLogging).Label(T("Enable diagnostic logs")).Changed() {
			a.developerLogs().SetEnabled(a.settings.DeveloperLogging)
			a.developer.text = ""
			a.developer.viewing = false
			a.changed()
		}
	})
	row(T("Recent logs"), T("Logs are not saved to disk. Review before sharing: plugin output may contain personal data."), func() {
		if ui.Button(c.Key("view-logs"), T("View logs")).Disabled(!a.settings.DeveloperLogging).Clicked() {
			a.developer.viewing = true
			a.developer.text = a.developerLogs().Snapshot()
		}
	})
	block(T("Recent logs"), func() {
		if !a.settings.DeveloperLogging || !a.developer.viewing {
			return
		}
		ui.Column(c.Key("log-viewer")).Padding(16).Gap(10).Children(func() {
			ui.Row(c).Wrap().Gap(8).Children(func() {
				if ui.Button(c.Key("refresh-logs"), T("Refresh logs")).Clicked() {
					a.developer.text = a.developerLogs().Snapshot()
				}
				if ui.Button(c.Key("copy-logs"), T("Copy logs")).Disabled(a.developer.text == "").Clicked() {
					if err := copyText(a.developer.text); err != nil {
						a.toast = T("Couldn't copy logs")
					} else {
						a.toast = T("Logs copied")
					}
				}
				if ui.Button(c.Key("clear-logs"), T("Clear logs")).Clicked() {
					a.developerLogs().Clear()
					a.developer.text = ""
				}
			})
			if a.developer.text == "" {
				ui.Text(c, T("No logs yet. Reproduce the problem, then refresh.")).FontSize(12).TextColor(a.pal.muted)
			}
			ui.TextArea(c.Key("log-text"), &a.developer.text).ReadOnly(true).Label(T("Log contents")).Height(280).WidthPercent(100).FontSize(12)
		})
	})
}
