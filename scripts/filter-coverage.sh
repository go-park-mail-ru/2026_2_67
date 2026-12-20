#!/bin/sh
set -eu

awk '
    NR == 1 { print; next }
    {
        file = $1
        sub(/:.*/, "", file)
        sub(/^vibe_market\//, "", file)
        if (!(file in generated)) {
            generated[file] = file ~ /(_easyjson|\.pb)\.go$/ || file ~ /(^|\/)(mocks?\/|mock_[^\/]*\.go$)/
            if (!generated[file]) {
                while ((getline line < file) > 0) {
                    if (line ~ /^\/\/ Code generated .* DO NOT EDIT\.$/) { generated[file] = 1; break }
                    if (line ~ /^package /) break
                }
                close(file)
            }
        }
        if (!generated[file]) print
    }
' "$1" > "$2"
