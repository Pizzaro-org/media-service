# Pizzaro Media Service

Каркас внутреннего сервиса управления медиафайлами. Предметные маршруты и хранилище пока не подключены.

- cmd/api — запуск HTTP-сервера на порту 8080.
- internal/server — проверка Bearer-токена SERVICE_TOKEN для /api/ и ограничение тела запроса до 10 MiB.
- GET /health и GET /ready — публичные проверки состояния процесса.

## Запуск

Задайте переменную SERVICE_TOKEN и выполните go run ./cmd/api.

Для сборки контейнера выполните docker build -t pizzaro/media-service:local . Передайте SERVICE_TOKEN контейнеру через окружение.
