# oi – Context-sensitive cd++

`oi` is an intelligent filesystem navigation tool that extends `cd` with checkpoints, a directory stack, fuzzy search, and learning capabilities.

## Features

- **cd Compatibility**: Works like `cd` with relative or absolute paths.
- **Checkpoints**: Bookmarked directories for quick jumping.
- **Directory Stack**: A separate `oi` history with a time-windowed back-jump.
- **Fuzzy Search**: Unscharfe matching for projects and folders.
- **Interactive Selector**: TUI menu for ambiguous matches (powered by `bubbletea`).
- **Learning**: Ranks frequent choices higher over time.
- **Explainable**: See what `oi` has learned with `oi stats`.

## Installation

1. Build the binary:
   ```bash
   go build -o bin/oi main.go
   ```
2. Add the wrapper to your `.zshrc` (or equivalent):
   ```bash
   eval "$(bin/oi init zsh)"
   ```

## Usage

- `oi <path>`: Standard cd behavior.
- `oi`: Go back in the `oi` stack (or to default checkpoint).
- `oi <name>`: Jump to a checkpoint or fuzzy-matched folder.
- `oi add <name> [path]`: Set a checkpoint (defaults to current dir).
- `oi rm <name>`: Remove a checkpoint.
- `oi list`: List all checkpoints.
- `oi stats`: Show learning and usage statistics.
- `oi reset-learned`: Clear all learning data.

## Configuration

Settings are stored in `~/.config/oi/config.json`.
State (checkpoints, stack, learning) is stored in `~/.local/share/oi/state.json`.
