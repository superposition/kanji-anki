package store

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/superposition/kanji-anki/internal/anki"
)

func TestStoreRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.sqlite")
	s := New(path)

	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	c := anki.NewCard("日", now)
	c = anki.Schedule(c, anki.Good, now)

	if err := s.SaveCard(c); err != nil {
		t.Fatalf("SaveCard: %v", err)
	}

	loaded, err := s.LoadCards()
	if err != nil {
		t.Fatalf("LoadCards: %v", err)
	}
	got, ok := loaded["日"]
	if !ok {
		t.Fatal("card 日 not found after save")
	}
	if got.State != anki.StateReview {
		t.Errorf("state = %q, want review", got.State)
	}
	if got.Interval != 3 {
		t.Errorf("interval = %d, want 3", got.Interval)
	}

	if err := s.LogReview("日", anki.Good, now); err != nil {
		t.Fatalf("LogReview: %v", err)
	}
	n, err := s.ReviewCount("日")
	if err != nil {
		t.Fatalf("ReviewCount: %v", err)
	}
	if n != 1 {
		t.Errorf("review count = %d, want 1", n)
	}

	total, err := s.TotalReviews()
	if err != nil {
		t.Fatalf("TotalReviews: %v", err)
	}
	if total != 1 {
		t.Errorf("total reviews = %d, want 1", total)
	}

	today, err := s.ReviewsToday(now)
	if err != nil {
		t.Fatalf("ReviewsToday: %v", err)
	}
	if today != 1 {
		t.Errorf("today = %d, want 1", today)
	}
}
