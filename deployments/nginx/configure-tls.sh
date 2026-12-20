#!/bin/sh
set -eu
[ -n "${SERVER_IP:-}" ] || exit 0
case "$SERVER_IP" in
    *[!0-9.]*) echo "Ожидается IPv4 в SERVER_IP" >&2; exit 1 ;;
esac
config=/etc/nginx/conf.d/public.conf
cat > "$config.tmp" <<NGINX
server {
    listen 80;
    location ^~ /.well-known/acme-challenge/ { root /var/www/acme; }
    location / { return 308 https://$SERVER_IP\$request_uri; }
}
NGINX
cat >> "$config.tmp" <<'NGINX'
server {
    listen 80;
    server_name vibemarket-go.ru;
    location ^~ /.well-known/acme-challenge/ { root /var/www/acme; }
    location / { return 308 https://vibemarket-go.ru$request_uri; }
}
NGINX
if [ -s /etc/letsencrypt/live/vibe/fullchain.pem ]; then
    cat >> "$config.tmp" <<'NGINX'
server {
    listen 443 ssl;
    http2 on;
    ssl_certificate /etc/letsencrypt/live/vibe/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/vibe/privkey.pem;
    ssl_protocols TLSv1.2 TLSv1.3;
    include /etc/nginx/routes.conf;
}
NGINX
fi
if [ -s /etc/letsencrypt/live/vibemarket-go.ru/fullchain.pem ] && [ -s /etc/letsencrypt/live/vibemarket-go.ru/privkey.pem ]; then
    cat >> "$config.tmp" <<'NGINX'
server {
    listen 443 ssl;
    http2 on;
    server_name vibemarket-go.ru;
    ssl_certificate /etc/letsencrypt/live/vibemarket-go.ru/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/vibemarket-go.ru/privkey.pem;
    ssl_protocols TLSv1.2 TLSv1.3;
    include /etc/nginx/routes.conf;
}
NGINX
fi
mv "$config.tmp" "$config"
