package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"NormalizeGlobalService/internal/config"
	"NormalizeGlobalService/internal/services"
	httppkg "NormalizeGlobalService/pkg/http"
	"NormalizeGlobalService/pkg/logger"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("Failed to load config: %v\n", err)
		os.Exit(1)
	}

	logger.Init(cfg.Logger.Level, cfg.Logger.Format)
	log := logger.GetLogger()

	log.WithFields(logrus.Fields{
		"version":   "1.0.0",
		"level":     cfg.Logger.Level,
		"format":    cfg.Logger.Format,
		"client_id": cfg.GigaChat.ClientID,
		"scope":     cfg.GigaChat.Scope,
	}).Info("Starting NormalizeGlobalService")

	if cfg.GigaChat.ClientID == "" || cfg.GigaChat.ClientSecret == "" {
		log.Fatal("GIGACHAT_CLIENT_ID and GIGACHAT_CLIENT_SECRET environment variables are required")
	}

	gigaChatService := services.NewGigaChatService(&cfg.GigaChat)

	if cfg.Logger.Level == "debug" {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	router := httppkg.SetupRouter(gigaChatService)

	// Создаем HTTP сервер
	server := &http.Server{
		Addr:         cfg.Server.Host + ":" + cfg.Server.Port,
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}

	// Запускаем сервер в горутине
	go func() {
		log.WithFields(logrus.Fields{
			"host": cfg.Server.Host,
			"port": cfg.Server.Port,
		}).Info("Starting HTTP server")

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.WithError(err).Fatal("Failed to start HTTP server")
		}
	}()

	// Ждем сигнал для graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("Shutting down server...")

	// Graceful shutdown с таймаутом
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.WithError(err).Error("Server forced to shutdown")
		os.Exit(1)
	}

	log.Info("Server exited")
}
