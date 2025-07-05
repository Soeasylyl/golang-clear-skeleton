package main

import (
	"github.com/golang-gosu/clear-skeleton/cmd/app"
	"log"
)

func main() {
	application := app.New()

	if err := application.Init(); err != nil {
		log.Fatalf("failed to initialize app: %v", err)
	}
	defer application.Close()

	application.Run()
}
