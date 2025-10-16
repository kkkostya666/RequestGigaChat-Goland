# 🚀 Быстрый старт

## 1. Настройка окружения

```bash
# Скопируйте файл с переменными окружения
cp env.example .env

# Отредактируйте .env файл, добавив ваш API ключ GigaChat
# GIGACHAT_API_KEY=your_actual_api_key_here
```

## 2. Запуск локально

```bash
# Установите зависимости
go mod download

# Запустите сервис
go run .

# Или используйте Makefile
make run
```

## 3. Запуск в Docker

```bash
# Соберите и запустите
docker-compose up -d

# Проверьте логи
docker-compose logs -f
```

## 4. Тестирование API

```bash
# Health check
curl http://localhost:8083/api/v1/health

# Отправка сообщения в GigaChat
curl -X POST http://localhost:8083/api/v1/chat \
  -H "Content-Type: application/json" \
  -d '{"message": "Привет!"}'
```

## 5. Полезные команды

```bash
make help          # Показать все команды
make test          # Запустить тесты
make docker-build  # Собрать Docker образ
make clean         # Очистить собранные файлы
```

## 📝 Важные замечания

- Убедитесь, что у вас есть валидный API ключ GigaChat
- Сервис будет доступен на `http://localhost:8083`
- Логи выводятся в JSON формате для удобства мониторинга
- Для остановки сервиса используйте `Ctrl+C` (graceful shutdown)
