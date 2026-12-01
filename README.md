# Kanji Anki

An Anki-style spaced-repetition kanji trainer as a terminal game.

Kanji Anki shows you a kanji, you recall the reading, and you self-grade
(Again / Hard / Good / Easy). A simplified SM-2 scheduler decides when each
kanji is due again. The interface is a bright ocean-arcade TUI in the same
style as [kotoba-line](https://github.com/superposition/kotoba-line).

## Install

```sh
go build -o kanji-anki ./cmd/kanji-anki
```

## Run

```sh
./kanji-anki
```

The game opens on the dashboard. Press **enter** to start a review session,
**d** for the deck, **s** for stats, **q** to quit.

## How it works

- **Cards**: one per seed kanji (73 kanji with kun/on readings, meanings, and an example word).
- **Scheduling**: simplified SM-2. Again → learning (10 min), Hard → 1 day,
  Good → 3 days (first) then `interval × ease`, Easy → 4 days (first) then
  `interval × ease × 1.3`. Ease starts at 2.5, floors at 1.3, caps at 3.5.
- **Mastery**: a card is mastered after 5 good-or-better reps with an interval ≥ 21 days.
- **Persistence**: SQLite at `state/kanji-anki.sqlite` (override with
  `KANJI_ANKI_DB` or `KANJI_ANKI_DIR`).

## Screens

- **Dashboard** — due count, new count, mastery %, reviews today, total reviews.
- **Review** — kanji + prompt, type the reading, reveal, self-grade with 1/2/3/4.
- **Deck** — every kanji with its state (new / learning / review / mastered) and due marker.
- **Stats** — total reviews, today, and per-state counts.

## Seed content

`internal/kanji/seed.json` holds the kanji. Each entry has kun/on readings, a
meaning, and one example word with its reading and meaning. Add more kanji by
dropping entries into the JSON — the loader validates that every entry has a
kanji, an id, and at least one reading.

## Layout

```
cmd/kanji-anki/      entry point
internal/kanji/      seed data + loader
internal/anki/       SM-2 scheduler (pure, tested)
internal/store/      SQLite persistence
internal/tui/atoms/  ANSI colors, frames, meters, dither (adapted from kotoba-line)
internal/tui/app/    Bubble Tea model (dashboard, review, deck, stats)
```

## Tests

```sh
go test ./...
```
