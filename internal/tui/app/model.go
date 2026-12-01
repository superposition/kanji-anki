package app

import (
	"fmt"
	"sort"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/superposition/kanji-anki/internal/anki"
	"github.com/superposition/kanji-anki/internal/kanji"
	"github.com/superposition/kanji-anki/internal/store"
	"github.com/superposition/kanji-anki/internal/tui/atoms"
)

type screenMode string

const (
	modeDashboard screenMode = "dashboard"
	modeReview    screenMode = "review"
	modeDeck      screenMode = "deck"
	modeStats     screenMode = "stats"
)

type Options struct {
	Store *store.Store
	Now   time.Time
}

type Model struct {
	width  int
	height int
	mode   screenMode
	store  *store.Store
	now    time.Time

	seed   []kanji.Kanji
	cards  map[string]anki.Card
	queue  []kanji.Kanji
	cursor int // index into queue

	input   string
	revealed bool
	last    string
	err     string
	tick    int
}

func New(opts Options) Model {
	now := opts.Now
	if now.IsZero() {
		now = time.Now()
	}
	seed, err := kanji.All()
	if err != nil {
		return Model{mode: modeDashboard, now: now, err: err.Error()}
	}

	st := opts.Store
	if st == nil {
		s := store.New(store.DefaultPath())
		st = &s
	}

	cards := make(map[string]anki.Card)
	if loaded, err := st.LoadCards(); err == nil {
		cards = loaded
	}
	// ensure every seed kanji has a card record (new)
	for _, k := range seed {
		if _, ok := cards[k.ID]; !ok {
			cards[k.ID] = anki.NewCard(k.ID, now)
		}
	}

	m := Model{
		mode:  modeDashboard,
		store: st,
		now:   now,
		seed:  seed,
		cards: cards,
	}
	m.rebuildQueue()
	return m
}

func (m Model) Init() tea.Cmd {
	return tick()
}

type tickMsg struct{}

func tick() tea.Cmd {
	return tea.Tick(time.Second, func(time.Time) tea.Msg {
		return tickMsg{}
	})
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tickMsg:
		m.tick++
		return m, tick()
	case tea.KeyMsg:
		if msg.String() == "q" || msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		switch m.mode {
		case modeDashboard:
			return m.updateDashboard(msg)
		case modeReview:
			return m.updateReview(msg)
		case modeDeck:
			return m.updateDeck(msg)
		case modeStats:
			return m.updateStats(msg)
		}
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	}
	return m, nil
}

func (m *Model) rebuildQueue() {
	m.queue = m.queue[:0]
	for _, k := range m.seed {
		c := m.cards[k.ID]
		if anki.Due(c, m.now) {
			m.queue = append(m.queue, k)
		}
	}
	sort.Slice(m.queue, func(i, j int) bool {
		return m.queue[i].ID < m.queue[j].ID
	})
	if m.cursor >= len(m.queue) {
		m.cursor = 0
	}
}

func (m Model) currentCard() (kanji.Kanji, anki.Card, bool) {
	if len(m.queue) == 0 || m.cursor >= len(m.queue) {
		return kanji.Kanji{}, anki.Card{}, false
	}
	k := m.queue[m.cursor]
	return k, m.cards[k.ID], true
}

func (m Model) updateDashboard(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter", " ":
		if len(m.queue) > 0 {
			m.mode = modeReview
			m.cursor = 0
			m.input = ""
			m.revealed = false
			m.last = ""
		} else {
			m.last = "no cards due — press d for deck"
		}
	case "d":
		m.mode = modeDeck
		m.cursor = 0
	case "s":
		m.mode = modeStats
	case "r":
		m.now = time.Now()
		m.rebuildQueue()
		m.last = "refreshed"
	}
	return m, nil
}

func (m Model) updateReview(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	_, _, ok := m.currentCard()
	if !ok {
		m.mode = modeDashboard
		m.last = "queue empty"
		return m, nil
	}
	switch msg.String() {
	case "esc":
		m.mode = modeDashboard
		m.input = ""
		m.revealed = false
		return m, nil
	case "enter":
		if !m.revealed {
			m.revealed = true
			m.last = ""
		} else {
			// rate with 1/2/3/4
			m.last = "press 1=Again 2=Hard 3=Good 4=Easy"
		}
		return m, nil
	case "1":
		if m.revealed {
			return m.rate(anki.Again), nil
		}
	case "2":
		if m.revealed {
			return m.rate(anki.Hard), nil
		}
	case "3":
		if m.revealed {
			return m.rate(anki.Good), nil
		}
	case "4":
		if m.revealed {
			return m.rate(anki.Easy), nil
		}
	case "backspace", "ctrl+h":
		if !m.revealed {
			if m.input != "" {
				r := []rune(m.input)
				m.input = string(r[:len(r)-1])
			}
		}
	default:
		if !m.revealed && msg.Type == tea.KeyRunes {
			m.input += string(msg.Runes)
		}
	}
	return m, nil
}

