# 2026_2_67
Backend репозиторий команды 67. Проект Ozon

# Ссылка на проект

[ТЫК](http://161.104.105.150)

# Документация

- [Документация Backend API](backend/docs/README.md)
- [Документация базы данных](db/docs/README.md)
- [ДЗ №3 по СУБД. Запуск, обоснование настроек, проверки и pgBadger](db/hw3/README.md)

## Запуск

Заполните `.env` по [инструкции](db/hw3/README.md) и выполните `docker compose up -d --build`.
По умолчанию API доступен на http://127.0.0.1:8080, Grafana на http://127.0.0.1:8051.
Для загрузки начальных медиа используйте `docker compose --profile tools run --rm media`.
