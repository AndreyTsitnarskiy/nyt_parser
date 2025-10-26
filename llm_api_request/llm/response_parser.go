package llm

import (
	"fmt"
	"llm_request/models"

	"regexp"
	"strings"
)

type ResponseParser struct{}

func NewResponseParser() *ResponseParser {
	return &ResponseParser{}
}

// ParseLLMResponse парсит ответ LLM и извлекает заголовок и содержание
func (p *ResponseParser) ParseLLMResponse(llmResponse string) (*models.ParsedLLMResponse, error) {
	if llmResponse == "" {
		return nil, fmt.Errorf("empty LLM response")
	}

	// Убираем лишние пробелы
	response := strings.TrimSpace(llmResponse)

	// Пытаемся извлечь заголовок (обычно первая строка или после первого двоеточия)
	title := p.extractTitle(response)
	content := p.extractContent(response, title)

	// Если не удалось извлечь отдельный заголовок, используем первые слова как заголовок
	if title == "" {
		title = p.generateTitleFromContent(content)
	}

	return &models.ParsedLLMResponse{
		Title:   title,
		Content: content,
	}, nil
}

func (p *ResponseParser) extractTitle(response string) string {
	// Паттерны для поиска заголовка
	patterns := []*regexp.Regexp{
		regexp.MustCompile(`^([^.:!?]+[.:!?])`),              // Первое предложение
		regexp.MustCompile(`"([^"]+)"`),                      // Текст в кавычках
		regexp.MustCompile(`^[A-Za-zА-Яа-я][^:\n]+:`),        // Текст до двоеточия
		regexp.MustCompile(`\n([A-ZА-Я][^\n]{10,50})[\n\.]`), // Отдельная строка как заголовок
	}

	for _, pattern := range patterns {
		if matches := pattern.FindStringSubmatch(response); matches != nil {
			title := strings.TrimSpace(matches[1])
			if len(title) > 10 && len(title) < 200 { // Разумная длина заголовка
				return title
			}
		}
	}

	return ""
}

func (p *ResponseParser) extractContent(response string, title string) string {
	content := response

	// Если нашли заголовок, убираем его из содержания
	if title != "" {
		// Пытаемся найти и удалить заголовок в разных форматах
		titlePatterns := []string{
			title + "\n",
			title + ":\n",
			title + "\n\n",
			title + ".\n",
		}

		for _, pattern := range titlePatterns {
			if strings.HasPrefix(content, pattern) {
				content = strings.TrimPrefix(content, pattern)
				break
			}
		}

		// Также проверяем случай, когда заголовок в кавычках
		if quotedTitle := `"` + title + `"`; strings.HasPrefix(content, quotedTitle) {
			content = strings.TrimPrefix(content, quotedTitle)
			content = strings.TrimSpace(content)
			// Убираем возможные разделители после кавычек
			if strings.HasPrefix(content, ":\n") {
				content = strings.TrimPrefix(content, ":\n")
			} else if strings.HasPrefix(content, "\n") {
				content = strings.TrimPrefix(content, "\n")
			}
		}
	}

	// Очищаем содержание от лишних пробелов
	content = strings.TrimSpace(content)

	// Если содержание слишком короткое, используем оригинальный ответ
	if len(content) < 100 {
		return response
	}

	return content
}

func (p *ResponseParser) generateTitleFromContent(content string) string {
	// Берем первые 3-5 слов как заголовок
	words := strings.Fields(content)
	if len(words) > 8 {
		words = words[:8]
	}
	title := strings.Join(words, " ")

	// Добавляем многоточие если обрезали
	if len(words) >= 8 {
		title += "..."
	}

	return title
}

// ValidateParsedResponse проверяет валидность распарсенного ответа
func (p *ResponseParser) ValidateParsedResponse(parsed *models.ParsedLLMResponse) error {
	if parsed.Title == "" {
		return fmt.Errorf("title is empty")
	}
	if parsed.Content == "" {
		return fmt.Errorf("content is empty")
	}
	if len(parsed.Title) > 250 {
		return fmt.Errorf("title too long: %d characters", len(parsed.Title))
	}
	if len(parsed.Content) < 100 {
		return fmt.Errorf("content too short: %d characters", len(parsed.Content))
	}

	return nil
}
