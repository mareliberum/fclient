# Transport Card Payment Authorization API

REST API сервер авторизации платежей транспортными картами MIFARE, реализованный на Go.

## Стек технологий

| Компонент | Технология |
|-----------|-----------|
| Язык | Go 1.22 |
| Web-фреймворк | Gin |
| База данных | SQLite 3 |
| Миграции БД | [goose](https://github.com/pressly/goose) |
| Аутентификация | JWT (golang-jwt/jwt v5) |
| Документация | Swagger (swaggo) |
| Веб-сервер | Nginx |
| Шифрование паролей | bcrypt |
| Контейнеризация | Docker (multi-stage build) |

## Структура проекта

```
backend/
├── cmd/server/          # Точка входа приложения
├── internal/
│   ├── config/          # Конфигурация из переменных окружения
│   ├── database/        # Инициализация БД и запуск миграций
│   ├── handlers/        # HTTP-обработчики
│   ├── middleware/       # JWT middleware
│   ├── models/          # Модели данных
│   └── repository/      # Слой доступа к данным
├── migrations_embed/    # Встроенные SQL-миграции (embed.FS)
│   └── sql/
│       ├── 00001_create_keys.sql
│       ├── 00002_create_users.sql
│       ├── 00003_create_terminals.sql
│       ├── 00004_create_cards.sql
│       └── 00005_create_transactions.sql
├── nginx/
│   ├── nginx.conf       # Конфигурация Nginx с TLS
│   └── generate-cert.sh # Генерация самоподписанного сертификата
├── docs/                # Swagger-документация (auto-generated)
├── Dockerfile           # Multi-stage build
├── docker-compose.yml
└── docker-entrypoint.sh # Запуск Nginx + API сервера
```

## Схема базы данных

```
keys (1) ──────< cards (N) ──────< transactions
                                         │
terminals (1) >──────────────────────────┘
users
```

| Таблица | Описание |
|---------|---------|
| `keys` | Ключи шифрования MIFARE (тип A/B). Один ключ — много карт. |
| `users` | Пользователи системы. Флаг `is_admin` разделяет роли. |
| `terminals` | Платёжные терминалы (серийный номер, адрес, статус). |
| `cards` | Транспортные карты MIFARE (номер, баланс, блокировка, владелец). |
| `transactions` | Транзакции (сумма, статус, ссылки на карту и терминал). |

## Запуск

### Через Docker Compose (рекомендуется)

```bash
# Запуск контейнера
docker compose up -d --build

# Просмотр логов
docker compose logs -f
```

### Переменные окружения

| Переменная | По умолчанию | Описание |
|-----------|-------------|---------|
| `JWT_SECRET` | `change-me-in-production-please` | Секрет для подписи JWT |
| `DATABASE_DSN` | `/data/transport_cards.db` | Путь к файлу SQLite |
| `SERVER_PORT` | `8080` | Порт Go-сервера (внутренний) |
| `GIN_MODE` | `release` | Режим Gin (`debug`/`release`) |

## API

Базовый URL: `https://localhost:8443/api/v1`

### Аутентификация

```http
POST /api/v1/auth/login
Content-Type: application/json

{"login": "admin", "password": "password"}
```

Ответ содержит JWT-токен. Передавайте его в заголовке:
```
Authorization: Bearer <token>
```

**Учётные данные по умолчанию:** `admin` / `password`

### Эндпоинты

| Метод | Путь | Описание | Права |
|-------|------|----------|-------|
| POST | `/auth/login` | Вход, получение JWT | — |
| GET | `/auth/me` | Текущий пользователь | Авторизован |
| GET | `/keys` | Список ключей | Авторизован |
| POST | `/keys` | Создать ключ | Администратор |
| PUT | `/keys/:id` | Обновить ключ | Администратор |
| DELETE | `/keys/:id` | Удалить ключ | Администратор |
| GET | `/users` | Список пользователей | Администратор |
| POST | `/users` | Создать пользователя | Администратор |
| GET | `/users/:id` | Получить пользователя | Свой или Администратор |
| PUT | `/users/:id` | Обновить пользователя | Свой или Администратор |
| PUT | `/users/:id/password` | Сменить пароль | Свой или Администратор |
| DELETE | `/users/:id` | Удалить пользователя | Администратор |
| GET | `/terminals` | Список терминалов | Авторизован |
| POST | `/terminals` | Создать терминал | Администратор |
| PUT | `/terminals/:id` | Обновить терминал | Администратор |
| DELETE | `/terminals/:id` | Удалить терминал | Администратор |
| GET | `/cards` | Список карт | Авторизован |
| POST | `/cards` | Создать карту | Администратор |
| PUT | `/cards/:id` | Обновить карту | Администратор |
| DELETE | `/cards/:id` | Удалить карту | Администратор |
| GET | `/cards/:id/transactions` | Транзакции карты | Авторизован |
| GET | `/transactions` | Список транзакций | Авторизован |
| GET | `/transactions/:id` | Получить транзакцию | Авторизован |
| POST | `/payment/authorize` | **Авторизация платежа** | Авторизован |
| GET | `/payment/keys` | **Загрузка ключей на терминал** | Авторизован |

### Авторизация платежа

```http
POST /api/v1/payment/authorize
Authorization: Bearer <token>
Content-Type: application/json

{
  "card_number": "1234567890",
  "amount": 50.00,
  "terminal_serial": "TERM-001"
}
```

Сервер проверяет:
1. Существование терминала и его активность
2. Существование карты
3. Флаг блокировки карты
4. Достаточность баланса

При успехе списывает сумму с карты в рамках одной транзакции БД и возвращает новый баланс.

### Загрузка ключей

```http
GET /api/v1/payment/keys
Authorization: Bearer <token>
```

Возвращает все ключи шифрования для расшифровки данных MIFARE-карт на терминале.

## Swagger UI

После запуска контейнера документация доступна по адресу:

```
https://localhost:8443/api/v1/swagger/index.html
```

## TLS

При первом запуске автоматически генерируется самоподписанный сертификат RSA-2048 (срок действия 10 лет),
сохраняется в Docker volume `ssl_certs`. Для production замените сертификат на выданный CA.

## Роли пользователей

| Роль | Может |
|------|-------|
| `user` | Читать карты, терминалы, транзакции; авторизовывать платежи; редактировать только свой профиль |
| `admin` | Всё вышеперечисленное + CRUD для всех таблиц, управление ключами и пользователями |
