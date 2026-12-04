package app

import (
	"sync"

	"github.com/egoist/mygo/ui"

	assets "mygo-music/public"
)

var brandBitmap = sync.OnceValue(func() *ui.Bitmap {
	bmp, err := ui.DecodeBitmap(assets.Icon)
	if err != nil {
		panic("decode embedded MYTide icon: " + err.Error())
	}
	return bmp
})
