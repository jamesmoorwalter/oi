#!/usr/bin/env bash
set -e

# 1. Install via Go
VERSION="v1"
go install -ldflags "-X main.Version=$VERSION" .

# 2. Find absolute path
OI_PATH=$(which oi 2>/dev/null || echo "$HOME/go/bin/oi")

if [ ! -f "$OI_PATH" ]; then
    echo "Error: 'oi' binary not found at $OI_PATH"
    exit 1
fi

# 3. Path instructions
OI_PATH=$(which oi 2>/dev/null || echo "$HOME/go/bin/oi")

echo "--------------------------------------------------------"
echo "DONE! 'oi' is installed at $OI_PATH"
echo "To use 'oi' as a cd-replacement, add this to your shell config:"
echo "eval \"\$($OI_PATH init zsh)\"  # or bash/fish/pwsh"
echo "--------------------------------------------------------"

# Launch config menu at the end
echo "Launching config menu..."
"$OI_PATH" config
