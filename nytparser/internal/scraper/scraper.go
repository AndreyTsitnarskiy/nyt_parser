package scraper

import (
	"compress/gzip"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"nytparser/pkg/models"
	"nytparser/pkg/utils"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

type HTTPScraper struct {
	minDelay int
	maxDelay int
	client   *http.Client
}

func NewHTTPScraper(minDelay, maxDelay int) *HTTPScraper {
	return &HTTPScraper{
		minDelay: minDelay,
		maxDelay: maxDelay,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (s *HTTPScraper) ScrapeNewsContent(url string) (*models.NewsContent, error) {
	// Случайная задержка
	delay := utils.RandomDelay(s.minDelay, s.maxDelay)
	time.Sleep(delay)

	log.Printf("Scraping with HTTP client: %s", url)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	// Устанавливаем заголовки браузера
	req.Header.Set("User-Agent", s.getRandomUserAgent())
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,*/*;q=0.8")
	req.Header.Set("Accept-Language", "en-US,en;q=0.5")
	req.Header.Set("Accept-Encoding", "gzip, deflate, br") // Поддерживаем gzip
	req.Header.Set("Connection", "keep-alive")
	req.Header.Set("Upgrade-Insecure-Requests", "1")
	req.Header.Set("Sec-Fetch-Dest", "document")
	req.Header.Set("Sec-Fetch-Mode", "navigate")
	req.Header.Set("Sec-Fetch-Site", "none")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	log.Printf("HTTP response status: %s", resp.Status)

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, resp.Status)
	}

	// Обрабатываем сжатый контент
	var reader io.ReadCloser
	switch resp.Header.Get("Content-Encoding") {
	case "gzip":
		reader, err = gzip.NewReader(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("gzip decompression error: %v", err)
		}
		defer reader.Close()
	default:
		reader = resp.Body
	}

	// Читаем тело ответа
	body, err := io.ReadAll(reader)
	if err != nil {
		return nil, err
	}

	log.Printf("Received %d bytes (decompressed: %d bytes)", len(body), len(body))

	// Проверяем, что это валидный HTML
	bodyStr := string(body)
	if !strings.Contains(bodyStr, "<html") && !strings.Contains(bodyStr, "<!DOCTYPE") {
		log.Printf("WARNING: Response doesn't appear to be HTML")
		log.Printf("First 500 chars: %.500s", bodyStr)
	}

	// Парсим HTML с помощью goquery
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(bodyStr))
	if err != nil {
		return nil, fmt.Errorf("goquery parse error: %v", err)
	}

	s.debugPageStructure(doc, url)

	var content models.NewsContent
	var authors []string
	var fullText []string

	// Парсим заголовок
	content.Title = s.extractTitle(doc)

	// Парсим авторов
	s.extractAuthors(doc, &authors)

	// Парсим основной текст статьи
	s.extractArticleText(doc, &fullText)

	// Парсим summary
	s.extractSummary(doc, &content, fullText)

	// Обрабатываем результаты
	content.FullText = strings.Join(fullText, "\n\n")
	content.WordCount = len(strings.Fields(content.FullText))
	content.Authors = authors

	if content.Summary == "" && len(fullText) > 0 {
		// Берем первый значимый абзац как summary
		for _, text := range fullText {
			if len(text) > 50 {
				content.Summary = text
				break
			}
		}
	}

	content.ParsingDate = time.Now()

	log.Printf("Successfully scraped content: %d words, %d authors, title: %s",
		content.WordCount, len(authors), content.Title)

	return &content, nil
}

// extractTitle извлекает заголовок статьи
func (s *HTTPScraper) extractTitle(doc *goquery.Document) string {
	// Основные селекторы для заголовка NYTimes
	selectors := []string{
		"h1[data-testid='headline']",
		"h1.css-1j7sd6a", // Новый селектор для NYTimes
		"h1.e1h9rw200",
		"h1.css-1sv3pxe", // Еще один возможный селектор
		"h1",
	}

	for _, selector := range selectors {
		title := doc.Find(selector).First().Text()
		if title != "" {
			title = strings.TrimSpace(title)
			log.Printf("Found title with selector '%s': %s", selector, title)
			return title
		}
	}
	return ""
}

// extractAuthors извлекает авторов
func (s *HTTPScraper) extractAuthors(doc *goquery.Document, authors *[]string) {
	// Селекторы для авторов NYTimes
	selectors := []string{
		"span[data-testid='byline']",
		"p[data-testid='byline']",
		"div[data-testid='byline-container']",
		"span.css-1baulvz", // Селектор для авторов
		"a.css-1n7hynb",    // Селектор для ссылок авторов
	}

	for _, selector := range selectors {
		doc.Find(selector).Each(func(i int, sel *goquery.Selection) {
			text := strings.TrimSpace(sel.Text())
			if text != "" && !s.sliceContains(*authors, text) {
				// Фильтруем не-авторов
				if !strings.Contains(strings.ToLower(text), "more in") &&
					!strings.Contains(strings.ToLower(text), "follow") &&
					!strings.Contains(strings.ToLower(text), "subscribe") &&
					len(text) > 3 {

					*authors = append(*authors, text)
					log.Printf("Found author: %s", text)
				}
			}
		})
	}
}

// extractArticleText извлекает основной текст статьи
func (s *HTTPScraper) extractArticleText(doc *goquery.Document, fullText *[]string) {
	// Основные селекторы для текста статьи NYTimes
	selectors := []string{
		"section[data-testid='article-body'] p",
		"div[data-testid='article-body'] p",
		"article section p",
		"div.css-53u6y8 p",
		"div[class*='StoryBodyCompanionColumn'] p",
		"p.css-at9mc1.evys1bk0", // Селектор для параграфов
		"div#story p",
		"article p",
	}

	log.Printf("Trying to extract text with %d selectors", len(selectors))

	textsFound := 0
	for _, selector := range selectors {
		doc.Find(selector).Each(func(i int, sel *goquery.Selection) {
			text := strings.TrimSpace(sel.Text())
			if s.shouldIncludeParagraph(text) {
				*fullText = append(*fullText, text)
				textsFound++

				// Логируем первые несколько найденных текстов
				if textsFound <= 3 {
					log.Printf("Found text with selector '%s': %.100s", selector, text)
				}
			}
		})

		// Если нашли достаточно текста, останавливаемся
		if len(*fullText) > 5 {
			log.Printf("Found sufficient text with selector: %s", selector)
			break
		}
	}

	// Если не нашли достаточно текста, пробуем все параграфы в статье
	if len(*fullText) < 3 {
		log.Println("Trying fallback: all paragraphs")
		doc.Find("p").Each(func(i int, sel *goquery.Selection) {
			text := strings.TrimSpace(sel.Text())
			if s.shouldIncludeParagraph(text) && len(text) > 50 {
				*fullText = append(*fullText, text)
			}
		})
	}

	// Если все еще нет текста, логируем структуру для отладки
	if len(*fullText) == 0 {
		log.Println("No text found with standard selectors, checking article structure...")
		doc.Find("div, section, article").Each(func(i int, sel *goquery.Selection) {
			class, _ := sel.Attr("class")
			id, _ := sel.Attr("id")
			testid, _ := sel.Attr("data-testid")

			if strings.Contains(class, "body") || strings.Contains(class, "content") ||
				strings.Contains(testid, "body") || strings.Contains(id, "story") {

				paragraphs := sel.Find("p")
				if paragraphs.Length() > 0 {
					log.Printf("Found container with %d paragraphs: class='%s', id='%s', data-testid='%s'",
						paragraphs.Length(), class, id, testid)
				}
			}
		})
	}

	log.Printf("Total paragraphs found: %d", len(*fullText))
}

// extractSummary извлекает summary статьи
func (s *HTTPScraper) extractSummary(doc *goquery.Document, content *models.NewsContent, fullText []string) {
	// Пробуем найти summary в мета-тегах
	doc.Find("meta[name='description'], meta[property='og:description']").Each(func(i int, sel *goquery.Selection) {
		if desc, exists := sel.Attr("content"); exists && content.Summary == "" {
			content.Summary = strings.TrimSpace(desc)
			log.Printf("Found summary from meta tags: %.100s", content.Summary)
		}
	})

	// Пробуем найти summary в статье
	if content.Summary == "" {
		doc.Find("p[data-testid*='summary'], #article-summary, .article-summary, p.css-1sgc39q").Each(func(i int, sel *goquery.Selection) {
			if content.Summary == "" {
				content.Summary = strings.TrimSpace(sel.Text())
				log.Printf("Found summary from article: %.100s", content.Summary)
			}
		})
	}
}

// shouldIncludeParagraph проверяет, стоит ли включать абзац в текст
func (s *HTTPScraper) shouldIncludeParagraph(text string) bool {
	if text == "" {
		return false
	}

	// Исключаем короткие тексты (меню, кнопки и т.д.)
	if len(text) < 50 {
		return false
	}

	// Исключаем тексты, которые похожи на навигацию или рекламу
	excludedPatterns := []string{
		"subscribe", "newsletter", "follow us", "share", "comment",
		"advertisement", "sponsored", "sign up", "log in",
		"read more", "continue reading", "most popular", "editors' picks",
		"trending in the times", "more in", "see more on:",
		"follow @", "email address", "already have an account",
	}

	lowerText := strings.ToLower(text)
	for _, pattern := range excludedPatterns {
		if strings.Contains(lowerText, pattern) {
			return false
		}
	}

	return true
}

// sliceContains проверяет наличие строки в слайсе
func (s *HTTPScraper) sliceContains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// getRandomUserAgent возвращает случайный User-Agent
func (s *HTTPScraper) getRandomUserAgent() string {
	userAgents := []string{
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/119.0.0.0 Safari/537.36",
		"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:121.0) Gecko/20100101 Firefox/121.0",
		"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.1 Safari/605.1.15",
	}

	rand.Seed(time.Now().UnixNano())
	return userAgents[rand.Intn(len(userAgents))]
}

// debugPageStructure выводит структуру страницы для диагностики
func (s *HTTPScraper) debugPageStructure(doc *goquery.Document, url string) {
	log.Printf("=== DEBUG PAGE STRUCTURE: %s ===", url)

	// Проверяем title
	title := doc.Find("title").Text()
	if title != "" {
		log.Printf("Page title: %s", title)
	}

	// Проверяем различные возможные селекторы для текста
	testSelectors := []string{
		"section[data-testid='article-body']",
		"div[data-testid='article-body']",
		"div.css-53u6y8",
		"div[data-testid*='companionColumn']",
		"div.StoryBodyCompanionColumn",
		"article",
		"div#story",
		"p",
		"p.css-at9mc1",
		"body",
	}

	for _, selector := range testSelectors {
		elements := doc.Find(selector)
		count := elements.Length()
		log.Printf("Selector '%s' found %d elements", selector, count)

		if count > 0 {
			// Показываем первый элемент для этого селектора
			firstElement := elements.First()
			html, _ := firstElement.Html()
			if html != "" {
				log.Printf("  First element HTML (first 200 chars): %.200s", html)
			}
		}
	}

	log.Printf("=== END DEBUG ===")
}
