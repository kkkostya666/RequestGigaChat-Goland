# 📚 API Документация NormalizeGlobalService

## 🚀 Обзор

NormalizeGlobalService - это микросервис на Go для интеграции с GigaChat API. Сервис принимает упрощенные запросы и преобразует их в формат, совместимый с официальным GigaChat API.

## 🌐 Базовый URL

```
http://localhost:8083
```

## 📡 Endpoints

### 1. Информация о сервисе

**GET** `/`

Возвращает информацию о сервисе.

**Ответ:**
```json
{
  "message": "NormalizeGlobalService is running",
  "version": "1.0.0"
}
```

### 2. Health Check

**GET** `/api/v1/health`

Проверяет состояние сервиса и доступность GigaChat API.

**Ответ:**
```json
{
  "status": "healthy",
  "timestamp": "2024-01-01T12:00:00Z",
  "version": "1.0.0"
}
```

### 3. Chat Completions

**POST** `/api/v1/chat`

Отправляет сообщение в GigaChat и возвращает ответ модели.

#### Запрос

**Content-Type:** `application/json`

**Тело запроса:**
```json
{
  "message": "Привет! Как дела?",
  "model": "GigaChat",
  "max_tokens": 1000,
  "temperature": 0.7,
  "top_p": 0.9,
  "stream": false,
  "repetition_penalty": 1.0,
  "update_interval": 0
}
```

#### Параметры

| Параметр | Тип | Обязательный | Описание |
|----------|-----|--------------|----------|
| `message` | string | ✅ | Текст сообщения пользователя |
| `model` | string | ❌ | Модель GigaChat (по умолчанию: "GigaChat") |
| `max_tokens` | integer | ❌ | Максимальное количество токенов в ответе |
| `temperature` | float | ❌ | Температура выборки (0.0-2.0) |
| `top_p` | float | ❌ | Вероятностная масса токенов (0.0-1.0) |
| `stream` | boolean | ❌ | Потоковая передача ответа |
| `repetition_penalty` | float | ❌ | Штраф за повторения (>=1.0) |
| `update_interval` | integer | ❌ | Интервал обновления для потокового режима |

#### Доступные модели

- `GigaChat` - базовая модель
- `GigaChat-Pro` - продвинутая модель
- `GigaChat-Pro-preview` - модель в раннем доступе

#### Ответ

**Успешный ответ:**
```json
{
  "id": "chatcmpl-123",
  "message": "Привет! У меня все хорошо, спасибо!",
  "model": "GigaChat",
  "usage": {
    "prompt_tokens": 10,
    "completion_tokens": 15,
    "total_tokens": 25
  },
  "created": "2024-01-01T12:00:00Z"
}
```

**Ошибка:**
```json
{
  "error": "Failed to process request",
  "message": "Описание ошибки"
}
```

## 🔧 Примеры использования

### Простой запрос

```bash
curl -X POST http://localhost:8083/api/v1/chat \
  -H "Content-Type: application/json" \
  -d '{"message": "Привет!"}'
```

### Расширенный запрос

```bash
curl -X POST http://localhost:8083/api/v1/chat \
  -H "Content-Type: application/json" \
  -d '{
    "message": "Расскажи анекдот",
    "model": "GigaChat-Pro",
    "max_tokens": 500,
    "temperature": 0.9,
    "top_p": 0.8,
    "repetition_penalty": 1.1
  }'
```

### Запрос с потоковой передачей

```bash
curl -X POST http://localhost:8083/api/v1/chat \
  -H "Content-Type: application/json" \
  -d '{
    "message": "Напиши стихотворение",
    "stream": true,
    "update_interval": 1
  }'
```

## 🔐 Авторизация

Сервис использует Authorization Key от GigaChat API, который настраивается через переменные окружения:

```bash
GIGACHAT_API_KEY=your_authorization_key_here
```

## 📊 Логирование

Все запросы логируются в структурированном JSON формате:

```json
{
  "level": "info",
  "msg": "Sending request to GigaChat",
  "url": "https://gigachat.devices.sberbank.ru/api/v1/chat/completions",
  "message": "Привет!",
  "time": "2024-01-01T12:00:00Z"
}
```

## 🚨 Коды ошибок

| Код | Описание |
|-----|----------|
| 200 | Успешный запрос |
| 400 | Неверный формат запроса |
| 401 | Ошибка авторизации GigaChat |
| 422 | Превышен контекст модели |
| 429 | Превышен лимит запросов |
| 500 | Внутренняя ошибка сервера |
| 503 | GigaChat API недоступен |

## 🔄 Потоковая передача

При установке `"stream": true` ответы передаются по протоколу SSE (Server-Sent Events):

```
data: {"id": "chatcmpl-123", "message": "Привет", "done": false}
data: {"id": "chatcmpl-123", "message": "! Как", "done": false}
data: {"id": "chatcmpl-123", "message": " дела?", "done": true}
data: [DONE]
```

## 📈 Мониторинг

### Health Check

```bash
curl http://localhost:8083/api/v1/health
```

### Логи Docker

```bash
docker-compose logs -f normalize-global-service
```

## 🐳 Docker

### Запуск

```bash
docker-compose up -d
```

### Остановка

```bash
docker-compose down
```

### Перезапуск

```bash
docker-compose restart
```

## 🔗 Связанные ресурсы

- [GigaChat API Документация](https://developers.sber.ru/docs/ru/gigachat/api/overview)
- [Портал разработчика Sber](https://developers.sber.ru/portal/products/gigachat-api)
- [Модели GigaChat](https://developers.sber.ru/docs/ru/gigachat/api/models)

