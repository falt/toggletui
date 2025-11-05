#!/bin/bash

# Installation script for ToggleTUI

echo "Installing ToggleTUI..."

# Check if binary exists
if [ ! -f "./toggletui" ]; then
    echo "Error: toggletui binary not found. Run 'go build -o toggletui' first."
    exit 1
fi

# Check if .env exists
if [ ! -f "./.env" ]; then
    echo "Error: .env file not found. Please create it with your TOGGL_API_TOKEN."
    exit 1
fi

# Copy binary to /usr/local/bin
sudo cp toggletui /usr/local/bin/toggletui
sudo chmod +x /usr/local/bin/toggletui

# Create config directory
mkdir -p ~/.config/toggletui

# Copy .env to config directory
cp .env ~/.config/toggletui/.env

# Create wrapper script that loads the API token
sudo tee /usr/local/bin/toggl > /dev/null << 'EOF'
#!/bin/bash
if [ -f ~/.config/toggletui/.env ]; then
    source ~/.config/toggletui/.env
    export TOGGL_API_TOKEN
    /usr/local/bin/toggletui
else
    echo "Error: ~/.config/toggletui/.env not found"
    echo "Please create it with: TOGGL_API_TOKEN=your_token_here"
    exit 1
fi
EOF

sudo chmod +x /usr/local/bin/toggl

echo "✓ Installation complete!"
echo ""
echo "You can now run 'toggl' from anywhere!"
echo "Your API token is stored in: ~/.config/toggletui/.env"
