package learning

import (
	"os"
	"sort"
	"time"

	"oi/internal/state"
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

func calcScore(s state.PathStats, now time.Time) int {
	score := s.Count * 10
	diff := now.Sub(s.LastAccessed)
	if diff < time.Hour {
		score += 1000
	} else if diff < 24*time.Hour {
		score += 500
	} else if diff < 7*24*time.Hour {
		score += 100
	}
	return score
}

// Score gibt den kombinierten Lern-Score für einen einzelnen Pfad zurück.
func (e *Engine) Score(query, path string) int {
	stats, err := e.state.GetLearning(query)
	if err != nil {
		return 0
	}
	s, ok := stats[path]
	if !ok {
		return 0
	}
	return calcScore(s, time.Now())
}

func (e *Engine) Rank(query string, paths []string) []string {
	stats, err := e.state.GetLearning(query)
	if err != nil {
		return paths
	}

	now := time.Now()
	var candidates []Candidate

	for _, p := range paths {
		if _, err := os.Stat(p); err != nil {
			continue
		}
		score := 0
		if s, ok := stats[p]; ok {
			score = calcScore(s, now)
		}
		candidates = append(candidates, Candidate{Path: p, Score: score})
	}

	sort.SliceStable(candidates, func(i, j int) bool {
		return candidates[i].Score > candidates[j].Score
	})

	result := make([]string, len(candidates))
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
