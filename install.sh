#!/usr/bin/env bash
# install.sh — build phps from source and install it to a directory on PATH.
#
# Usage:
#   ./install.sh                  # install to default location
#   ./install.sh --prefix DIR     # install to DIR/bin/phps (default: /opt/homebrew or /usr/local)
#   ./install.sh --no-init        # skip running `phps init` after install
#   ./install.sh --help

set -euo pipefail

PREFIX=""
RUN_INIT=1

usage() {
    cat <<EOF
Usage: $0 [--prefix DIR] [--no-init]

Builds phps from source and installs it to DIR/bin/phps.

Options:
  --prefix DIR   install root (binary goes to DIR/bin/phps)
                 default: /opt/homebrew on Apple Silicon, /usr/local elsewhere
  --no-init      don't run 'phps init' after install
  --help, -h     show this help
EOF
}

while [[ $# -gt 0 ]]; do
    case "$1" in
        --prefix)    PREFIX="$2"; shift 2 ;;
        --no-init)   RUN_INIT=0; shift ;;
        --help|-h)   usage; exit 0 ;;
        *)           echo "unknown flag: $1" >&2; usage >&2; exit 1 ;;
    esac
done

# Default prefix: prefer /opt/homebrew on Apple Silicon, fall back to /usr/local.
if [[ -z "$PREFIX" ]]; then
    if [[ -d /opt/homebrew/bin ]]; then
        PREFIX=/opt/homebrew
    else
        PREFIX=/usr/local
    fi
fi
BIN_DIR="$PREFIX/bin"

if ! command -v go >/dev/null 2>&1; then
    echo "phps install: 'go' is not on PATH." >&2
    echo "Install Go 1.22+ first:  brew install go    (or https://go.dev/dl/)" >&2
    exit 1
fi

SCRIPT_DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" && pwd )"
cd "$SCRIPT_DIR"

echo "▸ Building phps..."
go build -o phps .

if [[ ! -d "$BIN_DIR" ]]; then
    echo "phps install: target directory $BIN_DIR does not exist." >&2
    echo "Pass --prefix DIR to choose a different location." >&2
    exit 1
fi

DEST="$BIN_DIR/phps"
echo "▸ Installing $DEST"
if [[ -w "$BIN_DIR" ]]; then
    mv phps "$DEST"
else
    sudo mv phps "$DEST"
fi

# Smoke check
if ! "$DEST" --version >/dev/null 2>&1; then
    echo "phps install: binary at $DEST is not runnable" >&2
    exit 1
fi

echo
echo "✓ Installed phps $("$DEST" --version) to $DEST"
echo

if [[ "$RUN_INIT" -eq 1 ]]; then
    echo "▸ Running phps init..."
    echo
    "$DEST" init
    echo
fi

cat <<EOF
Next steps
  1. Add this line to ~/.zshrc (or ~/.bashrc):

       eval "\$(phps shell-init zsh)"

  2. Reload your shell:  exec zsh

After that, every \`php\`, \`phpize\`, \`pecl\`, etc. routes through phps.
EOF
