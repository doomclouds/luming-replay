#!/bin/sh
set -eu
hash_file() {
    if command -v sha256sum >/dev/null 2>&1; then
        result=$(sha256sum < "$1")
    else
        result=$(shasum -a 256 < "$1")
    fi
    printf '%s\n' "${result%% *}"
}
stop_quality() {
    echo "$*" >&2
    exit 1
}
config="$HOME/.config/go-mygo-development"
MYGO_POLICY_DIR="$config/trust"
case "$(uname -s)/$(uname -m)" in
    MINGW*/x86_64|MSYS*/x86_64|CYGWIN*/x86_64)
        platform=windows-amd64
        default_tools="$(cygpath -u "$LOCALAPPDATA")/GoMyGoTools"
        go_sha=cd2b16395b939317e74e2237612ebd7a95cca6d423427f71905fb26341cdb109 ;;
    Linux/x86_64)
        platform=linux-amd64
        default_tools="${XDG_DATA_HOME:-$HOME/.local/share}/GoMyGoTools"
        go_sha=309fc42328fbde1e2e57f9f464c0114f7c2a87cd9096c054ea7fb258894168c9 ;;
    Darwin/arm64)
        platform=darwin-arm64
        default_tools="$HOME/Library/Application Support/GoMyGoTools"
        go_sha=36596af896fb5cf4601a7a061e2df0df2a9367179692a0bf11a230908ffbf972 ;;
    Darwin/x86_64)
        platform=darwin-amd64
        default_tools="$HOME/Library/Application Support/GoMyGoTools"
        go_sha=feafef38e569f4155aef6a13de9f9ae06d1ddf6ab5276a0ce7bd3cda9e4f7100 ;;
    *) stop_quality 'Unsupported host. Review platform pins before enabling.' ;;
esac
if [ -z "${MYGO_TOOLS:-}" ] && [ -f "$config/tools.path" ]; then
    MYGO_TOOLS=$(cat "$config/tools.path")
fi
tools=${MYGO_TOOLS:-"$default_tools"}
suffix=''
cc=/usr/bin/cc
if [ "$platform" = windows-amd64 ]; then
    suffix=.exe
    tools=$(cygpath -u "$tools")
    MYGO_POLICY_DIR=$(cygpath -m "$MYGO_POLICY_DIR")
fi
case "$tools" in /*) ;; *) stop_quality 'MYGO_TOOLS must be absolute' ;; esac
go="$tools/go1.27.5/go/bin/go$suffix"
lint="$tools/golangci-lint-2.16.0/golangci-lint$suffix"
[ -x "$go" ] || stop_quality "Missing $go. Install the pinned toolset or set MYGO_TOOLS."
[ "$(hash_file "$go")" = "$go_sha" ] || stop_quality 'Go SDK binary does not match the approved checksum.'
export MYGO_POLICY_DIR
export PATH="$tools/go1.27.5/go/bin:$PATH"
export GOPATH="$tools/gopath" GOCACHE="$tools/cache"
export GOENV=off GOWORK=off GOTOOLCHAIN=local GOFLAGS=-mod=readonly CGO_ENABLED=0
unset GO111MODULE GOOS GOARCH GOROOT GITLEAKS_CONFIG GITLEAKS_CONFIG_TOML MYGO_AUTOMATION
case "$platform" in
    windows-amd64) cc="$tools/20261215/llvm-mingw-20261215-ucrt-x86_64/bin/x86_64-w64-mingw32-clang.exe" ;;
    darwin-*)
        cc=$(xcrun --find clang)
        SDKROOT=$(xcrun --show-sdk-path)
        export SDKROOT ;;
esac
MYGO_CC_PATH=$cc
if [ "$platform" = windows-amd64 ]; then
    MYGO_CC_PATH=$(cygpath -m "$cc")
fi
case "$MYGO_CC_PATH" in
    *\"*\'*|*\'*\"*) stop_quality 'Compiler path contains incompatible quotes.' ;;
    *\"*) CC="'$MYGO_CC_PATH'" ;;
    *) CC="\"$MYGO_CC_PATH\"" ;;
esac
export MYGO_CC_PATH CC

check_compiler() (
    probe=$(mktemp -d "${TMPDIR:-/tmp}/go-mygo-cc-XXXXXXXX")
    trap 'rm -f "$probe/main.go" "$probe/check$suffix" && rmdir "$probe"' EXIT
    printf '%s\n' 'package main' 'import "C"' 'func main() {}' > "$probe/main.go"
    CGO_ENABLED=1 "$go" build -o "$probe/check$suffix" "$probe/main.go" ||
        stop_quality "Cannot build with the approved compiler: $MYGO_CC_PATH"
    [ -s "$probe/check$suffix" ] || stop_quality 'Compiler probe did not produce a binary.'
)
