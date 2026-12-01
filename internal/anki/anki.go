package anki

import (
	"fmt"
	"time"
)

// Rating is the user's self-grade for a review.
type Rating int

const (
	Again Rating = iota
	Hard
	Good
	Easy
)

func (r Rating) String() string {
	switch r {
	case Again:
		return "again"
	case Hard:
		return "hard"
	case Good:
		return "good"
	case Easy:
		return "easy"
	}
	return "unknown"
}

// State is the lifecycle state of a card.
type State string

const (
	StateNew       State = "new"
	StateLearning  State = "learning"
	StateReview    State = "review"
	StateMastered  State = "mastered"
)

// Card is the scheduling record for one kanji.
type Card struct {
	ID          string
	State       State
	Reps        int
	Ease        float64
	Interval    int // days
	Lapses      int
	DueDate     time.Time
	LastReview  time.Time
	TotalReviews int
	Streak      int // consecutive good-or-better reviews
}

// NewCard returns a fresh card for a kanji id.
func NewCard(id string, now time.Time) Card {
	return Card{
		ID:      id,
		State:   StateNew,
		Ease:    2.5,
		Interval: 0,
		DueDate: now,
	}
}

const (
	minEase      = 1.3
	firstGood    = 3
	firstEasy    = 4
	firstHard    = 1
	learningMin  = 10 // minutes
	masteryReps  = 5
)

// Schedule applies a rating to a card and returns the updated card.
func Schedule(c Card, rating Rating, now time.Time) Card {
	if c.Ease < minEase {
		c.Ease = minEase
	}
	c.TotalReviews++
	c.LastReview = now

	switch rating {
	case Again:
		c.State = StateLearning
		c.Reps = 0
		c.Interval = 0
		c.Ease = maxFloat(minEase, c.Ease-0.2)
		c.Streak = 0
		c.DueDate = now.Add(learningMin * time.Minute)
		c.Lapses++
	case Hard:
		c.State = StateReview
		c.Interval = maxInt(firstHard, int(float64(c.Interval)*1.2))
		if c.Reps == 0 {
			c.Interval = firstHard
		}
		c.Ease = maxFloat(minEase, c.Ease-0.15)
		c.Streak = 0
		c.DueDate = now.Add(time.Duration(c.Interval) * 24 * time.Hour)
	case Good:
		c.State = StateReview
		if c.Reps == 0 {
			c.Interval = firstGood
		} else {
			c.Interval = maxInt(1, int(float64(c.Interval)*c.Ease))
		}
		c.Reps++
		c.Streak++
		c.DueDate = now.Add(time.Duration(c.Interval) * 24 * time.Hour)
		if c.Reps >= masteryReps && c.Interval >= 21 {
			c.State = StateMastered
		}
	case Easy:
		c.State = StateReview
		if c.Reps == 0 {
			c.Interval = firstEasy
		} else {
			c.Interval = maxInt(1, int(float64(c.Interval)*c.Ease*1.3))
		}
		c.Ease = minFloat(3.5, c.Ease+0.15)
		c.Reps++
		c.Streak++
		c.DueDate = now.Add(time.Duration(c.Interval) * 24 * time.Hour)
		if c.Reps >= masteryReps && c.Interval >= 21 {
			c.State = StateMastered
		}
	}
	return c
}

// Due reports whether the card is due at or before now.
func Due(c Card, now time.Time) bool {
	if c.State == StateNew {
		return true
	}
	return !c.DueDate.After(now)
}

// Validate checks a card record for sanity.
func Validate(c Card) error {
	if c.ID == "" {
		return fmt.Errorf("card id is empty")
	}
	if c.Ease < minEase {
		return fmt.Errorf("ease %.2f below minimum %.2f", c.Ease, minEase)
	}
	if c.Interval < 0 {
		return fmt.Errorf("interval %d is negative", c.Interval)
	}
	return nil
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxFloat(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

func minFloat(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}
