package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/superposition/kanji-anki/internal/tui/app"
)

func main() {
	m := app.New(app.Options{})
	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "kanji-anki:", err)
		os.Exit(1)
	}
}
