package state

import (
	"database/sql"
	"os"
	"path/filepath"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type Checkpoint struct {
	Name string
	Path string
}

type PathStats struct {
	Count        int
	LastAccessed time.Time
}

type LearningEntry struct {
	Query string
	Paths map[string]PathStats // path -> stats
}

type State struct {
	db *sql.DB
}

func GetStatePath() string {
	dataDir, err := os.UserHomeDir()
	if err == nil {
		return filepath.Join(dataDir, ".local", "share", "oi", "oi.db")
	}
	// Fallback
	return "oi.db"
}

func Load() (*State, error) {
	dbPath := GetStatePath()
	if err := os.MkdirAll(filepath.Dir(dbPath), 0755); err != nil {
		return nil, err
	}

	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, err
	}

	s := &State{db: db}
	if err := s.initSchema(); err != nil {
		db.Close()
		return nil, err
	}

	return s, nil
}

func (s *State) initSchema() error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS checkpoints (
			name TEXT PRIMARY KEY,
			path TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS learning (
			query TEXT NOT NULL,
			path TEXT NOT NULL,
			count INTEGER DEFAULT 1,
			last_accessed DATETIME DEFAULT CURRENT_TIMESTAMP,
			PRIMARY KEY (query, path)
		);`,
	}

	for _, q := range queries {
		if _, err := s.db.Exec(q); err != nil {
			return err
		}
	}

	// Migration: Add last_accessed if it doesn't exist (robustness)
	_, _ = s.db.Exec(`ALTER TABLE learning ADD COLUMN last_accessed DATETIME DEFAULT CURRENT_TIMESTAMP`)

	return nil
}

func (s *State) Close() error {
	return s.db.Close()
}

// -- Checkpoints --

func (s *State) AddCheckpoint(name, path string) error {
	_, err := s.db.Exec(`INSERT OR REPLACE INTO checkpoints (name, path) VALUES (?, ?)`, name, path)
	return err
}

func (s *State) RemoveCheckpoint(name string) error {
	_, err := s.db.Exec(`DELETE FROM checkpoints WHERE name = ?`, name)
	return err
}

func (s *State) ListCheckpoints() ([]Checkpoint, error) {
	rows, err := s.db.Query(`SELECT name, path FROM checkpoints ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var checkpoints []Checkpoint
	for rows.Next() {
		var c Checkpoint
		if err := rows.Scan(&c.Name, &c.Path); err != nil {
			return nil, err
		}
		checkpoints = append(checkpoints, c)
	}
	return checkpoints, nil
}

func (s *State) GetCheckpoint(name string) (string, bool) {
	var path string
	err := s.db.QueryRow(`SELECT path FROM checkpoints WHERE name = ?`, name).Scan(&path)
	if err == sql.ErrNoRows {
		return "", false
	}
	if err != nil {
		return "", false
	}
	return path, true
}

// -- Learning --

func (s *State) RecordLearning(query, path string) error {
	_, err := s.db.Exec(`
		INSERT INTO learning (query, path, count, last_accessed) VALUES (?, ?, 1, CURRENT_TIMESTAMP)
		ON CONFLICT(query, path) DO UPDATE SET count = count + 1, last_accessed = CURRENT_TIMESTAMP
	`, query, path)
	return err
}

func (s *State) GetLearning(query string) (map[string]PathStats, error) {
	rows, err := s.db.Query(`SELECT path, count, last_accessed FROM learning WHERE query = ?`, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	res := make(map[string]PathStats)
	for rows.Next() {
		var path string
		var count int
		var lastAccessed time.Time
		if err := rows.Scan(&path, &count, &lastAccessed); err != nil {
			return nil, err
		}
		res[path] = PathStats{Count: count, LastAccessed: lastAccessed}
	}
	return res, nil
}

func (s *State) GetAllLearning() (map[string]LearningEntry, error) {
	rows, err := s.db.Query(`SELECT query, path, count, last_accessed FROM learning`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	res := make(map[string]LearningEntry)
	for rows.Next() {
		var query, path string
		var count int
		var lastAccessed time.Time
		if err := rows.Scan(&query, &path, &count, &lastAccessed); err != nil {
			return nil, err
		}

		entry, ok := res[query]
		if !ok {
			entry = LearningEntry{Query: query, Paths: make(map[string]PathStats)}
		}
		entry.Paths[path] = PathStats{Count: count, LastAccessed: lastAccessed}
		res[query] = entry
	}
	return res, nil
}

func (s *State) ResetLearning() error {
	_, err := s.db.Exec(`DELETE FROM learning`)
	return err
}

func (s *State) PruneLearning() (int64, error) {
	res, err := s.db.Exec(`DELETE FROM learning WHERE count <= 1 AND last_accessed < datetime('now', '-30 days')`)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
