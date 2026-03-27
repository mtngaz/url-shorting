package main

import (
	"log"
	"url-shorting/internal/app"
	"url-shorting/internal/config"
)

// @title           URL Shortener API
// @version         1.0
// @description     Сервис сокращения ссылок с поддержкой 100 RPS
// @host            localhost:8080
// @BasePath        /
func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("❌ Failed to load config: %v", err)
	}

	app, err := app.New(cfg)
	if err != nil {
		log.Fatal(err)
	}

	app.Run()
	app.Stop()
}
