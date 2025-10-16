package services

import (
	"context"

	"NormalizeGlobalService/internal/models"
)

// GigaChatServiceInterface интерфейс для GigaChat сервиса
type GigaChatServiceInterface interface {
	SendMessage(ctx context.Context, req *models.ChatRequest) (*models.ChatResponse, error)
	HealthCheck(ctx context.Context) error
}
