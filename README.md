> Фронтенд сгенерирован как демо-слой, см. [README_FRONTEND_NOTE.md](./README_FRONTEND_NODE.md)

# Link Shortener (Go Backend)

Сервис сокращения ссылок с аналитикой: REST API на Go, PostgreSQL, Redis, JWT, асинхронная запись кликов, Prometheus, Swagger, Docker, CI/CD.

- **Фронтенд (демо-слой):** https://shortener-7qbe.onrender.com/app/login.html
- **Swagger UI:** https://shortener-7qbe.onrender.com/swagger/index.html

## Стек
- Go 1.26 (net/http, Go 1.22+ routing)
- PostgreSQL 16 + golang-migrate
- Redis 7
- JWT (RS256/HS256), bcrypt
- Prometheus, slog, Swagger (swag)
- Docker / Docker Compose, GitHub Actions
- (Фронт: HTML/CSS/JS + Chart.js — демо-слой)

## Возможности
- Регистрация/логин, JWT access (15 мин) + refresh (30 дней) в HttpOnly-куке, ротация
- Создание коротких ссылок, редирект
- Аналитика: клики по дням, источники (Referer), топ ссылок
- Асинхронная обработка кликов (канал + воркеры, транзакция, UPSERT)
- Rate limiting по IP, CORS, Request ID, структурированные логи
- Метрики Prometheus, Swagger UI
- Unit + интеграционные тесты (Testcontainers), golangci-lint
- Docker Compose, CI/CD (GitHub Actions - Docker Hub)

## Архитектура
(кратко: cmd - internal/app - handlers - repository - database; кеш, воркеры, middleware)

## Быстрый старт (локально)
1. `cp .env.example .env` (или описать переменные)
2. `docker compose up -d --build`
3. Открыть:
   - API/Swagger: http://localhost:8080/swagger/index.html
   - Фронт (демо): http://localhost:8080/app/login.html
   - Метрики: http://localhost:8080/metrics
   - Prometheus: http://localhost:9090

## Документация
Полная документация — Swagger UI.

