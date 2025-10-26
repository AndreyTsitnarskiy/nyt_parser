package models

import (
	"encoding/xml"
	"time"
)

type URLSet struct {
	XMLName xml.Name     `xml:"urlset"`
	URLs    []SitemapURL `xml:"url"`
}

type SitemapURL struct {
	XMLName    xml.Name  `xml:"url"`
	Loc        string    `xml:"loc"`
	LastMod    string    `xml:"lastmod"`
	ChangeFreq string    `xml:"changefreq"`
	Priority   float64   `xml:"priority"`
	News       NewsItem  `xml:"news"`
	Image      ImageItem `xml:"image"` // Добавляем поддержку image
}

type NewsItem struct {
	XMLName         xml.Name    `xml:"news"`
	Publication     Publication `xml:"publication"`
	PublicationDate string      `xml:"publication_date"`
	Title           string      `xml:"title"`
	Keywords        string      `xml:"keywords"`
}

type Publication struct {
	XMLName  xml.Name `xml:"publication"`
	Name     string   `xml:"name"`
	Language string   `xml:"language"`
}

// Добавляем структуру для изображения
type ImageItem struct {
	XMLName xml.Name `xml:"image"`
	Loc     string   `xml:"loc"`
}

type NewsMetadata struct {
	ID              int       `json:"id"`
	URL             string    `json:"url"`
	Title           string    `json:"title"`
	PublicationDate time.Time `json:"publication_date"`
	LastModified    time.Time `json:"last_modified"`
	Language        string    `json:"language"`
	Categories      []string  `json:"categories"`
	ImageURL        string    `json:"image_url"`  // URL изображения из XML
	ImagePath       string    `json:"image_path"` // Локальный путь к сохраненному изображению
	CreatedAt       time.Time `json:"created_at"`
	IsParsed        bool      `json:"is_parsed"`
	ShouldParse     bool      `json:"should_parse"`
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
