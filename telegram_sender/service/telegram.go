package service

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"telegram_sender/config"
	"telegram_sender/models"
	"time"

	telebot "gopkg.in/telebot.v3"
)

type TelegramService struct {
	bot     *telebot.Bot
	channel telebot.Recipient
	config  *config.Config
}

func NewTelegramService(cfg *config.Config) (*TelegramService, error) {
	pref := telebot.Settings{
		Token:  cfg.TelegramKey,
		Poller: &telebot.LongPoller{Timeout: 10 * time.Second},
	}

	bot, err := telebot.NewBot(pref)
	if err != nil {
		return nil, fmt.Errorf("failed to create bot: %v", err)
	}

	log.Printf("Bot @%s started successfully", bot.Me.Username)

	// Преобразуем ChannelID в int64
	chatID, err := strconv.ParseInt(cfg.ChannelID, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid channel ID format: %s", cfg.ChannelID)
	}

	channel := &telebot.Chat{ID: chatID}
	log.Printf("Using channel ID: %d", chatID)

	return &TelegramService{
		bot:     bot,
		channel: channel,
		config:  cfg,
	}, nil
}

// extractFullTitleAndContent извлекает полный заголовок и очищает содержание
func extractFullTitleAndContent(russianContent string) (string, string) {
	// Пробуем разные форматы заголовка

	// Формат 1: **"заголовок"**\n\nтекст
	startMarker := "**\""
	endMarker := "\"**"
	startIdx := strings.Index(russianContent, startMarker)
	if startIdx != -1 {
		contentStart := startIdx + len(startMarker)
		endIdx := strings.Index(russianContent[contentStart:], endMarker)
		if endIdx != -1 {
			endIdx += contentStart
			fullTitle := russianContent[contentStart:endIdx]
			content := strings.TrimSpace(russianContent[endIdx+len(endMarker):])
			return fullTitle, content
		}
	}

	// Формат 2: "заголовок"\n\nтекст (только кавычки)
	startMarker = "\""
	endMarker = "\""
	startIdx = strings.Index(russianContent, startMarker)
	if startIdx != -1 {
		contentStart := startIdx + len(startMarker)
		endIdx := strings.Index(russianContent[contentStart:], endMarker)
		if endIdx != -1 {
			endIdx += contentStart
			fullTitle := russianContent[contentStart:endIdx]
			// Проверяем, что после кавычек идет перенос строки
			remaining := strings.TrimSpace(russianContent[endIdx+len(endMarker):])
			if strings.HasPrefix(remaining, "\n") || len(remaining) > 50 {
				// Это похоже на заголовок, извлекаем его
				content := remaining
				return fullTitle, content
			}
		}
	}

	// Формат 3: **заголовок**\n\nтекст (без кавычек)
	startMarker = "**"
	endMarker = "**"
	startIdx = strings.Index(russianContent, startMarker)
	if startIdx != -1 {
		contentStart := startIdx + len(startMarker)
		endIdx := strings.Index(russianContent[contentStart:], endMarker)
		if endIdx != -1 {
			endIdx += contentStart
			fullTitle := russianContent[contentStart:endIdx]
			// Проверяем, что это не слишком длинный текст (должен быть заголовок)
			if len(fullTitle) < 200 && (strings.Contains(russianContent[endIdx+len(endMarker):], "\n") ||
				strings.TrimSpace(russianContent[endIdx+len(endMarker):]) != "") {
				content := strings.TrimSpace(russianContent[endIdx+len(endMarker):])
				return fullTitle, content
			}
		}
	}

	// Если не нашли форматированный заголовок, возвращаем как есть
	return "", russianContent
}

func (ts *TelegramService) SendNewsWithImage(news models.LLMResult, imagePath string) error {
	// Извлекаем полный заголовок и очищаем содержание
	fullTitle, cleanContent := extractFullTitleAndContent(news.RussianContent)

	// Если не удалось извлечь полный заголовок, используем короткий из russian_title
	if fullTitle == "" {
		fullTitle = strings.TrimSuffix(news.RussianTitle, ":")
		cleanContent = news.RussianContent
	}

	// Формируем полный текст
	fullText := fmt.Sprintf("**%s**\n\n%s", fullTitle, cleanContent)

	log.Printf("  📏 Full text length: %d characters", len(fullText))

	// Формируем полный путь к изображению
	fullImagePath := filepath.Join(ts.config.ImageStoragePath, imagePath)

	log.Printf("  🔍 Checking image at: %s", fullImagePath)

	// Проверяем существование файла изображения
	if _, err := os.Stat(fullImagePath); os.IsNotExist(err) {
		log.Printf("  ❌ Image file not found: %s", fullImagePath)
		return fmt.Errorf("image not found")
	}

	log.Printf("  📸 Image found, sending with long caption...")

	// Создаем фото из файла
	photo := &telebot.Photo{
		File:    telebot.FromDisk(fullImagePath),
		Caption: fullText,
	}

	// Отправляем сообщение с фото и длинной подписью
	_, err := ts.bot.Send(ts.channel, photo, &telebot.SendOptions{
		ParseMode: telebot.ModeMarkdown,
	})

	if err != nil {
		log.Printf("  ⚠️ Failed with long caption: %v", err)
		log.Printf("  🔄 Trying alternative method...")
		return ts.sendWithAlternativeMethod(news, fullImagePath)
	}

	log.Printf("  ✅ Image with long caption sent successfully")
	return nil
}

