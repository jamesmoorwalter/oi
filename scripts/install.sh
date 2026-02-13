#!/usr/bin/env bash
set -e

# 1. Install via Go
go install .

# 2. Find absolute path
OI_PATH=$(which oi 2>/dev/null || echo "$HOME/go/bin/oi")

if [ ! -f "$OI_PATH" ]; then
    echo "Error: 'oi' binary not found at $OI_PATH"
    exit 1
fi

# 3. Update .zshrc
# Remove existing lines to avoid duplicates or broken paths
if [ -f ~/.zshrc ]; then
    sed -i '' '/oi init/d' ~/.zshrc
    echo "eval \"\$($OI_PATH init zsh)\"" >> ~/.zshrc
    echo "Successfully updated ~/.zshrc with absolute path: $OI_PATH"
else
    echo "Warning: ~/.zshrc not found. Please manually add: eval \"\$($OI_PATH init zsh)\""
fi

echo "--------------------------------------------------------"
echo "DONE! 'oi' is installed."
echo "CRITICAL: Run 'source ~/.zshrc' in your current terminal."
echo "--------------------------------------------------------"

# Launch config menu at the end
echo "Launching config menu..."
"$OI_PATH" config
