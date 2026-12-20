FROM nginx:stable-alpine@sha256:83cc137be6094da4a311e2882a048eb15d463ff06250f4c05dd611d27468bdce
COPY origins.conf /etc/nginx/origins.conf
COPY cors.conf /etc/nginx/cors.conf
COPY default.conf.template /etc/nginx/templates/default.conf.template
COPY routes.conf /etc/nginx/routes.conf
COPY --chmod=755 configure-tls.sh /docker-entrypoint.d/40-configure-tls.sh
