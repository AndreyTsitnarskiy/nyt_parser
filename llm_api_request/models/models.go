package models

import (
	"database/sql"
)

type NewsMetadata struct {
	ID              int            `json:"id"`
	URL             string         `json:"url"`
	Title           sql.NullString `json:"title"`
	PublicationDate sql.NullTime   `json:"publication_date"`
	LastModified    sql.NullTime   `json:"last_modified"`
	Language        sql.NullString `json:"language"`
	Categories      []string       `json:"categories"`
	ImageURL        sql.NullString `json:"image_url"`
	ImagePath       sql.NullString `json:"image_path"`
	CreatedAt       sql.NullTime   `json:"created_at"`
	IsParsed        sql.NullBool   `json:"is_parsed"`
	ShouldParse     sql.NullBool   `json:"should_parse"`
}

type NewsContent struct {
	ID          int            `json:"id"`
	MetadataID  sql.NullInt64  `json:"metadata_id"`
	Title       sql.NullString `json:"title"`
	FullText    sql.NullString `json:"full_text"`
	Authors     []string       `json:"authors"`
	Summary     sql.NullString `json:"summary"`
	WordCount   sql.NullInt64  `json:"word_count"`
	ParsingDate sql.NullTime   `json:"parsing_date"`
}

type LLMResult struct {
	ID             int            `json:"id"`
	MetadataID     int            `json:"metadata_id"`
	ContentID      int            `json:"content_id"`
	OriginalTitle  sql.NullString `json:"original_title"`
	OriginalText   sql.NullString `json:"original_text"`
	LLMResponseRaw sql.NullString `json:"llm_response_raw"` // Сырой ответ
	RussianTitle   sql.NullString `json:"russian_title"`    // Парсированный заголовок
	RussianContent sql.NullString `json:"russian_content"`  // Парсированный текст
	GonzoStyle     bool           `json:"gonzo_style"`      // Стиль Хантера Томпсона
	ProcessedAt    sql.NullTime   `json:"processed_at"`
	SentToTelegram bool           `json:"sent_to_telegram"`
	ErrorMessage   sql.NullString `json:"error_message"`
}

// Для парсинга LLM ответа
type ParsedLLMResponse struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}

type UnprocessedNews struct {
	ContentID  int    `json:"content_id"`
	MetadataID int    `json:"metadata_id"`
	Title      string `json:"title"`
	FullText   string `json:"full_text"`
}
