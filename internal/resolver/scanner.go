package resolver

import (
	"os"
	"path/filepath"
)

func (r *Resolver) Scan() ([]Match, error) {
	var results []Match
	maxDepth := 3 // Configurable later

	for _, root := range r.searchPaths {
		err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return nil // Skip errors
			}
			if !info.IsDir() {
				return nil
			}

			// Calculate depth relative to root
			rel, _ := filepath.Rel(root, path)
			if rel == "." {
				return nil
			}
			depth := len(filepath.SplitList(rel))
			if depth > maxDepth {
				return filepath.SkipDir
			}

			// Add as candidate
			results = append(results, Match{
				Path:  path,
				Label: filepath.Base(path),
			})
			return nil
		})
		if err != nil {
			return nil, err
		}
	}

	return results, nil
}
