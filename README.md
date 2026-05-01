# Subscription Aggregator

REST-сервис для учета онлайн-подписок пользователей и подсчета суммарной стоимости за выбранный период.

## Стек

- Go 1.25
- PostgreSQL
- Docker Compose
- Swagger/OpenAPI: `docs/swagger.yaml`

## Запуск

```bash
cp .env.example .env
docker compose up --build
```

API будет доступен на `http://localhost:8080`.

## Эндпоинты

- `POST /subscriptions` - создать подписку
- `GET /subscriptions/{id}` - получить подписку
- `PUT /subscriptions/{id}` - обновить подписку
- `DELETE /subscriptions/{id}` - удалить подписку
- `GET /subscriptions` - список подписок
- `GET /subscriptions/total` - сумма подписок за период
- `GET /health` - healthcheck
- `GET /swagger.yaml` - Swagger-документация

## Пример создания

```bash
curl -X POST http://localhost:8080/subscriptions \
  -H 'Content-Type: application/json' \
  -d '{
    "service_name": "Yandex Plus",
    "price": 400,
    "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
    "start_date": "07-2025"
  }'
```

## Пример подсчета суммы

```bash
curl 'http://localhost:8080/subscriptions/total?period_start=07-2025&period_end=12-2025&user_id=60601fee-2bf1-4721-ae6f-7636e79a0cba&service_name=Yandex'
```

Периоды считаются по месяцам включительно. Если подписка за 400 рублей активна с `07-2025` по `09-2025`, то за этот период в сумму попадет `1200`.
