package database

import (
	"database/sql"
	"fmt"
	"llm_request/models"
	"log"

	_ "github.com/lib/pq"
)

type DB struct {
	*sql.DB
}

func NewDB(connStr string) (*DB, error) {
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	return &DB{db}, nil
}

func (db *DB) GetUnprocessedNews(limit int) ([]models.UnprocessedNews, error) {
	query := `
		SELECT 
			nc.id as content_id,
			nc.metadata_id,
			COALESCE(nc.title, '') as title,
			COALESCE(nc.full_text, '') as full_text
		FROM news_content nc
		LEFT JOIN llm_results lr ON nc.id = lr.content_id
		WHERE lr.id IS NULL  -- Только те, что еще не обрабатывались LLM
		AND nc.title IS NOT NULL 
		AND nc.full_text IS NOT NULL
		AND LENGTH(COALESCE(nc.full_text, '')) > 100  -- Минимальная длина текста
		AND nc.parsing_date IS NOT NULL
		ORDER BY nc.parsing_date DESC  -- Сначала самые свежие
		LIMIT $1
	`

	rows, err := db.Query(query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var news []models.UnprocessedNews
	for rows.Next() {
		var n models.UnprocessedNews
		err := rows.Scan(&n.ContentID, &n.MetadataID, &n.Title, &n.FullText)
		if err != nil {
			return nil, err
		}
		news = append(news, n)
	}

	log.Printf("Found %d unprocessed news articles", len(news))
	return news, nil
}

// Новая функция для получения статистики
func (db *DB) GetProcessingStats() (*ProcessingStats, error) {
	var stats ProcessingStats

	// Всего новостей
	err := db.QueryRow(`
		SELECT COUNT(*) FROM news_content 
		WHERE title IS NOT NULL AND full_text IS NOT NULL
	`).Scan(&stats.TotalNews)
	if err != nil {
		return nil, err
	}

	// Обработанных LLM
	err = db.QueryRow(`
		SELECT COUNT(*) FROM llm_results 
		WHERE error_message IS NULL 
		AND russian_title IS NOT NULL
	`).Scan(&stats.ProcessedNews)
	if err != nil {
		return nil, err
	}

	// С ошибками
	err = db.QueryRow(`
		SELECT COUNT(*) FROM llm_results 
		WHERE error_message IS NOT NULL
	`).Scan(&stats.FailedNews)
	if err != nil {
		return nil, err
	}

	// Ожидающих обработки
	err = db.QueryRow(`
		SELECT COUNT(*) FROM news_content nc
		LEFT JOIN llm_results lr ON nc.id = lr.content_id
		WHERE lr.id IS NULL
		AND nc.title IS NOT NULL 
		AND nc.full_text IS NOT NULL
		AND LENGTH(COALESCE(nc.full_text, '')) > 100
	`).Scan(&stats.PendingNews)
	if err != nil {
		return nil, err
	}

	// Готовых к отправке в Telegram
	err = db.QueryRow(`
		SELECT COUNT(*) FROM llm_results 
		WHERE sent_to_telegram = false 
		AND russian_title IS NOT NULL 
		AND russian_content IS NOT NULL
		AND error_message IS NULL
	`).Scan(&stats.ReadyForTelegram)
	if err != nil {
		return nil, err
	}

	return &stats, nil
}

type ProcessingStats struct {
	TotalNews        int `json:"total_news"`
	ProcessedNews    int `json:"processed_news"`
	FailedNews       int `json:"failed_news"`
	PendingNews      int `json:"pending_news"`
	ReadyForTelegram int `json:"ready_for_telegram"`
}

func (db *DB) SaveLLMResult(result *models.LLMResult) error {
	query := `
		INSERT INTO llm_results 
		(metadata_id, content_id, original_title, original_text, 
		 llm_response_raw, russian_title, russian_content, gonzo_style, error_message)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id
	`

	err := db.QueryRow(
		query,
		result.MetadataID,
		result.ContentID,
		result.OriginalTitle,
		result.OriginalText,
		result.LLMResponseRaw,
		result.RussianTitle,
		result.RussianContent,
		result.GonzoStyle,
		result.ErrorMessage,
	).Scan(&result.ID)

	return err
}

func (db *DB) MarkAsProcessed(contentID int, parsedResponse *models.ParsedLLMResponse, errMsg *string) error {
	var (
		metadataID    int
		originalTitle sql.NullString
		originalText  sql.NullString
	)

	// Получаем metadata_id и оригинальные данные из news_content
	err := db.QueryRow(`
		SELECT metadata_id, title, full_text 
		FROM news_content 
		WHERE id = $1`, contentID).Scan(&metadataID, &originalTitle, &originalText)
	if err != nil {
		return err
	}

	result := &models.LLMResult{
		ContentID:      contentID,
		MetadataID:     metadataID,
		OriginalTitle:  originalTitle,
		OriginalText:   originalText,
		GonzoStyle:     true,
		SentToTelegram: false,
	}

	if errMsg != nil {
		// Случай ошибки
		result.ErrorMessage = sql.NullString{String: *errMsg, Valid: true}
		result.LLMResponseRaw = sql.NullString{Valid: false}
		result.RussianTitle = sql.NullString{Valid: false}
		result.RussianContent = sql.NullString{Valid: false}
	} else if parsedResponse != nil {
		// Успешная обработка
		result.LLMResponseRaw = sql.NullString{String: fmt.Sprintf("Title: %s\nContent: %s", parsedResponse.Title, parsedResponse.Content), Valid: true}
		result.RussianTitle = sql.NullString{String: parsedResponse.Title, Valid: true}
		result.RussianContent = sql.NullString{String: parsedResponse.Content, Valid: true}
		result.ErrorMessage = sql.NullString{Valid: false}
	}

	return db.SaveLLMResult(result)
}

// Новая функция для получения готовых к отправке в Telegram сообщений
func (db *DB) GetReadyForTelegram(limit int) ([]models.LLMResult, error) {
	query := `
		SELECT 
			id, metadata_id, content_id, 
			russian_title, russian_content,
			processed_at
		FROM llm_results 
		WHERE sent_to_telegram = false 
		AND russian_title IS NOT NULL 
		AND russian_content IS NOT NULL
		AND error_message IS NULL
		ORDER BY processed_at
		LIMIT $1
	`

	rows, err := db.Query(query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []models.LLMResult
	for rows.Next() {
		var r models.LLMResult
		err := rows.Scan(
			&r.ID, &r.MetadataID, &r.ContentID,
			&r.RussianTitle, &r.RussianContent,
			&r.ProcessedAt,
		)
		if err != nil {
			return nil, err
		}
		results = append(results, r)
	}

	return results, nil
}

// Функция для отметки отправленных в Telegram сообщений
func (db *DB) MarkAsSentToTelegram(id int) error {
	_, err := db.Exec(`
		UPDATE llm_results 
		SET sent_to_telegram = true 
		WHERE id = $1`, id)
	return err
}