func (m Model) rate(rating anki.Rating) Model {
	k, c, ok := m.currentCard()
	if !ok {
		m.mode = modeDashboard
		return m
	}
	now := time.Now()
	newCard := anki.Schedule(c, rating, now)
	m.cards[k.ID] = newCard
	if m.store != nil {
		_ = m.store.SaveCard(newCard)
		_ = m.store.LogReview(k.ID, rating, now)
	}
	m.now = now
	m.input = ""
	m.revealed = false
	m.last = fmt.Sprintf("%s → %s (%s)", k.Kanji, newCard.State, rating)
	m.rebuildQueue()
	if len(m.queue) == 0 {
		m.mode = modeDashboard
		m.last = "queue empty — press d for deck"
		return m
	}
	if m.cursor >= len(m.queue) {
		m.cursor = 0
	}
	return m
}

func (m Model) updateDeck(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "q":
		m.mode = modeDashboard
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if m.cursor < len(m.seed)-1 {
			m.cursor++
		}
	case "enter":
		// jump to review if this card is due
		k := m.seed[m.cursor]
		c := m.cards[k.ID]
		if anki.Due(c, m.now) {
			m.mode = modeReview
			m.cursor = 0
			m.input = ""
			m.revealed = false
			// find this card in queue
			for i, qk := range m.queue {
				if qk.ID == k.ID {
					m.cursor = i
					break
				}
			}
		} else {
			m.last = "not due yet"
		}
	}
	return m, nil
}

func (m Model) updateStats(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "q":
		m.mode = modeDashboard
	}
	return m, nil
}

func (m Model) View() string {
	if m.width == 0 {
		return "loading…"
	}
	var body string
	switch m.mode {
	case modeDashboard:
		body = m.viewDashboard()
	case modeReview:
		body = m.viewReview()
	case modeDeck:
		body = m.viewDeck()
	case modeStats:
		body = m.viewStats()
	}
	return m.frame(body)
}

func (m Model) frame(body string) string {
	w := m.width
	if w < 40 {
		w = 40
	}
	header := atoms.Paint(atoms.Yellow, " KANJI ANKI ") +
		atoms.Paint(atoms.Seafoam, "  —  Anki-style kanji spaced repetition  ")
	footer := atoms.Paint(atoms.Cyan, " q quit  ") +
		atoms.Paint(atoms.Seafoam, "d deck  s stats  ") +
		atoms.Paint(atoms.Seafoam, "enter start review  ") +
		atoms.Paint(atoms.Seafoam, "r refresh")
	dither := atoms.DitherFill(w, 1, m.tick)
	return dither + "\n" + header + "\n" + body + "\n" + footer + "\n" + dither
}

func (m Model) viewDashboard() string {
	var due, newCount, mastered int
	for _, k := range m.seed {
		c := m.cards[k.ID]
		if anki.Due(c, m.now) {
			due++
		}
		if c.State == anki.StateNew {
			newCount++
		}
		if c.State == anki.StateMastered {
			mastered++
		}
	}
	total := len(m.seed)
	mastery := 0
	if total > 0 {
		mastery = mastered * 100 / total
	}

	totalReviews := 0
	if m.store != nil {
		if n, err := m.store.TotalReviews(); err == nil {
			totalReviews = n
		}
	}
	today := 0
	if m.store != nil {
		if n, err := m.store.ReviewsToday(m.now); err == nil {
			today = n
		}
	}

	lines := []string{
		"",
		atoms.Paint(atoms.Yellow, "  ── DASHBOARD ──"),
		"",
		fmt.Sprintf("  %s  %s", atoms.Paint(atoms.Cyan, "due now:"), atoms.Paint(atoms.Yellow, fmt.Sprintf("%d", due))),
		fmt.Sprintf("  %s  %s", atoms.Paint(atoms.Cyan, "new:"), atoms.Paint(atoms.Seafoam, fmt.Sprintf("%d", newCount))),
		fmt.Sprintf("  %s  %s", atoms.Paint(atoms.Cyan, "mastered:"), atoms.Paint(atoms.Seafoam, fmt.Sprintf("%d / %d (%d%%)", mastered, total, mastery))),
		fmt.Sprintf("  %s  %s", atoms.Paint(atoms.Cyan, "reviews today:"), atoms.Paint(atoms.Yellow, fmt.Sprintf("%d", today))),
		fmt.Sprintf("  %s  %s", atoms.Paint(atoms.Cyan, "total reviews:"), atoms.Paint(atoms.Seafoam, fmt.Sprintf("%d", totalReviews))),
		"",
		fmt.Sprintf("  %s", atoms.Paint(atoms.Seafoam, "press ENTER to start review  ·  d deck  ·  s stats")),
	}
	if m.last != "" {
		lines = append(lines, "", atoms.Paint(atoms.Coral, "  "+m.last))
	}
	if m.err != "" {
		lines = append(lines, "", atoms.Paint(atoms.Coral, "  error: "+m.err))
	}
	return strings.Join(lines, "\n")
}

