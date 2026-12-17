# PLYGLO

> Foreign language courses API

## 🚀 Quick Start

### Local development (Docker Compose)

```bash
cd apps/plyglo-study
docker compose up -d --build
```

This starts PostgreSQL, applies `infrastructure/plyglo-backend/db/seed.sql`, and runs the API on `http://localhost:6060`.

Reset the local database with:

```bash
docker compose down -v
docker compose up -d --build
```

### With Docker

## build from directory
```bash
docker build --tag ghcr.io/imirjar/plyglo-study:latest .
```

## run from GitHub registry
```bash
docker run -d -p 3000:3000 \
  -e PORT=3000 \
  -e DB_CONN='postgresql://user:password@host:5432/plyglo?sslmode=disable' \
  ghcr.io/imirjar/plyglo-study:latest
```

### With Docker Compose
```yaml
services:
  api:
    image: ghcr.io/imirjar/plyglo-study:latest
    ports: ["3000:3000"]
    environment:
      - PORT=3000
      - DB_CONN=${DB_CONN}
```

## 📖 What is Poliglotim?

Poliglotim API Gateway provides secure access to educational content - courses, chapters, and lessons. It handles authentication, authorization, and serves as the main entry point for the Poliglotim learning platform.


## ⚙️ Configuration

| Env Variable | Purpose              | Default                                                              |
|--------------|----------------------|----------------------------------------------------------------------|
| `PORT`       | Server port          | `3000`                                                               |
| `DB_CONN`    | Database connection  | `postgresql://{login}:{password}@{db_host}:5432/{db_name}?sslmode=disable` |

Схема БД создаётся и обновляется автоматически при старте сервиса: встроенные миграции из
`internal/storage/postgres/migrations` применяются к базе и фиксируются в `public.study_schema_migrations`.

## 📝 Lesson JSON and exercises

Урок хранит публичный JSON в `lessons.content` и приватные ответы в `lessons.solutions`.
`solutions` никогда не попадает в JSON-ответ API.

```json
{
  "content": {
    "exercises": [
      {
        "id": "ex-1",
        "type": "single_choice",
        "prompt": "Выберите правильную форму: I ___ Lira.",
        "options": [
          { "id": "a", "text": "am" },
          { "id": "b", "text": "is" },
          { "id": "c", "text": "are" }
        ]
      }
    ]
  },
  "solutions": {
    "ex-1": { "type": "single_choice", "correct": ["a"] }
  }
}
```

Проверка выбранных вариантов:

```http
POST /lessons/{lesson_id}/check
Content-Type: application/json

{
  "answers": {
    "ex-1": ["a"]
  }
}
```

```json
{
  "results": [
    { "exercise_id": "ex-1", "correct": true, "selected": ["a"] }
  ]
}
```

Поддерживаются `single_choice`, `multiple_choice` и `true_false`. Свободный ввод текста пока не проверяется.

## 📚 Swagger Docs

Interactive API documentation available at:
```
http://localhost:6060/swagger/
```

`GET /` redirects to the Swagger UI. To regenerate the docs locally, run `make docs` (requires the `swag` CLI).

## 🛠 For Developers

This is an open-source project! Contributions welcome.

### Build & Deploy
- Automatic Docker builds via GitHub Actions
- Images published to GitHub Container Registry
- Swagger docs auto-generated from code annotations
