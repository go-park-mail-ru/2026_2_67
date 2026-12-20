#!/bin/sh
set -eu

find backend/services -type d -name delivery | sort | while IFS= read -r directory; do
    if grep -q '^//easyjson:json$' "$directory"/*.go; then
        go run github.com/mailru/easyjson/easyjson -pkg \
            -output_filename "$directory/zz_easyjson.go" "$directory"
    fi
done
