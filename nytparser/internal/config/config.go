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
	SitemapURL       string
	MinDelay         int
	MaxDelay         int
	MinInterval      int
	MaxInterval      int
	ImageStoragePath string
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
		sitemapURL       = flag.String("sitemap-url", getEnv("SITEMAP_URL", "https://www.nytimes.com/sitemaps/new/news.xml.gz"), "Sitemap URL")
		minDelay         = flag.Int("min-delay", getEnvInt("MIN_DELAY", 20), "Minimum delay between requests (seconds)")
		maxDelay         = flag.Int("max-delay", getEnvInt("MAX_DELAY", 40), "Maximum delay between requests (seconds)")
		minInterval      = flag.Int("min-interval", getEnvInt("MIN_INTERVAL", 2), "Minimum interval between runs (hours)")
		maxInterval      = flag.Int("max-interval", getEnvInt("MAX_INTERVAL", 3), "Maximum interval between runs (hours)")
		ImageStoragePath = flag.String("image_storage_path", getEnv("", "./images"), "storage for images")
	)

	flag.Parse()

	return &Config{
		DBName:           *dbName,
		DBURL:            *dbURL,
		DBPort:           *dbPort,
		DBUser:           *dbUser,
		DBPass:           *dbPass,
		SitemapURL:       *sitemapURL,
		MinDelay:         *minDelay,
		MaxDelay:         *maxDelay,
		MinInterval:      *minInterval,
		MaxInterval:      *maxInterval,
		ImageStoragePath: *ImageStoragePath,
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
