package main

import (
	"go_project/config"
	"log"

	"github.com/joho/godotenv"
)

func main() {
	// Configuration
	if err := godotenv.Load(); err != nil {
		log.Printf("Error loading .env file")
	}
	cfg, err := config.NewConfig()
	if err != nil {
		log.Fatalf("Config error: %s", err)
	}
	_ = cfg
}
