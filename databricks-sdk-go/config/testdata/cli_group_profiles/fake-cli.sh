#!/bin/sh
set -eu
cd "${0%/*}"
printf '<%s>' "$@" >> calls
printf '\n' >> calls
if [ "$1" = version ]; then
    IFS= read -r version < version
    if [ "$version" = failure ]; then
        printf 'version unavailable\n' >&2
        exit 1
    fi
    printf 'Databricks CLI %s\n' "$version"
    exit 0
fi
count=0
if [ -f count ]; then
    IFS= read -r count < count
fi
count=$((count + 1))
printf '%s\n' "$count" > count
if [ -f "error-$count" ]; then
    cat "error-$count" >&2
    exit 1
fi
identity=ordinary
if [ "$3" = --profile ]; then
    group_id=$(awk -v selected="$4" '
        /^\[/ {section = $0; gsub(/^\[|\]$/, "", section); next}
        section == selected && $1 == "group_id" {print $3}
    ' .databrickscfg)
    if [ -n "$group_id" ]; then
        identity=$group_id
    fi
fi
printf '{"access_token":"%s-%s","token_type":"Bearer","expiry":"2000-01-01T00:00:00Z"}\n' "$identity" "$count"
