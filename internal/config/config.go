package config

import (
	"os"
	"time"

	"github.com/joho/godotenv"
)

// Config содержит все конфигурационные параметры приложения
type Config struct {
	Server   ServerConfig
	GigaChat GigaChatConfig
	Logger   LoggerConfig
}

// ServerConfig конфигурация HTTP сервера
type ServerConfig struct {
	Host         string
	Port         string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration
}

// GigaChatConfig конфигурация для GigaChat API
type GigaChatConfig struct {
	BaseURL      string
	APIKey       string
	Timeout      time.Duration
	OAuthURL     string
	ClientID     string
	ClientSecret string
	Scope        string
}

// LoggerConfig конфигурация логгера
type LoggerConfig struct {
	Level  string
	Format string
}

// Load загружает конфигурацию из переменных окружения
func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil {
	}

	config := &Config{
		Server: ServerConfig{
			Host:         getEnv("SERVER_HOST", "0.0.0.0"),
			Port:         getEnv("SERVER_PORT", "8080"),
			ReadTimeout:  getDurationEnv("SERVER_READ_TIMEOUT", 30*time.Second),
			WriteTimeout: getDurationEnv("SERVER_WRITE_TIMEOUT", 30*time.Second),
			IdleTimeout:  getDurationEnv("SERVER_IDLE_TIMEOUT", 120*time.Second),
		},
		GigaChat: GigaChatConfig{
			BaseURL:      getEnv("GIGACHAT_BASE_URL", "https://gigachat.devices.sberbank.ru/api/v1"),
			APIKey:       getEnv("GIGACHAT_API_KEY", ""),
			Timeout:      getDurationEnv("GIGACHAT_TIMEOUT", 60*time.Second),
			OAuthURL:     getEnv("GIGACHAT_OAUTH_URL", "https://ngw.devices.sberbank.ru:9443/api/v2/oauth"),
			ClientID:     getEnv("GIGACHAT_CLIENT_ID", ""),
			ClientSecret: getEnv("GIGACHAT_CLIENT_SECRET", ""),
			Scope:        getEnv("GIGACHAT_SCOPE", "GIGACHAT_API_PERS"),
		},
		Logger: LoggerConfig{
			Level:  getEnv("LOG_LEVEL", "info"),
			Format: getEnv("LOG_FORMAT", "json"),
		},
	}

	return config, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getDurationEnv(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}
