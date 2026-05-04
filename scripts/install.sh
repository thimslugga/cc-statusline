#!/bin/bash
set -euo pipefail

# cc-statusline installer
# Usage: curl -fsSL https://raw.githubusercontent.com/thimslugga/cc-statusline/main/scripts/install.sh | bash

# Globals are intentionally shared across functions
readonly REPO="thimslugga/cc-statusline"
readonly INSTALL_DIR="$HOME/.local/bin"
readonly BINARY="$INSTALL_DIR/cc-statusline"

# Populated by detect_platform()
OS=""
ARCH=""
PLATFORM=""

# Populated by get_latest_version()
LATEST_VERSION=""

# ANSI Colors
readonly RED=$'\033[0;31m'
readonly GREEN=$'\033[0;32m'
readonly YELLOW=$'\033[1;33m'
readonly NC=$'\033[0m'

# Logging functions
info() { printf '%s[INFO]%s %s\n' "$GREEN" "$NC" "$1"; }
warn() { printf '%s[WARN]%s %s\n' "$YELLOW" "$NC" "$1"; }
error() {
  printf '%s[ERROR]%s %s\n' "$RED" "$NC" "$1" >&2
  exit 1
}

# Detects the platform (OS and architecture)
detect_platform() {
  local os arch
  os=$(uname -s | tr '[:upper:]' '[:lower:]')
  arch=$(uname -m)

  case "$os" in
  linux) OS="linux" ;;
  darwin) OS="darwin" ;;
  mingw* | msys* | cygwin*) OS="windows" ;;
  *) error "Unsupported operating system: $os" ;;
  esac

  case "$arch" in
  x86_64 | amd64) ARCH="amd64" ;;
  aarch64 | arm64) ARCH="arm64" ;;
  *) error "Unsupported architecture: $arch" ;;
  esac

  PLATFORM="${OS}-${ARCH}"
  info "Detected platform: $PLATFORM"
}

# Gets the latest version from GitHub
get_latest_version() {
  LATEST_VERSION=$(
    curl -fsSL "https://api.github.com/repos/${REPO}/releases/latest" |
      grep '"tag_name"' |
      sed -E 's/.*"([^"]+)".*/\1/'
  )
  if [[ -z "$LATEST_VERSION" ]]; then
    error "Failed to get latest version"
  fi
  info "Latest version: $LATEST_VERSION"
}

# Installs the binary to the user's local bin directory
install_binary() {
  local binary_name url
  binary_name="cc-statusline-${PLATFORM}"
  if [[ "$OS" == "windows" ]]; then
    binary_name="${binary_name}.exe"
  fi
  url="https://github.com/${REPO}/releases/download/${LATEST_VERSION}/${binary_name}"

  info "Creating install directory: $INSTALL_DIR"
  mkdir -p "$INSTALL_DIR"

  info "Downloading binary..."
  curl -fsSL "$url" -o "$BINARY"
  chmod u+x "$BINARY"

  # On macOS, strip quarantine and ad-hoc sign so Gatekeeper allows it.
  if [[ "$OS" == "darwin" ]]; then
    info "Signing binary for macOS..."
    xattr -cr "$BINARY" 2>/dev/null || true
    codesign -s - "$BINARY" 2>/dev/null || true
  fi

  info "Installation complete!"
}

# Inserts both statusLine and subagentStatusLine into ~/.claude/settings.json,
# pointing at the installed binary. Backs up first.
configure_settings() {
  local settings_file="$HOME/.claude/settings.json"
  local jq_filter
  # $cmd here is a jq variable (bound via --arg), not a shell variable.
  # shellcheck disable=SC2016
  jq_filter='. + {
    "statusLine":         {"type": "command", "command": $cmd},
    "subagentStatusLine": {"type": "command", "command": $cmd}
  }'

  if ! command -v jq >/dev/null 2>&1; then
    warn "jq not found — skipping automatic settings.json configuration."
    warn "Add the following manually to $settings_file:"
    cat <<EOF
  "statusLine":         { "type": "command", "command": "$BINARY" },
  "subagentStatusLine": { "type": "command", "command": "$BINARY" }
EOF
    return
  fi

  if [[ ! -f "$settings_file" ]]; then
    info "Creating new settings.json with cc-statusline config"
    mkdir -p "$(dirname "$settings_file")"
    jq -n --arg cmd "$BINARY" "{} | $jq_filter" >"$settings_file"
    return
  fi

  if grep -q '"statusLine"' "$settings_file"; then
    warn "Existing statusLine found in $settings_file"
    printf 'Replace with cc-statusline? [y/N]: '
    local choice=""
    if [[ -e /dev/tty ]]; then
      read -r choice </dev/tty 2>/dev/null || choice=""
    elif [[ -t 0 ]]; then
      read -r choice
    fi
    if [[ ! "$choice" =~ ^[Yy] ]]; then
      info "Skipping settings.json update"
      return
    fi
  fi

  cp -a "$settings_file" "${settings_file}.bak"
  info "Backed up settings to ${settings_file}.bak"

  jq --arg cmd "$BINARY" "$jq_filter" "$settings_file" >"${settings_file}.tmp"
  mv "${settings_file}.tmp" "$settings_file"
  info "Wrote statusLine and subagentStatusLine to settings.json"
}

# Verifies the installation was successful
verify() {
  if [[ ! -x "$BINARY" ]]; then
    error "Binary installation failed: $BINARY"
  fi
  info "Binary installed: $BINARY"
  printf '\n%sInstallation successful!%s\n' "$GREEN" "$NC"
  printf '\nTest manually with:  echo \047{}\047 | %s\n' "$BINARY"
  printf 'Restart Claude Code to see the status line.\n'
}

# Main entry point function
main() {
  printf '\n╔═══════════════════════════════════════════╗\n'
  printf '║   cc-statusline installer                 ║\n'
  printf '╚═══════════════════════════════════════════╝\n\n'

  detect_platform
  get_latest_version
  install_binary
  configure_settings
  verify
}

main "$@"
