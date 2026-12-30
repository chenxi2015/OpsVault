#!/usr/bin/env bash
# OpsVault One-Click Installation Script
# Supports: Linux (amd64 / arm64) & macOS (amd64 / arm64)
#
# Run locally with bash scripts/install.sh, or use the mirror-aware command in README.md.
# When editing this script, update its SHA256 in both READMEs.
#
# Environment Variables / Options:
#   OPSVAULT_VERSION      Target release tag (e.g. v0.1.0, default: latest)
#   OPSVAULT_INSTALL_DIR  Root directory for OpsVault (default: /data/opsvault on Linux root, ~/.opsvault otherwise)
#   OPSVAULT_BIN_DIR      Directory for global binary symlink (default: /usr/local/bin)

set -e

REPO="chenxi2015/opsvault"
VERSION="${OPSVAULT_VERSION:-latest}"
INSTALL_DIR="${OPSVAULT_INSTALL_DIR:-}"
BIN_DIR="${OPSVAULT_BIN_DIR:-/usr/local/bin}"

# Try GitHub first, then retry each failed file through HTTPS mirrors.
PROXIES=("" "https://gh-proxy.com/" "https://gh-proxy.org/" "https://ghproxy.com/")

info()  { printf "\033[1;34m==>\033[0m %s\n" "$*"; }
ok()    { printf "\033[1;32m✓\033[0m %s\n" "$*"; }
warn()  { printf "\033[1;33m!\033[0m %s\n" "$*"; }
error() { printf "\033[1;31m✗ Error:\033[0m %s\n" "$*" >&2; exit 1; }

# Parse CLI flags when invoked with arguments (e.g. bash -s -- --version v0.1.0)
while [ $# -gt 0 ]; do
  case "$1" in
    -v|--version)
      VERSION="$2"
      shift 2
      ;;
    -d|--install-dir)
      INSTALL_DIR="$2"
      shift 2
      ;;
    -b|--bin-dir)
      BIN_DIR="$2"
      shift 2
      ;;
    -h|--help)
      echo "Usage: install.sh [--version vX.Y.Z] [--install-dir /path] [--bin-dir /usr/local/bin]"
      exit 0
      ;;
    *)
      shift
      ;;
  esac
done

detect_platform() {
  local uname_s uname_m
  uname_s="$(uname -s | tr '[:upper:]' '[:lower:]')"
  uname_m="$(uname -m)"

  case "$uname_s" in
    linux*)  OS="linux" ;;
    darwin*) OS="darwin" ;;
    *)       error "Unsupported operating system: ${uname_s} (only Linux and macOS are supported)" ;;
  esac

  case "$uname_m" in
    x86_64|amd64)   ARCH="amd64" ;;
    aarch64|arm64)  ARCH="arm64" ;;
    *)              error "Unsupported architecture: ${uname_m} (only amd64 and arm64 are supported)" ;;
  esac
}

resolve_install_dir() {
  if [ -n "$INSTALL_DIR" ]; then
    return
  fi

  if [ "$OS" = "linux" ] && [ "${EUID:-$(id -u)}" -eq 0 ]; then
    INSTALL_DIR="/data/opsvault"
  else
    INSTALL_DIR="${HOME}/.opsvault"
  fi
}

# A successful HTTP response can be an HTML error page or a partial file.
# Only publish a download after its validator accepts it.
download_with_fallback() {
  local url="$1" dest="$2" timeout="$3" proxy
  shift 3
  for proxy in "${PROXIES[@]}"; do
    info "Trying ${proxy:-GitHub} for ${url##*/}..."
    if curl -fsSL --proto '=https' --connect-timeout 5 --max-time "$timeout" \
        --speed-limit 1024 --speed-time 15 -o "$dest.part" "${proxy}${url}" &&
        "$@" "$dest.part"; then
      mv -f "$dest.part" "$dest" || return 1
      return 0
    fi
    warn "Download or validation failed for ${proxy}${url}" >&2
    rm -f "$dest.part"
  done
  return 1
}

checksum_for() {
  awk -v name="$1" 'length($1) == 64 && $1 ~ /^[[:xdigit:]]+$/ && ($2 == name || $2 == "*" name) {
    print tolower($1); exit
  }' "$2"
}

# Release archives in checksums.txt include the tag. This also works when
# api.github.com is blocked or the proxy hides GitHub's redirect headers.
validate_manifest() {
  local target="$1" file="$2" tag="$VERSION"
  if [ "$tag" = latest ]; then
    tag="$(awk -v prefix="$target-" 'length($1) == 64 && $1 ~ /^[[:xdigit:]]+$/ {
      sub(/^\*/, "", $2)
      if (index($2, prefix) == 1 && $2 ~ /\.tar\.gz$/) {
        sub(/\.tar\.gz$/, "", $2); print substr($2, length(prefix)+1); exit
      }
    }' "$file")"
    [[ "$tag" =~ ^v[0-9]+\.[0-9]+\.[0-9]+[a-zA-Z0-9.+_-]*$ ]] || return 1
  fi
  [ -n "$(checksum_for "$target-$tag.tar.gz" "$file")" ] ||
    [ -n "$(checksum_for "$target" "$file")" ] || return 1
  VERSION="$tag"
}

