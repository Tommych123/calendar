````md
# Calendar API

HTTP-сервис календаря с:
- CRUD событиями
- выборками событий за день/неделю/месяц
- асинхронным логированием (через канал + отдельная горутина)
- фоновым архиватором (каждые X минут переносит старые события в архив)
- воркером напоминаний (при создании/обновлении события с напоминанием — задача кладётся в канал; воркер ждёт время и отправляет напоминание в лог)

## Запуск

```bash
go run cmd/server/main.go -port=8080
````

### Флаги

```bash
# как часто архивировать
-archive_every=5m

# архивировать события старше N дней
-archive_retention_days=30
```

Пример:

```bash
go run cmd/server/main.go -port=9090 -archive_every=1m -archive_retention_days=7
```

## Endpoints

### POST /create_event

Создание события (простой формат)

```bash
curl -X POST http://localhost:8080/create_event \
  -H "Content-Type: application/json" \
  -d '{"user_id": 1, "date": "2024-12-31", "title": "Новый год"}'
```

Создание события с временем и напоминанием

```bash
curl -X POST http://localhost:8080/create_event \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": 1,
    "title": "Встреча",
    "start_at": "2026-02-17T12:00:00+01:00",
    "has_reminder": true,
    "remind_at": "2026-02-17T11:55:00+01:00"
  }'
```

Если указан `start_at`, то поле `date` вычисляется автоматически из `start_at` (YYYY-MM-DD), чтобы выборки day/week/month работали корректно.

### POST /update_event

Обновить событие

```bash
curl -X POST http://localhost:8080/update_event \
  -H "Content-Type: application/json" \
  -d '{"id": 1, "title": "Обновлённое событие"}'
```

Обновить напоминание

```bash
curl -X POST http://localhost:8080/update_event \
  -H "Content-Type: application/json" \
  -d '{"id": 1, "has_reminder": true, "remind_at": "2026-02-17T11:50:00+01:00"}'
```

Отключить напоминание

```bash
curl -X POST http://localhost:8080/update_event \
  -H "Content-Type: application/json" \
  -d '{"id": 1, "has_reminder": false}'
```

### POST /delete_event

Удаление события

```bash
curl -X POST http://localhost:8080/delete_event \
  -H "Content-Type: application/json" \
  -d '{"id": 1}'
```

### GET /events_for_day

События за день

```bash
curl "http://localhost:8080/events_for_day?user_id=1&date=2024-12-31"
```

### GET /events_for_week

События за неделю

```bash
curl "http://localhost:8080/events_for_week?user_id=1&date=2024-12-31"
```

### GET /events_for_month

События за месяц

```bash
curl "http://localhost:8080/events_for_month?user_id=1&date=2024-12-01"
```

### GET /health

Проверка работоспособности

```bash
curl http://localhost:8080/health
```

## Формат ответов

Успех:

```json
{"result":"..."}
```

Ошибка:

```json
{"error":"описание"}
```

## Напоминания

Напоминания "шлются" в лог (stdout) асинхронно воркером:

* `[REMINDER] scheduled ...` — запланировано
* `[REMINDER] FIRE ...` — напоминание сработало

## Тесты

Unit-тесты бизнес-логики и воркеров:

```bash
go test ./... -v
```

Скрипт проверки API (порт 8080):

```bash
./test_endpoints.sh
```