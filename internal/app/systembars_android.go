package app

import "github.com/egoist/mygo"

func mobileSetBarIcons(light bool) {
	style := mygo.BarStyleDark
	if light {
		style = mygo.BarStyleLight
	}
	mygo.SystemBars.SetStyle(style)
}
