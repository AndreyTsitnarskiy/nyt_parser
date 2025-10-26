package config

import (
	"flag"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	DBName        string
	DBURL         string
	DBPort        string
	DBUser        string
	DBPass        string
	GroqApiKey    string
	CheckInterval time.Duration
	BatchSize     int
}

func Load() *Config {
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: .env file not found: %v", err)
	}

	var (
		dbName        = flag.String("db-name", getEnv("DB_NAME", "nyt_news"), "Database name")
		dbURL         = flag.String("db-url", getEnv("DB_URL", "localhost"), "Database URL")
		dbPort        = flag.String("db-port", getEnv("DB_PORT", "5432"), "Database port")
		dbUser        = flag.String("db-user", getEnv("DB_USER", "nyt_user"), "Database user")
		dbPass        = flag.String("db-pass", getEnv("DB_PASS", "nyt_news_678"), "Database password")
		groqApiKey    = flag.String("grok-api-key", getEnv("GROQ_API_KEY", ""), "Api key LLM groq")
		checkInterval = flag.Int("check-interval", getEnvInt("CHECK_INTERVAL", 60), "Check interval in minutes")
		batchSize     = flag.Int("batch-size", getEnvInt("BATCH_SIZE", 10), "Batch size for processing")
	)

	flag.Parse()

	return &Config{
		DBName:        *dbName,
		DBURL:         *dbURL,
		DBPort:        *dbPort,
		DBUser:        *dbUser,
		DBPass:        *dbPass,
		GroqApiKey:    *groqApiKey,
		CheckInterval: time.Duration(*checkInterval) * time.Minute,
		BatchSize:     *batchSize,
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
