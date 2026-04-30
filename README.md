# SalesTracker

Сервис учёта финансовых записей (доход/расход) с CRUD и агрегированной аналитикой: сумма, среднее, количество, медиана и 90-й перцентиль за период, с группировкой по дням/неделям/месяцам/категориям и экспортом в CSV.

## Архитектура

```
webserver — HTTP API + веб-интерфейс (Gin)
PostgreSQL — хранилище записей
```

Чистая архитектура: `domain → application → infrastructure → cmd`.
Доменный слой разбит на `entities`, `repository` (интерфейсы), `service` (интерфейсы).

## API

| Метод | Путь | Описание |
|---|---|---|
| `POST` | `/items` | Создать запись |
| `GET` | `/items` | Список с фильтрами (`from`, `to`, `type`, `category`) и сортировкой (`sort`, `order`) |
| `PUT` | `/items/{id}` | Обновить запись |
| `DELETE` | `/items/{id}` | Удалить запись |
| `GET` | `/analytics` | Сводка: `sum`, `avg`, `count`, `median`, `p90` за период |
| `GET` | `/analytics/grouped` | То же с группировкой (`group_by=day\|week\|month\|category`) |
| `GET` | `/export` | Выгрузка записей в CSV |

OpenAPI-спецификация: [`api/web-server.yaml`](api/web-server.yaml)

## Аналитика и SQL

Медиана и 90-й перцентиль считаются в SQL через **CTE + оконные функции + JOIN** (`ROW_NUMBER()`, `COUNT() OVER`), как разрешает ТЗ. Логика: отсортировать значения, медиана — средний ряд(ы), `p90` — ряд `CEIL(0.9 * n)`. Все фильтры передаются параметрами (`$1..$n`) — конкатенации строк нет, инъекции исключены. Динамический `ORDER BY` и выражение группировки берутся из белого списка в Go (не из пользовательского ввода).

Чтение строк в структуры — через `pgx.CollectRows` + `pgx.RowToStructByName` поверх инфраструктурных DTO (теги `db:"..."`), домен остаётся без зависимостей от БД.

## Запуск

```bash
cp .env.example .env
make up
```

Откроется на [http://localhost:8080](http://localhost:8080).

Остановка:

```bash
make down
```

## Разработка

```bash
make format       # fmt + vet + lint
make gen          # перегенерация из OpenAPI-спеки + моки
make migrate-up   # применить миграции
make test         # go test -race ./...
```
