# Weather Service API (Go + PostgreSQL)

REST API для управления пользователями, их городами и получения текущей погоды с сохранением истории запросов.

## Что делает сервис

- CRUD для пользователей.
- Добавление/удаление избранных городов пользователя.
- Получение текущей погоды по всем городам пользователя.
- Сохранение истории погодных запросов в PostgreSQL.
- Просмотр истории погоды с пагинацией и фильтром по городу.
- Swagger/OpenAPI документация.

## Стек

- Go `1.24.3`
- PostgreSQL
- Драйвер БД: `github.com/lib/pq`
- HTTP роутинг: стандартный `net/http` (`http.ServeMux`)

## Структура проекта

- `cmd/api/main.go` — точка входа приложения.
- `internal/adapter/http/` — роутер и HTTP-обработчики.
- `internal/service/` — бизнес-логика.
- `internal/adapter/repository/postgres/` — репозитории PostgreSQL.
- `internal/external/http/` — клиенты внешних API (геокодинг и погода).
- `internal/domain/` — доменные модели и интерфейсы репозиториев.
- `api/openapi.yaml` — OpenAPI спецификация.
- `migrations/init.sql` — SQL-инициализация схемы БД.

## Требования

- Установленный Go.
- Установленный PostgreSQL.
- Созданная база данных, например `weather_db`.

## Переменные окружения

- `DATABASE_URL` — строка подключения к PostgreSQL.

Если `DATABASE_URL` не задана, используется значение по умолчанию:

`postgres://postgres:postgres@localhost:5432/weather_db?sslmode=disable`

## Запуск миграции (init.sql)

В PowerShell:

```powershell
$env:PGPASSWORD="postgres"
psql -h localhost -p 5432 -U postgres -d weather_db -f .\migrations\init.sql
```

Проверка, что таблицы созданы:

```powershell
$env:PGPASSWORD="postgres"
psql -h localhost -p 5432 -U postgres -d weather_db -c "\dt"
```

## Запуск сервера

```powershell
go run .\cmd\api\main.go
```

Сервис стартует на `http://localhost:8080`.

## Документация API

- Swagger UI: `GET /docs`
- OpenAPI YAML: `GET /openapi.yaml`

Полный контракт API описан в `api/openapi.yaml`.

## Основные эндпоинты

### Пользователи

- `POST /users` — создать пользователя
- `GET /users` — получить список пользователей
- `GET /users/{id}` — получить пользователя по ID
- `PUT /users/{id}` — обновить пользователя
- `DELETE /users/{id}` — удалить пользователя

### Города пользователя

- `POST /users/{id}/cities` — добавить город
- `GET /users/{id}/cities` — список городов пользователя
- `DELETE /users/{id}/cities/{city_id}` — удалить город

### Погода

- `GET /users/{id}/weather` — текущая погода по всем городам пользователя
- `GET /users/{id}/weather/history?city=...&limit=...&offset=...` — история погоды

## Примечания

- Описания погодных кодов в сервисе переведены на русский (`internal/service/weather_service.go`).
- Если `GET /openapi.yaml` возвращает ошибку, проверьте корректность пути к файлу `api/openapi.yaml` относительно рабочей директории процесса.
