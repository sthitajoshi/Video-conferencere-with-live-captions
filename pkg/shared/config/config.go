package config

import (
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

var AppName string
var RedisAddr string
var RedisPassword string
var RedisDB int
var RedisPoolSize int
var RedisMinIdle int

var KafkaBrokers []string
var KafkaTopicCaptions string

func Load() {
	// Load from repo root .env
	err := godotenv.Load(".env")
	if err != nil {
		log.Println("⚠ No .env file found, using system env")
	}

	AppName = getenvDefault("APP_NAME", "livecaption")

	RedisAddr = getenvDefault("REDIS_ADDR", "127.0.0.1:6379")
	RedisPassword = os.Getenv("REDIS_PASSWORD")
	RedisDB = mustAtoiDefault("REDIS_DB", 0)
	RedisPoolSize = mustAtoiDefault("REDIS_POOL_SIZE", 10)
	RedisMinIdle = mustAtoiDefault("REDIS_MIN_IDLE", 2)

	KafkaBrokers = splitAndTrim(getenvDefault("KAFKA_BROKERS", "127.0.0.1:9092"))
	KafkaTopicCaptions = getenvDefault("KAFKA_TOPIC_CAPTIONS", "captions")
}

func getenvDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func mustAtoiDefault(key string, def int) int {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	i, err := strconv.Atoi(v)
	if err != nil {
		log.Printf("invalid int for %s, using default %d: %v", key, def, err)
		return def
	}
	return i
}

func splitAndTrim(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
