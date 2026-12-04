package main

import (
	"github.com/egoist/mygo"
	"log"

	"mygo-music/internal/app"
)

func main() {
	mygo.App.SetName("MYTide")
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
