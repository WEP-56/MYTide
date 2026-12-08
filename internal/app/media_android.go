package app

import (
	"context"
	"encoding/json"
	"github.com/egoist/mygo"
	"log"
	"mygo-music/internal/androidmedia"
	"time"
)

func (a *app) initMedia() {
	a.pl.BeforePlay = func() bool {
		// MyGo's Native.Call pumps its event loop when invoked on the main
		// thread. The host only starts the service and asks for focus here.
		// Never wait for user interaction or networking in this method.
		err := androidmedia.Call("prepare", nil)
		if err != nil {
			log.Printf("media prepare: %v", err)
			a.toast.Set(T("Couldn't start background playback. Please try again."))
			return false
		}
		return true
	}
	a.pl.MetadataChanged = a.syncMedia
	mygo.Native("mytidemedia").On("command", func(data []byte) {
		var e struct {
			Action   string `json:"action"`
			Position int64  `json:"position"`
		}
		if json.Unmarshal(data, &e) != nil {
			return
		}
		// Native events run on MyGo's main thread, including while backgrounded.
		switch e.Action {
		case "play":
			if !a.pl.Playing() {
				a.pl.TogglePlay()
			}
		case "pause", "stop":
			if a.pl.Playing() {
				a.pl.TogglePlay()
			}
		case "next":
			a.pl.Next()
		case "previous":
			a.pl.Prev()
		case "seek":
			position := max(int64(0), e.Position)
			if duration := a.pl.Duration().Milliseconds(); duration > 0 {
				position = min(position, duration)
			}
			a.pl.Seek(time.Duration(position) * time.Millisecond)
		}
		a.syncMedia()
		a.saveBackgroundState()
		a.redraw()
	})
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_ = mygo.Native("mytidemedia").Call(ctx, "clear", nil, nil)
	})
}

func (a *app) syncMedia() {
	if a.pl == nil {
		return
	}
	tr := a.pl.Current()
	if tr == nil {
		_ = androidmedia.Call("clear", nil)
		return
	}
	info, _ := mygo.NowPlaying.Info()
	var art []byte
	if info.Title == tr.Name && info.Artist == tr.ArtistNames() {
		art = info.Artwork
	}
	err := androidmedia.Call("update", map[string]any{
		"title": tr.Name, "artist": tr.ArtistNames(), "album": tr.Album.Name,
		"key": tr.Source + ":" + tr.ID, "duration": a.pl.Duration().Milliseconds(),
		"position": a.pl.Position().Milliseconds(), "playing": a.pl.Playing(), "loading": a.pl.Loading(), "artwork": art,
	})
	if err != nil {
		log.Printf("media update: %v", err)
	}
}
