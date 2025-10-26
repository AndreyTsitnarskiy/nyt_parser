package processor

import (
	"llm_request/database"
	"llm_request/llm"
	"log"
	"time"
)

type NewsProcessor struct {
	db        *database.DB
	llmClient *llm.GroqClient
	rateLimit time.Duration
}

func NewNewsProcessor(db *database.DB, llmClient *llm.GroqClient) *NewsProcessor {
	return &NewsProcessor{
		db:        db,
		llmClient: llmClient,
		rateLimit: time.Minute, // 1 запрос в минуту
	}
}

func (p *NewsProcessor) ProcessBatch(batchSize int) {
	log.Printf("Starting to process news batch (size: %d)", batchSize)

	// Получаем статистику перед обработкой
	stats, err := p.db.GetProcessingStats()
	if err != nil {
		log.Printf("Error getting stats: %v", err)
	} else {
		log.Printf("Processing stats: Total: %d, Processed: %d, Failed: %d, Pending: %d, Ready for TG: %d",
			stats.TotalNews, stats.ProcessedNews, stats.FailedNews, stats.PendingNews, stats.ReadyForTelegram)
	}

	unprocessedNews, err := p.db.GetUnprocessedNews(batchSize)
	if err != nil {
		log.Printf("Error getting unprocessed news: %v", err)
		return
	}

	if len(unprocessedNews) == 0 {
		log.Println("No unprocessed news found - nothing to do")
		return
	}

	log.Printf("Found %d unprocessed news articles to process", len(unprocessedNews))

	successCount := 0
	failCount := 0

	for i, news := range unprocessedNews {
		log.Printf("Processing article %d/%d: %s", i+1, len(unprocessedNews), news.Title)

		// Соблюдаем rate limit
		if i > 0 {
			log.Printf("Waiting %v before next request...", p.rateLimit)
			time.Sleep(p.rateLimit)
		}

		parsedResponse, err := p.llmClient.ProcessNewsArticle(news.Title, news.FullText)
		if err != nil {
			log.Printf("Error processing article %d: %v", news.ContentID, err)
			errMsg := err.Error()
			if saveErr := p.db.MarkAsProcessed(news.ContentID, nil, &errMsg); saveErr != nil {
				log.Printf("Error saving error result for article %d: %v", news.ContentID, saveErr)
			}
			failCount++
			continue
		}

		log.Printf("Successfully processed article %d. Title: %s, Content length: %d",
			news.ContentID, parsedResponse.Title, len(parsedResponse.Content))

		if err := p.db.MarkAsProcessed(news.ContentID, parsedResponse, nil); err != nil {
			log.Printf("Error saving result for article %d: %v", news.ContentID, err)
			failCount++
			continue
		}

		log.Printf("Article %d saved to database successfully", news.ContentID)
		successCount++
	}

	log.Printf("Batch processing completed: %d successful, %d failed", successCount, failCount)
}
