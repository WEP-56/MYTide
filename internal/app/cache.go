package app

import (
	"path/filepath"

	"github.com/egoist/mygo"

	"mygo-music/internal/music"
	"mygo-music/internal/player"
)

// newSongCache returns the cache of songs played, in the app's cache
// directory, or nil without one.
func newSongCache(mb int) *player.Cache {
	dir, err := mygo.App.Path(mygo.PathCache)
	if err != nil {
		return nil
	}
	return player.NewCache(filepath.Join(dir, "songs"), int64(mb)<<20)
}

// applyCacheLimit gives the cache the limit the settings say.
func (a *app) applyCacheLimit() {
	if cache := a.pl.Cache; cache != nil {
		limit := int64(a.settings.CacheMB) << 20
		go func() {
			cache.SetLimit(limit)
			a.measureCache()
		}()
	}
}

// measureCache finds how much the cache takes, on a goroutine, for the
// settings to show.
func (a *app) measureCache() {
	a.measureImageCache()
	cache := a.pl.Cache
	if cache == nil {
		return
	}
	go func() {
		n := cache.Size()
		a.post(func() {
			a.cacheUsed = n
			a.redraw()
		})
	}()
}

func (a *app) clearCache() {
	if cache := a.pl.Cache; cache != nil {
		a.cacheUsed = 0
		go func() {
			cache.Clear()
			a.measureCache()
		}()
	}
}

// cacheUsage says how much the cache takes, once measured.
func (a *app) cacheUsage() string { return cacheSizeUsage(a.cacheUsed) }
func cacheSizeUsage(n int64) string {
	switch {
	case n < 0:
		return T("Measuring the space used…")
	case n >= 1<<30:
		return Tf("%.1f GB used", float64(n)/(1<<30))
	default:
		return Tf("%d MB used", n>>20)
	}
}

func newImageCache(mb int) *music.ImageCache {
	dir, err := mygo.App.Path(mygo.PathCache)
	if err != nil {
		return nil
	}
	return music.NewImageCache(filepath.Join(dir, "artwork"), int64(mb)<<20)
}
func (a *app) measureImageCache() {
	cache := a.imageCache
	if cache == nil {
		a.post(func() { a.imageCacheUsed = 0 })
		return
	}
	go func() {
		n := cache.Size()
		a.post(func() {
			a.imageCacheUsed = n
			a.redraw()
		})
	}()
}
func (a *app) applyImageCacheLimit() {
	if cache := a.imageCache; cache != nil {
		limit := int64(a.settings.ArtworkCacheMB) << 20
		a.queueImageCacheChange(func() { cache.SetLimit(limit) })
	}
}
func (a *app) clearImageCache() {
	if cache := a.imageCache; cache != nil {
		a.queueImageCacheChange(cache.Clear)
	}
}

// queueImageCacheChange serializes settings actions without putting disk I/O on
// the UI thread. In particular, a slow earlier limit must not overwrite the
// user's final choice, or clear images fetched after a later choice completed.
func (a *app) queueImageCacheChange(change func()) {
	a.imageCacheJobs = append(a.imageCacheJobs, change)
	if len(a.imageCacheJobs) == 1 {
		a.runImageCacheChange()
	}
}

func (a *app) runImageCacheChange() {
	change := a.imageCacheJobs[0]
	cache := a.imageCache
	go func() {
		change()
		n := cache.Size()
		a.post(func() {
			a.imageCacheUsed = n
			a.imageCacheJobs[0] = nil
			a.imageCacheJobs = a.imageCacheJobs[1:]
			if len(a.imageCacheJobs) != 0 {
				a.runImageCacheChange()
			}
		})
	}()
}
