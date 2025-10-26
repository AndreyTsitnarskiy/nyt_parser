package repository

import (
	"database/sql"
	"fmt"
	"log"
	"telegram_sender/config"
	"telegram_sender/models"

	_ "github.com/lib/pq"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(cfg *config.Config) (*Repository, error) {
	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.DBURL, cfg.DBPort, cfg.DBUser, cfg.DBPass, cfg.DBName)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %v", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %v", err)
	}

	log.Println("Successfully connected to database")
	return &Repository{db: db}, nil
}

func (r *Repository) Close() error {
	return r.db.Close()
}

func (r *Repository) MarkAsSent(id int) error {
	query := "UPDATE llm_results SET sent_to_telegram = true WHERE id = $1"

	_, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to mark as sent: %v", err)
	}

	return nil
}

func (r *Repository) MarkAsError(id int, errorMessage string) error {
	query := "UPDATE llm_results SET error_message = $1 WHERE id = $2"

	_, err := r.db.Exec(query, errorMessage, id)
	if err != nil {
		return fmt.Errorf("failed to mark as error: %v", err)
	}

	return nil
}

func (r *Repository) GetUnsentNews() ([]models.LLMResult, error) {
	query := `
		SELECT 
			lr.id, 
			lr.metadata_id, 
			lr.content_id, 
			lr.russian_title, 
			lr.russian_content,
			nm.image_path
		FROM llm_results lr
		JOIN news_metadata nm ON lr.metadata_id = nm.id
		JOIN news_content nc ON lr.content_id = nc.id
		WHERE lr.sent_to_telegram = false 
		AND lr.russian_title IS NOT NULL 
		AND lr.russian_content IS NOT NULL
		ORDER BY nm.publication_date ASC
		LIMIT 10
	`

	log.Printf("📋 Executing SQL query for unsent news")

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query unsent news: %v", err)
	}
	defer rows.Close()

	var results []models.LLMResult
	rowCount := 0

	for rows.Next() {
		var result models.LLMResult
		var imagePath sql.NullString

		err := rows.Scan(
			&result.ID,
			&result.MetadataID,
			&result.ContentID,
			&result.RussianTitle,
			&result.RussianContent,
			&imagePath,
		)
		if err != nil {
			log.Printf("❌ Error scanning row: %v", err)
			continue
		}

		// Сохраняем путь к изображению в поле OriginalTitle (временно)
		if imagePath.Valid {
			result.OriginalTitle = imagePath.String
		} else {
			result.OriginalTitle = ""
		}

		results = append(results, result)
		rowCount++
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %v", err)
	}

	log.Printf("📊 Retrieved %d rows from database", rowCount)

	// Логируем детали первой новости для отладки
	if len(results) > 0 {
		first := results[0]
		log.Printf("🔍 First news sample - ID: %d, Title: %.50s..., Image: %s",
			first.ID, first.RussianTitle, first.OriginalTitle)
	}

	return results, nil
}
