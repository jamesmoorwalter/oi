package fastls

import (
	"bufio"
	"io"
	"os"
	"sort"
	"strings"

	"golang.org/x/term"
)

// ANSI Color Codes for maximum speed (avoiding lipgloss init/allocs)
const (
	colorDir   = "\x1b[1;34m"     // Bold Blue
	colorExec  = "\x1b[1;32m"     // Bold Green
	colorFile  = "\x1b[38;5;252m" // Gray/Whiteish
	colorReset = "\x1b[0m"
)

// LS lists directory contents with high performance to a given writer.
func LS(path string, out io.Writer) error {
	entries, err := os.ReadDir(path)
	if err != nil {
		return err
	}

	// Sort manually for consistency (OS doesn't guarantee order)
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Name() < entries[j].Name()
	})

	// Get terminal width for grid layout
	width, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		width = 80 // Fallback
	}

	// Use buffered writer for speed
	w := bufio.NewWriter(out)
	defer w.Flush()

	// Simple flow layout: Print items separated by 2 spaces, wrap at width.
	// This avoids complex column calculations but is very fast.
	currentLineLen := 0

	for _, entry := range entries {
		name := entry.Name()
		displayName := name
		isDir := entry.IsDir()

		// Skip hidden files if not requested (standard ls behavior usually excludes dotfiles unless -a)
		// But let's assume user wants to see what's important. Just follow standard `ls` default (hide dotfiles).
		if strings.HasPrefix(name, ".") {
			continue
		}

		// Styling
		var styledName string
		if isDir {
			styledName = colorDir + name + "/" + colorReset
			displayName = name + "/"
		} else {
			info, err := entry.Info()
			if err == nil && (info.Mode()&0111) != 0 {
				styledName = colorExec + name + "*" + colorReset
				displayName = name + "*"
			} else {
				styledName = colorFile + name + colorReset
			}
		}

		// Check if we need a newline
		// Length of visible chars + separator
		displayLen := len(displayName) + 2

		if currentLineLen+displayLen > width {
			w.WriteString("\n")
			currentLineLen = 0
		}

		w.WriteString(styledName)
		w.WriteString("  ")
		currentLineLen += displayLen
	}

	// Ensure final newline
	if currentLineLen > 0 {
		w.WriteString("\n")
	}

	return nil
}
