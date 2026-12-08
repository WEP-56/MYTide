package app

import (
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"mygo-music/internal/music"
)

// Keep the exact source and account that the listener agreed to sign out of.
type signOutDialogState struct {
	open    *ui.Signal[bool]
	lib     *library
	account *music.Account
}

func (a *app) requestSignOut(lib *library) {
	if lib == nil || lib.account == nil || !lib.can("signOut") {
		return
	}
	a.signOutConfirm.lib, a.signOutConfirm.account = lib, lib.account
	a.signOutConfirm.open.Set(true)
}

func (a *app) signOutDialog() {
	d := &a.signOutConfirm
	ui.Watch(func() bool {
		a.externalRev.Get()
		a.libsRev.Get()
		if d.lib != nil {
			d.lib.accountRev.Get()
		}
		return d.open.Get() && (d.lib == nil || a.libOf(d.lib.id) != d.lib || d.lib.account != d.account)
	}, func(stale, _ bool) {
		if stale {
			d.open.Set(false)
		}
	})
	p := a.pal
	ui.DialogBase(d.open, func(backdrop, panel ui.Element) {
		if d.account == nil {
			return
		}
		backdrop.Style(sty.Background(sty.RGBA(0, 0, 0, 0.4)))
		panel.Key("sign-out-confirm").Style(sty.Width(380), sty.MaxWidth(sty.Percent(90)), sty.Padding(24), sty.Radius(24), sty.Gap(12), sty.Background(p.card)).Label(T("Confirm Sign Out"))
		shadowFloat(panel, p)
		ui.Text(T("Confirm Sign Out")).Style(sty.FontSize(20), sty.FontWeight(sty.Bold))
		ui.Text(Tf("Sign out of %s on %s?", d.account.Name, d.lib.name())).Style(sty.FontSize(14), sty.TextColor(p.muted), sty.LineHeight(1.5))
		ui.Row().Style(sty.Gap(12), sty.Justify(sty.End)).Children(func() {
			pillButton(nil, T("Cancel"), p.card2, p.text).AutoFocus().OnClick(func() {
				d.open.Set(false)
			})
			pillButton(iconSignOut, T("Sign Out Now"), sty.Hex("#d93838"), white).OnClick(func() {
				lib, acc := d.lib, d.account
				d.open.Set(false)
				if a.libOf(lib.id) == lib && lib.account == acc {
					a.signOut(lib)
				}
			})
		})
	})

}
