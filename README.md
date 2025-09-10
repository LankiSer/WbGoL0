# L0 — сервис заказов

Минимальный сервис: хранение заказов в PostgreSQL, кэш в памяти, HTTP-эндпоинт для получения заказа, опционально — потребление заказов из Kafka/Redpanda.

## Быстрый старт (Docker Compose)

1. Установите Docker и Docker Compose
2. В корне проекта выполните:

```
docker compose up --build
```

- HTTP: http://localhost:8081
- Получение заказа: GET http://localhost:8081/order/{order_uid}
- Статика: http://localhost:8081/

По умолчанию база будет проинициализирована тестовым заказом из `backend/model.json` (или из переменной окружения `SEED_ORDER_JSON`).

## Переменные окружения приложения

- `DB_HOST` (по умолчанию `localhost` при локальном запуске, в compose — `postgres`)
- `DB_PORT` (по умолчанию `5432`)
- `DB_USER` (по умолчанию `postgres`)
- `DB_PASSWORD` (по умолчанию `password`, в compose — `postgres`)
- `DB_NAME` (по умолчанию `l0_db`)
- `KAFKA_BROKERS` (опционально, напр. `redpanda:9092`)
- `KAFKA_TOPIC` (опционально, напр. `orders`)
- `KAFKA_GROUP` (опционально, напр. `l0-group`)
- `SEED_ORDER_JSON` (опционально: JSON заказа для первичного наполнения)

## Локальный запуск без Docker

1. Поднимите PostgreSQL и создайте БД `l0_db`
2. Экспортируйте переменные окружения подключения к БД
3. Запустите приложение:

```
go run ./backend
```

Сервис поднимется на `:8081`. При первом запуске таблица `orders` создастся автоматически, и, если она пуста, будет добавлен тестовый заказ из `backend/model.json` или `SEED_ORDER_JSON`.

## Проверка

- Откройте `backend/model.json` и возьмите `order_uid`
- Запросите: `GET http://localhost:8081/order/{order_uid}` — должен вернуться JSON заказа

## Kafka (опционально)

Redpanda поднимается в docker-compose. Для потребления сообщений задайте переменные `KAFKA_BROKERS`, `KAFKA_TOPIC`, `KAFKA_GROUP`. Сообщения должны быть валидным JSON и содержать поле `order_uid`.
