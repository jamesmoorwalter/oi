package checkpoint

import (
	"oi/internal/state"
)

type Manager struct {
	state *state.State
}

func NewManager(s *state.State) *Manager {
	return &Manager{state: s}
}

func (m *Manager) Add(name, path string) error {
	// Check if exists first to potentially update
	return m.state.AddCheckpoint(name, path)
}

func (m *Manager) Remove(name string) error {
	// We might want to check if it exists first to return error,
	// but SQL delete is idempotent if not exists (returns 0 rows affected).
	// For CLI UX, let's just try delete.
	return m.state.RemoveCheckpoint(name)
}

func (m *Manager) Get(name string) (string, bool) {
	return m.state.GetCheckpoint(name)
}

func (m *Manager) List() []state.Checkpoint {
	cps, _ := m.state.ListCheckpoints()
	return cps
}
