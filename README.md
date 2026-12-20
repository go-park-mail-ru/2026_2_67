# 2026_2_67
Backend репозиторий команды 67. Проект Ozon

# Ссылка на проект

[ТЫК](http://161.104.105.150)

# Документация

- [Документация Backend API](backend/docs/README.md)
- [Документация базы данных](db/docs/README.md)

# Сборка в Docker с docker-compose.

## Настройка окружения
Создайте файл `.env` в корневой директории проекта, по примеру из `.env.example`. Заполните его.

## docker compose

Соберите и запустите контейнеры:
```bash
# поднимает nginx, auth, catalog, order, onlineconf, БД, хранилище и миграции.
docker compose up --build -d
# добавляет в хранилище начальные медиа.
docker compose --profile tools run --rm media
```

Ограничение прав PostgreSQL по сервисам описано в `db/docs/database_isolation.md`. Оно включается отдельно через `DB_ISOLATION_ENABLED=true`; сервис `order` намеренно не переводится на отдельную роль до миграции его кода.

## API через nginx

Сервис `app` принимает запросы на порту `APP_PORT` хоста (по умолчанию 8080).
В сети Compose nginx слушает 8080. [Маршруты](deployments/nginx/default.conf.template) используют имена сервисов и порты из окружения.
Профиль покупателя обслуживает auth, корзину и заказы — order, товары, категории и продавцов — catalog.
Список разрешённых источников для CORS находится в [origins.conf](deployments/nginx/origins.conf).

После изменения конфигурации пересоберите образ и проверьте API.

```bash
docker compose up -d --build app
docker compose exec -T app nginx -t
curl -fsS http://localhost:8080/healthz
curl -fsS 'http://localhost:8080/api/v1/products/search?query=test&limit=2'
```

[Мониторинг nginx и Go-сервисов](backend/docs/monitoring/README.md)

## HTTPS на сервере

[Первый запуск, продление сертификата и откат](deployments/https/README.md)
