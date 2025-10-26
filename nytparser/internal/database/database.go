package database

import (
	"database/sql"
	"fmt"
	"log"
	"nytparser/pkg/models"

	"github.com/lib/pq"
)

type DB struct {
	Conn *sql.DB
}

func New(connStr string) (*DB, error) {
	conn, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, err
	}

	if err := conn.Ping(); err != nil {
		return nil, err
	}

	return &DB{Conn: conn}, nil
}

func (db *DB) Init() error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS news_metadata (
    	id SERIAL PRIMARY KEY,
    	url VARCHAR(1000) UNIQUE NOT NULL,
    	title VARCHAR(500),
    	publication_date TIMESTAMPTZ,
    	last_modified TIMESTAMPTZ,
    	language VARCHAR(50),
    	categories TEXT[],
    	image_url VARCHAR(1000),
    	image_path VARCHAR(1000),  -- Добавляем поле для локального пути
    	created_at TIMESTAMPTZ DEFAULT NOW(),
    	is_parsed BOOLEAN DEFAULT FALSE,
    	should_parse BOOLEAN DEFAULT TRUE
		)`,
		`CREATE TABLE IF NOT EXISTS news_content (
    	id SERIAL PRIMARY KEY,
    	metadata_id INTEGER REFERENCES news_metadata(id),
		title VARCHAR(500),
    	full_text TEXT,
    	authors TEXT[],
    	summary TEXT,
    	word_count INTEGER,
    	parsing_date TIMESTAMPTZ DEFAULT NOW()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_news_metadata_url ON news_metadata(url)`,
		`CREATE INDEX IF NOT EXISTS idx_news_metadata_date ON news_metadata(publication_date)`,
		`CREATE INDEX IF NOT EXISTS idx_news_metadata_parsed ON news_metadata(is_parsed)`,
		`CREATE INDEX IF NOT EXISTS idx_news_metadata_should_parse ON news_metadata(should_parse)`,
		`CREATE TABLE IF NOT EXISTS public.llm_results (
    	id serial4 NOT NULL,
    	metadata_id int4 NOT NULL,
    	content_id int4 NOT NULL,
    	original_title text NULL,
    	original_text text NULL,
    	llm_response_raw text NULL,  -- Полный сырой ответ от LLM
    	russian_title text NULL,     -- Парсированный русский заголовок
    	russian_content text NULL,   -- Парсированный русский текст
    	gonzo_style bool DEFAULT true NULL, -- Флаг гонзо-стиля
    	processed_at timestamptz DEFAULT now() NULL,
    	sent_to_telegram bool DEFAULT false NULL,
    	error_message text NULL,
    	CONSTRAINT llm_results_pkey PRIMARY KEY (id),
    	CONSTRAINT llm_results_content_id_fkey FOREIGN KEY (content_id) REFERENCES public.news_content(id),
    	CONSTRAINT llm_results_metadata_id_fkey FOREIGN KEY (metadata_id) REFERENCES public.news_metadata(id)
		)`,

		`CREATE INDEX IF NOT EXISTS idx_llm_results_processed ON public.llm_results USING btree (processed_at)`,
		`CREATE INDEX IF NOT EXISTS idx_llm_results_sent ON public.llm_results USING btree (sent_to_telegram)`,
		`CREATE INDEX IF NOT EXISTS idx_llm_results_ready ON public.llm_results USING btree (sent_to_telegram) WHERE sent_to_telegram = false AND russian_title IS NOT NULL AND russian_content IS NOT NULL`,
	}

	for _, query := range queries {
		if _, err := db.Conn.Exec(query); err != nil {
			return fmt.Errorf("failed to execute query: %v", err)
		}
	}

	return nil
}

func (db *DB) SaveNewsMetadata(items []models.NewsMetadata) error {
	tx, err := db.Conn.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`
        INSERT INTO news_metadata 
        (url, title, publication_date, last_modified, language, categories, image_url, image_path)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
        ON CONFLICT (url) DO UPDATE SET
            last_modified = EXCLUDED.last_modified,
            title = EXCLUDED.title,
            image_url = EXCLUDED.image_url,
            image_path = EXCLUDED.image_path
        RETURNING id
    `)
	if err != nil {
		return err
	}
	defer stmt.Close()

	// Фильтруем только те новости, которые нужно парсить
	var itemsToSave []models.NewsMetadata
	for _, item := range items {
		if item.ShouldParse {
			itemsToSave = append(itemsToSave, item)
		}
	}

	log.Printf("Saving %d news items to database (filtered from %d total)",
		len(itemsToSave), len(items))

	for _, item := range itemsToSave {
		var id int
		err := stmt.QueryRow(
			item.URL,
			item.Title,
			item.PublicationDate,
			item.LastModified,
			item.Language,
			pq.Array(item.Categories),
			item.ImageURL,
			item.ImagePath, // Сохраняем путь к изображению
		).Scan(&id)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

// Остальные методы остаются без изменений...
func (db *DB) GetUnparsedNews(limit int) ([]models.NewsMetadata, error) {
	rows, err := db.Conn.Query(`
        SELECT id, url, title, publication_date, image_url, image_path
        FROM news_metadata 
        WHERE is_parsed = FALSE AND should_parse = TRUE
        ORDER BY publication_date DESC
        LIMIT $1
    `, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []models.NewsMetadata
	for rows.Next() {
		var item models.NewsMetadata
		err := rows.Scan(&item.ID, &item.URL, &item.Title, &item.PublicationDate, &item.ImageURL, &item.ImagePath)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, nil
}

func (db *DB) MarkAsParsed(id int) error {
	_, err := db.Conn.Exec(`
        UPDATE news_metadata 
        SET is_parsed = TRUE 
        WHERE id = $1
    `, id)
	return err
}

func (db *DB) SaveNewsContent(content *models.NewsContent) error {
	_, err := db.Conn.Exec(`
        INSERT INTO news_content 
        (metadata_id, title, full_text, authors, summary, word_count)
        VALUES ($1, $2, $3, $4, $5, $6)
    `, content.MetadataID, content.Title, content.FullText,
		pq.Array(content.Authors), content.Summary, content.WordCount)
	return err
}

// Добавьте этот метод в конец файла
func (db *DB) GetNewsCount() (int, error) {
	var count int
	err := db.Conn.QueryRow("SELECT COUNT(*) FROM news_metadata").Scan(&count)
	return count, err
}
