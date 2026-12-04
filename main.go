package main

import (
	"github.com/egoist/mygo"
	"log"

	"mygo-music/internal/app"
)

func main() {
	mygo.App.SetName("MYTide")
	mygo.App.SetVersion("0.1.1")
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
