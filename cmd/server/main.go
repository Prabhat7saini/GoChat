package main

import (
	"github.com/Prabhat7saini/GoChat/cmd/app"
	"github.com/Prabhat7saini/GoChat/config"
	"log"
	"github.com/Prabhat7saini/GoChat/shared/logger"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	logger := logger.Init(cfg.Log)

	app := app.NewApp(cfg, logger)
	app.Run()
}