func (m Model) viewReview() string {
	k, c, ok := m.currentCard()
	if !ok {
		return "\n  queue empty\n"
	}
	lines := []string{
		"",
		atoms.Paint(atoms.Seafoam, fmt.Sprintf("  card %d of %d  ·  %s", m.cursor+1, len(m.queue), c.State)),
		"",
		"",
		"",
		centered(k.Kanji, m.width),
		"",
		centered(atoms.Paint(atoms.Cyan, "meaning: "+k.Meaning), m.width),
		"",
	}
	if !m.revealed {
		lines = append(lines,
			centered(atoms.Paint(atoms.Yellow, "type the reading (kana) or meaning:"), m.width),
			"",
			atoms.InputBar(">", m.input, m.width-4, true),
			"",
			centered(atoms.Paint(atoms.Seafoam, "enter to reveal  ·  esc to quit review"), m.width),
		)
	} else {
		kun := strings.Join(k.Kun, " / ")
		on := strings.Join(k.On, " / ")
		lines = append(lines,
			centered(atoms.Paint(atoms.Yellow, "kun: "+kun), m.width),
			centered(atoms.Paint(atoms.Yellow, "on:  "+on), m.width),
			centered(atoms.Paint(atoms.Seafoam, "example: "+k.Example.Word+" ("+k.Example.Reading+") — "+k.Example.Meaning), m.width),
			"",
			centered(atoms.Paint(atoms.Cyan, "1 Again  2 Hard  3 Good  4 Easy"), m.width),
		)
		if m.last != "" {
			lines = append(lines, "", centered(atoms.Paint(atoms.Coral, m.last), m.width))
		}
	}
	return strings.Join(lines, "\n")
}

func (m Model) viewDeck() string {
	lines := []string{
		"",
		atoms.Paint(atoms.Yellow, "  ── DECK ──"),
		"",
	}
	for i, k := range m.seed {
		c := m.cards[k.ID]
		marker := " "
		if i == m.cursor {
			marker = ">"
		}
		state := stateLabel(c)
		due := ""
		if anki.Due(c, m.now) {
			due = atoms.Paint(atoms.Yellow, " [due]")
		}
		line := fmt.Sprintf("  %s %s %s  %s%s", marker, k.Kanji, atoms.Paint(atoms.Cyan, k.Meaning), state, due)
		if i == m.cursor {
			lines = append(lines, atoms.Paint(atoms.Yellow, line))
		} else {
			lines = append(lines, line)
		}
	}
	lines = append(lines, "", atoms.Paint(atoms.Seafoam, "  up/down navigate  ·  enter review  ·  esc back"))
	return strings.Join(lines, "\n")
}

func (m Model) viewStats() string {
	totalReviews := 0
	if m.store != nil {
		if n, err := m.store.TotalReviews(); err == nil {
			totalReviews = n
		}
	}
	today := 0
	if m.store != nil {
		if n, err := m.store.ReviewsToday(m.now); err == nil {
			today = n
		}
	}
	var mastered, review, learning, newCount int
	for _, k := range m.seed {
		c := m.cards[k.ID]
		switch c.State {
		case anki.StateMastered:
			mastered++
		case anki.StateReview:
			review++
		case anki.StateLearning:
			learning++
		case anki.StateNew:
			newCount++
		}
	}
	lines := []string{
		"",
		atoms.Paint(atoms.Yellow, "  ── STATS ──"),
		"",
		fmt.Sprintf("  %s  %s", atoms.Paint(atoms.Cyan, "total reviews:"), atoms.Paint(atoms.Yellow, fmt.Sprintf("%d", totalReviews))),
		fmt.Sprintf("  %s  %s", atoms.Paint(atoms.Cyan, "today:"), atoms.Paint(atoms.Yellow, fmt.Sprintf("%d", today))),
		"",
		fmt.Sprintf("  %s  %s", atoms.Paint(atoms.Cyan, "new:"), atoms.Paint(atoms.Seafoam, fmt.Sprintf("%d", newCount))),
		fmt.Sprintf("  %s  %s", atoms.Paint(atoms.Cyan, "learning:"), atoms.Paint(atoms.Seafoam, fmt.Sprintf("%d", learning))),
		fmt.Sprintf("  %s  %s", atoms.Paint(atoms.Cyan, "review:"), atoms.Paint(atoms.Seafoam, fmt.Sprintf("%d", review))),
		fmt.Sprintf("  %s  %s", atoms.Paint(atoms.Cyan, "mastered:"), atoms.Paint(atoms.Seafoam, fmt.Sprintf("%d", mastered))),
		"",
		atoms.Paint(atoms.Seafoam, "  esc back"),
	}
	return strings.Join(lines, "\n")
}

func stateLabel(c anki.Card) string {
	switch c.State {
	case anki.StateNew:
		return atoms.Paint(atoms.Seafoam, "new")
	case anki.StateLearning:
		return atoms.Paint(atoms.Coral, "learning")
	case anki.StateReview:
		return atoms.Paint(atoms.Cyan, "review")
	case anki.StateMastered:
		return atoms.Paint(atoms.Yellow, "mastered")
	}
	return atoms.Paint(atoms.Seafoam, "?")
}

func centered(text string, width int) string {
	text = atoms.StripANSI(text)
	w := atoms.DisplayWidth(text)
	if w >= width {
		return text
	}
	left := (width - w) / 2
	return strings.Repeat(" ", left) + text
}
