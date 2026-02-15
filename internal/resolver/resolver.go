package resolver

import (
	"oi/internal/checkpoint"
	"oi/internal/learning"
	"os"
	"path/filepath"
	"strings"
)

type Match struct {
	Path         string
	Label        string
	IsCheckpoint bool
	IsPrefix     bool
	IsDir        bool
}

type Resolver struct {
	checkpoints *checkpoint.Manager
	learning    *learning.Engine
	searchPaths []string
}

func NewResolver(cp *checkpoint.Manager, ln *learning.Engine, searchPaths []string) *Resolver {
	return &Resolver{
		checkpoints: cp,
		learning:    ln,
		searchPaths: searchPaths,
	}
}

func (r *Resolver) Resolve(input string) ([]Match, error) {
	// 1. Direct path check (relative or absolute)
	if _, err := os.Stat(input); err == nil {
		abs, err := filepath.Abs(input)
		if err == nil {
			return []Match{{Path: abs, Label: input}}, nil
		}
	}

	// 2. Exact Checkpoint check
	if path, ok := r.checkpoints.Get(input); ok {
		// Priority Rule: Check if a folder in CWD has the EXACT same name
		if _, err := os.Stat(input); err == nil {
			// Folder beats checkpoint if names match exactly
			abs, _ := filepath.Abs(input)
			return []Match{{Path: abs, Label: input}}, nil
		}
		return []Match{{Path: path, Label: input, IsCheckpoint: true}}, nil
	}

	// 3. Exact subfolder of CWD
	files, _ := os.ReadDir(".")
	for _, f := range files {
		if f.IsDir() && f.Name() == input {
			abs, _ := filepath.Abs(input)
			return []Match{{Path: abs, Label: input}}, nil
		}
	}

	// 4. Fuzzy search (Partitioned)
	var localPaths []string
	var globalPaths []string
	pathMap := make(map[string]Match)

	// Helper to collect matches
	collect := func(root string, isLocal bool) {
		rootAbs, _ := filepath.Abs(root)
		dirs, _ := os.ReadDir(rootAbs)
		for _, d := range dirs {
			name := d.Name()
			if strings.Contains(strings.ToLower(name), strings.ToLower(input)) {
				path := filepath.Join(rootAbs, name)

				// If already found (e.g. as local), don't overwrite with global
				if _, exists := pathMap[path]; exists {
					continue
				}

				label := name
				isPrefix := strings.HasPrefix(strings.ToLower(name), strings.ToLower(input))
				isDir := d.IsDir()

				if isLocal {
					label = "./" + label
					localPaths = append(localPaths, path)
				} else {
					globalPaths = append(globalPaths, path)
				}

				pathMap[path] = Match{
					Path:     path,
					Label:    label,
					IsPrefix: isPrefix,
					IsDir:    isDir,
				}
			}
		}
	}

	// First collect from CWD (High Priority)
	collect(".", true)
	// Then collect from Global Search Paths
	for _, root := range r.searchPaths {
		collect(root, false)
	}

	// 5. Apply Ranking within Partitions
	var finalMatches []Match

	rankAndAppend := func(paths []string) {
		if len(paths) == 0 {
			return
		}
		ranked := r.learning.Rank(input, paths)

		// Partition ranked results into Prefix and Non-Prefix
		var prefixMatches []Match
		var otherMatches []Match

		for _, p := range ranked {
			m := pathMap[p]
			if m.IsPrefix && m.IsDir {
				prefixMatches = append(prefixMatches, m)
			} else if m.IsPrefix {
				// Prefix file matches come after prefix dir matches
				otherMatches = append(otherMatches, m)
			} else {
				otherMatches = append(otherMatches, m)
			}
		}
		finalMatches = append(finalMatches, prefixMatches...)
		finalMatches = append(finalMatches, otherMatches...)
	}

	// Process Local Matches first (Absolute Priority)
	rankAndAppend(localPaths)

	// Process Global Matches second
	rankAndAppend(globalPaths)

	return finalMatches, nil
}

func (r *Resolver) ListDirectory(path string) ([]Match, error) {
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}

	var matches []Match
	for _, e := range entries {
		if e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
			fullPath := filepath.Join(path, e.Name())
			matches = append(matches, Match{
				Path:  fullPath,
				Label: e.Name(),
			})
		}
	}
	return matches, nil
}
