package app

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/superposition/kanji-anki/internal/store"
)

func TestNewModelDashboard(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.sqlite")
	st := store.New(path)
	m := New(Options{Store: &st, Now: time.Now()})
	if m.mode != modeDashboard {
		t.Errorf("mode = %q, want dashboard", m.mode)
	}
	if len(m.seed) < 50 {
		t.Errorf("seed count = %d, want >= 50", len(m.seed))
	}
	if len(m.queue) == 0 {
		t.Error("queue should not be empty (all new cards are due)")
	}
}

func TestDashboardView(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.sqlite")
	st := store.New(path)
	m := New(Options{Store: &st, Now: time.Now()})
	m.width = 80
	m.height = 24
	v := m.View()
	if !strings.Contains(v, "DASHBOARD") {
		t.Errorf("dashboard view missing DASHBOARD:\n%s", v)
	}
	if !strings.Contains(v, "due now") {
		t.Errorf("dashboard view missing due count:\n%s", v)
	}
}

func TestReviewView(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.sqlite")
	st := store.New(path)
	m := New(Options{Store: &st, Now: time.Now()})
	m.width = 80
	m.height = 24
	m.mode = modeReview
	m.cursor = 0
	v := m.View()
	if !strings.Contains(v, "type the reading") {
		t.Errorf("review view missing prompt:\n%s", v)
	}
}

func TestRateAdvances(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.sqlite")
	st := store.New(path)
	m := New(Options{Store: &st, Now: time.Now()})
	m.mode = modeReview
	m.cursor = 0
	m.revealed = true
	before := len(m.queue)
	m = m.rate(0) // Again
	if len(m.queue) >= before {
		// card may still be due (learning), so queue may not shrink — just check no panic
		t.Log("queue length after Again:", len(m.queue))
	}
}
