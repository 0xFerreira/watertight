#!/bin/bash

# A service's exported API never mentions its store: the compiler stops the
# import, not a store type handed up in a return value or a field.

set -euo pipefail

failed=0
for dir in internal/services/*/; do
    dir=${dir%/}
    renamed=$(grep -nE '^[[:space:]]*(import[[:space:]]+)?[A-Za-z_.][A-Za-z0-9_]*[[:space:]]+"[^"]*/internal/store"' "$dir"/*.go /dev/null \
        | grep -vE ':[0-9]+:[[:space:]]*import[[:space:]]+"' || true)
    exported=$(go doc -all "./$dir")
    leaks=$(grep -E '\bstore\.[A-Z]' <<<"$exported" || true)
    if [ -n "$renamed" ]; then
        echo "✗ $dir imports its store under another name, which hides it from this check"
        echo "$renamed"
        failed=1
    fi
    if [ -n "$leaks" ]; then
        echo "✗ $dir exports store types"
        echo "$leaks"
        failed=1
    fi
done

[ $failed -eq 0 ] && echo "✓ store leaks: all OK"
exit $failed
