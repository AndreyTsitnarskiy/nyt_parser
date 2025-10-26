package utils

import (
	"log"
	"math/rand"
	"net/url"
	"strings"
	"time"
)

// Список разрешенных категорий (префиксов после даты)
var allowedCategories = []string{
	"world",
	"us",
	//"opinion",
	"nyregion",
	//"climate",
	"business",
	"politics",
	//"technology",
	//"science",
	//"health",
}

func RandomDelay(min, max int) time.Duration {
	rand.Seed(time.Now().UnixNano())
	delay := rand.Intn(max-min+1) + min
	return time.Duration(delay) * time.Second
}

func RandomInterval(min, max int) time.Duration {
	rand.Seed(time.Now().UnixNano())
	interval := rand.Intn(max-min+1) + min
	return time.Duration(interval) * time.Hour
}

// ShouldParseURL проверяет, нужно ли парсить этот URL
func ShouldParseURL(urlStr string) bool {
	u, err := url.Parse(urlStr)
	if err != nil {
		log.Printf("Failed to parse URL %s: %v", urlStr, err)
		return false
	}

	path := u.Path

	// Разбираем путь: /2025/10/15/category/title/
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) < 4 {
		log.Printf("URL %s excluded - insufficient path parts: %d", urlStr, len(parts))
		return false
	}

	// Проверяем формат даты (год/месяц/день)
	year, month, day := parts[0], parts[1], parts[2]
	if !isValidDate(year, month, day) {
		log.Printf("URL %s excluded - invalid date: %s/%s/%s", urlStr, year, month, day)
		return false
	}

	// Категория - четвертая часть пути
	category := parts[3]

	// Проверяем, что категория в списке разрешенных
	for _, allowed := range allowedCategories {
		if category == allowed {
			log.Printf("URL %s INCLUDED - category: %s", urlStr, category)
			return true
		}
	}

	log.Printf("URL %s excluded - category not allowed: %s", urlStr, category)
	return false
}

// isValidDate проверяет корректность даты в URL
func isValidDate(year, month, day string) bool {
	if len(year) != 4 || len(month) != 2 || len(day) != 2 {
		return false
	}

	if !isNumeric(year) || !isNumeric(month) || !isNumeric(day) {
		return false
	}

	// Дополнительные проверки даты (опционально)
	yearNum := toInt(year)
	monthNum := toInt(month)
	dayNum := toInt(day)

	if yearNum < 2020 || yearNum > 2030 {
		return false
	}
	if monthNum < 1 || monthNum > 12 {
		return false
	}
	if dayNum < 1 || dayNum > 31 {
		return false
	}

	return true
}

func isNumeric(s string) bool {
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

func toInt(s string) int {
	result := 0
	for _, c := range s {
		result = result*10 + int(c-'0')
	}
	return result
}

// IsImageURL проверяет, является ли URL ссылкой на изображение
func IsImageURL(urlStr string) bool {
	imageExtensions := []string{".jpg", ".jpeg", ".png", ".gif", ".webp", ".avif"}
	for _, ext := range imageExtensions {
		if strings.HasSuffix(strings.ToLower(urlStr), ext) {
			return true
		}
	}
	return false
}

// ExtractImageURLs извлекает все URL изображений из текста
func ExtractImageURLs(text string) []string {
	var imageURLs []string
	words := strings.Fields(text)

	for _, word := range words {
		if IsImageURL(word) && strings.HasPrefix(word, "http") {
			imageURLs = append(imageURLs, word)
		}
	}

	return imageURLs
}
