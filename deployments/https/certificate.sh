#!/bin/sh
set -eu
cd "$(dirname "$0")/../.."
case "${1:-}" in
    issue)
        docker compose run --rm -T --entrypoint sh certbot -ec '
            exec certbot certonly --non-interactive --agree-tos --email "$CERTBOT_EMAIL" \
                --webroot -w /var/www/acme --cert-name vibe --ip-address "$SERVER_IP" \
                --required-profile shortlived --keep-until-expiring'
        ;;
    renew)
        docker compose run --rm -T certbot renew --cert-name vibe --quiet
        ;;
    *) echo "Использование: $0 issue|renew" >&2; exit 1 ;;
esac
docker compose exec -T app /docker-entrypoint.d/40-configure-tls.sh
docker compose exec -T app nginx -t
docker compose exec -T app nginx -s reload
