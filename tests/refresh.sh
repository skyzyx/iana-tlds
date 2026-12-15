#!/bin/sh
set -eu

makefile="$(cd "$(dirname "$0")/.." && pwd)/Makefile"
workdir=$(mktemp -d)
trap 'rm -rf "$workdir"' EXIT
cd "$workdir"

cat > go <<'EOF'
#!/bin/sh
set -eu
case "$*" in
    'run tlds.go') result=$FIRST ;;
    'run -tags realistic tlds-realistic.go') result=$SECOND ;;
    *) exit 2 ;;
esac
case "$result" in
    fail) printf '["partial"]\n'; exit 1 ;;
    blank) ;;
    *) printf '%s\n' "$result" ;;
esac
EOF
chmod +x go
printf '["previous-iana"]\n' > expected-iana
printf '["previous-psl"]\n' > expected-psl
cp expected-iana tlds.json
cp expected-psl tlds-realistic.json

run_generate() {
    PATH="$workdir:$PATH" FIRST="$1" SECOND="$2" make --no-print-directory -f "$makefile" GO=./go generate
}

expect_unchanged() {
    if run_generate "$1" "$2" > refresh.log 2>&1; then
        printf 'Expected generation to fail: FIRST=%s SECOND=%s\n' "$1" "$2" >&2
        cat refresh.log >&2
        exit 1
    fi
    cmp expected-iana tlds.json
    cmp expected-psl tlds-realistic.json
    test -z "$(find . -maxdepth 1 -name '.tlds-refresh.*' -print)"
}

# Failures in either generator, even after stdout has been written.
expect_unchanged fail '["co.uk"]'
expect_unchanged '["com"]' fail

# A successful exit is not enough: validate both outputs before replacing either.
expect_unchanged blank '["co.uk"]'
expect_unchanged '["com"]' '[]'
expect_unchanged '["com"]' '["co.uk"'
expect_unchanged '["com"]' '[""]'
expect_unchanged '[7]' '["co.uk"]'
expect_unchanged '["com"] ["org"]' '["co.uk"]'

run_generate '["com"]' '["co.uk"]'
printf '["com"]\n' > expected-iana
printf '["co.uk"]\n' > expected-psl
cmp expected-iana tlds.json
cmp expected-psl tlds-realistic.json
test -z "$(find . -maxdepth 1 -name '.tlds-refresh.*' -print)"
printf 'Refresh regression tests passed.\n'
