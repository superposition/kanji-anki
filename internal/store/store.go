package store

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"

	"github.com/superposition/kanji-anki/internal/anki"
)

// Store is the SQLite-backed persistence for kanji cards and review log.
type Store struct {
	path string
}

func New(path string) Store {
	return Store{path: path}
}

func DefaultPath() string {
	if dbPath := strings.TrimSpace(os.Getenv("KANJI_ANKI_DB")); dbPath != "" {
		return dbPath
	}
	if dir := strings.TrimSpace(os.Getenv("KANJI_ANKI_DIR")); dir != "" {
		return filepath.Join(dir, "kanji-anki.sqlite")
	}
	return filepath.Join("state", "kanji-anki.sqlite")
}

func (s Store) Path() string { return s.path }

func (s Store) open() (*sql.DB, error) {
	if s.path == "" {
		return nil, fmt.Errorf("store path is empty")
	}
	if dir := filepath.Dir(s.path); dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("mkdir store dir: %w", err)
		}
	}
	db, err := sql.Open("sqlite", s.path)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	if err := s.migrate(db); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func (s Store) migrate(db *sql.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS cards (
			id TEXT PRIMARY KEY,
			state TEXT NOT NULL,
			reps INTEGER NOT NULL DEFAULT 0,
			ease REAL NOT NULL DEFAULT 2.5,
			interval INTEGER NOT NULL DEFAULT 0,
			lapses INTEGER NOT NULL DEFAULT 0,
			due_date TEXT NOT NULL,
			last_review TEXT,
			total_reviews INTEGER NOT NULL DEFAULT 0,
			streak INTEGER NOT NULL DEFAULT 0
		);
		CREATE TABLE IF NOT EXISTS reviews (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			card_id TEXT NOT NULL,
			rating TEXT NOT NULL,
			reviewed_at TEXT NOT NULL
		);
		CREATE INDEX IF NOT EXISTS idx_reviews_card ON reviews(card_id);
		CREATE INDEX IF NOT EXISTS idx_reviews_at ON reviews(reviewed_at);
	`)
	if err != nil {
		return fmt.Errorf("migrate sqlite: %w", err)
	}
	return nil
}

// LoadCards returns all card records keyed by id.
func (s Store) LoadCards() (map[string]anki.Card, error) {
	db, err := s.open()
	if err != nil {
		return nil, err
	}
	defer db.Close()

	rows, err := db.Query(`SELECT id, state, reps, ease, interval, lapses, due_date, last_review, total_reviews, streak FROM cards`)
	if err != nil {
		return nil, fmt.Errorf("query cards: %w", err)
	}
	defer rows.Close()

	out := make(map[string]anki.Card)
	for rows.Next() {
		var c anki.Card
		var state string
		var dueDate, lastReview string
		if err := rows.Scan(&c.ID, &state, &c.Reps, &c.Ease, &c.Interval, &c.Lapses, &dueDate, &lastReview, &c.TotalReviews, &c.Streak); err != nil {
			return nil, fmt.Errorf("scan card: %w", err)
		}
		c.State = anki.State(state)
		c.DueDate, _ = time.Parse(time.RFC3339, dueDate)
		if lastReview != "" {
			c.LastReview, _ = time.Parse(time.RFC3339, lastReview)
		}
		out[c.ID] = c
	}
	return out, rows.Err()
}

// SaveCard upserts a card record.
func (s Store) SaveCard(c anki.Card) error {
	db, err := s.open()
	if err != nil {
		return err
	}
	defer db.Close()

	lastReview := ""
	if !c.LastReview.IsZero() {
		lastReview = c.LastReview.UTC().Format(time.RFC3339)
	}
	_, err = db.Exec(`
		INSERT INTO cards (id, state, reps, ease, interval, lapses, due_date, last_review, total_reviews, streak)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			state=excluded.state, reps=excluded.reps, ease=excluded.ease, interval=excluded.interval,
			lapses=excluded.lapses, due_date=excluded.due_date, last_review=excluded.last_review,
			total_reviews=excluded.total_reviews, streak=excluded.streak
	`, c.ID, string(c.State), c.Reps, c.Ease, c.Interval, c.Lapses,
		c.DueDate.UTC().Format(time.RFC3339), lastReview, c.TotalReviews, c.Streak)
	if err != nil {
		return fmt.Errorf("save card: %w", err)
	}
	return nil
}

// LogReview appends a review event.
func (s Store) LogReview(cardID string, rating anki.Rating, at time.Time) error {
	db, err := s.open()
	if err != nil {
		return err
	}
	defer db.Close()
	_, err = db.Exec(`INSERT INTO reviews (card_id, rating, reviewed_at) VALUES (?, ?, ?)`,
		cardID, rating.String(), at.UTC().Format(time.RFC3339))
	if err != nil {
		return fmt.Errorf("log review: %w", err)
	}
	return nil
}

// ReviewCount returns the number of reviews logged for a card.
func (s Store) ReviewCount(cardID string) (int, error) {
	db, err := s.open()
	if err != nil {
		return 0, err
	}
	defer db.Close()
	var n int
	err = db.QueryRow(`SELECT COUNT(*) FROM reviews WHERE card_id = ?`, cardID).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("count reviews: %w", err)
	}
	return n, nil
}

// TotalReviews returns the number of reviews logged overall.
func (s Store) TotalReviews() (int, error) {
	db, err := s.open()
	if err != nil {
		return 0, err
	}
	defer db.Close()
	var n int
	err = db.QueryRow(`SELECT COUNT(*) FROM reviews`).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("count total reviews: %w", err)
	}
	return n, nil
}

// ReviewsToday returns the number of reviews logged today (local date).
func (s Store) ReviewsToday(now time.Time) (int, error) {
	db, err := s.open()
	if err != nil {
		return 0, err
	}
	defer db.Close()
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	end := start.Add(24 * time.Hour)
	var n int
	err = db.QueryRow(`SELECT COUNT(*) FROM reviews WHERE reviewed_at >= ? AND reviewed_at < ?`,
		start.UTC().Format(time.RFC3339), end.UTC().Format(time.RFC3339)).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("count today: %w", err)
	}
	return n, nil
}
