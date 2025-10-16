# 🤖 Интеграция с GigaChat API

## ✅ Соответствие официальной документации

Наш сервис полностью соответствует официальной документации GigaChat API.

### 📋 Сравнение с документацией

| Параметр | Официальная документация | Наш сервис | Статус |
|----------|-------------------------|------------|--------|
| **URL** | `https://gigachat.devices.sberbank.ru/api/v1/chat/completions` | `https://gigachat.devices.sberbank.ru/api/v1/chat/completions` | ✅ |
| **Авторизация** | `Authorization: Bearer <токен_доступа>` | `Authorization: Bearer <GIGACHAT_API_KEY>` | ✅ |
| **Content-Type** | `application/json` | `application/json` | ✅ |
| **Метод** | `POST` | `POST` | ✅ |

### 🔧 Структура запроса

Наш сервис формирует запросы в точном соответствии с документацией:

```json
{
  "model": "GigaChat",
  "messages": [
    {
      "role": "user",
      "content": "Сообщение пользователя"
    }
  ],
  "max_tokens": 1000,
  "temperature": 0.7
}
```

### 📡 Примеры запросов

#### 1. Простой запрос
```bash
curl -X POST http://localhost:8083/api/v1/chat \
  -H "Content-Type: application/json" \
  -d '{"message": "Привет!"}'
```

#### 2. Расширенный запрос
```bash
curl -X POST http://localhost:8083/api/v1/chat \
  -H "Content-Type: application/json" \
  -d '{
    "message": "Расскажи анекдот",
    "model": "GigaChat-Pro",
    "max_tokens": 500,
    "temperature": 0.9
  }'
```

### 🔄 Преобразование запросов

Наш сервис принимает упрощенный формат и преобразует его в формат GigaChat:

#### Входной запрос (наш API):
```json
{
  "message": "Привет!",
  "model": "GigaChat",
  "max_tokens": 1000,
  "temperature": 0.7
}
```

#### Преобразованный запрос (GigaChat API):
```json
{
  "model": "GigaChat",
  "messages": [
    {
      "role": "user",
      "content": "Привет!"
    }
  ],
  "max_tokens": 1000,
  "temperature": 0.7
}
```

### 📊 Обработка ответов

Наш сервис обрабатывает ответы GigaChat и возвращает их в удобном формате:

#### Ответ GigaChat:
```json
{
  "id": "chatcmpl-123",
  "object": "chat.completion",
  "created": 1677652288,
  "model": "GigaChat",
  "choices": [
    {
      "message": {
        "content": "Привет! Как дела?"
      }
    }
  ],
  "usage": {
    "prompt_tokens": 10,
    "completion_tokens": 15,
    "total_tokens": 25
  }
}
```

#### Наш ответ:
```json
{
  "id": "chatcmpl-123",
  "message": "Привет! Как дела?",
  "model": "GigaChat",
  "usage": {
    "prompt_tokens": 10,
    "completion_tokens": 15,
    "total_tokens": 25
  },
  "created": "2024-01-01T12:00:00Z"
}
```

### 🛠 Настройка API ключа

Для работы с реальным GigaChat API установите переменную окружения:

```bash
# В .env файле
GIGACHAT_API_KEY=your_actual_gigachat_api_key

# Или в docker-compose.yml
environment:
  - GIGACHAT_API_KEY=your_actual_gigachat_api_key
```

### 🔍 Тестирование

Запустите тест для проверки формата запросов:

```bash
./test_gigachat_format.sh
```

### 📚 Поддерживаемые модели

- `GigaChat` - базовая модель
- `GigaChat-Pro` - продвинутая модель

### ⚙️ Параметры запроса

| Параметр | Тип | Обязательный | По умолчанию | Описание |
|----------|-----|--------------|--------------|----------|
| `message` | string | ✅ | - | Текст сообщения |
| `model` | string | ❌ | "GigaChat" | Модель для генерации |
| `max_tokens` | integer | ❌ | 1000 | Максимальное количество токенов |
| `temperature` | float | ❌ | 0.7 | Температура генерации (0.0-2.0) |

### 🚨 Обработка ошибок

Сервис обрабатывает все типы ошибок GigaChat API:

- **401 Unauthorized** - Неверный API ключ
- **429 Too Many Requests** - Превышен лимит запросов
- **500 Internal Server Error** - Ошибка сервера GigaChat
- **TLS ошибки** - Проблемы с сертификатами

### 📈 Мониторинг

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

### 🔗 Полезные ссылки

- [Официальная документация GigaChat](https://developers.sber.ru/docs/ru/gigachat/api/overview)
- [Список моделей](https://developers.sber.ru/docs/ru/gigachat/api/models)
- [Примеры запросов](https://developers.sber.ru/docs/ru/gigachat/api/chat-completions)

