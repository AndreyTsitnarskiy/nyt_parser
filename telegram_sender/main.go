package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
	"telegram_sender/config"
	"telegram_sender/repository"
	"telegram_sender/service"
	"time"
)

func main() {
	// Загружаем конфигурацию
	cfg := config.Load()

	// Инициализируем репозиторий БД
	repo, err := repository.NewRepository(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize repository: %v", err)
	}
	defer repo.Close()

	// Инициализируем Telegram сервис
	telegramService, err := service.NewTelegramService(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize Telegram service: %v", err)
	}
	defer telegramService.Stop()

	log.Printf("Telegram sender started. Check interval: %d minutes", cfg.CheckInterval)

	// Обработка сигналов для graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Запускаем бесконечный цикл
	ticker := time.NewTicker(time.Duration(cfg.CheckInterval) * time.Minute)
	defer ticker.Stop()

	// Выполняем первую проверку сразу при запуске
	processUnsentNews(repo, telegramService, cfg)

	// Затем по расписанию
	for {
		select {
		case <-ticker.C:
			processUnsentNews(repo, telegramService, cfg)
		case <-sigChan:
			log.Println("Received shutdown signal, exiting...")
			return
		}
	}
}

func processUnsentNews(repo *repository.Repository, telegramService *service.TelegramService, cfg *config.Config) {
	log.Println("=== Starting check for unsent news ===")

	// Получаем неотправленные новости
	unsentNews, err := repo.GetUnsentNews()
	if err != nil {
		log.Printf("❌ Error getting unsent news: %v", err)
		return
	}

	log.Printf("📊 Database query returned %d news items", len(unsentNews))

	if len(unsentNews) == 0 {
		log.Println("ℹ️ No unsent news found")
		return
	}

	log.Printf("🎯 Found %d unsent news items to process:", len(unsentNews))

	// Детальная информация о каждой новости
	for i, news := range unsentNews {
		log.Printf("  %d. ID: %d, Title: %.50s..., Image: %s",
			i+1, news.ID, news.RussianTitle, news.OriginalTitle)
	}

	// Обрабатываем каждую новость
	successCount := 0
	for _, news := range unsentNews {
		log.Printf("🔄 Processing news ID: %d", news.ID)

		var err error

		// Проверяем есть ли изображение
		if news.OriginalTitle != "" {
			log.Printf("  📷 Trying to send with image: %s", news.OriginalTitle)

			// Пытаемся отправить с изображением и полным текстом в одном сообщении
			err = telegramService.SendNewsWithImage(news, news.OriginalTitle)
			if err != nil {
				log.Printf("  ❌ Failed to send news with image ID %d: %v", news.ID, err)
				log.Printf("  📝 Trying text only...")
				// Если не получилось с изображением, пробуем только текст
				err = telegramService.SendTextOnly(news)
			}
		} else {
			log.Printf("  📝 No image found, sending text only")
			// Отправляем полный текст с заголовком
			err = telegramService.SendTextOnly(news)
		}

		if err != nil {
			log.Printf("❌ Failed to send news ID %d: %v", news.ID, err)

			// Помечаем ошибку в БД
			err = repo.MarkAsError(news.ID, err.Error())
			if err != nil {
				log.Printf("❌ Failed to mark news ID %d as error: %v", news.ID, err)
			}
			continue
		}

		log.Printf("✅ Successfully sent news ID: %d to Telegram", news.ID)

		// Помечаем как отправленное в БД
		err = repo.MarkAsSent(news.ID)
		if err != nil {
			log.Printf("❌ Failed to mark news ID %d as sent: %v", news.ID, err)
			continue
		}

		log.Printf("✅ Marked news ID %d as sent in database", news.ID)
		successCount++

		// Пауза между отправками чтобы не спамить
		time.Sleep(2 * time.Second)
	}

	log.Printf("=== Processing completed: %d/%d successful ===\n", successCount, len(unsentNews))
}
