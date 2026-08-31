# Comment Tree Service

Backend-сервис древовидных комментариев на Go.

Приложение позволяет создавать комментарии и ответы произвольной вложенности, получать дерево комментариев, выполнять полнотекстовый поиск и удалять комментарий вместе со всем его поддеревом.

Для хранения данных используется **PostgreSQL**. Полнотекстовый поиск реализован с помощью `tsvector` и GIN-индекса, а удаление вложенных комментариев — через рекурсивный SQL-запрос `WITH RECURSIVE`.

## Возможности

* создание корневых комментариев;
* создание ответов на существующие комментарии;
* произвольная глубина вложенности;
* получение дерева комментариев;
* получение всех корневых деревьев;
* получение дерева от указанного родителя;
* пагинация;
* сортировка;
* полнотекстовый поиск;
* GIN-индекс для поиска;
* автоматическое обновление `search_vector` через PostgreSQL trigger;
* рекурсивное удаление комментария вместе со всеми потомками;
* PostgreSQL;
* Docker;
* Docker Compose;
* web-интерфейс;
* автоматизация через Makefile.

## Модель комментария

Комментарий содержит:

```text
id
parent_id
author
body
created_at
updated_at
children
```

Поле:

```text
parent_id
```

определяет родительский комментарий.

Для корневого комментария:

```text
parent_id = null
```

Для ответа:

```text
parent_id = ID родительского комментария
```

В API дочерние элементы возвращаются через:

```json
{
  "children": []
}
```

## Древовидная структура

Например:

```text
Комментарий #1
├── Ответ #2
│   ├── Ответ #4
│   └── Ответ #5
│       └── Ответ #7
└── Ответ #3
    └── Ответ #6
```

В базе данных структура хранится через self-reference:

```text
comments.parent_id → comments.id
```

При выдаче API сервис рекурсивно получает дочерние комментарии и формирует вложенную структуру `children`.

## Архитектура

```text
HTTP
 │
 ▼
Handler
 │
 ▼
Service
 │
 ▼
Repository
 │
 ▼
PostgreSQL
```

### Handler

HTTP-слой отвечает за:

* обработку HTTP-запросов;
* JSON;
* query parameters;
* URL parameters;
* HTTP status codes;
* преобразование ошибок приложения в HTTP-ответы.

### Service

Содержит бизнес-логику:

* валидацию автора;
* валидацию текста;
* проверку существования родителя;
* построение дерева;
* рекурсивную загрузку дочерних комментариев;
* нормализацию пагинации;
* удаление комментариев;
* поиск.

### Repository

Отвечает за взаимодействие с PostgreSQL:

* `INSERT`;
* `SELECT`;
* получение дочерних комментариев;
* получение корневых комментариев;
* пагинацию;
* сортировку;
* полнотекстовый поиск;
* рекурсивное удаление поддерева.

## Создание дерева

При запросе дерева сначала загружаются комментарии текущего уровня.

Затем для каждого комментария рекурсивно запрашиваются его дочерние элементы:

```text
Comment
   │
   ├── Child
   │      │
   │      └── Child
   │
   └── Child
```

Результат формируется в Go как вложенная структура:

```go
type Comment struct {
	ID        int64
	ParentID  *int64
	Author    string
	Body      string
	CreatedAt time.Time
	UpdatedAt time.Time
	Children  []Comment
}
```

## REST API

| Метод    | Endpoint           | Назначение                         |
| -------- | ------------------ | ---------------------------------- |
| `GET`    | `/`                | web-интерфейс                      |
| `POST`   | `/comments`        | создать комментарий                |
| `GET`    | `/comments`        | получить дерево комментариев       |
| `GET`    | `/comments/all`    | получить все корневые деревья      |
| `POST`   | `/comments/search` | полнотекстовый поиск               |
| `DELETE` | `/comments/:id`    | удалить комментарий и его потомков |

## Создание комментария

```http
POST /comments
Content-Type: application/json
```

### Корневой комментарий

```json
{
  "author": "Semyon",
  "body": "Первый комментарий"
}
```

### Ответ на комментарий

```json
{
  "parent_id": 1,
  "author": "Alex",
  "body": "Ответ на первый комментарий"
}
```

Если указанный `parent_id` не существует, сервис возвращает ошибку.

Также проверяется:

* `author` не должен быть пустым;
* `body` не должен быть пустым.

## Получение комментариев

```http
GET /comments
```

По умолчанию используются:

```text
page = 1
limit = 10
```

Максимальный `limit`:

```text
100
```

### Получение дочернего дерева

Можно указать родительский комментарий:

```http
GET /comments?parent=10
```

