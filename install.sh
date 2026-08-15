#!/usr/bin/env bash
set -e

# Repository information
REPO="themaverickhome/go-top"
BIN_NAME="gotop"
ASSET_NAME="gotop-linux-amd64"
INSTALL_DIR="/usr/local/bin"

echo "Installing latest version of ${BIN_NAME} from ${REPO}..."

# Fetch the latest release tag from GitHub API
LATEST_RELEASE=$(curl -s "https://api.github.com/repos/${REPO}/releases/latest" | grep '"tag_name":' | sed -E 's/.*"([^"]+)".*/\1/')

if [ -z "$LATEST_RELEASE" ]; then
    echo "Error: Could not determine latest release for ${REPO}. Have any releases been published?"
    exit 1
fi

echo "Found latest version: ${LATEST_RELEASE}"

# Construct the download URL
DOWNLOAD_URL="https://github.com/${REPO}/releases/download/${LATEST_RELEASE}/${ASSET_NAME}"

# Download to a temporary location
TMP_BIN=$(mktemp)
echo "Downloading ${ASSET_NAME}..."
curl -sL -o "$TMP_BIN" "$DOWNLOAD_URL"

# Make executable
chmod +x "$TMP_BIN"

# Install system-wide
echo "Installing to ${INSTALL_DIR}/${BIN_NAME} (this may require sudo password)..."
sudo mv "$TMP_BIN" "${INSTALL_DIR}/${BIN_NAME}"

echo "Installation complete! Run it by typing '${BIN_NAME}' in your terminal."
