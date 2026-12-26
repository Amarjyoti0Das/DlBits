#!/bin/sh
set -eu

REPO="Amarjyoti0Das/DlBits"
INSTALL_DIR="${DLBITS_INSTALL_DIR:-${HOME}/.local/bin}"

fail() {
  printf "error: %s\n" "$1" >&2
  exit 1
}

need_cmd() {
  command -v "$1" >/dev/null 2>&1 || fail "missing required command: $1"
}

detect_os() {
  raw_os="$(uname -s)"
  case "$raw_os" in
    Linux) printf "linux" ;;
    Darwin) printf "darwin" ;;
    *) fail "unsupported operating system: ${raw_os}" ;;
  esac
}

detect_arch() {
  raw_arch="$(uname -m)"
  case "$raw_arch" in
    x86_64|amd64) printf "amd64" ;;
    aarch64|arm64) printf "arm64" ;;
    *) fail "unsupported architecture: ${raw_arch}" ;;
  esac
}

resolve_tag() {
  if [ -n "${DLBITS_VERSION:-}" ]; then
    case "${DLBITS_VERSION}" in
      *[!0-9A-Za-z._+-]*) fail "invalid DLBITS_VERSION: ${DLBITS_VERSION}" ;;
    esac
    case "${DLBITS_VERSION}" in
      v*) printf "%s" "${DLBITS_VERSION}" ;;
      *) printf "v%s" "${DLBITS_VERSION}" ;;
    esac
    return
  fi

  api_url="https://api.github.com/repos/${REPO}/releases/latest"
  tag="$(curl -fsSL "$api_url" | sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' | head -n 1)"
  [ -n "$tag" ] || fail "could not determine latest release tag from GitHub"
  printf "%s" "$tag"
}

sha256_file() {
  file="$1"
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$file" | awk '{print $1}'
    return
  fi
  if command -v shasum >/dev/null 2>&1; then
    shasum -a 256 "$file" | awk '{print $1}'
    return
  fi
  fail "missing required command: sha256sum or shasum"
}

need_cmd curl
need_cmd tar
need_cmd awk
need_cmd sed
need_cmd mktemp
need_cmd install

OS="$(detect_os)"
ARCH="$(detect_arch)"
TAG="$(resolve_tag)"
VERSION="${TAG#v}"
ARCHIVE="dlbits-tui_${VERSION}_${OS}_${ARCH}.tar.gz"
BASE_URL="https://github.com/${REPO}/releases/download/${TAG}"

tmp_dir="$(mktemp -d)"
trap 'rm -rf "$tmp_dir"' EXIT

ARCHIVE_PATH="${tmp_dir}/${ARCHIVE}"
CHECKSUMS_PATH="${tmp_dir}/checksums.txt"

curl -fsSL "${BASE_URL}/${ARCHIVE}" -o "$ARCHIVE_PATH"
curl -fsSL "${BASE_URL}/checksums.txt" -o "$CHECKSUMS_PATH"

EXPECTED_HASH="$(awk -v name="$ARCHIVE" '$2 == name || $2 == "*" name {print $1; exit}' "$CHECKSUMS_PATH")"
[ -n "$EXPECTED_HASH" ] || fail "checksum entry for ${ARCHIVE} not found in checksums.txt"

ACTUAL_HASH="$(sha256_file "$ARCHIVE_PATH")"
[ "$ACTUAL_HASH" = "$EXPECTED_HASH" ] || fail "checksum verification failed for ${ARCHIVE} (expected ${EXPECTED_HASH}, got ${ACTUAL_HASH})"

tar -xzf "$ARCHIVE_PATH" -C "$tmp_dir" dlbits dlb

mkdir -p "$INSTALL_DIR"
install -m 0755 "${tmp_dir}/dlbits" "${INSTALL_DIR}/dlbits"
install -m 0755 "${tmp_dir}/dlb" "${INSTALL_DIR}/dlb"

printf "Installed dlbits %s and dlb to %s\n" "$TAG" "$INSTALL_DIR"

case ":${PATH}:" in
  *":${INSTALL_DIR}:"*) ;;
  *)
    printf "warning: %s is not in your PATH\n" "$INSTALL_DIR" >&2
    printf "add it with: export PATH=\"%s:\$PATH\"\n" "$INSTALL_DIR" >&2
    ;;
esac
