package config

import (
	"flag"
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	DBName           string
	DBURL            string
	DBPort           string
	DBUser           string
	DBPass           string
	GroqApiKey       string
	ImageStoragePath string
	TelegramKey      string
	ChannelID        string
	CheckInterval    int
}

func Load() *Config {
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: .env file not found: %v", err)
	}

	var (
		dbName           = flag.String("db-name", getEnv("DB_NAME", "nyt_news"), "Database name")
		dbURL            = flag.String("db-url", getEnv("DB_URL", "localhost"), "Database URL")
		dbPort           = flag.String("db-port", getEnv("DB_PORT", "5432"), "Database port")
		dbUser           = flag.String("db-user", getEnv("DB_USER", "nyt_user"), "Database user")
		dbPass           = flag.String("db-pass", getEnv("DB_PASS", "nyt_news_678"), "Database password")
		groqApiKey       = flag.String("grok-api-key", getEnv("GROQ_API_KEY", ""), "Api key LLM groq")
		imageStoragePath = flag.String("image-storage-path", getEnv("IMAGES_STORAGE_PATH", "./images"), "storage for images")
		telegramKey      = flag.String("telegram-key", getEnv("TELEGRAM_KEY", ""), "Telegram bot API key")
		channelID        = flag.String("channel-id", getEnv("CHANNEL_ID", ""), "Telegram channel ID")
		checkInterval    = flag.Int("check-interval", getEnvInt("CHECK_INTERVAL", 60), "Check interval in minutes")
	)

	flag.Parse()

	return &Config{
		DBName:           *dbName,
		DBURL:            *dbURL,
		DBPort:           *dbPort,
		DBUser:           *dbUser,
		DBPass:           *dbPass,
		GroqApiKey:       *groqApiKey,
		ImageStoragePath: *imageStoragePath,
		TelegramKey:      *telegramKey,
		ChannelID:        *channelID,
		CheckInterval:    *checkInterval,
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}
