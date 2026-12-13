# 2026_2_67
Backend репозиторий команды 67. Проект Ozon

# Ссылка на проект

[ТЫК](http://161.104.105.150)

# Документация

- [Документация Backend API](backend/docs/README.md)
- [Документация базы данных](db/docs/README.md)
- [ДЗ №3 по СУБД. Запуск, обоснование настроек, проверки и pgBadger](db/hw3/README.md)

## Учебный стенд PostgreSQL 16

Из корня проекта в Linux выполните команды ниже. Первая команда нужна только при первичной настройке, она создаёт локальный файл .env.hw3.

```bash
db/hw3/env.sh
db/hw3/compose up -d --build
db/hw3/compose ps -a
```

API доступен на http://127.0.0.1:18080, Grafana на http://127.0.0.1:8051. Для загрузки начальных медиа используйте `db/hw3/compose --profile tools run --rm media`.
