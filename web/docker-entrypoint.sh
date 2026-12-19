#!/bin/sh
# With no arguments, serve (after migrating, when MIGRATE_ON_START=true).
# Anything else runs as a command: queue:work, schedule:work, migrate --force...
set -e

if [ "$#" -eq 0 ]; then
    if [ "${MIGRATE_ON_START:-false}" = "true" ]; then
        /app/app migrate --force
    fi
    exec /app/app
fi

exec /app/app "$@"
