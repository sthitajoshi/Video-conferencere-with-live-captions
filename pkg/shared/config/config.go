package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

var AppName string

func Load() {
	// Load from repo root .env
	err := godotenv.Load(".env")
	if err != nil {
		log.Println("⚠ No .env file found, using system env")
	}

	AppName = os.Getenv("APP_NAME")
}
