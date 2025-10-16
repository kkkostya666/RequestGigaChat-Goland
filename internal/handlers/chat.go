package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"NormalizeGlobalService/internal/models"
	"NormalizeGlobalService/internal/services"
	"NormalizeGlobalService/pkg/logger"
)

// ChatHandler обработчик для chat endpoints
type ChatHandler struct {
	gigaChatService services.GigaChatServiceInterface
}

// NewChatHandler создает новый экземпляр ChatHandler
func NewChatHandler(gigaChatService services.GigaChatServiceInterface) *ChatHandler {
	return &ChatHandler{
		gigaChatService: gigaChatService,
	}
}

func (h *ChatHandler) SendMessage(c *gin.Context) {
	log := logger.GetLogger()

	var req models.ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.WithError(err).Error("Failed to bind request")
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Invalid request format",
			Message: err.Error(),
		})
		return
	}

	if req.Message == "" {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Message is required",
			Message: "The message field cannot be empty",
		})
		return
	}

	if req.Model == "" {
		req.Model = "GigaChat"
	}

	log.WithFields(logrus.Fields{
		"message":     req.Message,
		"model":       req.Model,
		"max_tokens":  req.MaxTokens,
		"temperature": req.Temperature,
	}).Info("Processing chat request")

	response, err := h.gigaChatService.SendMessage(c.Request.Context(), &req)
	if err != nil {
		log.WithError(err).Error("Failed to send message to GigaChat")
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "Failed to process request",
			Message: err.Error(),
		})
		return
	}

	log.WithFields(logrus.Fields{
		"response_id": response.ID,
		"tokens_used": response.Usage.TotalTokens,
	}).Info("Successfully processed chat request")

	c.JSON(http.StatusOK, response)
}

func (h *ChatHandler) HealthCheck(c *gin.Context) {
	log := logger.GetLogger()

	// Проверяем доступность GigaChat API
	if err := h.gigaChatService.HealthCheck(c.Request.Context()); err != nil {
		log.WithError(err).Error("Health check failed")
		c.JSON(http.StatusServiceUnavailable, models.HealthResponse{
			Status:    "unhealthy",
			Timestamp: time.Now(),
			Version:   "1.0.0",
		})
		return
	}

	c.JSON(http.StatusOK, models.HealthResponse{
		Status:    "healthy",
		Timestamp: time.Now(),
		Version:   "1.0.0",
	})
}