В этом случае сервис получает комментарии, непосредственно находящиеся под указанным родителем, и рекурсивно формирует их дочерние деревья.

## Получение всех деревьев

```http
GET /comments/all
```

Возвращает корневые комментарии вместе со всеми загруженными потомками.

Поддерживается пагинация корневого уровня:

```http
GET /comments/all?page=2&limit=20
```

## Пагинация

Поддерживаются параметры:

| Параметр | Назначение           |
| -------- | -------------------- |
| `page`   | номер страницы       |
| `limit`  | количество элементов |

Например:

```http
GET /comments/all?page=1&limit=20
```

Для некорректных значений сервис нормализует параметры.

Значение `limit` ограничено максимумом:

```text
100
```

## Сортировка

Поддерживаются:

```text
sort_by=created_at
sort_by=updated_at
```

и направления:

```text
order=asc
order=desc
```

Например:

```http
GET /comments/all?sort_by=updated_at&order=asc
```

По умолчанию используется:

```text
sort_by=created_at
order=desc
```

Набор допустимых полей сортировки ограничен в repository layer, поэтому значение пользователя не подставляется в `ORDER BY` без проверки.

## Полнотекстовый поиск

Endpoint:

```http
POST /comments/search
Content-Type: application/json
```

Пример:

```json
{
  "query": "golang postgres"
}
```

Можно использовать пагинацию и сортировку:

```http
POST /comments/search?page=1&limit=20&sort_by=created_at&order=desc
```

Поиск выполняется по:

```text
author
body
```

## PostgreSQL Full-Text Search

Для каждого комментария хранится:

```text
search_vector tsvector
```

По нему создан GIN-индекс:

```sql
CREATE INDEX idx_comments_search_vector
ON comments
USING GIN(search_vector);
```

Для поиска используется:

```sql
search_vector @@ plainto_tsquery('simple', $1)
```

Это позволяет использовать встроенный механизм полнотекстового поиска PostgreSQL вместо перебора всех строк приложения.

## Автоматическое обновление Search Vector

Для автоматического формирования поискового индекса используется PostgreSQL trigger.

Перед `INSERT` или `UPDATE` выполняется:

```sql
to_tsvector(
    'simple',
    coalesce(author, '') || ' ' || coalesce(body, '')
)
```

Таким образом, Go-приложению не требуется самостоятельно синхронизировать `search_vector` после изменения комментария.

## Удаление поддерева

```http
DELETE /comments/10
```

Удаляется не только комментарий `10`, но и все его потомки.

Для поиска всего поддерева используется recursive CTE:

```sql
WITH RECURSIVE subtree AS (
    SELECT id
    FROM comments
    WHERE id = $1

    UNION ALL

    SELECT c.id
    FROM comments c
    INNER JOIN subtree s ON c.parent_id = s.id
)
DELETE FROM comments
WHERE id IN (SELECT id FROM subtree);
```

Например:

```text
1
├── 2
│   ├── 4
│   └── 5
└── 3
```

При удалении:

```text
2
```

будут удалены:

```text
2
4
5
```

Комментарий `1` и ветка `3` останутся.

## Структура базы данных

Основная таблица:

```text
comments
```

Содержит:

```text
id
parent_id
author
body
created_at
updated_at
search_vector
```

Для ускорения запросов созданы индексы по:

```text
parent_id
created_at
search_vector
```

Для `search_vector` используется GIN.

## Структура проекта

```text
.
├── cmd
│   └── comment-tree
│       └── main.go
│
├── configs
│   └── config.yaml
│
├── internal
│   ├── config
│   ├── dto
│   ├── handler
│   ├── model
│   ├── repository
│   ├── service
│   └── transport
│
├── migrations
│   ├── 001_init.up.sql
│   └── 002_search_trigger.up.sql
│
├── static
├── Dockerfile
├── docker-compose.yml
├── Makefile
├── go.mod
└── go.sum
```

## Запуск

### Клонирование

```bash
git clone https://github.com/MarmulevSemyon/comment-tree-service.git
cd comment-tree-service
```

## Запуск через Docker Compose

Рекомендуемый вариант:

```bash
make docker-up
```

Перед запуском Makefile выполняет:

```text
fmt → vet → build
```

После этого выполняется:

```bash
docker compose up --build -d
```

Запускаются:

* PostgreSQL;
* Comment Tree Service.

PostgreSQL имеет health check, а приложение запускается после готовности базы.

SQL-файлы из:

```text
migrations/
```

монтируются в:

```text
/docker-entrypoint-initdb.d
```

и применяются PostgreSQL при первоначальном создании базы.

Сервис доступен:

