#!/bin/sh
# Installs Orb: downloads the right binary, checks its checksum and puts it in ~/.local/bin.
set -eu

REPO="Hamuz-git/Orb"
BIN_DIR="${HOME}/.local/bin"

# 1. System and architecture
os=$(uname -s | tr '[:upper:]' '[:lower:]')
case "$os" in
  linux|darwin|freebsd|netbsd) ;;
  *) echo "Unsupported system: $os" >&2; exit 1 ;;
esac

arch=$(uname -m)
case "$arch" in
  x86_64|amd64) arch="amd64" ;;
  aarch64|arm64) arch="arm64" ;;
  *) echo "Unsupported architecture: $arch" >&2; exit 1 ;;
esac

file="orb_${os}_${arch}.tar.gz"
base="https://github.com/${REPO}/releases/latest/download"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

# 2. Download
echo "Downloading $file..."
curl -fsSL "$base/$file" -o "$tmp/$file"
curl -fsSL "$base/checksums.txt" -o "$tmp/checksums.txt"

# 3. Checksum
echo "Verifying the checksum..."
expected=$(grep " $file\$" "$tmp/checksums.txt" | cut -d ' ' -f 1)
if [ -z "$expected" ]; then
  echo "No checksum found for $file" >&2
  exit 1
fi
if command -v sha256sum >/dev/null 2>&1; then
  actual=$(sha256sum "$tmp/$file" | cut -d ' ' -f 1)
else
  actual=$(shasum -a 256 "$tmp/$file" | cut -d ' ' -f 1)
fi
if [ "$expected" != "$actual" ]; then
  echo "The checksum does not match: nothing was installed." >&2
  exit 1
fi

# 4. Install in a user folder (no sudo needed)
tar -xzf "$tmp/$file" -C "$tmp" orb
if mkdir -p "$BIN_DIR" && install -m 755 "$tmp/orb" "$BIN_DIR/orb"; then
  echo "Orb installed in $BIN_DIR/orb"
else
  echo "Cannot write in $BIN_DIR." >&2
  echo "To install it for all users: sudo install -m 755 \"$tmp/orb\" /usr/local/bin/orb" >&2
  trap - EXIT
  exit 1
fi

case ":$PATH:" in
  *":$BIN_DIR:"*) ;;
  *) echo "Warning: $BIN_DIR is not in your PATH. Add it to your shell configuration file." ;;
esac
