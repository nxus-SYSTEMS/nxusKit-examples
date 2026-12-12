#!/usr/bin/env bash
# Configures Cargo to build Rust examples against the installed nxusKit SDK.
#
# Links the Rust crate at the path used by the example Cargo manifests.
# Set NXUSKIT_SDK_DIR to the extracted SDK root. If unset, use the
# conventional ~/.nxuskit/sdk/current installation.

set -euo pipefail

REPO_ROOT="$(cd "$(dirname "$0")/.." && pwd)"
SDK_SOURCE="${NXUSKIT_SDK_DIR:-$HOME/.nxuskit/sdk/current}/rust"
SDK_LINK="$REPO_ROOT/sdk/nxuskit-rust"

# --- Verify SDK is installed ---

if [ ! -f "$SDK_SOURCE/Cargo.toml" ]; then
    echo "Error: $SDK_SOURCE/Cargo.toml not found. Set NXUSKIT_SDK_DIR to the extracted SDK root." >&2
    exit 1
fi

# --- Resolve absolute path ---

SDK_ABSOLUTE="$(cd "$SDK_SOURCE" && pwd -P)"

if [ -e "$SDK_LINK" ] && [ ! -L "$SDK_LINK" ]; then
    echo "Error: $SDK_LINK already exists and is not a symbolic link." >&2
    exit 1
fi
mkdir -p "$REPO_ROOT/sdk"
ln -sfn "$SDK_ABSOLUTE" "$SDK_LINK"
echo "sdk/nxuskit-rust -> $SDK_ABSOLUTE"
