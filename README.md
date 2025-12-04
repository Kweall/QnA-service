# Q&A Service

Сервис для хранения вопросов и пользовательских ответов.
Работает через HTTP API, использует PostgreSQL и GORM, содержит миграции (goose), логирование. Покрыт тестами.

## Возможности сервиса

Сервис предоставляет REST API для:

* создания/получения/удаления вопросов,
* добавления и получения ответов,
* каскадного удаления ответов при удалении вопроса,

## Основные сущности

### **Question**

| Поле       | Тип      | Описание       |
| ---------- | -------- | -------------- |
| id         | int      | первичный ключ |
| text       | string   | текст вопроса  |
| created_at | datetime | время создания |

### **Answer**

| Поле        | Тип      | Описание                        |
| ----------- | -------- | ------------------------------- |
| id          | int      | первичный ключ                  |
| question_id | int      | ссылка на Question (FK)         |
| user_id     | string   | ID пользователя (UUID) |
| text        | string   | текст ответа                    |
| created_at  | datetime | время создания                  |

## API

### **Вопросы**

| Метод  | URL             | Описание                      |
| ------ | --------------- | ----------------------------- |
| GET    | /questions/     | Получить список всех вопросов |
| POST   | /questions/     | Создать новый вопрос          |
| GET    | /questions/{id} | Получить вопрос и его ответы  |
| DELETE | /questions/{id} | Удалить вопрос и все ответы   |

### **Ответы**

| Метод  | URL                      | Описание       |
| ------ | ------------------------ | -------------- |
| POST   | /questions/{id}/answers/ | Добавить ответ |
| GET    | /answers/{id}            | Получить ответ |
| DELETE | /answers/{id}            | Удалить ответ  |

## Логика работы

* Нельзя создать ответ к несуществующему вопросу.
* Один пользователь может оставить любое количество ответов.
* При удалении вопроса все ответы удаляются каскадно.
* Используется GORM + PostgreSQL.
* Миграции выполняются через goose.
* Приложение завернуто в Docker и запускается через docker-compose.

---

# Архитектура проекта

```
/cmd/server       — точка входа (main.go)
/internal
    /handlers     — HTTP-хендлеры
    /service      — бизнес-логика (интерфейсы и реализация)
    /repo         — работа с БД (GORM)
    /models       — модели Question и Answer
    /logger       — обертка логирования
/migrations       — миграции для goose
Dockerfile
docker-compose.yml
.env.example (локальная конфигурация)
```

---

# База данных (PostgreSQL + goose)

## Миграции

Пример миграции:

```sql
-- +goose Up
BEGIN;

CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS questions (
  id SERIAL PRIMARY KEY,
  text TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS answers (
  id SERIAL PRIMARY KEY,
  question_id INT NOT NULL REFERENCES questions(id) ON DELETE CASCADE,
  user_id UUID NOT NULL DEFAULT gen_random_uuid(),
  text TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

COMMIT;

-- +goose Down
BEGIN;

DROP TABLE IF EXISTS answers;
DROP TABLE IF EXISTS questions;

COMMIT;
```

# Запуск через Docker Compose

## 1. Создайте `.env`:

```
DATABASE_DSN=host=db user=postgres password=postgres dbname=postgres port=5432 sslmode=disable
PORT=8080
LOG_LEVEL=info
```

## 2. Запустите:

```bash
docker-compose up --build
```

### Сервис будет доступен по адресу:

[http://localhost:8080](http://localhost:8080)

# Примеры запросов

### **Создать вопрос**

```bash
curl -X POST http://localhost:8080/questions/ \
  -H "Content-Type: application/json" \
  -d '{"text": "У вас воровали деньги палочкми в Китае?"}'
```

### **Получить список всех вопросов**

```bash
curl -X GET http://localhost:8080/questions/
```

### **Получить вопрос и все ответы на него**

```bash
curl -X GET http://localhost:8080/questions/1
```

### **Удалить вопрос и все ответы на него**

```bash
curl -X DELETE http://localhost:8080/questions/1
```

### **Создать ответ**

```bash
curl -X POST http://localhost:8080/questions/1/answers/ \
  -H "Content-Type: application/json" \
  -d '{"user_id": "87fd7d0b-3daf-4ff9-8193-286048f2f60a", "text": "Да, и не один раз"}'
```

### **Получить ответ по id**

```bash
curl -X GET http://localhost:8080/answers/1
```

### **Удалить ответ по id**

```bash
curl -X DELETE http://localhost:8080/answers/1
```

# Тестирование

Запуск всех тестов:

```bash
go test ./... -v
```

# Логирование

Используется кастомный интерфейс `logger.Logger` с методами:

* `Info`, `Error`, `Warn`, `Success`, `WithWorker`.

Логируется каждый запрос вне зависимости от того, валидный он или нет.