// Альтернативный метод отправки для длинных текстов
func (ts *TelegramService) sendWithAlternativeMethod(news models.LLMResult, imagePath string) error {
	// Извлекаем полный заголовок и очищаем содержание
	fullTitle, cleanContent := extractFullTitleAndContent(news.RussianContent)

	if fullTitle == "" {
		fullTitle = strings.TrimSuffix(news.RussianTitle, ":")
		cleanContent = news.RussianContent
	}

	fullText := fmt.Sprintf("**%s**\n\n%s", fullTitle, cleanContent)

	// Пытаемся отправить как документ с подписью
	doc := &telebot.Document{
		File:     telebot.FromDisk(imagePath),
		Caption:  fullText,
		FileName: "image.jpg",
	}

	_, err := ts.bot.Send(ts.channel, doc, &telebot.SendOptions{
		ParseMode: telebot.ModeMarkdown,
	})

	if err != nil {
		log.Printf("  ⚠️ Failed with document method: %v")
		return ts.sendWithSplitMessages(news, imagePath)
	}

	log.Printf("  ✅ Sent as document with long caption")
	return nil
}

// Метод разделения на несколько сообщений
func (ts *TelegramService) sendWithSplitMessages(news models.LLMResult, imagePath string) error {
	// Извлекаем полный заголовок и очищаем содержание
	fullTitle, cleanContent := extractFullTitleAndContent(news.RussianContent)

	if fullTitle == "" {
		fullTitle = strings.TrimSuffix(news.RussianTitle, ":")
		cleanContent = news.RussianContent
	}

	// Сначала отправляем изображение с заголовком
	photo := &telebot.Photo{
		File:    telebot.FromDisk(imagePath),
		Caption: fmt.Sprintf("**%s**", fullTitle),
	}

	_, err := ts.bot.Send(ts.channel, photo, &telebot.SendOptions{
		ParseMode: telebot.ModeMarkdown,
	})

	if err != nil {
		return fmt.Errorf("failed to send image: %v", err)
	}

	log.Printf("  ✅ Image with title sent")

	// Затем отправляем текст статьи
	time.Sleep(500 * time.Millisecond)

	// Отправляем только содержание
	if len(cleanContent) > 4096 {
		return ts.sendLongText(cleanContent)
	}

	_, err = ts.bot.Send(ts.channel, cleanContent, &telebot.SendOptions{
		ParseMode: telebot.ModeMarkdown,
	})

	if err != nil {
		log.Printf("  ⚠️ Failed to send text part: %v", err)
		return err
	}

	log.Printf("  ✅ Article text sent")
	return nil
}

// Отправка длинного текста частями
func (ts *TelegramService) sendLongText(text string) error {
	maxLength := 4000
	start := 0

	for start < len(text) {
		end := start + maxLength
		if end > len(text) {
			end = len(text)
		}

		if end < len(text) {
			if lastDot := findLastSentenceBoundary(text[start:end]); lastDot != -1 {
				end = start + lastDot + 1
			}
			if lastNewline := findLastNewline(text[start:end]); lastNewline != -1 {
				end = start + lastNewline + 1
			}
		}

		part := text[start:end]
		_, err := ts.bot.Send(ts.channel, part, &telebot.SendOptions{
			ParseMode: telebot.ModeMarkdown,
		})

		if err != nil {
			return fmt.Errorf("failed to send text part: %v", err)
		}

		start = end
		time.Sleep(500 * time.Millisecond)
	}

	return nil
}

// Вспомогательные функции для поиска границ предложений
func findLastSentenceBoundary(text string) int {
	for i := len(text) - 1; i >= 0; i-- {
		if text[i] == '.' || text[i] == '!' || text[i] == '?' {
			return i
		}
	}
	return -1
}

func findLastNewline(text string) int {
	for i := len(text) - 1; i >= 0; i-- {
		if text[i] == '\n' {
			return i
		}
	}
	return -1
}

func (ts *TelegramService) SendTextOnly(news models.LLMResult) error {
	// Извлекаем полный заголовок и очищаем содержание
	fullTitle, cleanContent := extractFullTitleAndContent(news.RussianContent)

	if fullTitle == "" {
		fullTitle = strings.TrimSuffix(news.RussianTitle, ":")
		cleanContent = news.RussianContent
	}

	text := fmt.Sprintf("**%s**\n\n%s", fullTitle, cleanContent)

	if len(text) > 4096 {
		return ts.sendLongText(text)
	}

	_, err := ts.bot.Send(ts.channel, text, &telebot.SendOptions{
		ParseMode: telebot.ModeMarkdown,
	})
	return err
}

func (ts *TelegramService) Stop() {
	ts.bot.Stop()
}