verify_checksum() {
  local expected="$1" file="$2" actual
  actual="$("${SHA256[@]}" "$file")" || return 1
  if [ "${actual%% *}" != "$expected" ]; then
    warn "SHA256 mismatch for ${file##*/}" >&2
    return 1
  fi
  ok "SHA256 checksum verified"
}

download_asset() {
  local base="$1" name="$2" dir="$3" expected
  expected="$(checksum_for "$name" "$dir/checksums.txt")"
  [ -n "$expected" ] || return 1
  download_with_fallback "$base/$name" "$dir/$name" 300 verify_checksum "$expected"
}

main() {
  command -v curl >/dev/null 2>&1 || error "'curl' is required but not installed."
  if command -v sha256sum >/dev/null 2>&1; then
    SHA256=(sha256sum)
  elif command -v shasum >/dev/null 2>&1; then
    SHA256=(shasum -a 256)
  else
    error "Install sha256sum or shasum to verify OpsVault downloads."
  fi

  detect_platform
  resolve_install_dir
  local target_name="opsvault-${OS}-${ARCH}"
  local releases="https://github.com/${REPO}/releases" manifest_url
  if [ "$VERSION" = latest ]; then
    manifest_url="$releases/latest/download/checksums.txt"
  else
    VERSION="v${VERSION#v}"
    [[ "$VERSION" =~ ^v[0-9]+\.[0-9]+\.[0-9]+[a-zA-Z0-9.+_-]*$ ]] || error "Invalid version: $VERSION"
    manifest_url="$releases/download/$VERSION/checksums.txt"
  fi

  # Keep tmp_dir in scope until the EXIT trap runs, including on success.
  tmp_dir="$(mktemp -d 2>/dev/null || mktemp -d -t opsvault_install)"
  trap 'rm -rf "$tmp_dir"' EXIT
  download_with_fallback "$manifest_url" "$tmp_dir/checksums.txt" 15 validate_manifest "$target_name" ||
    error "No valid checksums.txt for $target_name ($VERSION) from GitHub or any mirror."

  local archive_name="${target_name}-${VERSION}.tar.gz"
  local base_download_url="$releases/download/$VERSION"
  info "Detected platform: ${OS}/${ARCH}"
  info "Target version:    ${VERSION}"
  info "Install directory: ${INSTALL_DIR}"

  if download_asset "$base_download_url" "$archive_name" "$tmp_dir"; then
    tar -xOzf "$tmp_dir/$archive_name" "$target_name/opsvault" > "$tmp_dir/$target_name"
  else
    info "Archive unavailable, trying standalone binary ${target_name}..."
    download_asset "$base_download_url" "$target_name" "$tmp_dir" ||
      error "No verified OpsVault binary ($VERSION) for $OS/$ARCH from GitHub or any mirror."
  fi

  mkdir -p "${INSTALL_DIR}/bin" "${INSTALL_DIR}/configs"
  local bin_dest="${INSTALL_DIR}/bin/opsvault"
  cp "$tmp_dir/$target_name" "$bin_dest"
  chmod +x "$bin_dest"
  ok "Installed binary to ${bin_dest}"

  # Create global symlink in BIN_DIR
  local symlink_path="${BIN_DIR}/opsvault"
  mkdir -p "$BIN_DIR" 2>/dev/null || true
  if ln -sf "$bin_dest" "$symlink_path" 2>/dev/null; then
    ok "Linked global command: ${symlink_path} -> ${bin_dest}"
  elif command -v sudo >/dev/null 2>&1 && sudo -n true 2>/dev/null && sudo mkdir -p "$BIN_DIR" && sudo ln -sf "$bin_dest" "$symlink_path"; then
    ok "Linked global command (via sudo): ${symlink_path} -> ${bin_dest}"
  else
    warn "No write permission to ${BIN_DIR}."
    warn "Please run: sudo ln -sf ${bin_dest} ${symlink_path}"
    warn "Or add ${INSTALL_DIR}/bin to your PATH: export PATH=\"${INSTALL_DIR}/bin:\$PATH\""
  fi

  # Initialize default configuration files (default.yaml & ansible.yaml) without overwriting existing configs
  info "Initializing configuration files in ${INSTALL_DIR}/configs..."
  "$bin_dest" init --config-only --config-dir "${INSTALL_DIR}/configs"

  printf "\n\033[1;32m============================================================\033[0m\n"
  printf "\033[1;32m  OpsVault %s installed successfully!\033[0m\n" "$VERSION"
  printf "\033[1;32m============================================================\033[0m\n"
  printf "  Binary Path:   %s\n" "$bin_dest"
  printf "  Config File:   %s/configs/default.yaml\n" "$INSTALL_DIR"
  printf "  Ansible File:  %s/configs/ansible.yaml\n" "$INSTALL_DIR"
  printf "\n  \033[1;36mQuick Start:\033[0m\n"
  printf "    opsvault version                # Verify version & platform\n"
  printf "    opsvault init --config-only     # Export default YAML configs anytime\n"
  printf "    opsvault init                   # Interactive middleware installation\n"
  printf "    opsvault tui                    # Launch interactive TUI console\n"
  printf "    opsvault upgrade                # Self-upgrade to latest release\n\n"
}

main "$@"

