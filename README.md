# NormalizeGlobalService

Микросервис на Go для интеграции с GigaChat API. Сервис принимает HTTP запросы и перенаправляет их в GigaChat, возвращая ответы клиентам.

## 🚀 Особенности

- **Высокая производительность**: Написан на Go с использованием Gin framework
- **Контейнеризация**: Готов к развертыванию в Docker
- **Логирование**: Структурированное логирование с помощью Logrus
- **Graceful shutdown**: Корректное завершение работы сервера
- **Health checks**: Мониторинг состояния сервиса
- **CORS поддержка**: Готов для веб-приложений
- **Конфигурация**: Гибкая настройка через переменные окружения

## 📁 Структура проекта

```
NormalizeGlobalService/
├── cmd/
│   └── server/           # Точка входа сервера
├── internal/
│   ├── config/           # Конфигурация приложения
│   ├── handlers/         # HTTP обработчики
│   ├── middleware/       # HTTP middleware
│   ├── models/           # Модели данных
│   └── services/         # Бизнес-логика
├── pkg/
│   ├── http/             # HTTP роутер
│   └── logger/           # Логгер
├── docker/               # Docker конфигурации
├── Dockerfile            # Docker образ
├── docker-compose.yml    # Docker Compose
├── Makefile              # Команды для разработки
└── README.md
```

## 🛠 Установка и запуск

### Предварительные требования

- Go 1.23+
- Docker и Docker Compose (для контейнеризации)
- API ключ GigaChat

### Локальная разработка

1. **Клонируйте репозиторий:**
   ```bash
   git clone <repository-url>
   cd NormalizeGlobalService
   ```

2. **Установите зависимости:**
   ```bash
   make deps
   # или
   go mod download
   ```

3. **Настройте переменные окружения:**
   ```bash
   cp env.example .env
   # Отредактируйте .env файл, добавив ваш GIGACHAT_API_KEY
   ```

4. **Запустите сервис:**
   ```bash
   make run
   # или
   go run .
   ```

### Запуск в Docker

1. **Соберите и запустите:**
   ```bash
   make docker-run
   # или
   docker-compose up -d
   ```

2. **Проверьте статус:**
   ```bash
   make docker-logs
   # или
   docker-compose logs -f
   ```

## 🔧 Конфигурация

### Переменные окружения

| Переменная | Описание | По умолчанию |
|------------|----------|--------------|
| `SERVER_HOST` | Хост сервера | `0.0.0.0` |
| `SERVER_PORT` | Порт сервера | `8080` |
| `GIGACHAT_API_KEY` | API ключ GigaChat | **Обязательно** |
| `GIGACHAT_BASE_URL` | Базовый URL GigaChat API | `https://gigachat.devices.sberbank.ru/api/v1` |
| `LOG_LEVEL` | Уровень логирования | `info` |
| `LOG_FORMAT` | Формат логов | `json` |

### Пример .env файла

```env
SERVER_HOST=0.0.0.0
SERVER_PORT=8080
GIGACHAT_API_KEY=your_gigachat_api_key_here
GIGACHAT_BASE_URL=https://gigachat.devices.sberbank.ru/api/v1
LOG_LEVEL=info
LOG_FORMAT=json
```

## 📡 API Endpoints

### POST /api/v1/chat

Отправляет сообщение в GigaChat.

**Запрос:**
```json
{
  "message": "Привет, как дела?",
  "model": "GigaChat",
  "max_tokens": 1000,
  "temperature": 0.7
}
```

**Ответ:**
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

### GET /api/v1/health

Проверяет состояние сервиса.

**Ответ:**
```json
{
  "status": "healthy",
  "timestamp": "2024-01-01T12:00:00Z",
  "version": "1.0.0"
}
```

### GET /

Информация о сервисе.

**Ответ:**
```json
{
  "message": "NormalizeGlobalService is running",
  "version": "1.0.0"
}
```

## 🧪 Тестирование

```bash
# Запуск тестов
make test

# Проверка кода
make check

# Форматирование кода
make fmt
```

## 🐳 Docker

### Сборка образа

```bash
make docker-build
```

### Запуск контейнера

```bash
make docker-run
```

### Остановка

```bash
make docker-stop
```

## 📊 Мониторинг

Сервис предоставляет следующие возможности мониторинга:

- **Health check**: `GET /api/v1/health`
- **Структурированные логи**: JSON формат с метаданными
- **Метрики запросов**: Логирование всех HTTP запросов
- **Graceful shutdown**: Корректное завершение при получении сигналов

## 🔒 Безопасность

- Использование непривилегированного пользователя в Docker
- Валидация входных данных
- Обработка ошибок без утечки информации
- CORS настройки для веб-приложений

## 🚀 Развертывание

### В продакшене

1. **Настройте переменные окружения**
2. **Соберите Docker образ**
3. **Запустите с помощью docker-compose или Kubernetes**

### Kubernetes

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: normalize-global-service
spec:
  replicas: 3
  selector:
    matchLabels:
      app: normalize-global-service
  template:
    metadata:
      labels:
        app: normalize-global-service
    spec:
      containers:
      - name: normalize-global-service
        image: normalize-global-service:latest
        ports:
        - containerPort: 8080
        env:
        - name: GIGACHAT_API_KEY
          valueFrom:
            secretKeyRef:
              name: gigachat-secret
              key: api-key
```

## 🤝 Разработка

### Команды Makefile

```bash
make help          # Показать все доступные команды
make deps          # Установить зависимости
make build         # Собрать приложение
make run           # Запустить локально
make test          # Запустить тесты
make docker-build  # Собрать Docker образ
make docker-run    # Запустить в Docker
make clean         # Очистить собранные файлы
```

### Архитектура

Проект следует принципам Clean Architecture:

- **Handlers**: HTTP обработчики (внешний слой)
- **Services**: Бизнес-логика (средний слой)
- **Models**: Модели данных (внутренний слой)
- **Config**: Конфигурация приложения

## 📝 Логирование

Сервис использует структурированное логирование с помощью Logrus:

```json
{
  "level": "info",
  "msg": "HTTP Request",
  "timestamp": "2024-01-01T12:00:00Z",
  "status": 200,
  "latency": "10ms",
  "client_ip": "127.0.0.1",
  "method": "POST",
  "path": "/api/v1/chat"
}
```

## 🐛 Отладка

### Локальная отладка

```bash
# Запуск в режиме отладки
LOG_LEVEL=debug make run
```

### Docker отладка

```bash
# Просмотр логов
docker-compose logs -f normalize-global-service

# Подключение к контейнеру
docker exec -it normalize-global-service sh
```

## 📄 Лицензия

MIT License

## 🤝 Вклад в проект

1. Fork репозитория
2. Создайте feature branch
3. Commit изменения
4. Push в branch
5. Создайте Pull Request

## 📞 Поддержка

Если у вас есть вопросы или проблемы, создайте issue в репозитории.
