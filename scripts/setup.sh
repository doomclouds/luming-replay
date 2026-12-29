#!/bin/sh
set -eu
CDPATH='' cd "$(dirname "$0")/.."
config="$HOME/.config/go-mygo-development"
trust="$config/trust"
module_id=046cafa5fa272461373a0ea8
gate="$config/gates/$module_id"
umask 077

reject() { echo "$*" >&2; exit 1; }

digest() {
    if command -v sha256sum >/dev/null 2>&1; then
        value=$(sha256sum < "$1")
    else
        value=$(shasum -a 256 < "$1")
    fi
    printf '%s\n' "${value%% *}"
}

record() {
    if [ -f "$1" ]; then
        [ "$(cat "$1")" = "$2" ] || reject "Existing approval differs: $1"
    else
        (set -C; printf '%s\n' "$2" > "$1") || reject "Cannot register $1"
    fi
}

copy_checked() {
    [ ! -L "$1" ] && [ -f "$1" ] || reject "Expected regular bootstrap: $1"
    cp "$1" "$work/$2"
    expected=$(digest "$work/$2")
    grep -Fqx "  \"$1\": \"$expected\"," "$work/approved.json" ||
        grep -Fqx "  \"$1\": \"$expected\"" "$work/approved.json" ||
        reject "Unapproved bootstrap file: $1"
}

enroll() {
    mkdir -p "$trust" "$config/gates"
    if [ -e "$trust/$module_id.sha256" ]; then
        [ "$(cat "$trust/$module_id.sha256")" = "$1" ] || reject 'Existing approval differs. Independent review required.'
    fi
    work=$(mktemp -d "$config/gates/.review-XXXXXXXX")
    trap 'rm -f "$work/approved.json" "$work/environment.sh" "$work/quality.sh" "$work/main.go" "$work/policy.go" "$work/tools.go"; rmdir "$work"' EXIT
    cp scripts/approved.json "$work/approved.json"
    [ "$(digest "$work/approved.json")" = "$1" ] || reject 'Reviewed manifest digest mismatch'
    copy_checked scripts/environment.sh environment.sh
    copy_checked scripts/quality.sh quality.sh
    for src in main.go policy.go tools.go; do copy_checked "tools/guard/$src" "$src"; done
    (
        . "$work/environment.sh"
        GO111MODULE=off "$go" run "$work/main.go" "$work/policy.go" "$work/tools.go" inspect . "$1"
    )
    if [ -e "$gate" ]; then
        for file in approved.json environment.sh quality.sh main.go policy.go tools.go; do
            cmp "$work/$file" "$gate/$file" || reject 'Guard changed. Independent review required.'
        done
    else
        mkdir "$gate" || reject 'Cannot create approved gate'
        for file in approved.json environment.sh quality.sh main.go policy.go tools.go; do
            cp "$work/$file" "$gate/$file"
        done
    fi
    record "$trust/$module_id.sha256" "$1"
    echo "Approved project guard: $module_id"
}

case "${1:-}" in
    --trust) [ "$#" = 2 ] || reject 'Pass the approved manifest SHA256'; enroll "$2" ;;
    --clang)
        [ "$#" = 2 ] && [ "$(uname -s)" = Darwin ] || reject 'Expected macOS and the reviewed Apple clang SHA256'
        [ "$(digest "$(xcrun --find clang)")" = "$2" ] || reject 'Reviewed Apple clang digest mismatch'
        mkdir -p "$trust"
        record "$trust/clang.sha256" "$2" ;;
    '') exec sh "$gate/quality.sh" setup ;;
    *) reject 'Usage: sh scripts/setup.sh [--trust SHA256 | --clang SHA256]' ;;
esac
