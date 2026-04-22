package learning

import (
	"oi/internal/state"
	"testing"
	"time"
)

func TestCalcScore_NoHistory(t *testing.T) {
	now := time.Now()
	s := state.PathStats{}
	got := calcScore(s, now)
	if got != 0 {
		t.Errorf("expected 0 for empty stats, got %d", got)
	}
}

func TestCalcScore_FrequencyOnly(t *testing.T) {
	now := time.Now()
	s := state.PathStats{
		Count:        3,
		LastAccessed: now.Add(-8 * 24 * time.Hour),
	}
	got := calcScore(s, now)
	if got != 30 {
		t.Errorf("expected 30 (3*10), got %d", got)
	}
}

func TestCalcScore_RecencyHour(t *testing.T) {
	now := time.Now()
	s := state.PathStats{
		Count:        1,
		LastAccessed: now.Add(-30 * time.Minute),
	}
	got := calcScore(s, now)
	if got != 1010 {
		t.Errorf("expected 1010 (1*10 + 1000), got %d", got)
	}
}

func TestCalcScore_RecencyToday(t *testing.T) {
	now := time.Now()
	s := state.PathStats{
		Count:        2,
		LastAccessed: now.Add(-4 * time.Hour),
	}
	got := calcScore(s, now)
	if got != 520 {
		t.Errorf("expected 520 (2*10 + 500), got %d", got)
	}
}

func TestCalcScore_RecencyWeek(t *testing.T) {
	now := time.Now()
	s := state.PathStats{
		Count:        1,
		LastAccessed: now.Add(-3 * 24 * time.Hour),
	}
	got := calcScore(s, now)
	if got != 110 {
		t.Errorf("expected 110 (1*10 + 100), got %d", got)
	}
}
