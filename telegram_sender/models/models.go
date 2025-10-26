package models

import (
	"time"
)

type LLMResult struct {
	ID             int       `json:"id"`
	MetadataID     int       `json:"metadata_id"`
	ContentID      int       `json:"content_id"`
	OriginalTitle  string    `json:"original_title"`
	OriginalText   string    `json:"original_text"`
	LLMResponseRaw string    `json:"llm_response_raw"`
	RussianTitle   string    `json:"russian_title"`
	RussianContent string    `json:"russian_content"`
	GonzoStyle     bool      `json:"gonzo_style"`
	ProcessedAt    time.Time `json:"processed_at"`
	SentToTelegram bool      `json:"sent_to_telegram"`
	ErrorMessage   string    `json:"error_message"`
}

type NewsMetadata struct {
	ID              int        `json:"id"`
	URL             string     `json:"url"`
	Title           string     `json:"title"`
	PublicationDate *time.Time `json:"publication_date"`
	LastModified    *time.Time `json:"last_modified"`
	Language        string     `json:"language"`
	Categories      []string   `json:"categories"`
	ImageURL        string     `json:"image_url"`
	ImagePath       string     `json:"image_path"`
	CreatedAt       time.Time  `json:"created_at"`
	IsParsed        bool       `json:"is_parsed"`
	ShouldParse     bool       `json:"should_parse"`
}

type NewsContent struct {
	ID          int       `json:"id"`
	MetadataID  int       `json:"metadata_id"`
	Title       string    `json:"title"`
	FullText    string    `json:"full_text"`
	Authors     []string  `json:"authors"`
	Summary     string    `json:"summary"`
	WordCount   int       `json:"word_count"`
	ParsingDate time.Time `json:"parsing_date"`
}
