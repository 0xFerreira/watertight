#!/bin/bash

# Each table belongs to the service it is named after: `todos` and `todos_*` to
# internal/services/todos. Only that service's store may name it.

set -euo pipefail

services=$(ls internal/services)
tables=$(sed -nE \
    -e 's/^ *create table (if not exists )?(public\.)?([a-z0-9_]+).*/\3/Ip' \
    -e 's/^ *alter table .* rename to ([a-z0-9_]+).*/\1/Ip' \
    internal/db/migrations/*.sql | tr '[:upper:]' '[:lower:]' | sort -u)
[ -n "$tables" ] || { echo "✗ tables: none found in internal/db/migrations"; exit 1; }

owner_of() {
    local best="" s
    for s in $services; do
        if [[ ($1 == "$s" || $1 == "${s}_"*) && ${#s} -gt ${#best} ]]; then best=$s; fi
    done
    echo "$best"
}

search() {
    { grep -rniE "$1" --include='*.go' --exclude='*_test.go' "${@:2}" || true; } \
        | { grep -vE '^[^:]+:[0-9]+:[[:space:]]*//|// lint:ignore' || true; }
}

failed=0
for table in $tables; do
    owner=$(owner_of "$table")
    if [ -z "$owner" ]; then
        echo "✗ $table has no owner: name it after a service in internal/services"
        failed=1
        continue
    fi
    home="internal/services/$owner/internal/store/"
    # A store holds little but SQL, so there the bare name is enough. Elsewhere it can be a Go package.
    found=$({
        search "\b$table\b" internal/services | { grep -E '^internal/services/[^/]+/internal/store/' || true; }
        search "\b(from|join|into|update)[[:space:]]+(public\.)?$table\b" cmd internal
    } | { grep -v "^$home" || true; } | sort -u)
    if [ -n "$found" ]; then
        echo "✗ $table belongs to $home"
        echo "$found"
        failed=1
    fi
done

[ $failed -eq 0 ] && echo "✓ tables: all OK"
exit $failed
