# Subscriptions Service

REST API для управления подписками пользователей.  
Стек: **Go**, **PostgreSQL**, **Docker**, **Swagger**.

## Возможности
- CRUD-операции над подписками.
- Подсчёт суммарной стоимости подписок за период с фильтрацией.
- Хранение данных в PostgreSQL.
- Миграции БД.
- Docker-контейнеризация.
- Swagger-документация.
- Структурированное логирование.

## Запуск

### Локально
1. **Клонируйте репозиторий**  
   ```bash
   git clone https://github.com/Korolyov/subscriptions-service.git
   cd subscriptions-service
   ```

2. **Скопируйте файл с переменными окружения**  
   ```bash
   cp .env.example .env
   ```
   При необходимости отредактируйте `.env` (например, укажите пароль БД).

3. **Запустите PostgreSQL** (если нет локальной БД)  
   ```bash
   docker run --name subscriptions-postgres \
     -e POSTGRES_PASSWORD=postgres \
     -e POSTGRES_DB=subscriptions \
     -p 5432:5432 \
     -d postgres:15
   ```

4. **Установите утилиту migrate**  
   ```bash
   go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
   ```

5. **Примените миграции**  
   ```bash
   migrate -path migrations -database "postgres://postgres:postgres@localhost:5432/subscriptions?sslmode=disable" up
   ```

6. **Запустите сервис**  
   ```bash
   go run cmd/server/main.go
   ```
   Сервер будет доступен по адресу `http://localhost:8080`.

### Через Docker Compose
1. **Запустите контейнеры**  
   ```bash
   docker-compose up --build
   ```
   Поднимутся PostgreSQL и само приложение.

2. **Примените миграции внутри контейнера**  
   ```bash
   docker-compose exec app sh
   ```
   Внутри контейнера выполните:
   ```bash
   migrate -path /migrations -database "postgres://postgres:postgres@postgres:5432/subscriptions?sslmode=disable" up
   exit
   ```
   > Если `migrate` не установлен в контейнере, выполните миграции с хоста, указав `localhost` и проброшенный порт 5432.

После этих шагов сервис готов к работе.

---

## API Endpoints

| Метод | Путь                        | Описание                          |
|-------|-----------------------------|-----------------------------------|
| POST  | `/subscriptions`            | Создать новую подписку            |
| GET   | `/subscriptions/{id}`       | Получить подписку по ID           |
| PUT   | `/subscriptions/{id}`       | Обновить подписку                  |
| DELETE| `/subscriptions/{id}`       | Удалить подписку                   |
| GET   | `/subscriptions`            | Список всех подписок               |
| GET   | `/subscriptions/total-cost` | Стоимость подписок за период       |

## Примеры запросов

### Создание подписки
```bash
curl -X POST http://localhost:8080/subscriptions \
  -H "Content-Type: application/json" \
  -d '{
    "service_name": "Yandex Plus",
    "price": 400,
    "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
    "start_date": "2025-07-01T00:00:00Z"
  }'
```

### Получение подписки по ID
```bash
curl http://localhost:8080/subscriptions/60601fee-2bf1-4721-ae6f-7636e79a0cba
```

### Обновление подписки
```bash
curl -X PUT http://localhost:8080/subscriptions/60601fee-2bf1-4721-ae6f-7636e79a0cba \
  -H "Content-Type: application/json" \
  -d '{
    "service_name": "Yandex Plus (updated)",
    "price": 500,
    "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
    "start_date": "2025-07-01T00:00:00Z"
  }'
```

### Удаление подписки
```bash
curl -X DELETE http://localhost:8080/subscriptions/60601fee-2bf1-4721-ae6f-7636e79a0cba
```

### Список всех подписок
```bash
curl http://localhost:8080/subscriptions
```

### Подсчёт стоимости за период (июль–август 2025) с фильтром по пользователю
```bash
curl "http://localhost:8080/subscriptions/total-cost?start_month=07-2025&end_month=08-2025&user_id=60601fee-2bf1-4721-ae6f-7636e79a0cba"
```

## Переменные окружения

Все настройки задаются через переменные окружения или файл `.env`.  
Пример `.env.example`:

```
SERVER_PORT=8080
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=subscriptions
DB_SSLMODE=disable
SHUTDOWN_TIMEOUT=5s
READ_HEADER_TIMEOUT=5s
```

## Миграции

Миграции хранятся в папке `migrations`. Используется [golang-migrate](https://github.com/golang-migrate/migrate).

**Создать новую миграцию:**
```bash
migrate create -ext sql -dir migrations -seq <migration_name>
```

**Применить все миграции:**
```bash
migrate -path migrations -database "postgres://postgres:postgres@localhost:5432/subscriptions?sslmode=disable" up
```

**Откатить последнюю миграцию:**
```bash
migrate -path migrations -database "postgres://postgres:postgres@localhost:5432/subscriptions?sslmode=disable" down 1
```

## Swagger документация

После генерации (команда `swag init -g cmd/server/main.go -o docs`) документация доступна по адресу:
```
http://localhost:8080/swagger/
```

Интерактивная Swagger UI позволит тестировать API прямо из браузера.