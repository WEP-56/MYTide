package app

import (
	"github.com/egoist/mygo/ui"
	"mygo-music/internal/music"
)

// Keep the exact source and account that the listener agreed to sign out of.
type signOutDialogState struct {
	open    bool
	lib     *library
	account *music.Account
}

func (a *app) requestSignOut(lib *library) {
	if lib == nil || lib.account == nil || !lib.can("signOut") {
		return
	}
	a.signOutConfirm = signOutDialogState{true, lib, lib.account}
}

func (a *app) signOutDialog(c *ui.Context) {
	d := &a.signOutConfirm
	if d.open && (d.lib == nil || a.libOf(d.lib.id) != d.lib || d.lib.account != d.account) {
		d.open = false
	}
	p := a.pal
	ui.DialogBase(c.Key("sign-out-confirm"), &d.open, func(backdrop, panel ui.Element) {
		if d.account == nil {
			return
		}
		backdrop.Background(ui.RGBA(0, 0, 0, 0.4))
		panel.Width(380).MaxWidthPercent(90).Padding(24).Radius(24).Gap(12).Background(p.card).Label(T("Confirm Sign Out"))
		shadowFloat(panel, p)
		ui.Text(c, T("Confirm Sign Out")).FontSize(20).Bold()
		ui.Text(c, Tf("Sign out of %s on %s?", d.account.Name, d.lib.name())).FontSize(14).TextColor(p.muted).LineHeight(1.5)
		ui.Row(c).Gap(12).Justify(ui.End).Children(func() {
			if pillButton(c.Key("cancel"), nil, T("Cancel"), p.card2, p.text).AutoFocus().Clicked() {
				d.open = false
			}
			if pillButton(c.Key("confirm"), iconSignOut, T("Sign Out Now"), ui.Hex("#d93838"), white).Clicked() {
				lib, acc := d.lib, d.account
				d.open = false
				if a.libOf(lib.id) == lib && lib.account == acc {
					a.signOut(lib)
				}
			}
		})
	})
}
