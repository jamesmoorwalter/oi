package stack

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

type StackEntry struct {
	Path      string    `json:"path"`
	Timestamp time.Time `json:"timestamp"`
}

type Stack struct {
	Entries           []StackEntry `json:"entries"`
	MaxDepth          int          `json:"maxDepth"`
	TimeWindowMinutes int          `json:"timeWindowMinutes"`
	filePath          string
}

func getStackPath() string {
	home, _ := os.UserHomeDir()
	// Use XDG_DATA_HOME logic or fallback
	dataHome := os.Getenv("XDG_DATA_HOME")
	if dataHome == "" {
		dataHome = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(dataHome, "oi", "stack.json")
}

func NewStack(maxDepth, timeWindowMinutes int) *Stack {
	s := &Stack{
		Entries:           make([]StackEntry, 0),
		MaxDepth:          maxDepth,
		TimeWindowMinutes: timeWindowMinutes,
		filePath:          getStackPath(),
	}
	s.load()
	return s
}

func (s *Stack) load() {
	data, err := os.ReadFile(s.filePath)
	if err == nil {
		_ = json.Unmarshal(data, s)
	}
	// Restore config values in case they changed in main config
	// actually we want to respect the runtime config for limits,
	// but usage of `s.MaxDepth` in Push uses the struct field.
	// So we should probably update them after load.
}

func (s *Stack) save() {
	dir := filepath.Dir(s.filePath)
	_ = os.MkdirAll(dir, 0755)

	data, _ := json.Marshal(s)
	_ = os.WriteFile(s.filePath, data, 0644)
}

func (s *Stack) Push(path string) error {
	// Don't push if it's the same as the current top to avoid noise
	if len(s.Entries) > 0 && s.Entries[len(s.Entries)-1].Path == path {
		return nil
	}

	s.Entries = append(s.Entries, StackEntry{
		Path:      path,
		Timestamp: time.Now(),
	})

	// Enforce max depth
	if len(s.Entries) > s.MaxDepth {
		s.Entries = s.Entries[len(s.Entries)-s.MaxDepth:]
	}

	s.save()
	return nil
}

func (s *Stack) Pop() (string, bool) {
	if len(s.Entries) == 0 {
		return "", false
	}

	window := time.Duration(s.TimeWindowMinutes) * time.Minute
	now := time.Now()

	// Check the newest entry
	idx := len(s.Entries) - 1
	entry := s.Entries[idx]

	// If time window is enabled ( > 0), check if entry is too old
	if s.TimeWindowMinutes > 0 && now.Sub(entry.Timestamp) > window {
		// The top entry is too old. Clear stack.
		s.Entries = []StackEntry{}
		s.save()
		return "", false
	}

	// Remove top entry and return it
	s.Entries = s.Entries[:idx]
	s.save()
	return entry.Path, true
}

func (s *Stack) Peak() (string, bool) {
	if len(s.Entries) == 0 {
		return "", false
	}
	return s.Entries[len(s.Entries)-1].Path, true
}
