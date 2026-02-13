package learning

import (
	"oi/internal/state"
	"sort"
)

type Engine struct {
	state *state.State
}

func NewEngine(s *state.State) *Engine {
	return &Engine{state: s}
}

func (e *Engine) Record(query, chosenPath string) error {
	return e.state.RecordLearning(query, chosenPath)
}

type Candidate struct {
	Path  string
	Score int
}

func (e *Engine) Rank(query string, paths []string) []string {
	// Ideally we'd do this in SQL, but for now we fetch and sort in memory
	// to match the existing interface signature efficiently enough for small datasets
	counts, err := e.state.GetLearning(query)
	if err != nil {
		return paths // Return unsorted on error
	}

	candidates := make([]Candidate, len(paths))
	for i, p := range paths {
		candidates[i] = Candidate{
			Path:  p,
			Score: counts[p],
		}
	}

	sort.SliceStable(candidates, func(i, j int) bool {
		return candidates[i].Score > candidates[j].Score
	})

	result := make([]string, len(paths))
	for i, c := range candidates {
		result[i] = c.Path
	}
	return result
}

func (e *Engine) Reset() error {
	return e.state.ResetLearning()
}

func (e *Engine) GetStats() map[string]state.LearningEntry {
	stats, _ := e.state.GetAllLearning()
	return stats
}
