# Chronos Backend

Backend API для приложения планирования Chronos: пользователи, аутентификация, тарифные планы, задачи и встречи, статистика, а также чат с Telegram.

API находится по префиксу `/api/v1`. Сервер реализован на Go, данные хранятся в PostgreSQL, чат дополнительно поддерживает WebSocket-соединения.

## Содержание

- [Возможности](#возможности)
- [Технологический стек](#технологический-стек)
- [Архитектура проекта](#архитектура-проекта)
- [Быстрый запуск](#быстрый-запуск)
- [Конфигурация](#конфигурация)
- [Формат API](#формат-api)
- [Аутентификация](#аутентификация)
- [Пользователи](#пользователи)
- [Планы](#планы)
- [Задачи и статистика](#задачи-и-статистика)
- [Telegram и чат](#telegram-и-чат)
- [База данных и миграции](#база-данных-и-миграции)
- [Команды Makefile](#команды-makefile)
- [Структура проекта](#структура-проекта)
- [Безопасность и эксплуатация](#безопасность-и-эксплуатация)

## Возможности

- Регистрация и вход по email и паролю.
- JWT-доступ с параллельным refresh-токеном.
- Ротация refresh-токенов и отзыв сессий при выходе.
- Роли `user` и `admin`.
- Ограничение доступа к профильным и административным операциям.
- Пользователи с тарифом и статусом аккаунта.
- Тарифные планы с признаками популярности, активности и пробного периода.
- Единый для пользователя список задач с группировкой по календарным датам.
- Разделение статистики по задачам и встречам.
- Связь веб-пользователя с Telegram.
- История сообщений и реальное время через WebSocket.
- Внутренний протокол для Telegram-бота с общим секретом.

## Технологический стек

| Компонент | Назначение |
|---|---|
| Go 1.27 | Основной язык и HTTP-сервер |
| `net/http` | Маршрутизация, обработка запросов и ответов |
| PostgreSQL 19 | Основное хранилище данных |
| `pgx/v5` | Подключение к PostgreSQL и транзакции |
| `golang-jwt/jwt/v5` | Генерация и проверка access JWT |
| `bcrypt` | Хеширование паролей |
| `gorilla/websocket` | Двусторонняя связь для чата |
| `validator/v10` | Валидация входных DTO |
| `envconfig` | Чтение конфигурации из переменных окружения |
| `zap` | Структурированное логирование |
| `migrate/migrate` | SQL-миграции базы данных |
| Docker Compose | Локальный PostgreSQL и port-forwarder |

Зависимости перечислены в `go.mod`.

## Архитектура проекта

Проект разделён на независимые функциональные модули в `internal/features`. Каждый модуль разделяет ответственность по слоям:

```text
transport/http  -> HTTP DTO, валидация и формирование ответов
service         -> сценарии и бизнес-правила
repository      -> SQL и работа с PostgreSQL
domain          -> сущности и проверки доменного уровня
```

Общие компоненты находятся в `internal/core`:

- HTTP-сервер и версионированный роутер.
- Middleware для CORS, логирования, request ID, tracing и panic recovery.
- Аутентификация и извлечение текущего пользователя из контекста.
- Унифицированная обработка JSON и ошибок.
- Пул PostgreSQL и конфигурация.
- Логгер Zap.

Запросы для `/api/v1` проходят middleware сервера, а защищённые маршруты дополнительно проходят middleware аутентификации или авторизации. Административные middleware проверяют поле `role` JWT-пользователя.

## Быстрый запуск

Требования:

- Go 1.27 или совместимая с модулем версия.
- Docker и Docker Compose.
- `make`.
- `openssl` для генерации секретов.

Создайте `.env` в корне проекта и задайте необходимые значения:

```env
POSTGRES_HOST=localhost
POSTGRES_PORT=5432
POSTGRES_USER=chronos
POSTGRES_PASSWORD=replace-me
POSTGRES_DB=chronos
POSTGRES_TIMEOUT=5s

HTTP_ADDR=:8080
HTTP_SHUTDOWN_TIMEOUT=10s
HTTP_ALLOWED_ORIGINS=http://localhost:3000

LOGGER_LEVEL=debug
LOGGER_FOLDER=./out/logs

AUTH_JWT_SECRET=replace-with-at-least-32-random-characters
AUTH_ACCESS_TOKEN_TTL=15m
AUTH_REFRESH_TOKEN_TTL=720h

CHAT_INTERNAL_TOKEN=replace-with-another-random-secret-at-least-32-chars
CHAT_BOT_USERNAME=AssistFromChronos_bot
```

Секреты ниже должны быть случайными и различными. Например:

```sh
openssl rand -base64 32
```

Запустите PostgreSQL, примените миграции и запустите API:

```sh
make docker-up
make port-forward-up
make migrate-up
make chronos-run
```

API по умолчанию доступен на `http://localhost:8080/api/v1`.

Остановка:

```sh
make docker-down
make port-forward-down
```

Осторожно: `make cleanup-db` удаляет persistent-данные PostgreSQL после подтверждения. Не используйте эту команду для рабочей базы.

## Конфигурация

Все переменные читаются с префиксом соответствующего раздела. Пароли и секреты не должны попадать в Git.

| Переменная | Обязательная | Назначение | Значение по умолчанию |
|---|---:|---|---|
| `POSTGRES_HOST` | да | Хост PostgreSQL | нет |
| `POSTGRES_PORT` | нет | Порт PostgreSQL | `5432` |
| `POSTGRES_USER` | да | Пользователь PostgreSQL | нет |
| `POSTGRES_PASSWORD` | да | Пароль PostgreSQL | нет |
| `POSTGRES_DB` | да | Имя базы данных | нет |
| `POSTGRES_TIMEOUT` | да | Тайм-аут операций PostgreSQL | нет |
| `HTTP_ADDR` | да | Адрес и порт HTTP-сервера | нет |
| `HTTP_SHUTDOWN_TIMEOUT` | да | Время graceful shutdown | нет |
| `HTTP_ALLOWED_ORIGINS` | нет | Разрешённые CORS origins через запятую | `http://localhost:3000` |
| `LOGGER_LEVEL` | да | Уровень логирования Zap | нет |
| `LOGGER_FOLDER` | да | Каталог файловых логов | нет |
| `AUTH_JWT_SECRET` | да | Ключ подписи access JWT, минимум 32 байта | нет |
| `AUTH_ACCESS_TOKEN_TTL` | нет | Время жизни access-токена | `15m` |
| `AUTH_REFRESH_TOKEN_TTL` | нет | Время жизни refresh-токена | `720h` |
| `CHAT_INTERNAL_TOKEN` | да | Секрет внутренних endpoint чата, минимум 32 символа | нет |
| `CHAT_BOT_USERNAME` | нет | Username Telegram-бота без `@` | `AssistFromChronos_bot` |

Команда `make chronos-run` дополнительно устанавливает:

```sh
LOGGER_FOLDER=<корень проекта>/out/logs
POSTGRES_HOST=localhost
```

## Формат API

Базовый URL:

```text
http://localhost:8080/api/v1
```

Пример заголовка для защищённых методов:

```http
Authorization: Bearer <access_token>
Content-Type: application/json
```

Внутренний Telegram-протокол использует отдельный заголовок:

```http
X-Internal-Token: <CHAT_INTERNAL_TOKEN>
```

### Успешные ответы

- `200 OK` — получение или изменение ресурса.
- `201 Created` — создание ресурса.
- `204 No Content` — операция выполнена, тело ответа отсутствует.
- WebSocket upgrade — успешное установление двустороннего соединения.

JSON-кодируется стандартным `encoding/json`. Временные метки представлены в формате RFC3339, например `2026-12-25T17:30:00Z`.

### Ошибки

Ошибки возвращаются как JSON:

```json
{
  "message": "failed to register user",
  "error": "email already exists"
}
```

Основные HTTP-статусы:

| Код | Значение |
|---:|---|
| `400 Bad Request` | Неверный JSON, параметры или доменное значение |
| `401 Unauthorized` | Нет токена, токен истёк или недействителен |
| `403 Forbidden` | Пользователь авторизован, но не имеет нужной роли или прав |
| `404 Not Found` | Ресурс не найден |
| `409 Conflict` | Конфликт уникальности, например email или существующий task list |
| `500 Internal Server Error` | Внутренняя ошибка сервера |

## Аутентификация

### Модель пользователя в ответах

Авторизационные операции возвращают пользователя в форме:

```json
{
  "id": 4,
  "version": 1,
  "name": "Ivan Ivanov",
  "email": "ivan@example.com",
  "role": "user",
  "plan": "Нет",
  "status": "Ожидание оплаты",
  "tgLinked": false
}
```

Возможные значения:

- `role`: `user`, `admin`.
- `plan`: произвольное имя тарифа до 30 символов или `Нет`.
- `status`: `Активен`, `Заблокирован`, `Ожидание оплаты`, `Не активен`.

### Регистрация

```http
POST /api/v1/register
```

Тело:

```json
{
  "name": "Ivan Ivanov",
  "email": "ivan@example.com",
  "password": "strong-password"
}
```

Ограничения:

- `name`: 3–100 символов.
- `email`: корректный email, максимум 255 символов.
- `password`: обязательный; лимита 72 байта применяется при проверке bcrypt.

Ответ `201 Created`:

```json
{
  "user": {},
  "access_token": "<jwt>",
  "refresh_token": "<opaque-refresh-token>"
}
```

Новый пользователь получает роль `user`, план `Нет` и статус `Ожидание оплаты`.

### Вход

```http
POST /api/v1/login
```

```json
{
  "email": "ivan@example.com",
  "password": "strong-password"
}
```

Ответ `200 OK` содержит тот же набор полей, что регистрация. Пользователи со статусом `Заблокирован` или `Не активен` не могут войти.

### Текущий пользователь

> В текущей реализации маршрут называется именно `/auth_me`.

```http
GET /api/v1/auth_me
Authorization: Bearer <access_token>
```

Ответ `200 OK` — объект пользователя.

### Обновление токенов

```http
POST /api/v1/auth/refresh
Content-Type: application/json

{"refresh_token":"<refresh-token>"}
```

Refresh-токен ротуется: старый токен отзывается, а в ответе выдаётся новый access JWT и новый refresh-токен.

Повторное использование уже отозванного refresh-токена завершится `401 Unauthorized`.

### Выход

```http
POST /api/v1/auth/logout
Content-Type: application/json

{"refresh_token":"<refresh-token>"}
```

Ответ `204 No Content`. Токен становится отозванным.

## Пользователи

Все маршруты пользователей требуют access-токен.

| Метод | Маршрут | Доступ | Назначение |
|---|---|---|---|
| `POST` | `/api/v1/users` | Только admin | Создать пользователя |
| `GET` | `/api/v1/users` | Только admin | Список пользователей |
| `GET` | `/api/v1/users/{id}` | Owner или admin | Получить пользователя |
| `PATCH` | `/api/v1/users/{id}` | Owner или admin | Частично изменить пользователя |
| `DELETE` | `/api/v1/users/{id}` | Только admin | Удалить пользователя |

При удалении пользователя PostgreSQL каскадно удаляет связанные задачи, статистику, refresh-токены и Telegram-связи.

### Создание пользователя администратором

```http
POST /api/v1/users
Authorization: Bearer <admin-access-token>

{"name":"Maria Petrova","email":"maria@example.com","password":"strong-password"}
```

Ответ `201 Created` — объект пользователя.

### Список пользователей

```http
GET /api/v1/users?limit=20&offset=0&sortBy=-name&role=user&status=Активен
Authorization: Bearer <admin-access-token>
```

Поддерживаемые query-параметры:

| Параметр | Назначение |
|---|---|
| `limit` | Количество элементов за страницу |
| `offset` | Смещение от начала списка |
| `page` | Номер страницы; работает только вместе с `limit`; нельзя комбинировать с `offset` |
| `role` | Фильтр `user` или `admin` |
| `plan` | Фильтр по имени тарифа |
| `status` | Фильтр по строковому статусу |
| `name` | Фильтр по имени |
| `email` | Фильтр по email |
| `sortBy` | Поле сортировки: `name`, `email`, `plan`, `status`, `role`; префикс `-` включает обратный порядок |

Ответ:

```json
{
  "meta": {
    "total_items": 42,
    "total_pages": 3,
    "current_page": 1,
    "per_page": 20,
    "remaining_count": 22
  },
  "items": []
}
```

### Изменение пользователя

```http
PATCH /api/v1/users/{id}
Authorization: Bearer <access-token>
Content-Type: application/json

{
  "name": "New Name",
  "email": "new@example.com",
  "plan": "Премиум",
  "status": "Активен"
}
```

Все поля необязательны. Поля нужно передавать только при изменении. `null` и JSON-поле со значением `null` для этих полей не поддерживаются.

Ограничения:

- `name`: 3–100 символов.
- `email`: максимум 255 символов.
- `plan`: максимум 100 символов в DTO-проверке.
- `status`: допустимые доменные значения перечислены выше.

Текущий доменный тип не позволяет владельцу менять собственную роль; поле `role` PATCH-запросом не принимается.

## Планы

Маршруты чтения планов доступны без аутентификации.

| Метод | Маршрут | Доступ | Назначение |
|---|---|---|---|
| `GET` | `/api/v1/plans` | Публично | Получить все планы |
| `GET` | `/api/v1/plans/{id}` | Публично | Получить один план |
| `POST` | `/api/v1/plans` | Только admin | Создать план |
| `PATCH` | `/api/v1/plans/{id}` | Только admin | Изменить план |
| `DELETE` | `/api/v1/plans/{id}` | Только admin | Удалить план |

### Формат плана

```json
{
  "id": 1,
  "version": 1,
  "name": "Premium",
  "price": 999.99,
  "description": "Расширенный функционал",
  "duration_days": 30,
  "popular": true,
  "active": true,
  "trial": false,
  "features": ["Неограниченные задачи", "Telegram-чаты"]
}
```

Ограничения:

- `name`: 1–100 символов, уникален.
- `price`: от `0` до `99999999.99`.
- `description`: 1–500 символов.
- `duration_days`: от 1 до 365.
- `features`: от 1 до 10 строк, каждая строка 1–200 символов.

### Создание плана

```http
POST /api/v1/plans
Authorization: Bearer <admin-access-token>
Content-Type: application/json

{
  "name": "Premium",
  "price": 999.99,
  "description": "Расширенный функционал",
  "duration_days": 30,
  "popular": true,
  "active": true,
  "trial": false,
  "features": ["Неограниченные задачи", "Telegram-чаты"]
}
```

Ответ `201 Created`.

### Частичное изменение плана

```http
PATCH /api/v1/plans/{id}
Authorization: Bearer <admin-access-token>
Content-Type: application/json

{
  "price": 799,
  "active": true,
  "features": ["Задачи", "Встречи", "Статистика"]
}
```

Все поля необязательны. Передача `features` полностью заменяет предыдущий массив. Позиции признаков сохраняются в порядке массива.

### Удаление плана

```http
DELETE /api/v1/plans/{id}
Authorization: Bearer <admin-access-token>
```

Ответ `204 No Content`.

## Задачи и статистика

Все маршруты задач и статистики требуют access-токен.

Обычный пользователь может запрашивать или изменять только данные своего `userId`. Администратор может управлять задачами любого пользователя.

### Формат задачи

```json
{
  "id": "123e4567-e89b-12d3-a456-426614174000",
  "title": "Подготовить отчёт",
  "description": "Собрать данные за месяц",
  "type": "задача",
  "completed": false,
  "created_at": "2026-12-25T17:30:00Z",
  "completed_at": null
}
```

Ограничения задачи:

- `id`: UUID.
- `title`: 1–100 символов.
- `description`: до 1000 символов.
- `type`: только `задача` или `встреча`.
- Ключи объекта `tasks` должны быть датами `YYYY-MM-DD`.
- ID задач в пределах одного списка должны быть уникальны.
- Новая задача по умолчанию не выполнена.
- Новая выполненная задача получает `completed_at = now()`.

### Task list

```json
{
  "id": 1,
  "userId": 4,
  "tasks": {
    "2026-12-25": [
      {
        "id": "123e4567-e89b-12d3-a456-426614174000",
        "title": "Подготовить отчёт",
        "description": "",
        "type": "задача",
        "completed": false
      }
    ]
  }
}
```

Ответ всегда содержит серверные поля `id`, `completed`, `created_at` и `completed_at`.

### Получить task list

```http
GET /api/v1/tasks?userId=4
Authorization: Bearer <access-token>
```

Ответ `200 OK` — массив списков. Для пользователя без списка это будет `[]`. На текущий момент база разрешает один task list для одного пользователя.

### Создать task list

```http
POST /api/v1/tasks
Authorization: Bearer <access-token>
Content-Type: application/json

{
  "userId": 4,
  "tasks": {
    "2026-12-25": [
      {
        "id": "123e4567-e89b-12d3-a456-426614174000",
        "title": "Подготовить отчёт",
        "description": "",
        "type": "задача",
        "completed": false
      }
    ]
  }
}
```

Ответ `201 Created`. Повторное создание для того же пользователя завершится `409 Conflict`.

### Полностью заменить task list

```http
PATCH /api/v1/tasks/{id}
Authorization: Bearer <access-token>
Content-Type: application/json

{
  "userId": 4,
  "tasks": {
    "2026-12-26": [
      {
        "id": "123e4567-e89b-12d3-a456-426614174000",
        "title": "Обновлённая задача",
        "description": "Новый текст",
        "type": "задача",
        "completed": true
      }
    ]
  }
}
```

Эта операция удаляет и заново создаёт task items внутри существующего списка. Для уже существующего UUID сохраняются исходные `completed`, `created_at` и `completed_at`, если поле `completed` не передано или не изменено. Передача изменения `completed` может обновить состояние; снятие выполнения сбрасывает `completed_at`. Новые UUID считаются новыми задачами.

Ответ `200 OK` — обновлённый task list.

### Статистика

```http
GET /api/v1/statistics?userId=4
Authorization: Bearer <access-token>
```

Ответ содержит строки отдельно для типов `задача` и `встреча`:

```json
[
  {
    "id": 1,
    "userId": 4,
    "type": "задача",
    "totalTasks": 12,
    "completedTasks": 7
  },
  {
    "id": 2,
    "userId": 4,
    "type": "встреча",
    "totalTasks": 5,
    "completedTasks": 2
  }
]
```

Статистика синхронизируется в транзакции при создании и замене task list.

## Telegram и чат

В БД существуют таблицы привязок Telegram, WebSocket-тикетов, одноразовых ссылочных токенов и сообщений.

Все пользовательские маршруты чата требуют access-токен:

| Метод | Маршрут | Назначение |
|---|---|---|
| `GET` | `/api/v1/messages?limit=10` | Последние сообщения пользователя |
| `POST` | `/api/v1/messages` | Отправить сообщение с web-клиента |
| `POST` | `/api/v1/messages/ws-ticket` | Получить одноразовый тикет для WebSocket |
| `GET` | `/api/v1/messages/ws?ticket=<ticket>` | Открыть WebSocket |
| `POST` | `/api/v1/telegram/link-token` | Создать токен привязки Telegram |
| `DELETE` | `/api/v1/telegram/link` | Отвязать Telegram |

Ограничения текста сообщения: от 1 до 4000 символов после удаления пробелов по краям. Для HTTP и WebSocket требуется уникальный UUID `clientMessageId`; повторная отправка того же UUID для того же пользователя возвращает уже сохранённое сообщение при соответствующей логике репозитория.

### Формат сообщения

```json
{
  "id": 15,
  "text": "Привет",
  "source": "web",
  "userId": "4",
  "telegramId": null,
  "replyToMessageId": null,
  "createdAt": "2026-12-25T17:30:00Z",
  "processed": false
}
```

`source` принимает значения `web`, `telegram`, `bot`.

### История сообщений

```http
GET /api/v1/messages?limit=10
Authorization: Bearer <access-token>
```

`limit` должен быть от 1 до 50; значение по умолчанию `10`.

### HTTP-сообщение

```http
POST /api/v1/messages
Authorization: Bearer <access-token>
Content-Type: application/json

{
  "text": "Привет",
  "clientMessageId": "123e4567-e89b-12d3-a456-426614174000"
}
```

Ответ `201 Created`.

### Привязка Telegram

Получить deep link:

```http
POST /api/v1/telegram/link-token
Authorization: Bearer <access-token>
```

Ответ `201 Created`:

```json
{
  "deepLink": "https://t.me/AssistFromChronos_bot?start=<token>",
  "expiresAt": "2026-12-25T17:40:00Z"
}
```

Токен одноразовый и хранится в БД только в виде SHA-256-хеша. Дальше Telegram-бот вызывает внутренний endpoint привязки.

Отвязать текущего пользователя:

```http
DELETE /api/v1/telegram/link
Authorization: Bearer <access-token>
```

Ответ `204 No Content`.

### WebSocket

Получить одноразовый ticket:

```http
POST /api/v1/messages/ws-ticket
Authorization: Bearer <access-token>
```

Ответ:

```json
{"ticket":"<ws-ticket>"}
```

Открыть соединение:

```text
ws://localhost:8080/api/v1/messages/ws?ticket=<ws-ticket>
```

Ticket является одноразовым. Сервер обновляет read deadline при ping/pong и отправляет WebSocket ping каждые 30 секунд.

Клиент отправляет событие:

```json
{
  "type": "message.send",
  "clientMessageId": "123e4567-e89b-12d3-a456-426614174000",
  "text": "Привет"
}
```

Сервер отправляет:

```json
{
  "type": "message.created",
  "data": {}
}
```

и автору сообщения также подтверждение:

```json
{
  "type": "message.ack",
  "clientMessageId": "123e4567-e89b-12d3-a456-426614174000",
  "data": {}
}
```

При изменении привязки сервер рассылает события `telegram.linked` или `telegram.unlinked`. При ошибке:

```json
{
  "type": "error",
  "clientMessageId": "...",
  "error": "описание ошибки"
}
```

### Внутренний API для Telegram-бота

Эти маршруты защищены заголовком `X-Internal-Token`, а не JWT:

| Метод | Маршрут | Назначение |
|---|---|---|
| `GET` | `/api/v1/internal/chat/messages?limit=20` | Необработанные web-сообщения для бота |
| `POST` | `/api/v1/internal/chat/messages` | Сохранить Telegram-сообщение или ответ бота |
| `PATCH` | `/api/v1/internal/chat/messages/{id}/processed` | Пометить сообщение обработанным |
| `POST` | `/api/v1/internal/telegram/link` | Привязать Telegram ID к пользователю |
| `DELETE` | `/api/v1/internal/telegram/link/{telegramId}` | Отвязать аккаунт по Telegram ID |

Пример сохранения ответа бота:

```json
{
  "text": "Ответ бота",
  "source": "bot",
  "userId": 4,
  "telegramId": "123456789",
  "replyToMessageId": 15
}
```

Пример сохранения входящего Telegram-сообщения:

```json
{
  "text": "Сообщение из Telegram",
  "source": "telegram",
  "telegramId": "123456789",
  "telegramUpdateId": 987654321
}
```

Для ответа бота `replyToMessageId` обязателен. Для Telegram-сообщения обязательны `telegramId` и `telegramUpdateId`. Значения Telegram ID передаются строками.

Указанные маршруты требуют совпадения случайного `CHAT_INTERNAL_TOKEN` в backend и `BOT_INTERNAL_TOKEN` в боте.

`CHAT_BOT_USERNAME` используется для формирования Telegram deep link в виде `https://t.me/<username>?start=<token>`.

## База данных и миграции

Миграции находятся в `migrations/` и применяются командой `migrate/migrate` через Docker Compose.

| Миграция | Назначение |
|---|---|
| `000001_init` | Основная схема: users, tasks, plans, Telegram-связи, сообщения и WebSocket-тickets |
| `000002_auth_sessions` | Таблица refresh-токенов |
| `000003_statistics` | Таблица агрегированной статистики и первичный заполнение данными |

Основная схема использует PostgreSQL schema `chronos`.

Важные связи:

- Пользователь → один task list marker.
- Пользователь → задачи через `task.user_id`.
- Пользователь → две строки статистики: по `задача` и `встреча`.
- Пользователь → множество refresh-сессий.
- Пользователь → один Telegram link.
- План → множество feature-записей в `plan_features`.
- Сообщение → пользователя, необязательную Telegram-ссылку и необязательный ответ на другое сообщение.

Refresh-токен и Telegram link token в БД хранятся в виде хеша, не в открытом виде.

### Создание миграции

```sh
make migrate-create seq=<имя>
```

Например:

```sh
make migrate-create seq=add_notifications
```

Это создаст пару SQL-файлов в `migrations/`.

### Применение и откат

```sh
make migrate-up
make migrate-down
```

Для уже применённой миграции изменения файла не применяются к существующей БД автоматически. Нужно создать новую forward-миграцию с безопасным SQL-upgrade, особенно для persistent PostgreSQL с данными.

## Команды Makefile

| Команда | Назначение |
|---|---|
| `make docker-up` | Запустить PostgreSQL |
| `make docker-down` | Остановить контейнер PostgreSQL |
| `make port-forward-up` | Запустить port-forwarder на `127.0.0.1:5432` |
| `make port-forward-down` | Остановить port-forwarder |
| `make migrate-up` | Применить все новые миграции |
| `make migrate-down` | Откатить одну миграцию |
| `make migrate-create seq=<name>` | Создать новую пару миграций |
| `make chronos-run` | Выполнить `go mod tidy` и запустить API |
| `make cleanup-db` | С запросом подтверждения удалить `out/pgdata` |

Логи приложения по умолчанию складываются в `out/logs/`.

## Структура проекта

```text
cmd/chronos/main.go                    Точка входа, конфигурация и сборка зависимостей
internal/core                          Общие HTTP, БД, логирование и доменные типы
internal/features/auth                 Регистрация, вход, refresh и logout
internal/features/users                CRUD пользователей и фильтрация
internal/features/plans                CRUD тарифных планов
internal/features/tasks                Task lists и синхронизация статистики
internal/features/statistics           Получение статистики пользователя
internal/features/chat                 Telegram-связи, сообщения и WebSocket
migrations/                             SQL миграции базы данных
docker-compose.yaml                    PostgreSQL и мигратор
Makefile                               Локальные команды разработки
```

## Безопасность и эксплуатация

- Не публикуйте `.env`, `AUTH_JWT_SECRET`, `CHAT_INTERNAL_TOKEN`, пароли PostgreSQL и refresh-токены.
- Для production задавайте минимальные `HTTP_ALLOWED_ORIGINS`, а не все origins.
- В production используйте HTTPS и безопасный reverse proxy.
- Access JWT имеет короткий TTL; используйте refresh-токен для обновления.
- Refresh-токен ротуется и должен храниться безопасно на клиенте.
- Внутренний secret бота не передавайте клиентскому JavaScript или публичным сервисам.
- Смена `AUTH_JWT_SECRET` инвалидирует ранее выпущенные access JWT.
- WebSocket ticket и Telegram link token короткоживущие и одноразовые.
- Для новых схем используйте отдельные миграции, а не редактирование уже применённой.
