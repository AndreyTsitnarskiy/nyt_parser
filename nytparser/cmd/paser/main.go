package main

import (
	"fmt"
	"log"
	"nytparser/internal/config"
	"nytparser/internal/database"
	"nytparser/internal/images"
	"nytparser/internal/scheduler"
	"nytparser/internal/scraper"
	"nytparser/internal/sitemap"
	"nytparser/internal/storage"
	"os"
	"os/signal"
	"strings"
	"syscall"
)

func main() {
	// Загружаем конфигурацию
	cfg := config.Load()

	// Создаем директорию для изображений, если не существует
	if err := os.MkdirAll(cfg.ImageStoragePath, 0755); err != nil {
		log.Fatalf("Failed to create image storage directory: %v", err)
	}
	log.Printf("Image storage path: %s", cfg.ImageStoragePath)

	// Подключаемся к БД
	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.DBURL, cfg.DBPort, cfg.DBUser, cfg.DBPass, cfg.DBName)

	db, err := database.New(connStr)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Conn.Close()

	// Инициализируем БД
	if err := db.Init(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// Создаем компоненты
	sitemapParser := sitemap.New()
	newsScraper := scraper.NewHTTPScraper(cfg.MinDelay, cfg.MaxDelay)
	imageManager := images.NewManager(cfg)
	newsStorage := storage.New(db, sitemapParser, newsScraper, imageManager, cfg.MinDelay, cfg.MaxDelay)

	// Тестируем парсинг sitemap отдельно с подробной диагностикой
	log.Println("=== TESTING SITEMAP PARSING ===")

	// Тест 1: Прямая загрузка без gzip
	log.Println("Test 1: Direct download...")
	testItems, err := sitemapParser.ParseSitemap(cfg.SitemapURL)
	if err != nil {
		log.Printf("Sitemap test failed: %v", err)

		// Тест 2: Попробуем альтернативный URL
		log.Println("Test 2: Trying without .gz extension...")
		altURL := strings.TrimSuffix(cfg.SitemapURL, ".gz")
		testItems, err = sitemapParser.ParseSitemap(altURL)
		if err != nil {
			log.Printf("Alternative URL also failed: %v", err)
		} else {
			log.Printf("Alternative URL successful: parsed %d items", len(testItems))
		}
	} else {
		log.Printf("Sitemap test successful: parsed %d items", len(testItems))

		// Сохраняем тестовые данные
		if len(testItems) > 0 {
			log.Println("Saving test items to database...")
			if err := db.SaveNewsMetadata(testItems); err != nil {
				log.Printf("Failed to save test items: %v", err)
			} else {
				log.Printf("Successfully saved %d test items to database", len(testItems))

				// Проверяем, что данные действительно сохранились
				count, err := db.GetNewsCount()
				if err != nil {
					log.Printf("Failed to get news count: %v", err)
				} else {
					log.Printf("Total news in database: %d", count)
				}
			}
		}
	}

	log.Println("=== END SITEMAP TEST ===")

	// Создаем и запускаем планировщик
	newsScheduler := scheduler.New(newsStorage, cfg.SitemapURL, cfg.MinInterval, cfg.MaxInterval)
	newsScheduler.Start()

	// Обработка сигналов для graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	<-sigChan
	log.Println("Received shutdown signal...")
	newsScheduler.Stop()
	log.Println("Application stopped gracefully")
}
