#!/bin/sh
set -eu
CDPATH='' cd "$(dirname "$0")/.."
exec sh "$HOME/.config/go-mygo-development/gates/046cafa5fa272461373a0ea8/quality.sh" verify "$@"
