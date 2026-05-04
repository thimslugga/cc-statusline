#!/usr/bin/env -S just --justfile
# vim:set ft=just ts=2 sts=4 sw=2 et:

set shell := ["bash", "-euo", "pipefail", "-c"]

[private]
_bin := "./bin/cc-statusline"
[private]
_pkg := "./cmd/cc-statusline/"
[private]
_ldflags := "-s -w"

# List available recipes
default:
    @just --list

# ---------------------------------------------------------------------------- #
#                                    BUILD                                     #
# ---------------------------------------------------------------------------- #

# Build the binary for the current platform
[group("build")]
build:
    CGO_ENABLED=0 go build "-ldflags={{ _ldflags }}" -o {{ _bin }} {{ _pkg }}

# Build and run
run: build
    {{ _bin }}

# Install to $GOPATH/bin
install:
    go install "-ldflags={{ _ldflags }}" {{ _pkg }}

# Build and install binary to ~/.local/bin
install-local: build
    cp {{ _bin }} ~/.local/bin/cc-statusline
    chmod +x ~/.local/bin/cc-statusline
    @echo "✓ Installed to ~/.local/bin/cc-statusline"
    @echo 'statusLine:         { "type": "command", "command": "/Users/$(whoami)/.local/bin/cc-statusline" }'
    @echo 'subagentStatusLine: { "type": "command", "command": "/Users/$(whoami)/.local/bin/cc-statusline" }'

# Build and pipe example statusline JSON to test rendering
test-render: build
    ./scripts/test-statusline.sh {{ _bin }}

# Build and pipe example subagent JSON to test rendering
test-render-subagent: build
    ./scripts/test-subagent.sh {{ _bin }}

# Build release binaries for all platforms
[script("bash")]
release:
    set -euo pipefail
    mkdir -p dist
    targets=(
        "linux   amd64 linux-amd64"
        "linux   arm64 linux-arm64"
        "darwin  amd64 darwin-amd64"
        "darwin  arm64 darwin-arm64"
        "windows amd64 windows-amd64.exe"
    )
    for t in "${targets[@]}"; do
        read -r goos goarch suffix <<< "$t"
        out="dist/{{ _bin }}-${suffix}"
        echo -e '{{ CYAN }}→ Building '"${out}"'...{{ NORMAL }}'
        CGO_ENABLED=0 GOOS="$goos" GOARCH="$goarch" go build "-ldflags={{ _ldflags }}" -o "$out" {{ _pkg }}
    done
    echo -e '{{ GREEN }}✓ All release binaries in dist/{{ NORMAL }}'

# ---------------------------------------------------------------------------- #
#                                   QUALITY                                    #
# ---------------------------------------------------------------------------- #

# Run go vet
vet:
    go vet {{ _pkg }}

# Run golangci-lint
lint:
    golangci-lint run {{ _pkg }}

# Run tests
test *flags:
    go test {{ flags }} {{ _pkg }}

# Run vet + lint + tests
[script("bash")]
check:
    echo -e '{{ CYAN }}→ vet{{ NORMAL }}'
    just vet
    echo -e '{{ CYAN }}→ lint{{ NORMAL }}'
    just lint
    echo -e '{{ CYAN }}→ test{{ NORMAL }}'
    just test
    echo -e '{{ GREEN }}✓ All checks passed{{ NORMAL }}'

# ---------------------------------------------------------------------------- #
#                                  UTILITIES                                   #
# ---------------------------------------------------------------------------- #

# Tidy go.mod and go.sum
tidy:
    go mod tidy

# Remove built artifacts
clean:
    rm -f {{ _bin }}
    rm -rf dist/
