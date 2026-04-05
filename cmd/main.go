package main

import (
	"log"

	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/app"
	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/infrastructure/config"
)

func main() {
	log.Println("Initializing application...")
	// Load config from environment or defaults
	cfg := config.LoadConfig()

	// Create the app
	a, err := app.NewApp(cfg)
	if err != nil {
		log.Fatal(err) // exit if something goes wrong
	}

	// Start the server
	log.Fatal(a.Start(":" + cfg.AppPort))
}