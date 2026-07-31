#!/bin/sh
# crwl installer. Detects your OS and architecture, downloads the matching
# release binary from GitHub, verifies its checksum, and installs it on PATH.
#
#   curl -fsSL crwl.sh/install | sh
#
# Overrides (optional):
#   CRWL_VERSION=v0.1.0        install a specific tag instead of the latest
#   CRWL_INSTALL_DIR=/path     install into a specific directory
set -eu

REPO="crwl-sh/crwl-cli"
BIN="crwl"

# --- detect platform ---------------------------------------------------------
os="$(uname -s)"
arch="$(uname -m)"
case "$os" in
	Linux) os="linux" ;;
	Darwin) os="darwin" ;;
	*) echo "crwl: unsupported OS: $os (use 'go install $REPO/cmd/crwl@latest')" >&2; exit 1 ;;
esac
case "$arch" in
	x86_64 | amd64) arch="amd64" ;;
	arm64 | aarch64) arch="arm64" ;;
	*) echo "crwl: unsupported architecture: $arch" >&2; exit 1 ;;
esac

# --- resolve download url -----------------------------------------------------
version="${CRWL_VERSION:-latest}"
releases="https://github.com/${REPO}/releases"
if [ "$version" = "latest" ]; then
	dl="${releases}/latest/download"
else
	dl="${releases}/download/${version}"
fi
# Asset name must match the archive name_template in .goreleaser.yaml.
asset="${BIN}_${os}_${arch}.tar.gz"

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT INT TERM

echo "crwl: downloading ${asset} (${version})"
if ! curl -fsSL "${dl}/${asset}" -o "${tmp}/${asset}"; then
	echo "crwl: download failed from ${dl}/${asset}" >&2
	exit 1
fi

# --- verify checksum ----------------------------------------------------------
if command -v sha256sum >/dev/null 2>&1; then
	sha="sha256sum"
elif command -v shasum >/dev/null 2>&1; then
	sha="shasum -a 256"
else
	sha=""
fi
if [ -n "$sha" ] && curl -fsSL "${dl}/checksums.txt" -o "${tmp}/checksums.txt" 2>/dev/null; then
	if (cd "$tmp" && grep " ${asset}\$" checksums.txt | $sha -c - >/dev/null 2>&1); then
		echo "crwl: checksum ok"
	else
		echo "crwl: checksum verification failed" >&2
		exit 1
	fi
else
	echo "crwl: warning: skipping checksum verification" >&2
fi

# --- extract + install --------------------------------------------------------
tar -xzf "${tmp}/${asset}" -C "$tmp"

if [ -n "${CRWL_INSTALL_DIR:-}" ]; then
	dest="$CRWL_INSTALL_DIR"
elif [ -w "/usr/local/bin" ]; then
	dest="/usr/local/bin"
else
	dest="${HOME}/.local/bin"
fi
mkdir -p "$dest"
if ! install -m 0755 "${tmp}/${BIN}" "${dest}/${BIN}" 2>/dev/null; then
	cp "${tmp}/${BIN}" "${dest}/${BIN}"
	chmod 0755 "${dest}/${BIN}"
fi

echo "crwl: installed to ${dest}/${BIN}"
case ":${PATH}:" in
	*":${dest}:"*) ;;
	*) echo "crwl: ${dest} is not on your PATH. add: export PATH=\"${dest}:\$PATH\"" >&2 ;;
esac
echo "crwl: done. run 'crwl <url>' to scan a site."
