# Переключение Vibe Market на HTTPS

Нужны Docker Compose 2.24.4+ (поддержка `!override`), curl, работающий cron и публичный IPv4 сервера. Откройте входящие TCP 80 и 443. Оставьте 80 доступным для проверки ACME при продлении.

## Подготовка

1. Под пользователем деплоя фронта выполните `sudo install -d -m 755 -o "$USER" /opt/vibe/frontend`.
2. Влейте фронтовую ветку в dev. После Actions проверьте `ls -l /opt/vibe/frontend/current/`. Нужны index.html, service-worker.js и onlineconf/index.html. Старый Node.js пока обслуживает сайт.
3. Влейте бэкенд в dev с обычным .env. Дождитесь успешного деплоя API на 8080. Оба репозитория используют прежние секреты SSH и PROJECT_PATH.
4. В каталоге бэкенда добавьте в .env настройки ниже. CERTBOT_EMAIL можно пропустить для регистрации без почты.

```dotenv
COMPOSE_FILE=docker-compose.yaml:compose.https.yaml
SERVER_IP=161.104.105.150
# CERTBOT_EMAIL=admin@example.com
```

## Переключение

Из каталога бэкенда под пользователем деплоя выполните предварительную проверку. При ошибке исправьте окружение до остановки Node.js.

```bash
docker compose config -q
docker compose pull certbot
command -v crontab
sudo ss -ltnp '( sport = :80 or sport = :443 )'
```

Проверьте PID слушателя 80 через `ps -fp PID` и `sudo readlink /proc/PID/cwd`. Для старого `node server.js --dist` из каталога фронта выполните `sudo kill -TERM PID`. При наличии менеджера процессов остановите его службу. Порт 443 должен быть свободен.

```bash
./deployments/https/enable.sh
crontab -l
curl -I https://161.104.105.150/service-worker.js
```

Скрипт запускает nginx с HTTP-01, получает короткоживущий сертификат Let's Encrypt, включает TLS, проверяет сайт и добавляет продление дважды в сутки. При сбое выпуска проверьте доступность 80 извне и повторите запуск. Ключи и файлы ACME находятся в именованных томах Compose. Сохраняйте эти тома и имя проекта при обновлении. Лог продления находится в .certbot-renew.log. Для проверки используйте `docker compose run --rm -T certbot renew --cert-name vibe --dry-run`.

Откройте сайт через HTTPS. В DevTools → Application → Service Workers проверьте статус activated и перезагрузите страницу в Offline. При переходе с HTTP браузер использует отдельное хранилище сайта, может потребоваться повторный вход.

## Откат

Удалите только задание certificate.sh из crontab через `crontab -e`. Уберите настройки HTTPS из .env и выполните `docker compose up -d --no-deps --force-recreate app`. В каталоге фронта запустите прежний сервер командой `sudo env PORT=80 ONLINECONF_URL=http://127.0.0.1:8025 node server.js --dist`. Для отката одной сборки фронта переключите ссылку current на нужный каталог в releases.
