# Telegram Bot Template

Шаблон для быстрого создания Telegram ботов на Go с поддержкой платежей.

## Возможности

- ✅ Готовая структура проекта
- 💰 Интеграция с Telegram Stars (встроенные платежи)
- 🪙 Интеграция с CryptoBot (USDT, TON, BTC и др.)
- 🐳 Docker & Docker Compose
- 🗄️ PostgreSQL с миграциями
- 🎯 Примеры команд, callback'ов, inline-кнопок
- 👨‍💼 Админ-панель с примерами
- 🔧 Билдер клавиатур с параметрами
- 📝 Обработка состояний пользователей

## Быстрый старт

### 1. Настройка окружения

Создайте `.env` файл на основе `.env.example`:

```bash
cp .env.example .env
```

Заполните необходимые переменные:
- `BOT_TOKEN` - токен вашего бота от @BotFather
- `ADMIN_IDS` - ID админов через запятую (ваш ID можно узнать у @userinfobot)
- `CRYPTOBOT_TOKEN` - токен от @CryptoBot (опционально, для крипто-платежей)

### 2. Запуск через Docker

```bash
make up
```

Или без make:
```bash
docker-compose up -d
```

### 3. Просмотр логов

```bash
make logs
```

### 4. Остановка

```bash
make down
```

## Структура проекта

```
.
├── cmd/
│   └── bot/              # Точка входа приложения
├── internal/
│   ├── bot/              # Логика бота
│   │   ├── bot.go        # Основной файл бота
│   │   ├── handlers.go   # Обработчики команд/сообщений
│   │   ├── callbacks.go  # Обработчики callback'ов
│   │   ├── keyboards.go  # Билдер клавиатур
│   │   ├── payments.go   # Обработка платежей
│   │   └── admin.go      # Админ-команды
│   ├── config/           # Конфигурация
│   ├── database/         # Подключение к БД
│   ├── models/           # Модели данных
│   ├── repository/       # Репозитории для работы с БД
│   ├── cryptobot/        # Клиент CryptoBot API
│   └── stars/            # Хелперы для Telegram Stars
├── migrations/           # SQL миграции
├── docker-compose.yml    # Docker конфигурация
├── Dockerfile           # Образ приложения
├── Makefile            # Команды для управления
└── go.mod              # Зависимости Go

```

## Примеры использования

### Команды

Примеры команд уже реализованы:
- `/start` - приветствие с клавиатурой
- `/help` - справка
- `/admin` - админ-панель (только для админов)
- `/cancel` - отмена текущего действия

### Callback кнопки

```go
// Простые кнопки
keyboard := NewInlineKeyboard().
    AddRow(
        NewButton("Кнопка 1", "callback_1"),
        NewButton("Кнопка 2", "callback_2"),
    ).
    AddRow(
        NewButton("URL кнопка", "").WithURL("https://example.com"),
    ).
    Build()

// Обработка callback
func (b *Bot) handleCallback(callback *tgbotapi.CallbackQuery) {
    switch callback.Data {
    case "callback_1":
        // Логика
    }
}
```

### Клавиатуры Reply

```go
keyboard := tgbotapi.NewReplyKeyboard(
    tgbotapi.NewKeyboardButtonRow(
        tgbotapi.NewKeyboardButton("🔘 Кнопка 1"),
        tgbotapi.NewKeyboardButton("🔘 Кнопка 2"),
    ),
)
keyboard.ResizeKeyboard = true
```

### Платежи через Telegram Stars

```go
// Создание invoice
invoice := tgbotapi.NewInvoice(
    chatID,
    "Название товара",
    "Описание",
    "unique_payload",
    "", // provider token пустой для Stars
    "XTR", // валюта Stars
    prices,
)
```

### Платежи через CryptoBot

```go
invoice, err := b.cryptoBot.CreateInvoice(cryptobot.CreateInvoiceRequest{
    Amount:      10.0,
    Asset:       "USDT",
    Description: "Оплата подписки",
})
```

## Разработка

### Локальная разработка без Docker

1. Запустите PostgreSQL локально или используйте только БД из Docker:
```bash
docker-compose up -d postgres
```

2. Примените миграции вручную или через БД контейнер

3. Запустите бота:
```bash
go run cmd/bot/main.go
```

### Добавление новых миграций

Создайте новый файл в `migrations/` с префиксом порядкового номера:
```sql
-- migrations/003_add_new_table.sql
CREATE TABLE IF NOT EXISTS new_table (
    id SERIAL PRIMARY KEY,
    ...
);
```

### Добавление новых команд

1. Добавьте обработку команды в `handleCommand()` в `internal/bot/handlers.go`
2. Создайте функцию-обработчик
3. При необходимости добавьте кнопки в клавиатуру

### Добавление новых callback'ов

1. Добавьте обработку в `handleCallback()` в `internal/bot/callbacks.go`
2. Создайте функцию-обработчик

## Настройки БД

PostgreSQL запускается автоматически через Docker Compose.

Параметры подключения:
- Host: `postgres` (внутри Docker) или `localhost` (локально)
- Port: `5432`
- Database: `bot_db`
- User: `bot_user`
- Password: из переменной окружения

## Полезные команды Make

```bash
make help            # Показать все команды
make build           # Собрать образы
make up              # Запустить сервисы
make down            # Остановить сервисы
make restart         # Перезапустить сервисы
make logs            # Показать логи
make logs-bot        # Показать логи только бота
make clean           # Удалить контейнеры и volumes
make rebuild         # Пересобрать и запустить
```

## Переменные окружения

| Переменная | Описание | Обязательная | Значение по умолчанию |
|-----------|----------|--------------|---------------------|
| `BOT_TOKEN` | Токен Telegram бота | Да | - |
| `ADMIN_IDS` | ID администраторов (через запятую) | Нет | - |
| `CRYPTOBOT_TOKEN` | Токен CryptoBot API | Нет | - |
| `DB_HOST` | Хост БД | Нет | postgres |
| `DB_PORT` | Порт БД | Нет | 5432 |
| `DB_USER` | Пользователь БД | Нет | bot_user |
| `DB_PASSWORD` | Пароль БД | Нет | bot_password |
| `DB_NAME` | Имя БД | Нет | bot_db |

## Лицензия

MIT

## Поддержка

Если возникли вопросы или проблемы, создайте Issue в репозитории.
