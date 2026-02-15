package learning

import (
	"oi/internal/state"
	"sort"
	"time"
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
	stats, err := e.state.GetLearning(query)
	if err != nil {
		return paths
	}

	candidates := make([]Candidate, len(paths))
	now := time.Now()

	for i, p := range paths {
		score := 0
		if s, ok := stats[p]; ok {
			// Base score is frequency
			score = s.Count * 10

			// Recency Bonus
			diff := now.Sub(s.LastAccessed)
			if diff < time.Hour {
				score += 1000 // Massive bonus for very recent
			} else if diff < 24*time.Hour {
				score += 500 // Big bonus for today
			} else if diff < 7*24*time.Hour {
				score += 100 // Small bonus for this week
			}
		}

		candidates[i] = Candidate{
			Path:  p,
			Score: score,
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