```text
http://localhost:8080
```

## Просмотр логов

```bash
make docker-logs
```

## Остановка

```bash
make docker-down
```

## Перезапуск

```bash
make docker-restart
```

Текущая команда выполняет:

```bash
docker compose down
docker compose up --build -d
```

PostgreSQL volume при этом **не удаляется**, поэтому данные сохраняются.

## Локальный запуск

```bash
make run
```

Команда выполняет:

```bash
go run ./cmd/comment-tree
```

По умолчанию локальная конфигурация ожидает PostgreSQL по адресу:

```text
localhost:5432
```

## Сборка

```bash
make build
```

Команда создаёт бинарный файл:

```text
bin/comment-tree
```

## Проверка качества кода

### Форматирование

```bash
make fmt
```

Выполняет:

```bash
gofmt -w ./cmd ./internal
```

### Go Vet

```bash
make vet
```

Перед `go vet` автоматически выполняется `make fmt`.

### Линтер

```bash
make lint
```

После исправления Makefile команда запускает:

```bash
golint ./...
```

Если `golint` не установлен:

```bash
go install golang.org/x/lint/golint@latest
```

## Основные команды Makefile

| Команда               | Назначение                               |
| --------------------- | ---------------------------------------- |
| `make run`            | локальный запуск приложения              |
| `make build`          | сборка бинарного файла                   |
| `make fmt`            | форматирование Go-кода                   |
| `make vet`            | форматирование + `go vet`                |
| `make lint`           | форматирование + `go vet` + `golint`     |
| `make docker-up`      | проверки, сборка и запуск Docker Compose |
| `make docker-down`    | остановка Docker Compose                 |
| `make docker-logs`    | просмотр логов                           |
| `make docker-restart` | перезапуск Docker Compose                |
| `make clean`          | удаление бинарных файлов                 |

## Очистка

```bash
make clean
```

Удаляет:

```text
bin/
```

## Использованные технологии

* **Go**
* **PostgreSQL**
* **REST API**
* **HTTP**
* **JSON**
* **SQL**
* **Recursive CTE**
* **PostgreSQL Full-Text Search**
* **tsvector**
* **GIN Index**
* **PostgreSQL Triggers**
* **Docker**
* **Docker Compose**
* **Makefile**
* **WB Framework**

## Демонстрируемые навыки

### Backend-разработка на Go

Организация backend-приложения с разделением ответственности между:

```text
transport
handler
service
repository
model
dto
```

### Древовидные структуры данных

Работа с self-referencing моделью данных:

```text
comment.parent_id → comment.id
```

и преобразование плоских записей базы данных во вложенную структуру Go.

### Рекурсия

Рекурсивное построение дерева комментариев произвольной глубины.

### PostgreSQL

Практическая работа с:

* SQL;
* self-referencing foreign keys;
* indexes;
* pagination;
* sorting;
* full-text search;
* triggers;
* recursive CTE.

### Recursive CTE

Использование:

```sql
WITH RECURSIVE
```

для поиска и удаления целого поддерева одним SQL-запросом.

### Full-Text Search

Реализация полнотекстового поиска средствами PostgreSQL:

```text
tsvector
plainto_tsquery
GIN
```

### Database Triggers

Автоматическое обновление поискового вектора при создании или изменении комментария.

### Индексы PostgreSQL

Использование индексов для ускорения:

* поиска дочерних комментариев;
* сортировки по времени;
* полнотекстового поиска.

### Pagination

Реализация:

```text
page
limit
offset
```

с ограничением максимального размера страницы.

### Безопасная динамическая сортировка

Пользователь может выбрать поле и направление сортировки, но repository разрешает только заранее определённые значения.

### REST API

Реализация:

* `GET`;
* `POST`;
* `DELETE`;
* JSON request/response;
* query parameters;
* URL parameters;
* HTTP status codes;
* error responses.

### Repository Pattern

Изоляция SQL и PostgreSQL-логики в repository layer.

### Dependency Injection

Передача зависимостей:

```text
repository → service → handler → transport
```

через конструкторы.

### Docker

Контейнеризация Go-приложения.

### Docker Compose

Оркестрация приложения и PostgreSQL с health check и автоматической инициализацией схемы.

### Makefile

Автоматизация:

* форматирования;
* статического анализа;
* линтинга;
* сборки;
* запуска;
* управления Docker Compose.

## История проекта

Проект разработан в рамках программы подготовки Go-разработчиков **WB Tech**.

Основная цель проекта — практическая работа с древовидными структурами данных, PostgreSQL, рекурсией, полнотекстовым поиском, Recursive CTE и построением REST API.
