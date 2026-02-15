# oi — High-Performance Context-Aware Navigation

`oi` is a navigation copilot for your terminal. It learns your habits, prioritizes your local context, and ensures that moving between projects is a matter of muscle memory, not typing.

## 🧠 Navigation with a Memory

Unlike standard `cd`, `oi` has a memory. It tracks:

- **Frequency**: How often you visit a directory.
- **Recency**: Recent visits get a massive priority boost.
- **Context**: Local subfolders always beat distant matches.

Run `oi memory` to see what `oi` knows, or `oi why <query>` to understand exactly why a specific path was chosen.

## 🚀 Speed & Robustness

- **Bulletproof Integration**: Shell wrappers use absolute paths and local variable isolation to prevent any environment collisions.
- **No Lag**: `oi` bypasses heavy shell hooks (like Git prompt updates) during navigation, ensuring sub-5ms jumps.
- **High-Performance LS**: A built-in, lightning-fast Go directory lister (`oi ls`) optimized for visual scannability.

## 🛠 Installation

### Via Go

```bash
go install github.com/jamesmoorwalter/oi@latest
```

### Shell Integration

Add the following to your shell config:

- **Zsh/Bash**: `eval "$(oi init zsh)"`
- **Fish**: `oi init fish | source`

## ⌨️ Usage

- `oi <query>`: Jump to the best match (Checkpoint or Folder).
- `oi //<exact>`: Match the directory name exactly (bypass fuzzy).
- `oi <file>`: Open the file with your associated application.
- `oi`: Quick back-jump (Toggle/Stack mode).
- `oi ls [path]`: Fast directory listing with premium styling.
- `oi memory`: Manage the ranking engine's memory.
- `oi why <query>`: Explain the current ranking logic for a query.
- `oi config`: Open the interactive settings menu.

---

Navigation as gelerntes Verhalten, nicht als Tipparbeit. 🚀🏁
