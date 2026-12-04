package app

import (
	"mygo-music/internal/music"
	"time"
)

type mobileUI struct {
	sheetMotion, navMotion mobileOverlayMotion
	sheetOpen              bool
	sheet, title           string
	song                   *music.Track
	options                []string
	selected               string
	pick                   func(string)
	listTab                int
	addSong                *music.Track
	dragX, dragY           float32
	axis                   int
	turn                   int
	turnAt                 time.Time
	greeted                bool
	born                   time.Time
	touched                bool
	sleepUntil             time.Time
	sleepGeneration        int
	barStyle               int
}

type mobileOverlayMotion struct {
	open           bool
	from, progress float32
	at             time.Time
	pull           float32
}
