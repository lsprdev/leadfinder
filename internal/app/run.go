package app

import (
	"fmt"

	tea "charm.land/bubbletea/v2"

	"github.com/lsprdev/leadfinder/internal/config"
	"github.com/lsprdev/leadfinder/internal/tui"
)

func Run() error {
	cfg := config.Load()

	p := tea.NewProgram(tui.NewModel(cfg))
	if _, err := p.Run(); err != nil {
		return fmt.Errorf("erro ao executar TUI: %w", err)
	}

	return nil
}
