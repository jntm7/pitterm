#!/usr/bin/env bash
set -euo pipefail

REPO="jntm7/pitterm"
VERSION="latest"
INSTALL_DIR="${PITTERM_INSTALL_DIR:-$HOME/.local/bin}"

usage() {
  cat <<'USAGE'
Usage: install.sh [--version <tag>] [--repo <owner/name>] [--install-dir <path>]

Examples:
  curl -fsSL https://raw.githubusercontent.com/jntm7/pitterm/main/scripts/install.sh | bash
  curl -fsSL https://raw.githubusercontent.com/jntm7/pitterm/main/scripts/install.sh | bash -s -- --version v0.1.0

Environment:
  PITTERM_INSTALL_DIR  Override install directory (default: ~/.local/bin)
USAGE
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --version)
      VERSION="$2"
      shift 2
      ;;
    --repo)
      REPO="$2"
      shift 2
      ;;
    --install-dir)
      INSTALL_DIR="$2"
      shift 2
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      echo "Unknown argument: $1" >&2
      usage
      exit 1
      ;;
  esac
done

if ! command -v curl >/dev/null 2>&1; then
  echo "curl is required." >&2
  exit 1
fi

if ! command -v tar >/dev/null 2>&1; then
  echo "tar is required." >&2
  exit 1
fi

case "$(uname -s)" in
  Darwin) os="darwin" ;;
  Linux) os="linux" ;;
  *)
    echo "Unsupported OS: $(uname -s)" >&2
    exit 1
    ;;
esac

case "$(uname -m)" in
  x86_64|amd64) arch="amd64" ;;
  arm64|aarch64) arch="arm64" ;;
  *)
    echo "Unsupported architecture: $(uname -m)" >&2
    exit 1
    ;;
esac

asset_name="pitterm_${os}_${arch}.tar.gz"

if [[ "$VERSION" == "latest" ]]; then
  base_url="https://github.com/${REPO}/releases/latest/download"
else
  base_url="https://github.com/${REPO}/releases/download/${VERSION}"
fi

tmp_dir="$(mktemp -d)"
trap 'rm -rf "$tmp_dir"' EXIT

archive_path="${tmp_dir}/${asset_name}"
echo "Downloading ${asset_name} (${VERSION})..."
if ! curl -fL "${base_url}/${asset_name}" -o "$archive_path"; then
  echo "Failed downloading ${asset_name} from ${base_url}." >&2
  echo "Possible causes:" >&2
  echo "  - No GitHub Release published yet, or the tag does not exist" >&2
  echo "  - The release has no asset named ${asset_name}" >&2
  echo "  - Repo name is incorrect: ${REPO}" >&2
  exit 1
fi

if curl -fsSL "${base_url}/checksums.txt" -o "${tmp_dir}/checksums.txt"; then
  expected="$(awk -v f="$asset_name" '$2 == f { print $1 }' "${tmp_dir}/checksums.txt")"
  if command -v sha256sum >/dev/null 2>&1; then
    actual="$(sha256sum "$archive_path" | awk '{ print $1 }')"
  elif command -v shasum >/dev/null 2>&1; then
    actual="$(shasum -a 256 "$archive_path" | awk '{ print $1 }')"
  else
    actual=""
  fi
  if [[ -n "$expected" && -n "$actual" && "$expected" != "$actual" ]]; then
    echo "Checksum mismatch for ${asset_name}." >&2
    exit 1
  fi
fi

extract_dir="${tmp_dir}/extract"
mkdir -p "$extract_dir"
tar -xzf "$archive_path" -C "$extract_dir"

if [[ ! -f "${extract_dir}/pitterm" ]]; then
  echo "Could not locate pitterm in the extracted archive." >&2
  exit 1
fi

mkdir -p "$INSTALL_DIR"
install -m 0755 "${extract_dir}/pitterm" "$INSTALL_DIR/pitterm"

echo "Installed pitterm to ${INSTALL_DIR}/pitterm"
if [[ ":$PATH:" != *":$INSTALL_DIR:"* ]]; then
  echo "Note: ${INSTALL_DIR} is not on your PATH."
  echo "Add this to your shell profile:"
  echo "  export PATH=\"${INSTALL_DIR}:\$PATH\""
fi

echo "Run: pitterm"
