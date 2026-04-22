package main

import (
	"fmt"
	"oi/internal/checkpoint"
	"oi/internal/config"
	"oi/internal/fastls"
	"oi/internal/learning"
	"oi/internal/resolver"
	"oi/internal/selector"
	"oi/internal/shell"
	"oi/internal/stack"
	"oi/internal/state"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

var Version = "v1"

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

				finalizeJump(cfg, prevDir)
				return
			}
		case "off":
			// Disabled
		default:
			// Stack Mode (default): Standard Pop
			prevDir, ok := dirStack.Pop()
			if ok {
				finalizeJump(cfg, prevDir)
				return
			}
		}

		// Stack empty or disabled, try default checkpoint (needs Config only)
		if cfg.DefaultCheckpoint != "" {
			finalizeJump(cfg, cfg.DefaultCheckpoint)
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
	case "memory":
		if len(args) > 1 && args[1] == "reset" {
			if err := learnEngine.Reset(); err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}
			fmt.Fprintf(os.Stderr, "Memory reset\n")
			return
		}
		if len(args) > 1 && args[1] == "prune" {
			n, err := st.PruneLearning()
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}
			fmt.Fprintf(os.Stderr, "Pruned %d entries\n", n)
			return
		}
		stats := learnEngine.GetStats()
		fmt.Fprintf(os.Stderr, "oi Memory:\n")
		for query, entry := range stats {
			fmt.Fprintf(os.Stderr, "  %s:\n", query)
			for path, stats := range entry.Paths {
				fmt.Fprintf(os.Stderr, "    [%d] %s (%s)\n", stats.Count, path, stats.LastAccessed.Format("2006-01-02 15:04"))
			}
		}
		return

	case "why":
		if len(args) < 2 {
			fmt.Fprintf(os.Stderr, "Usage: oi why <query>\n")
			os.Exit(1)
		}
		query := args[1]
		matches, _ := pathResolver.Resolve(query)
		if len(matches) == 0 {
			fmt.Fprintf(os.Stderr, "No matches found for '%s'\n", query)
			return
		}

		fmt.Fprintf(os.Stderr, "Ranking breakdown for '%s':\n", query)
		for _, m := range matches {
			score := learnEngine.Score(query, m.Path)
			reason := "Fuzzy/Prefix"
			if score > 0 {
				reason = fmt.Sprintf("Score(%d)", score)
			}
			fmt.Fprintf(os.Stderr, "  %4d | %s (%s)\n", score, m.Path, reason)
		}
		return

	case "reset-learned":
		_ = learnEngine.Reset()
		fmt.Fprintf(os.Stderr, "Learning reset\n")
		return

	case "set-default":
		if len(args) < 2 {
			fmt.Fprintf(os.Stderr, "Usage: oi set-default <name|path>\n")
			os.Exit(1)
		}
		target := args[1]
		if path, ok := cpManager.Get(target); ok {
			cfg.DefaultCheckpoint = path
		} else {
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
		query := subcommand
		isExact := strings.HasPrefix(query, "//")
		if isExact {
			query = strings.TrimPrefix(query, "//")
		}

		matches, err := pathResolver.Resolve(query)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		if len(matches) == 0 {
			fmt.Fprintf(os.Stderr, "No match found for: %s\n", query)
			os.Exit(1)
		}

		// Exact Mode Filter
		if isExact {
			var exactMatches []resolver.Match
			for _, m := range matches {
				if strings.EqualFold(filepath.Base(m.Path), query) {
					exactMatches = append(exactMatches, m)
				}
			}
			if len(exactMatches) == 0 {
				fmt.Fprintf(os.Stderr, "No exact match found for: %s\n", query)
				os.Exit(1)
			}
			matches = exactMatches
		}

		selected := matches[0]

		if len(matches) > 1 {
			showTUI := cfg.SelectorMode == "always"
			if cfg.SelectorMode == "smart" {
				topScore := learnEngine.Score(query, matches[0].Path)
				secondScore := learnEngine.Score(query, matches[1].Path)
				showTUI = (topScore - secondScore) < cfg.AmbiguityThreshold
			}
			if showTUI {
				chosen, ok := selector.Select(matches, pathResolver, os.Stderr)
				if !ok {
					return
				}
				selected = *chosen
			}
		}

		// Push current dir to stack before jumping (if enabled)
		if cfg.BackJumpMode != "off" {
			cwd, _ := os.Getwd()
			dirStack.Push(cwd)
		}

		// Record choice for learning (if enabled)
		if cfg.LearningEnabled {
			learnEngine.Record(query, selected.Path)
		}

		// Use our centralized landing logic
		finalizeJump(cfg, selected.Path)
	}
}

func finalizeJump(cfg *config.Config, targetPath string) {
	fileInfo, stErr := os.Stat(targetPath)
	if stErr != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", stErr)
		os.Exit(1)
	}

	ttyInfo, _ := os.Stdout.Stat()
	isTTY := (ttyInfo.Mode() & os.ModeCharDevice) != 0

	// 1. Handle Side-Effects (Clear Terminal)
	if cfg.AutoLS && cfg.ClearBeforeLS {
		fmt.Fprint(os.Stderr, "\033[H\033[2J")
	}

	// 2. Handle Side-Effects (Auto-LS)
	if cfg.AutoLS {
		lsPath := targetPath
		if !fileInfo.IsDir() {
			lsPath, _ = os.Getwd()
		}
		fmt.Fprintf(os.Stderr, "\n")
		_ = fastls.LS(lsPath, os.Stderr)
		fmt.Fprintf(os.Stderr, "\n")
	}

	if fileInfo.IsDir() {
		if isTTY {
			// Without the wrapper, we can't 'cd' the parent shell.
			// We print the path as a hint/output.
			fmt.Println(targetPath)
			return
		}

		// Print path for shell wrapper to cd
		fmt.Print(targetPath)
	} else {
		// handle File opening
		ext := filepath.Ext(targetPath)
		app, ok := cfg.FileAssociations[ext]
		if !ok {
			app = cfg.FileAssociations["*"]
			if app == "" {
				app = "Antigravity"
			}
		}

		if isTTY {
			_ = exec.Command("open", "-a", app, targetPath).Run()
			return
		}

		// Tell the wrapper to open it
		fmt.Printf("OPEN:%s:%s", app, targetPath)
	}
}

func printHelp() {
	fmt.Fprintf(os.Stderr, `oi — High-Performance Navigation v1

Usage:
  oi <name|path>       Jump to a checkpoint or fuzzy-match a path
  oi //<exact>         Explicit matching (bypass fuzzy priority)
  oi <file>            Open a file with associated application
  oi                   Quick back-jump (Toggle/Stack mode)

Navigation Power-Tools:
  oi ls [path]         Lightning-fast directory listing (Premium Styling)
  oi memory            Manage the ranking engine's memory
  oi why <query>       Explain why a directory was ranked first
  oi config            Premium interactive settings menu

Configuration & State:
  oi cp, checkpoints   List all saved bookmarks
  oi add <name>        Add a checkpoint at current directory
  oi rm <name>         Remove a checkpoint
  oi set-default <p>   Set fallback path for empty stack
  oi init <shell>      Setup shell integration (zsh, bash, fish, pwsh)

Meta:
  oi memory reset      Clear all learned behavior
  oi memory prune      Remove old, low-frequency entries
  oi --help, -h        Show this help message
  oi --version, -v     Show current version

"oi has a memory. It learns your habits so you can focus on work."
`)
}
