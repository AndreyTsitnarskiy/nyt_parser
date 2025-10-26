package sitemap

import (
	"bytes"
	"compress/gzip"
	"encoding/xml"
	"io"
	"log"
	"net/http"
	"nytparser/pkg/models"
	"nytparser/pkg/utils"
	"path/filepath"
	"strings"
	"time"
)

type Parser struct {
	client *http.Client
}

func New() *Parser {
	return &Parser{
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (p *Parser) ParseSitemap(url string) ([]models.NewsMetadata, error) {
	log.Printf("Fetching sitemap from: %s", url)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	req.Header.Set("Accept", "application/xml")

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	log.Printf("Sitemap response status: %s", resp.Status)
	log.Printf("Content-Type: %s", resp.Header.Get("Content-Type"))
	log.Printf("Content-Encoding: %s", resp.Header.Get("Content-Encoding"))

	// Читаем все содержимое
	rawContent, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	log.Printf("Received %d bytes of raw content", len(rawContent))
	var content []byte

	// Проверяем, является ли содержимое gzip по сигнатуре
	if p.isGzipped(rawContent) {
		log.Println("Content appears to be gzipped (by signature), decompressing...")
		gzReader, err := gzip.NewReader(bytes.NewReader(rawContent))
		if err != nil {
			log.Printf("Gzip decompression failed: %v", err)
			return nil, err
		}
		defer gzReader.Close()

		content, err = io.ReadAll(gzReader)
		if err != nil {
			log.Printf("Gzip read failed: %v", err)
			return nil, err
		}
		log.Printf("After decompression: %d bytes", len(content))
	} else {
		log.Println("Content is not gzipped, using as-is")
		content = rawContent
	}

	// Парсим XML
	var urlSet models.URLSet
	if err := xml.Unmarshal(content, &urlSet); err != nil {
		log.Printf("XML unmarshal error: %v", err)
		return nil, err
	}

	log.Printf("Successfully parsed URLSet with %d URLs", len(urlSet.URLs))

	var newsItems []models.NewsMetadata
	includedCount := 0
	excludedCount := 0

	for i, urlItem := range urlSet.URLs {
		// Пропускаем пустые URL
		if urlItem.Loc == "" {
			continue
		}

		// Проверяем, нужно ли парсить этот URL
		shouldParse := utils.ShouldParseURL(urlItem.Loc)
		category := p.extractCategory(urlItem.Loc)

		item := models.NewsMetadata{
			URL:         urlItem.Loc,
			Title:       urlItem.News.Title,
			Language:    urlItem.News.Publication.Language,
			ShouldParse: shouldParse,
			Categories:  []string{category},
			ImageURL:    urlItem.Image.Loc, // Сохраняем URL изображения
		}

		// Парсим даты
		if pubDate, err := time.Parse(time.RFC3339, urlItem.News.PublicationDate); err == nil {
			item.PublicationDate = pubDate
		} else {
			log.Printf("Failed to parse publication date '%s': %v", urlItem.News.PublicationDate, err)
		}

		if lastMod, err := time.Parse(time.RFC3339, urlItem.LastMod); err == nil {
			item.LastModified = lastMod
		} else {
			log.Printf("Failed to parse last modified '%s': %v", urlItem.LastMod, err)
		}

		// Парсим категории из keywords
		if urlItem.News.Keywords != "" {
			keywords := strings.Split(urlItem.News.Keywords, ", ")
			item.Categories = append(item.Categories, keywords...)
		}

		newsItems = append(newsItems, item)

		if shouldParse {
			includedCount++
			if includedCount <= 5 {
				log.Printf("INCLUDED [%s]: %s (Image: %s)", category, item.Title, p.getImageFileName(item.ImageURL))
			}
		} else {
			excludedCount++
			if excludedCount <= 5 {
				log.Printf("EXCLUDED [%s]: %s", category, item.URL)
			}
		}

		// Логируем первые 3 элемента для отладки
		if i < 3 {
			log.Printf("Parsed item %d:", i+1)
			log.Printf("  URL: %s", item.URL)
			log.Printf("  Title: %s", item.Title)
			log.Printf("  Language: %s", item.Language)
			log.Printf("  Category: %s", category)
			log.Printf("  Should parse: %v", shouldParse)
			log.Printf("  Publication Date: %s", item.PublicationDate)
			log.Printf("  Image URL: %s", item.ImageURL)
		}
	}

	log.Printf("=== FILTRATION SUMMARY ===")
	log.Printf("Total items parsed: %d", len(newsItems))
	log.Printf("Included for parsing: %d", includedCount)
	log.Printf("Excluded from parsing: %d", excludedCount)

	if len(newsItems) > 0 {
		log.Printf("Inclusion rate: %.1f%%", float64(includedCount)/float64(len(newsItems))*100)
	}

	return newsItems, nil
}

// getImageFileName извлекает имя файла из URL изображения
func (p *Parser) getImageFileName(imageURL string) string {
	if imageURL == "" {
		return "none"
	}
	return filepath.Base(imageURL)
}

// isGzipped проверяет сигнатуру gzip
func (p *Parser) isGzipped(data []byte) bool {
	if len(data) < 2 {
		return false
	}
	// Gzip signature: 0x1f 0x8b
	return data[0] == 0x1f && data[1] == 0x8b
}

// extractCategory извлекает категорию из URL
func (p *Parser) extractCategory(urlStr string) string {
	parts := strings.Split(strings.Trim(urlStr, "/"), "/")
	if len(parts) >= 4 {
		return parts[3] // Категория после даты
	}
	return "unknown"
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
