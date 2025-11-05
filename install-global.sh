#!/bin/bash
set -e

echo "======================================"
echo "  ToggleTUI Installation Script"
echo "======================================"
echo ""

# Detect OS
OS="$(uname -s)"
case "${OS}" in
    Linux*)     MACHINE=Linux;;
    Darwin*)    MACHINE=Mac;;
    *)          MACHINE="UNKNOWN:${OS}"
esac

echo "Detected OS: $MACHINE"
echo ""

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "❌ Go is not installed"
    echo "Please install Go from: https://golang.org/dl/"
    exit 1
fi

echo "✓ Go is installed: $(go version)"
echo ""

# Install toggletui
echo "📦 Installing toggletui..."
go install github.com/falt/toggletui@latest

if [ $? -ne 0 ]; then
    echo "❌ Installation failed"
    exit 1
fi

echo "✓ ToggleTUI installed successfully"
echo ""

# Get GOPATH
GOPATH=$(go env GOPATH)
GOBIN="$GOPATH/bin"

echo "Go binary location: $GOBIN"
echo ""

# Detect shell
SHELL_NAME=$(basename "$SHELL")
SHELL_RC=""

case "$SHELL_NAME" in
    bash)
        SHELL_RC="$HOME/.bashrc"
        ;;
    zsh)
        SHELL_RC="$HOME/.zshrc"
        ;;
    fish)
        SHELL_RC="$HOME/.config/fish/config.fish"
        ;;
    *)
        echo "⚠️  Unknown shell: $SHELL_NAME"
        echo "Please manually add the following to your shell config:"
        echo "export PATH=\"$GOBIN:\$PATH\""
        exit 0
        ;;
esac

echo "Detected shell: $SHELL_NAME"
echo "Shell config: $SHELL_RC"
echo ""

# Check if PATH already contains GOBIN
if echo "$PATH" | grep -q "$GOBIN"; then
    echo "✓ $GOBIN is already in your PATH"
else
    echo "📝 Adding $GOBIN to PATH in $SHELL_RC"

    # Add to shell config
    if [ "$SHELL_NAME" = "fish" ]; then
        echo "" >> "$SHELL_RC"
        echo "# Added by ToggleTUI installer" >> "$SHELL_RC"
        echo "fish_add_path $GOBIN" >> "$SHELL_RC"
    else
        echo "" >> "$SHELL_RC"
        echo "# Added by ToggleTUI installer" >> "$SHELL_RC"
        echo "export PATH=\"$GOBIN:\$PATH\"" >> "$SHELL_RC"
    fi

    echo "✓ PATH updated in $SHELL_RC"

    # Export for current session
    export PATH="$GOBIN:$PATH"
fi

echo ""
echo "======================================"
echo "  ✅ Installation Complete!"
echo "======================================"
echo ""
echo "To start using toggletui:"
echo ""

if echo "$PATH" | grep -q "$GOBIN"; then
    echo "  toggletui"
else
    echo "  1. Restart your terminal (or run: source $SHELL_RC)"
    echo "  2. Run: toggletui"
fi

echo ""
echo "On first run, you'll be prompted to enter your Toggl API token."
echo "Get your token from: https://track.toggl.com/profile"
echo ""
