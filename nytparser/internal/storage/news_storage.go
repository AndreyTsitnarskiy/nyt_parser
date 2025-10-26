package storage

import (
	"log"
	"nytparser/internal/database"
	"nytparser/internal/images"
	"nytparser/internal/scraper"
	"nytparser/internal/sitemap"
	"nytparser/pkg/models"
)

type Storage struct {
	db           *database.DB
	sitemap      *sitemap.Parser
	scraper      *scraper.HTTPScraper
	imageManager *images.ImageManager
	config       struct {
		minDelay int
		maxDelay int
	}
}

func New(db *database.DB, sitemap *sitemap.Parser, scraper *scraper.HTTPScraper, imageManager *images.ImageManager, minDelay, maxDelay int) *Storage {
	return &Storage{
		db:           db,
		sitemap:      sitemap,
		scraper:      scraper,
		imageManager: imageManager,
		config: struct {
			minDelay int
			maxDelay int
		}{minDelay, maxDelay},
	}
}

func (s *Storage) UpdateNewsFromSitemap(sitemapURL string) error {
	log.Println("Updating news from sitemap...")

	items, err := s.sitemap.ParseSitemap(sitemapURL)
	if err != nil {
		return err
	}

	// ФИЛЬТРУЕМ новости перед скачиванием изображений
	var filteredItems []models.NewsMetadata
	for _, item := range items {
		if item.ShouldParse { // Используем уже установленный флаг ShouldParse
			filteredItems = append(filteredItems, item)
		}
	}

	log.Printf("After filtering: %d items to process (from %d total)", len(filteredItems), len(items))

	// Скачиваем изображения ТОЛЬКО для отфильтрованных новостей
	downloadedCount := 0
	for i := range filteredItems {
		if filteredItems[i].ImageURL != "" {
			imagePath, err := s.imageManager.DownloadImage(filteredItems[i].ImageURL, filteredItems[i].PublicationDate)
			if err != nil {
				log.Printf("Failed to download image for %s: %v", filteredItems[i].Title, err)
				// Продолжаем без изображения
				continue
			}

			// Сохраняем относительный путь
			filteredItems[i].ImagePath = s.imageManager.GetRelativePath(imagePath)
			downloadedCount++
			log.Printf("Downloaded image for '%s': %s", filteredItems[i].Title, filteredItems[i].ImagePath)
		}
	}

	log.Printf("Successfully downloaded %d images for %d filtered news items", downloadedCount, len(filteredItems))

	err = s.db.SaveNewsMetadata(filteredItems) // Сохраняем только отфильтрованные
	if err != nil {
		return err
	}

	log.Printf("Successfully updated %d news items in database", len(filteredItems))
	return nil
}

func (s *Storage) ParseNewsContent(limit int) error {
	log.Println("Starting to parse news content...")

	items, err := s.db.GetUnparsedNews(limit)
	if err != nil {
		return err
	}

	log.Printf("Found %d unparsed news items", len(items))

	for _, item := range items {
		log.Printf("Parsing content for: %s (Image: %s)", item.Title, item.ImagePath)

		content, err := s.scraper.ScrapeNewsContent(item.URL)
		if err != nil {
			log.Printf("Error parsing content for %s: %v", item.URL, err)
			continue
		}

		content.MetadataID = item.ID

		if err := s.db.SaveNewsContent(content); err != nil {
			log.Printf("Error saving content for %s: %v", item.URL, err)
			continue
		}

		if err := s.db.MarkAsParsed(item.ID); err != nil {
			log.Printf("Error marking as parsed for %s: %v", item.URL, err)
			continue
		}

		log.Printf("Successfully parsed and saved content for: %s", item.Title)
	}

	return nil
}
