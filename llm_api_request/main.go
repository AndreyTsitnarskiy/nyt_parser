package main

import (
	"fmt"
	"llm_request/config"
	"llm_request/database"
	"llm_request/llm"
	"llm_request/processor"
	"log"

	"time"
)

func main() {
	// Загрузка конфигурации
	cfg := config.Load()

	// Формирование строки подключения к БД
	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.DBURL, cfg.DBPort, cfg.DBUser, cfg.DBPass, cfg.DBName)

	// Подключение к БД
	db, err := database.NewDB(connStr)
	if err != nil {
		log.Fatalf("Error connecting to database: %v", err)
	}
	defer db.Close()

	log.Println("Successfully connected to database")

	// Создание клиента Groq
	if cfg.GroqApiKey == "" {
		log.Fatal("GROQ_API_KEY is required")
	}
	llmClient := llm.NewGroqClient(cfg.GroqApiKey)

	// Создание процессора
	newsProcessor := processor.NewNewsProcessor(db, llmClient)

	log.Printf("Starting LLM processor service")
	log.Printf("Check interval: %v", cfg.CheckInterval)
	log.Printf("Batch size: %d articles per cycle", cfg.BatchSize)
	log.Printf("Rate limit: 1 request per minute")

	// Бесконечный цикл с периодической проверкой
	ticker := time.NewTicker(cfg.CheckInterval)
	defer ticker.Stop()

	// Запускаем первую проверку сразу при старте
	runProcessingCycle(newsProcessor, cfg.BatchSize)

	// Затем по расписанию
	for range ticker.C {
		runProcessingCycle(newsProcessor, cfg.BatchSize)
	}
}

func runProcessingCycle(processor *processor.NewsProcessor, batchSize int) {
	log.Println("=== Starting processing cycle ===")
	log.Printf("Current time: %v", time.Now().Format("2006-01-02 15:04:05"))

	startTime := time.Now()

	processor.ProcessBatch(batchSize)

	duration := time.Since(startTime)
	log.Printf("Processing cycle completed in %v", duration)
	log.Println("=== Waiting for next cycle ===")
}
