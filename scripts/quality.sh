#!/bin/sh
set -eu
set -f
[ "$#" = 1 ] || { echo 'Expected one action' >&2; exit 2; }
case "$1" in lint|build|verify|setup) action=$1 ;; *) echo 'Invalid action' >&2; exit 2 ;; esac
gate="$HOME/.config/go-mygo-development/gates/046cafa5fa272461373a0ea8"
if [ ! -r "$gate/approved.json" ]; then
    echo 'Guard missing. Review the manifest and use setup.sh --trust first.' >&2
    exit 1
fi
. "$gate/environment.sh"
preflight() {
    cmp "$gate/approved.json" scripts/approved.json || stop_quality 'Unapproved manifest'
    GO111MODULE=off "$go" run "$gate/main.go" "$gate/policy.go" "$gate/tools.go" "$1" . "$tools"
}
setup_modules() (
    project=$PWD
    tmp=$(mktemp -d "${TMPDIR:-/tmp}/mygo-mod-XXXXXXXX")
    trap 'rm -f "$tmp/go.mod" "$tmp/go.sum"; rmdir "$tmp"' EXIT
    cp go.mod go.sum "$tmp/"
    CDPATH='' cd "$tmp"
    "$go" mod download
    "$go" mod verify
    cmp go.mod "$project/go.mod" && cmp go.sum "$project/go.sum" || stop_quality 'Module prefetch changed the lock files'
)
if [ "$action" = setup ]; then
    preflight verify
    check_compiler
    setup_modules
    preflight verify
    echo "Toolchain, module cache and approvals ready on $platform"
    exit 0
fi
preflight "$action"
if [ "$action" = verify ]; then check_compiler; fi
settings=$("$go" run ./tools/quality profile)
{
    read -r targets
    read -r entries
    read -r names
    read -r e2e
    read -r fuzz_package
    read -r fuzz_name
    read -r module
} <<EOF
$settings
EOF
set -- $entries
desktop=$1
programs="./$desktop"
if [ "$#" -eq 2 ]; then programs="$programs ./$2"; fi
set -- ./cmd/... ./internal/... ./tests/... ./tools/...

run_tests() (
    phase=$1
    shift
    report=$(mktemp artifacts/reports/tests-XXXXXXXX)
    trap 'rm -f "$report"' EXIT
    if ! "$go" test -json -count=1 "$@" >"$report"; then
        cat "$report" >&2
        exit 1
    fi
    "$go" run ./tools/quality "$phase" <"$report"
    if [ "$phase" = e2e ]; then
        cp "$report" "artifacts/reports/e2e-$platform.jsonl"
    fi
    echo "Passed go test $*"
)

check_all_targets() (
    mkdir -p artifacts/reports
    graph=$(mktemp artifacts/reports/architecture-XXXXXXXX)
    coverage=$(mktemp artifacts/reports/sources-XXXXXXXX)
    trap 'rm -f "$graph" "$coverage"' EXIT
    for target in $targets; do
        echo "Checking imports and source coverage $target"
        export GOOS=${target%/*} GOARCH=${target#*/} CGO_ENABLED=0
        printf '@%s\n' "$target" >>"$graph"
        "$go" list -deps -f '{{.ImportPath}} {{.Standard}} {{join .Imports " "}}' $programs >>"$graph"
        printf '@%s\n' "$target" >>"$coverage"
        "$go" list -json=Dir,GoFiles,CgoFiles,TestGoFiles,XTestGoFiles,ImportPath "$@" >>"$coverage"
    done
    printf '@end\n' >>"$graph"
    printf '@end\n' >>"$coverage"
    unset GOOS GOARCH
    "$go" run ./tools/projectlint graph <"$graph"
    "$go" run ./tools/projectlint coverage <"$coverage"
    for target in $targets; do
        echo "Lint and vet $target"
        export GOOS=${target%/*} GOARCH=${target#*/} CGO_ENABLED=0
        "$lint" run -c .golangci.yml "$@"
        "$go" vet "$@"
        "$go" vet -overlay=tests/e2e/overlay.json "./$desktop"
    done
)

publish() (
    set -- $names
    client=$1
    server=${2-}
    set -- $programs
    stage=$(mktemp -d artifacts/delivery-XXXXXXXX)
    trap 'rm -f "$stage/$client$suffix"; if [ -n "$server" ]; then rm -f "$stage/$server$suffix"; fi; rmdir "$stage"' EXIT
    flags='-s -w'
    if [ "$platform" = windows-amd64 ]; then flags="-H=windowsgui $flags"; fi
    "$go" build -ldflags "$flags" -o "$stage/$client$suffix" "$1"
    if [ -n "$server" ]; then
        "$go" build -ldflags '-s -w' -o "$stage/$server$suffix" "$2"
    fi
    "$go" run ./tools/quality/delivery "${stage##*/}"
    echo "Built artifacts/bin/$platform/"
)

"$go" version
"$lint" version
"$lint" config verify -c .golangci.yml
"$go" mod verify
unformatted=$("$tools/go1.27.5/go/bin/gofmt" -l cmd internal tests tools)
if [ -n "$unformatted" ]; then
    printf 'Run gofmt on:\n%s\n' "$unformatted" >&2
    exit 1
fi
"$go" run ./tools/projectlint
check_all_targets "$@"
inventory=$("$go" test -count=1 -list '^Test' "./$e2e")
printf '%s\n' "$inventory" | "$go" run ./tools/quality inventory
all=$("$go" list "$@")
regular=$(printf '%s\n' "$all" | grep -Fvx "$module/$e2e")
MYGO_TEST_PACKAGES=$("$go" list -f '{{if or .TestGoFiles .XTestGoFiles}}{{.ImportPath}}{{end}}' $regular)
export MYGO_TEST_PACKAGES
if [ "$action" = verify ]; then
    mkdir -p artifacts/coverage
    profile="artifacts/coverage/$platform.out"
    run_tests tests -coverpkg=./internal/... -coverprofile="$profile" $regular
    "$go" tool cover -html="$profile" -o "artifacts/coverage/$platform.html"
    "$tools/security/gitleaks" dir --no-banner --redact=100 --ignore-gitleaks-allow --exit-code 1 .
    "$tools/security/govulncheck" -db https://vuln.go.dev -test "$@"
    CGO_ENABLED=1 run_tests tests -race $regular
    fuzz=$("$go" test "./$fuzz_package" -list "^$fuzz_name\$")
    printf '%s\n' "$fuzz" | grep -Fxq "$fuzz_name"
    "$go" test "./$fuzz_package" -run='^$' -fuzz="^$fuzz_name\$" -fuzztime=5s -parallel=2
    run_tests e2e -timeout=2m "./$e2e"
else
    run_tests tests $regular
fi
preflight "$action"
if [ "$action" != lint ]; then publish; fi
