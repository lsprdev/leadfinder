package main

import (
	"log"
	"os"

	"github.com/lsprdev/leadfinder/internal/app"
)

func main() {
	if err := app.Run(); err != nil {
		log.SetFlags(0)
		log.Println("erro:", err)
		os.Exit(1)
	}
}
