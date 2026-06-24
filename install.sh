#!/usr/bin/env sh
# fastmind installer — downloads a prebuilt binary from GitHub Releases.
#
#   curl -fsSL https://raw.githubusercontent.com/AndrewMeleka/fastmind/main/install.sh | sh
#
# Environment overrides:
#   FASTMIND_VERSION   tag to install (default: latest release, e.g. v0.1.0)
#   FASTMIND_INSTALL_DIR   target dir (default: /usr/local/bin if writable, else ~/.local/bin)
set -eu

REPO="AndrewMeleka/fastmind"
BINARY="fastmind"

# ---- pretty output -----------------------------------------------------------
if [ -t 1 ]; then
	BOLD="$(printf '\033[1m')"; RED="$(printf '\033[31m')"
	GREEN="$(printf '\033[32m')"; YELLOW="$(printf '\033[33m')"; RESET="$(printf '\033[0m')"
else
	BOLD=""; RED=""; GREEN=""; YELLOW=""; RESET=""
fi
info()  { printf '%s==>%s %s\n' "$GREEN" "$RESET" "$1"; }
warn()  { printf '%swarning:%s %s\n' "$YELLOW" "$RESET" "$1" >&2; }
die()   { printf '%serror:%s %s\n' "$RED" "$RESET" "$1" >&2; exit 1; }

need() { command -v "$1" >/dev/null 2>&1 || die "required command not found: $1"; }

# ---- pick a downloader -------------------------------------------------------
if command -v curl >/dev/null 2>&1; then
	dl() { curl -fsSL "$1"; }
	dlo() { curl -fsSL "$1" -o "$2"; }
elif command -v wget >/dev/null 2>&1; then
	dl() { wget -qO- "$1"; }
	dlo() { wget -qO "$2" "$1"; }
else
	die "need curl or wget to download"
fi
need tar
need uname

# ---- detect platform ---------------------------------------------------------
os="$(uname -s)"
case "$os" in
	Linux)  GOOS="linux" ;;
	Darwin) GOOS="darwin" ;;
	*) die "unsupported OS: $os (prebuilt binaries cover linux and darwin; build from source with: go install github.com/andrewnageh/fast-mind/cmd/fastmind@latest)" ;;
esac

arch="$(uname -m)"
case "$arch" in
	x86_64|amd64) GOARCH="amd64" ;;
	arm64|aarch64) GOARCH="arm64" ;;
	*) die "unsupported architecture: $arch" ;;
esac

# ---- resolve version ---------------------------------------------------------
VERSION="${FASTMIND_VERSION:-}"
if [ -z "$VERSION" ]; then
	info "Resolving latest release…"
	# Follow the /releases/latest redirect to discover the newest tag.
	VERSION="$(dl "https://api.github.com/repos/$REPO/releases/latest" \
		| grep '"tag_name"' | head -n1 | sed -E 's/.*"tag_name": *"([^"]+)".*/\1/')"
	[ -n "$VERSION" ] || die "could not determine latest version; set FASTMIND_VERSION=vX.Y.Z"
fi
# Strip a leading "v" for the archive name (goreleaser drops it there).
NUM="${VERSION#v}"

ARCHIVE="${BINARY}_${NUM}_${GOOS}_${GOARCH}.tar.gz"
BASE="https://github.com/$REPO/releases/download/$VERSION"
info "Installing ${BOLD}${BINARY} ${VERSION}${RESET} (${GOOS}/${GOARCH})"

# ---- download + verify -------------------------------------------------------
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

dlo "$BASE/$ARCHIVE" "$TMP/$ARCHIVE" || die "download failed: $BASE/$ARCHIVE"

# Verify checksum when checksums.txt is published (best effort).
if dlo "$BASE/checksums.txt" "$TMP/checksums.txt" 2>/dev/null; then
	if command -v sha256sum >/dev/null 2>&1; then sha="sha256sum"
	elif command -v shasum >/dev/null 2>&1; then sha="shasum -a 256"
	else sha=""; fi
	if [ -n "$sha" ]; then
		want="$(grep " $ARCHIVE\$" "$TMP/checksums.txt" | awk '{print $1}')"
		got="$(cd "$TMP" && $sha "$ARCHIVE" | awk '{print $1}')"
		if [ -n "$want" ] && [ "$want" != "$got" ]; then
			die "checksum mismatch for $ARCHIVE (expected $want, got $got)"
		fi
		[ -n "$want" ] && info "Checksum verified."
	fi
fi

tar -xzf "$TMP/$ARCHIVE" -C "$TMP"
[ -f "$TMP/$BINARY" ] || die "archive did not contain '$BINARY'"
chmod +x "$TMP/$BINARY"

# ---- choose install dir ------------------------------------------------------
DEST="${FASTMIND_INSTALL_DIR:-}"
if [ -z "$DEST" ]; then
	if [ -w /usr/local/bin ] 2>/dev/null; then
		DEST="/usr/local/bin"
	else
		DEST="$HOME/.local/bin"
	fi
fi
mkdir -p "$DEST"

if mv "$TMP/$BINARY" "$DEST/$BINARY" 2>/dev/null; then
	:
elif command -v sudo >/dev/null 2>&1; then
	warn "elevating with sudo to write $DEST"
	sudo mv "$TMP/$BINARY" "$DEST/$BINARY"
else
	die "cannot write to $DEST; set FASTMIND_INSTALL_DIR to a writable dir"
fi

info "Installed to ${BOLD}$DEST/$BINARY${RESET}"

# ---- PATH hint ---------------------------------------------------------------
case ":$PATH:" in
	*":$DEST:"*) ;;
	*) warn "$DEST is not on your PATH. Add it, e.g.:"
	   printf '    echo '\''export PATH="%s:$PATH"'\'' >> ~/.profile\n' "$DEST" ;;
esac

printf '\n%sRun:%s %s\n' "$GREEN" "$RESET" "$BINARY --help"
printf 'Optional features need:  nvim (Esc → open transcript), and a reachable Ollama host.\n'
