package main

import (
	"fmt"
	"oi/internal/checkpoint"
	"oi/internal/config"
	"oi/internal/fastls"
	"oi/internal/learning"
	"oi/internal/resolver"
	"oi/internal/shell"
	"oi/internal/stack"
	"oi/internal/state"
	"os"
	"path/filepath"
)

var Version = "dev" // Overwritten by build script

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
		os.Exit(1)
	}

	// Stack only depends on JSON, so init it early.
	// Note: NewStack takes maxDepth, timeWindow. BackJumpMode is handled in main.
	// Wait, stack doesn't persist BackJumpMode, config does. Correct.
	dirStack := stack.NewStack(cfg.StackDepth, cfg.TimeWindowMinutes)

	args := os.Args[1:]

	if len(args) == 0 {
		// oi (no args) -> Handle Back-Jump logic
		// This block ONLY uses Config and Stack (JSON). NO SQLite needed.

		switch cfg.BackJumpMode {
		case "toggle":
			// Toggle Mode: Swap current and top of stack
			// 1. Pop previous
			prevDir, ok := dirStack.Pop()
			if ok {
				// 2. Push current (to enable jumping back to it next time)
				cwd, _ := os.Getwd()
				dirStack.Push(cwd) // This appends to stack

				fmt.Print(prevDir)
				return
			}
		case "off":
			// Disabled
		default:
			// Stack Mode (default): Standard Pop
			prevDir, ok := dirStack.Pop()
			if ok {
				fmt.Print(prevDir)
				return
			}
		}

		// Stack empty or disabled, try default checkpoint (needs Config only)
		if cfg.DefaultCheckpoint != "" {
			fmt.Print(cfg.DefaultCheckpoint)
			return
		}

		// No default? Open config menu as fallback or explain
		fmt.Fprintf(os.Stderr, "No arguments, empty stack, and no default checkpoint.\n")
		fmt.Fprintf(os.Stderr, "Tip: Run 'oi config' to setup options or 'oi set-default <path>'\n")
		os.Exit(1)
	}

	// If we are here, we have args -> Need resolution -> Need State (SQLite)
	st, err := state.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading state (sqlite): %v\n", err)
		os.Exit(1)
	}
	defer st.Close()

	cpManager := checkpoint.NewManager(st)
	learnEngine := learning.NewEngine(st)
	pathResolver := resolver.NewResolver(cpManager, learnEngine, cfg.SearchPaths)

	subcommand := args[0]
	switch subcommand {
	case "config":
		if err := config.ShowMenu(cfg); err != nil {
			fmt.Fprintf(os.Stderr, "Error showing menu: %v\n", err)
			os.Exit(1)
		}
		// Since config might have changed, we should ideally reload or just exit.
		// Exiting is fine, next run will pick up changes.
		return

	case "version", "-v", "--version":
		fmt.Fprintf(os.Stderr, "oi version %s\n", Version)
		return

	case "help", "-h", "--help":
		printHelp()
		return

	case "add":
		if len(args) < 2 {
			fmt.Fprintf(os.Stderr, "Usage: oi add <name> [path]\n")
			os.Exit(1)
		}
		name := args[1]
		path, _ := filepath.Abs(".")
		if len(args) > 2 {
			path, _ = filepath.Abs(args[2])
		}
		if err := cpManager.Add(name, path); err != nil {
			fmt.Fprintf(os.Stderr, "Error adding checkpoint: %v\n", err)
			os.Exit(1)
		}
		fmt.Fprintf(os.Stderr, "Added checkpoint: %s -> %s\n", name, path)
		return

	case "rm":
		if len(args) < 2 {
			fmt.Fprintf(os.Stderr, "Usage: oi rm <name>\n")
			os.Exit(1)
		}
		if err := cpManager.Remove(args[1]); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		fmt.Fprintf(os.Stderr, "Removed checkpoint: %s\n", args[1])
		return

	case "ls":
		path := "."
		if len(args) > 1 {
			path = args[1]
		}
		// Use fastls for directory listing to Stdout
		if err := fastls.LS(path, os.Stdout); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		os.Exit(0)
		return

	case "checkpoints", "cp":
		// Renamed from 'list' to be explicit, but keeping 'list' as alias below if desired,
		// or repurposing 'list' for checkpoints if user context implies it.
		// Given user said "parameter list soll durch ls ersetzt werden", I will make 'list' an alias for 'ls' (Directory)?
		// Or remove it?
		// Let's keep "checkpoints" for listing checkpoints.
		checkpoints := cpManager.List()
		if len(checkpoints) == 0 {
			fmt.Fprintf(os.Stderr, "No checkpoints set\n")
			return
		}
		for _, cp := range checkpoints {
			fmt.Fprintf(os.Stderr, "%s -> %s\n", cp.Name, cp.Path)
		}
		return

	case "init":
		if len(args) < 2 {
			fmt.Fprintf(os.Stderr, "Usage: oi init <shell>\n")
			os.Exit(1)
		}
		exe, err := os.Executable()
		if err != nil {
			exe = "oi" // Fallback to PATH
		}
		wrapper, err := shell.GenerateWrapper(args[1], exe)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(wrapper)
		return

	case "stats":
		stats := learnEngine.GetStats()
		fmt.Fprintf(os.Stderr, "Learning Stats:\n")
		for query, entry := range stats {
			fmt.Fprintf(os.Stderr, "  %s:\n", query)
			for path, count := range entry.Paths {
				fmt.Fprintf(os.Stderr, "    %d x %s\n", count, path)
			}
		}
		return

	case "reset-learned":
		if err := learnEngine.Reset(); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		fmt.Fprintf(os.Stderr, "Learning data reset\n")
		return

	case "set-default":
		if len(args) < 2 {
			fmt.Fprintf(os.Stderr, "Usage: oi set-default <name|path>\n")
			os.Exit(1)
		}
		target := args[1]
		// Check if it's a checkpoint name
		if path, ok := cpManager.Get(target); ok {
			cfg.DefaultCheckpoint = path
		} else {
			// Otherwise treat as absolute path
			abs, err := filepath.Abs(target)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error resolving path: %v\n", err)
				os.Exit(1)
			}
			cfg.DefaultCheckpoint = abs
		}
		if err := cfg.Save(); err != nil {
			fmt.Fprintf(os.Stderr, "Error saving config: %v\n", err)
			os.Exit(1)
		}
		fmt.Fprintf(os.Stderr, "Default checkpoint set to: %s\n", cfg.DefaultCheckpoint)
		return

	default:
		// Normal jump
		matches, err := pathResolver.Resolve(subcommand)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		if len(matches) == 0 {
			fmt.Fprintf(os.Stderr, "No match found for: %s\n", subcommand)
			os.Exit(1)
		}

		// Navigation: ALWAYS take the first match (which is now strictly prioritized and ranked)
		// The TUI selector is removed from the jump flow to ensure zero-friction navigation.
		selected := matches[0]

		// Push current dir to stack before jumping (if enabled)
		if cfg.BackJumpMode != "off" {
			cwd, _ := os.Getwd()
			dirStack.Push(cwd)
		}

		// Record choice for learning (if enabled)
		if cfg.LearningEnabled {
			learnEngine.Record(subcommand, selected.Path)
		}

		// Check if we are running in a terminal (not captured by a script)
		// If stdout is a TTY, the shell wrapper is NOT active.
		fileInfo, _ := os.Stdout.Stat()
		if (fileInfo.Mode() & os.ModeCharDevice) != 0 {
			fmt.Fprintf(os.Stderr, "\n> [!TIP]\n")
			fmt.Fprintf(os.Stderr, "> You are running 'oi' directly in a terminal.\n")
			fmt.Fprintf(os.Stderr, "> For the jump-magic to work, you need the shell function.\n")
			fmt.Fprintf(os.Stderr, "> Run 'oi config' to adjust settings.\n\n")

			fmt.Fprintf(os.Stderr, "Target path: %s\n", selected.Path)
			return
		}

		// Auto-LS: Print listing to Stderr (so it's visible but not captured by shell)
		if cfg.AutoLS {
			// Print a newline for spacing
			fmt.Fprintf(os.Stderr, "\n")
			_ = fastls.LS(selected.Path, os.Stderr)
			fmt.Fprintf(os.Stderr, "\n")
		}

		// Print path for shell wrapper to cd
		fmt.Print(selected.Path)
	}
}

func printHelp() {
	fmt.Fprintf(os.Stderr, `oi - Context-sensitive navigation

Usage:
  oi <name|path>       Jump to a checkpoint or fuzzy-match a path
  oi                   Jump back (or toggle, depending on config)
  oi ls [path]         List files in directory (High-performance)
  oi cp, checkpoints   List all checkpoints
  oi add <name> [path] Add a new checkpoint (defaults to CWD)
  oi rm <name>         Remove a checkpoint
  oi config            Open interactive configuration menu
  oi set-default <p>   Set a fallback path when stack is empty
  oi stats             Show learning statistics
  oi reset-learned     Reset learning data
  oi init <shell>      Output shell wrapper (zsh, bash, fish, pwsh)
  oi --help, -h        Show this help message
  oi --version, -v     Show version

`)
}
