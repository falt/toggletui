#!/bin/bash

# Add ToggleTUI to PATH via shell config

INSTALL_DIR="$HOME/Sites/localhost/ToggleTUI"

# Detect shell
if [ -n "$ZSH_VERSION" ]; then
    SHELL_CONFIG="$HOME/.zshrc"
elif [ -n "$BASH_VERSION" ]; then
    SHELL_CONFIG="$HOME/.bashrc"
else
    echo "Unsupported shell. Please add manually to your shell config."
    exit 1
fi

# Create alias
ALIAS_LINE="alias toggl='cd $INSTALL_DIR && ./run.sh'"

# Check if alias already exists
if grep -q "alias toggl=" "$SHELL_CONFIG"; then
    echo "Alias 'toggl' already exists in $SHELL_CONFIG"
else
    echo "" >> "$SHELL_CONFIG"
    echo "# ToggleTUI" >> "$SHELL_CONFIG"
    echo "$ALIAS_LINE" >> "$SHELL_CONFIG"
    echo "✓ Added 'toggl' alias to $SHELL_CONFIG"
    echo ""
    echo "Run 'source $SHELL_CONFIG' or restart your terminal"
    echo "Then you can run 'toggl' from anywhere!"
fi
