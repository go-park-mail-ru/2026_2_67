#!/bin/sh
set -eu
umask 077
set -C
while IFS= read -r line || [ -n "$line" ]; do
    case "$line" in
        *_PASSWORD=*|JWT_SECRET=*) echo "${line%%=*}=$(openssl rand -hex 24)" ;;
        *) printf '%s\n' "$line" ;;
    esac
done < db/hw3/env.example > .env.hw3
