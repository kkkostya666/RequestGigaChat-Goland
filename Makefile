# Makefile для NormalizeGlobalService

.PHONY: help build run test clean docker-build docker-run docker-stop deps

# Переменные
APP_NAME=NormalizeGlobalService
DOCKER_IMAGE=normalize-global-service
DOCKER_TAG=latest

# Помощь
help: ## Показать справку
	@echo "Доступные команды:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

# Установка зависимостей
deps: ## Установить зависимости
	go mod download
	go mod tidy

# Сборка приложения
build: deps ## Собрать приложение
	go build -o bin/$(APP_NAME) .

# Запуск приложения
run: ## Запустить приложение локально
	go run .

# Тестирование
test: ## Запустить тесты
	go test -v ./...

# Очистка
clean: ## Очистить собранные файлы
	rm -rf bin/

# Docker команды
docker-build: ## Собрать Docker образ
	docker build -t $(DOCKER_IMAGE):$(DOCKER_TAG) .

docker-run: ## Запустить в Docker
	docker-compose up -d

docker-stop: ## Остановить Docker контейнеры
	docker-compose down

docker-logs: ## Показать логи Docker контейнеров
	docker-compose logs -f

# Разработка
dev: ## Запустить в режиме разработки
	LOG_LEVEL=debug go run .

# Проверка кода
lint: ## Проверить код линтером
	golangci-lint run

# Форматирование кода
fmt: ## Отформатировать код
	go fmt ./...

# Проверка безопасности
security: ## Проверить безопасность
	gosec ./...

# Полная проверка
check: fmt lint test ## Выполнить все проверки
