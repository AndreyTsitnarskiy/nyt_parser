package llm

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"llm_request/models"
	"log"
	"net/http"
	"time"
)

type GroqClient struct {
	APIKey         string
	HTTPClient     *http.Client
	BaseURL        string
	ResponseParser *ResponseParser
}

type GroqMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type GroqRequest struct {
	Messages    []GroqMessage `json:"messages"`
	Model       string        `json:"model"`
	Temperature float64       `json:"temperature"`
	MaxTokens   int           `json:"max_tokens"`
	TopP        float64       `json:"top_p"`
}

type GroqResponse struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Created int64  `json:"created"`
	Model   string `json:"model"`
	Choices []struct {
		Index   int `json:"index"`
		Message struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
}

// ProcessNewsArticle возвращает структурированный результат
func (g *GroqClient) ProcessNewsArticle(title, content string) (*models.ParsedLLMResponse, error) {
	systemPrompt := "Ты Хантер С. Томпсон. Анализируй английские новостные статьи и пиши гонзо-репортажи на русском. Сохраняй факты, добавляй цинизм, избегай повторов. Только реальные детали из статьи. В ответе сначала дай яркий заголовок, затем содержание, сделай ответ не более 2500 символов."

	userContent := fmt.Sprintf("Проанализируй эту статью и напиши репортаж в моем стиле:\n\nЗаголовок: %s\nТекст статьи:\n\n%s", title, content)

	request := GroqRequest{
		Messages: []GroqMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userContent},
		},
		Model:       "meta-llama/llama-4-maverick-17b-128e-instruct",
		Temperature: 0.7,
		MaxTokens:   1800,
		TopP:        0.9,
	}

	jsonData, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("error marshaling request: %v", err)
	}

	req, err := http.NewRequest("POST", g.BaseURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("error creating request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+g.APIKey)

	log.Printf("Sending request to Groq API for article: %s", title)

	resp, err := g.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error making request: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading response: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(body))
	}

	var groqResp GroqResponse
	if err := json.Unmarshal(body, &groqResp); err != nil {
		return nil, fmt.Errorf("error parsing response: %v", err)
	}

	if len(groqResp.Choices) == 0 {
		return nil, fmt.Errorf("no choices in response")
	}

	llmResponse := groqResp.Choices[0].Message.Content

	// Парсим ответ LLM
	parsedResponse, err := g.ResponseParser.ParseLLMResponse(llmResponse)
	if err != nil {
		log.Printf("Warning: error parsing LLM response: %v. Using raw response.", err)
		// Если парсинг не удался, используем сырой ответ как содержание
		parsedResponse = &models.ParsedLLMResponse{
			Title:   g.generateFallbackTitle(title),
			Content: llmResponse,
		}
	}

	// Валидируем распарсенный ответ
	if err := g.ResponseParser.ValidateParsedResponse(parsedResponse); err != nil {
		log.Printf("Warning: parsed response validation failed: %v", err)
	}

	return parsedResponse, nil
}

func (g *GroqClient) generateFallbackTitle(originalTitle string) string {
	// Генерируем заголовок на основе оригинального
	if len(originalTitle) > 50 {
		return originalTitle[:50] + "..."
	}
	return originalTitle
}

// Обновим конструктор
func NewGroqClient(apiKey string) *GroqClient {
	return &GroqClient{
		APIKey:         apiKey,
		BaseURL:        "https://api.groq.com/openai/v1/chat/completions",
		ResponseParser: NewResponseParser(),
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}
