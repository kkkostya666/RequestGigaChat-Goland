package services

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"

	"NormalizeGlobalService/internal/config"
	"NormalizeGlobalService/internal/models"
	"NormalizeGlobalService/pkg/logger"
)

// GigaChatService сервис для работы с GigaChat API
type GigaChatService struct {
	client       *http.Client
	baseURL      string
	apiKey       string
	oauthURL     string
	clientID     string
	clientSecret string
	scope        string
	accessToken  string
	tokenExpires int64
}

// NewGigaChatService создает новый экземпляр GigaChatService
func NewGigaChatService(cfg *config.GigaChatConfig) *GigaChatService {
	// Создаем транспорт с настройками SSL
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: true, // Отключаем проверку SSL для разработки
		},
	}

	return &GigaChatService{
		client: &http.Client{
			Timeout:   cfg.Timeout,
			Transport: transport,
		},
		baseURL:      cfg.BaseURL,
		apiKey:       cfg.APIKey,
		oauthURL:     cfg.OAuthURL,
		clientID:     cfg.ClientID,
		clientSecret: cfg.ClientSecret,
		scope:        cfg.Scope,
	}
}

func (s *GigaChatService) SendMessage(ctx context.Context, req *models.ChatRequest) (*models.ChatResponse, error) {
	log := logger.GetLogger()

	accessToken, err := s.getAccessToken(ctx)
	if err != nil {
		log.WithError(err).Error("Failed to get access token")
		return nil, fmt.Errorf("failed to get access token: %w", err)
	}

	gigaChatReq := map[string]interface{}{
		"model": getOrDefault(req.Model, "GigaChat"),
		"messages": []map[string]string{
			{
				"role":    "user",
				"content": req.Message,
			},
		},
	}

	if req.MaxTokens > 0 {
		gigaChatReq["max_tokens"] = req.MaxTokens
	}
	if req.Temperature > 0 {
		gigaChatReq["temperature"] = req.Temperature
	}
	if req.TopP > 0 {
		gigaChatReq["top_p"] = req.TopP
	}
	if req.Stream {
		gigaChatReq["stream"] = req.Stream
	}
	if req.RepetitionPenalty > 0 {
		gigaChatReq["repetition_penalty"] = req.RepetitionPenalty
	}
	if req.UpdateInterval > 0 {
		gigaChatReq["update_interval"] = req.UpdateInterval
	}

	jsonData, err := json.Marshal(gigaChatReq)
	if err != nil {
		log.WithError(err).Error("Failed to marshal request")
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", s.baseURL+"/chat/completions", bytes.NewBuffer(jsonData))
	if err != nil {
		log.WithError(err).Error("Failed to create HTTP request")
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+accessToken)
	httpReq.Header.Set("X-Client-ID", "normalize-global-service")
	httpReq.Header.Set("X-Request-ID", generateRequestID())
	httpReq.Header.Set("X-Session-ID", "default-session")

	log.WithFields(logrus.Fields{
		"url":         httpReq.URL.String(),
		"message":     req.Message,
		"auth_header": "Bearer " + s.apiKey[:min(20, len(s.apiKey))] + "...",
	}).Info("Sending request to GigaChat")

	resp, err := s.client.Do(httpReq)
	if err != nil {
		log.WithError(err).Error("Failed to send request to GigaChat")
		return nil, fmt.Errorf("failed to send request to GigaChat: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.WithError(err).Error("Failed to read response body")
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		log.WithFields(logrus.Fields{
			"status_code": resp.StatusCode,
			"body":        string(body),
		}).Error("GigaChat API returned error")
		return nil, fmt.Errorf("GigaChat API error: status %d, body: %s", resp.StatusCode, string(body))
	}

	var gigaChatResp struct {
		ID      string `json:"id"`
		Object  string `json:"object"`
		Created int64  `json:"created"`
		Model   string `json:"model"`
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Usage struct {
			PromptTokens     int `json:"prompt_tokens"`
			CompletionTokens int `json:"completion_tokens"`
			TotalTokens      int `json:"total_tokens"`
		} `json:"usage"`
	}

	if err := json.Unmarshal(body, &gigaChatResp); err != nil {
		log.WithError(err).Error("Failed to unmarshal GigaChat response")
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	if len(gigaChatResp.Choices) == 0 {
		return nil, fmt.Errorf("no choices in GigaChat response")
	}

	response := &models.ChatResponse{
		ID:      gigaChatResp.ID,
		Message: gigaChatResp.Choices[0].Message.Content,
		Model:   gigaChatResp.Model,
		Usage: models.Usage{
			PromptTokens:     gigaChatResp.Usage.PromptTokens,
			CompletionTokens: gigaChatResp.Usage.CompletionTokens,
			TotalTokens:      gigaChatResp.Usage.TotalTokens,
		},
		Created: time.Unix(gigaChatResp.Created, 0),
	}

	log.WithFields(logrus.Fields{
		"response_id": response.ID,
		"tokens_used": response.Usage.TotalTokens,
	}).Info("Successfully received response from GigaChat")

	return response, nil
}

func (s *GigaChatService) HealthCheck(ctx context.Context) error {
	log := logger.GetLogger()

	accessToken, err := s.getAccessToken(ctx)
	if err != nil {
		log.WithError(err).Error("Failed to get access token for health check")
		return fmt.Errorf("failed to get access token: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "GET", s.baseURL+"/models", nil)
	if err != nil {
		return fmt.Errorf("failed to create health check request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := s.client.Do(req)
	if err != nil {
		log.WithError(err).Error("GigaChat health check failed")
		return fmt.Errorf("GigaChat health check failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GigaChat health check failed: status %d", resp.StatusCode)
	}

	log.Info("GigaChat health check passed")
	return nil
}

// Вспомогательные функции
func getOrDefault(value, defaultValue string) string {
	if value == "" {
		return defaultValue
	}
	return value
}

func getOrDefaultInt(value, defaultValue int) int {
	if value == 0 {
		return defaultValue
	}
	return value
}

func getOrDefaultFloat(value, defaultValue float64) float64 {
	if value == 0 {
		return defaultValue
	}
	return value
}

func generateRequestID() string {
	bytes := make([]byte, 16)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func (s *GigaChatService) getAccessToken(ctx context.Context) (string, error) {
	log := logger.GetLogger()

	// Проверяем, есть ли действующий токен
	if s.accessToken != "" && time.Now().Unix() < s.tokenExpires-60 { // 60 секунд запас
		return s.accessToken, nil
	}

	log.Info("Getting new access token from OAuth API")

	data := url.Values{}
	data.Set("scope", s.scope)

	// Создаем HTTP запрос
	req, err := http.NewRequestWithContext(ctx, "POST", s.oauthURL, bytes.NewBufferString(data.Encode()))
	if err != nil {
		return "", fmt.Errorf("failed to create OAuth request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("RqUID", uuid.New().String())

	// Создаем Basic Auth заголовок
	auth := base64.StdEncoding.EncodeToString([]byte(s.clientID + ":" + s.clientSecret))
	req.Header.Set("Authorization", "Basic "+auth)

	// Отправляем запрос
	resp, err := s.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send OAuth request: %w", err)
	}
	defer resp.Body.Close()

	// Читаем ответ
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read OAuth response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		log.WithFields(logrus.Fields{
			"status_code": resp.StatusCode,
			"body":        string(body),
		}).Error("OAuth API returned error")
		return "", fmt.Errorf("OAuth API error: status %d, body: %s", resp.StatusCode, string(body))
	}

	var oauthResp models.OAuthResponse
	if err := json.Unmarshal(body, &oauthResp); err != nil {
		return "", fmt.Errorf("failed to unmarshal OAuth response: %w", err)
	}

	s.accessToken = oauthResp.AccessToken
	s.tokenExpires = oauthResp.ExpiresAt

	log.WithFields(logrus.Fields{
		"expires_at":   oauthResp.ExpiresAt,
		"token_length": len(oauthResp.AccessToken),
	}).Info("Successfully obtained access token")

	return s.accessToken, nil
}
