package anki

import (
	"testing"
	"time"
)

func TestNewCard(t *testing.T) {
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	c := NewCard("日", now)
	if c.ID != "日" {
		t.Errorf("id = %q, want 日", c.ID)
	}
	if c.State != StateNew {
		t.Errorf("state = %q, want new", c.State)
	}
	if c.Ease != 2.5 {
		t.Errorf("ease = %v, want 2.5", c.Ease)
	}
	if !c.DueDate.Equal(now) {
		t.Errorf("due = %v, want %v", c.DueDate, now)
	}
}

func TestScheduleAgain(t *testing.T) {
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	c := NewCard("日", now)
	c = Schedule(c, Again, now)
	if c.State != StateLearning {
		t.Errorf("state = %q, want learning", c.State)
	}
	if c.Reps != 0 {
		t.Errorf("reps = %d, want 0", c.Reps)
	}
	if c.Streak != 0 {
		t.Errorf("streak = %d, want 0", c.Streak)
	}
	if c.DueDate.Before(now) {
		t.Errorf("due = %v, want after now", c.DueDate)
	}
}

func TestScheduleGoodFirst(t *testing.T) {
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	c := NewCard("日", now)
	c = Schedule(c, Good, now)
	if c.State != StateReview {
		t.Errorf("state = %q, want review", c.State)
	}
	if c.Interval != 3 {
		t.Errorf("interval = %d, want 3", c.Interval)
	}
	if c.Reps != 1 {
		t.Errorf("reps = %d, want 1", c.Reps)
	}
	if c.Streak != 1 {
		t.Errorf("streak = %d, want 1", c.Streak)
	}
}

func TestScheduleEasyFirst(t *testing.T) {
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	c := NewCard("日", now)
	c = Schedule(c, Easy, now)
	if c.Interval != 4 {
		t.Errorf("interval = %d, want 4", c.Interval)
	}
	if c.Ease <= 2.5 {
		t.Errorf("ease = %v, want > 2.5", c.Ease)
	}
}

func TestScheduleHardFirst(t *testing.T) {
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	c := NewCard("日", now)
	c = Schedule(c, Hard, now)
	if c.Interval != 1 {
		t.Errorf("interval = %d, want 1", c.Interval)
	}
	if c.State != StateReview {
		t.Errorf("state = %q, want review", c.State)
	}
}

func TestScheduleGoodRepeated(t *testing.T) {
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	c := NewCard("日", now)
	c = Schedule(c, Good, now) // interval 3
	c = Schedule(c, Good, now.Add(24*time.Hour))
	if c.Interval <= 3 {
		t.Errorf("interval = %d, want > 3", c.Interval)
	}
	if c.Reps != 2 {
		t.Errorf("reps = %d, want 2", c.Reps)
	}
}

func TestDue(t *testing.T) {
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	c := NewCard("日", now)
	if !Due(c, now) {
		t.Error("new card should be due")
	}
	c = Schedule(c, Good, now)
	if Due(c, now) {
		t.Error("card with future due should not be due")
	}
}

func TestValidate(t *testing.T) {
	c := NewCard("日", time.Now())
	if err := Validate(c); err != nil {
		t.Errorf("valid card: %v", err)
	}
	c.ID = ""
	if err := Validate(c); err == nil {
		t.Error("empty id should fail")
	}
}
