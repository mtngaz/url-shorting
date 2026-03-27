## URL Shortener (Go, Gin, PostgreSQL)

Сервис для сокращения ссылок: принимает длинный URL, генерирует короткий код, сохраняет пару `code -> url` в PostgreSQL и редиректит по коду.

### Основные возможности

* REST API на `gin`
* Хранение ссылок в PostgreSQL (таблица `urls`)
* Генерация уникальных коротких кодов (`code_length` регулируется)
* Защита от злоупотреблений: rate limiting (по умолчанию до `100` запросов/сек)
* Request tracing: прокидывается `X-Request-ID`, ошибки содержат `request_id`
* Swagger-документация
* Подсчет кликов: при редиректе увеличивается `click_count` (в фоне)

---

### API

#### `POST /shorten`
Сокращает URL.

**Request**
```json
{
  "url": "https://example.com/some/very/long/path"
}
```

**Response (201)**
```json
{
  "short_url": "http://localhost:8080/<code>",
  "code": "<code>"
}
```

Если не удалось сгенерировать уникальный код (коллизии), возвращается `409 Conflict`.
Если тело запроса невалидное — `400 Bad Request`.

#### `GET /{code}`
Редиректит на оригинальный URL.

* При успехе: `301 Moved Permanently`
* Если код не найден: `404 Not Found` с JSON `ErrorResponse`

#### `GET /health`
Быстрая проверка доступности.
```json
{
  "status": "ok",
  "time": 1710000000
}
```

#### `GET /swagger/*any`
Swagger UI.
После запуска откройте: `http://localhost:8080/swagger/index.html`

---

### Конфигурация

Приложение читает конфиг через `viper` из `configs/config.yaml` (или использует дефолты, если файла нет).

Пример параметров из `configs/config.yaml`:

* `server.port`: `8080`
* `database.*`: подключение к PostgreSQL (по умолчанию host `localhost`, port `5433`, user/password `postgres`)
* `shortener.base_url`: `http://localhost:8080`
* `shortener.code_length`: `6` (валидно: от `4` до `10`)
* `shortener.max_retries`: `3`
* `rate_limit.requests_per_second`: `100`
* `rate_limit.burst`: `150`

---

### База данных и миграция

Миграция лежит в: `migrations/000001_create_urls_table.up.sql`.

Схема таблицы `urls`:

* `id` `BIGSERIAL` PRIMARY KEY
* `code` `VARCHAR(10)` UNIQUE NOT NULL
* `url` `TEXT` NOT NULL
* `created_at` `TIMESTAMP WITH TIME ZONE` DEFAULT `NOW()`
* `click_count` `BIGINT` DEFAULT `0`

Чтобы применить миграцию (если у вас есть `psql`):

```bash
psql -h localhost -p 5433 -U postgres -d urlshortener -f migrations/000001_create_urls_table.up.sql
```

---

### Запуск

#### 1) PostgreSQL через Docker
```bash
docker compose up -d
```

Сервис PostgreSQL слушает порт `5433` на вашей машине (маппинг `5433:5432`).

#### 2) Запуск приложения
```bash
go run ./cmd/app
```

Сервер поднимется на `http://localhost:8080`.

---

### Тестирование
```bash
go test ./...
```

