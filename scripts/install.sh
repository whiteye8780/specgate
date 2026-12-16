#!/bin/sh
set -eu

REPO="${SPECGATE_REPO:-whiteye8780/specgate}"
VERSION="${SPECGATE_VERSION:-latest}"
INSTALL_DIR="${SPECGATE_INSTALL_DIR:-$HOME/.local/bin}"

detect_os() {
  case "$(uname -s)" in
    Linux*)  echo "linux" ;;
    Darwin*) echo "darwin" ;;
    *)
      echo "error: unsupported OS: $(uname -s)" >&2
      exit 1
      ;;
  esac
}

detect_arch() {
  case "$(uname -m)" in
    x86_64|amd64)  echo "amd64" ;;
    arm64|aarch64) echo "arm64" ;;
    *)
      echo "error: unsupported architecture: $(uname -m)" >&2
      exit 1
      ;;
  esac
}

fetch() {
  url="$1"
  out="$2"
  if command -v curl >/dev/null 2>&1; then
    curl -fsSL "$url" -o "$out"
  elif command -v wget >/dev/null 2>&1; then
    wget -qO "$out" "$url"
  else
    echo "error: curl or wget is required" >&2
    exit 1
  fi
}

resolve_version() {
  if [ "$VERSION" != "latest" ]; then
    echo "$VERSION"
    return
  fi
  api_url="https://api.github.com/repos/${REPO}/releases/latest"
  tmp_json="$(mktemp)"
  fetch "$api_url" "$tmp_json"
  tag="$(sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' "$tmp_json" | head -n 1)"
  rm -f "$tmp_json"
  if [ -z "$tag" ]; then
    echo "error: failed to resolve latest release tag from ${api_url}" >&2
    exit 1
  fi
  echo "$tag"
}

OS="$(detect_os)"
ARCH="$(detect_arch)"
TAG="$(resolve_version)"
ARCHIVE="specgate_${TAG}_${OS}_${ARCH}.tar.gz"
URL="https://github.com/${REPO}/releases/download/${TAG}/${ARCHIVE}"

TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT

echo "Downloading SpecGate ${TAG} (${OS}/${ARCH})..."
fetch "$URL" "${TMP_DIR}/${ARCHIVE}"
tar -C "$TMP_DIR" -xzf "${TMP_DIR}/${ARCHIVE}"

mkdir -p "$INSTALL_DIR"
BIN_SRC="${TMP_DIR}/specgate_${TAG}_${OS}_${ARCH}/specgate"
if [ ! -f "$BIN_SRC" ]; then
  BIN_SRC="${TMP_DIR}/specgate"
fi
install -m 0755 "$BIN_SRC" "${INSTALL_DIR}/specgate"

echo "Installed: ${INSTALL_DIR}/specgate"
case ":${PATH}:" in
  *":${INSTALL_DIR}:"*) ;;
  *)
    echo "Add ${INSTALL_DIR} to your PATH:"
    echo "  export PATH=\"${INSTALL_DIR}:\$PATH\""
    ;;
esac
