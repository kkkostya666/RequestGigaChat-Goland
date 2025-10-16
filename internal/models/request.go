package models

import "time"

// ChatRequest представляет запрос к GigaChat
type ChatRequest struct {
	Message           string  `json:"message" binding:"required"`
	Model             string  `json:"model,omitempty"`
	MaxTokens         int     `json:"max_tokens,omitempty"`
	Temperature       float64 `json:"temperature,omitempty"`
	TopP              float64 `json:"top_p,omitempty"`
	Stream            bool    `json:"stream,omitempty"`
	RepetitionPenalty float64 `json:"repetition_penalty,omitempty"`
	UpdateInterval    int     `json:"update_interval,omitempty"`
}

// ChatResponse представляет ответ от GigaChat
type ChatResponse struct {
	ID      string    `json:"id"`
	Message string    `json:"message"`
	Model   string    `json:"model"`
	Usage   Usage     `json:"usage"`
	Created time.Time `json:"created"`
}

// Usage содержит информацию об использовании токенов
type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// ErrorResponse представляет ошибку API
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
	Code    int    `json:"code,omitempty"`
}

// HealthResponse представляет ответ для health check
type HealthResponse struct {
	Status    string    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
	Version   string    `json:"version"`
}

// OAuthResponse представляет ответ от OAuth API
type OAuthResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresAt   int64  `json:"expires_at"`
}
