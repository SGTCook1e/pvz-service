# PVZService

Backend-сервис учёта пунктов выдачи заказов (ПВЗ): приёмки, товары, отчёты.

REST API реализован по спецификации `task/swagger.yaml`.

## Технологии

- Go 1.26, стандартный `net/http` (ServeMux 1.22+ с паттернами методов/путей)
- PostgreSQL 16 (драйвер `pgx` через `database/sql`)
- Миграции `golang-migrate` (файлы вшиты в бинарник через `go:embed`, применяются автоматически при старте)
- JWT (HS256) для авторизации, роли `employee` / `moderator`
- Docker / Docker Compose

## Запуск локально (для разработки)

1. Поднять только базу:

   ```bash
   docker compose up -d postgresql
   ```

   Postgres доступен на `localhost:5433` (порт 5432 занят другим проектом).

2. Создать конфигурацию из примера:

   ```bash
   cp .env.example .env
   ```

   и при необходимости поменять `JWT_SECRET`.

3. Запустить сервер:

   ```bash
   go run ./cmd/server
   ```

   Сервер слушает порт `:8080`. Миграции применятся автоматически при первом старте.

## Запуск в Docker (postgres + сервер)

```bash
docker compose up --build
```

- сервер: `http://localhost:8080`
- внутри docker-сети сервер ходит в БД по адресу `postgresql:5432` (имя сервиса, внутренний порт) — этот URL уже задан в `docker-compose.yml`, `.env` для этого не нужен.
- `JWT_SECRET` подставляется из `.env` через `${JWT_SECRET}`.

## Примеры запросов

Получить токен модератора и сотрудника:

```bash
curl -X POST http://localhost:8080/dummyLogin \
  -H "Content-Type: application/json" \
  -d '{"role":"moderator"}'

curl -X POST http://localhost:8080/dummyLogin \
  -H "Content-Type: application/json" \
  -d '{"role":"employee"}'
```

Создать ПВЗ (moderator):

```bash
curl -X POST http://localhost:8080/pvz \
  -H "Authorization: Bearer <moderator_token>" \
  -H "Content-Type: application/json" \
  -d '{"city":"Москва"}'
```

Создать приёмку (employee):

```bash
curl -X POST http://localhost:8080/receptions \
  -H "Authorization: Bearer <employee_token>" \
  -H "Content-Type: application/json" \
  -d '{"pvzId":"<pvz_uuid>"}'
```

Добавить товары (employee):

```bash
curl -X POST http://localhost:8080/products \
  -H "Authorization: Bearer <employee_token>" \
  -H "Content-Type: application/json" \
  -d '{"pvzId":"<pvz_uuid>","type":"электроника"}'
```

Удалить последний товар (employee):

```bash
curl -X POST http://localhost:8080/pvz/<pvz_uuid>/delete_last_product \
  -H "Authorization: Bearer <employee_token>"
```

Закрыть приёмку (employee):

```bash
curl -X POST http://localhost:8080/pvz/<pvz_uuid>/close_last_reception \
  -H "Authorization: Bearer <employee_token>"
```

Получить список ПВЗ с пагинацией и фильтром по датам (employee/moderator):

```bash
curl "http://localhost:8080/pvz?page=1&limit=10&startDate=2026-01-01T00:00:00Z&endDate=2026-12-31T23:59:59Z" \
  -H "Authorization: Bearer <employee_token>"
```

## Эндпоинты

| Метод | Путь | Роли | Описание |
|-------|------|------|----------|
| POST | `/dummyLogin` | без авторизации | выдать тестовый JWT |
| POST | `/pvz` | moderator | создать ПВЗ (город: Москва, Санкт-Петербург, Казань) |
| GET | `/pvz` | employee, moderator | список ПВЗ (page/limit, startDate/endDate) |
| POST | `/receptions` | employee | создать приёмку |
| POST | `/products` | employee | добавить товар (электроника, одежда, обувь) |
| POST | `/pvz/{pvzId}/delete_last_product` | employee | удалить последний добавленный товар (LIFO) |
| POST | `/pvz/{pvzId}/close_last_reception` | employee | закрыть открытую приёмку |

## Тесты

Unit-тесты и интеграционный тест БД. Интеграционный тест требует поднятый Postgres.

```bash
# unit
go test ./...

# интеграционный (postgres на 5433 должен быть поднят, см. .env.example)
go test ./... -cover -run Integration
```

Требование задания — покрытие не менее 75%.

## Вопросы и принятые решения

- **Порт БД**: локально 5433, потому что 5432 занят другим учебным проектом. Внутри docker-сети используется внутренний порт 5432.
- **Статус-коды**: 201 при создании ПВЗ/приёмки/товара, 200 при закрытии приёмки и удалении товара (как в спецификации).
- **Пагинация**: `page` ≥ 1, `limit` от 1 до 30, по умолчанию 10.
- **Гонка при создании приёмки**: проверка «нет открытой приёмки» выполняется SELECT-ом внутри транзакции. При двух одновременных запросах теоретически возможна гонка (оба могут пройти проверку до INSERT). Полное решение — частичный уникальный индекс `CREATE UNIQUE INDEX ... ON receptions(pvz_id) WHERE status = 'in_progress'`, но в рамках тестового задания оставлено текущее решение с транзакцией.
- **LIFO-удаление товара**: `ORDER BY date_time DESC` — удаляется последний добавленный товар.
- **N+1 в `ListPVZ`**: запрос приёмок/товаров отдельными запросами на каждый ПВЗ. Осознанный компромисс для тестового масштаба данных.
- **Миграции**: файлы вшиты в бинарник (`go:embed`) и применяются автоматически при старте сервера — не требуется ручной запуск.
- **Авторизация**: JWT HS256, секрет берётся из переменной окружения `JWT_SECRET`. `dummyLogin` выдаёт токены для тестирования.
