package tui

import "github.com/lsprdev/leadfinder/internal/domain"

type scrapeFinishedMsg struct {
	leads    []domain.Lead
	filePath string
	err      error
}

type progressMsg string
