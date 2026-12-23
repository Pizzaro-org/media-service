# Pizzaro Media Service

Внутренний сервис хранения изображений в S3. Ключи доступа передаются только серверу.

- cmd/api — запуск HTTP-сервера на порту 8080.
- internal/server — проверка Bearer-токена SERVICE_TOKEN для /api/ и ограничение тела запроса до 10 MiB.
- GET /health и GET /ready — публичные проверки состояния процесса.

## Запуск

Задайте переменную SERVICE_TOKEN и выполните go run ./cmd/api.

Для сборки контейнера выполните docker build -t pizzaro/media-service:local . Передайте SERVICE_TOKEN контейнеру через окружение.

internal/storage создаёт клиент S3 с подписью SigV4. /ready проверяет доступ к бакету. Для SeaweedFS задайте S3_ENDPOINT=http://seaweedfs-all-in-one.pizzaro.svc:8333, S3_REGION=us-east-1, S3_PATH_STYLE=true, S3_BUCKET=pizzaro-files. AWS_ACCESS_KEY_ID и AWS_SECRET_ACCESS_KEY берите из pizzaro-s3-files.

Для Yandex Object Storage перенесите объекты с исходными ключами, смените endpoint на https://storage.yandexcloud.net, регион на ru-central1, имя бакета и ключи доступа.

## Изображения

internal/media обслуживает запросы Next.js. На сервере сайта задайте MEDIA_SERVICE_URL и MEDIA_SERVICE_TOKEN со значением SERVICE_TOKEN.

- POST /api/upload принимает multipart-поле file (JPEG, PNG, GIF, WebP) и создаёт объект в temp-uploads/.
- POST /api/media/promote принимает JSON с полем url, копирует объект в uploads/ и удаляет временный экземпляр.
- GET /api/media/{scope}/{filename} возвращает содержимое объекта через сервер сайта.
- POST /api/cleanup-temp удаляет временные изображения старше суток.

В каталоге храните относительный путь /api/media/uploads/{filename}. Файлы из прежней локальной папки public автоматически не переносятся.
