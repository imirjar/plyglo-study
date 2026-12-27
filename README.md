# PLYGLO

> Foreign language courses API

## 🚀 Quick Start

### Local development (Docker Compose)

```bash
cd apps/plyglo-study
docker compose up -d --build
```

This starts PostgreSQL, applies `plyglo/db/seed.sql`, and runs the API on `http://localhost:6060`.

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

## 📝 Lessons and exercises

`Lesson` — текстовый урок. `Exercise` — отдельная сущность в таблице `courses.exercises`,
связанная с уроком через `lesson_id` (у одного урока может быть много заданий).

`data` — публичный массив: `data[0]` — формулировка задания, остальные элементы — варианты ответа.
`answers` — приватный массив правильных вариантов; он хранится в БД, используется при проверке
и никогда не попадает в JSON-ответ API.

```json
// GET /lessons/{lesson_id}
{
  "id": "english-beginner-01-01",
  "chapter_id": "english-beginner-01",
  "title": "Урок 1.1. Падение с потолка",
  "text": "...",
  "position": 1
}
```

```json
// GET /exercises?lesson_id=english-beginner-01-01
{
  "id": "ex-1-1",
  "lesson_id": "english-beginner-01-01",
  "position": 1,
  "data": ["I ___ Lira.", "am", "is", "are"]
}
```

Ручки синхронны с lessons: `GET /exercises`, `GET /exercises/{exercise_id}`,
`POST /exercises`, `PUT /exercises/{exercise_id}`, `DELETE /exercises/{exercise_id}`.

Проверка одного задания (ответы сравниваются как множества):

```http
POST /exercises/{exercise_id}/check
Content-Type: application/json

{
  "answers": ["am"]
}
```

```json
{
  "exercise_id": "ex-1-1",
  "correct": true
}
```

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
