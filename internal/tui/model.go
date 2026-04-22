package tui

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/lsprdev/leadfinder/internal/config"
	"github.com/lsprdev/leadfinder/internal/exporter"
	"github.com/lsprdev/leadfinder/internal/scraper"
)

type state int

const (
	stateForm state = iota
	stateRunning
	stateDone
)

type Model struct {
	cfg      config.Config
	state    state
	inputs   []textinput.Model
	focus    int
	progress string
	result   string
	errText  string
	quitting bool
}

func NewModel(cfg config.Config) Model {
	search := textinput.New()
	search.Placeholder = "Ex: Padaria"
	search.Focus()
	search.Prompt = ""

	location := textinput.New()
	location.Placeholder = "Ex: São Paulo, SP"
	location.Prompt = ""

	filename := textinput.New()
	filename.Placeholder = "Ex: padarias_sp.csv"
	filename.Prompt = ""

	return Model{
		cfg:    cfg,
		state:  stateForm,
		inputs: []textinput.Model{search, location, filename},
		focus:  0,
	}
}

func (m Model) Init() tea.Cmd {
	return textinput.Blink
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			m.quitting = true
			return m, tea.Quit
		}

		if m.state == stateForm {
			switch msg.String() {
			case "tab", "shift+tab", "up", "down":
				if msg.String() == "up" || msg.String() == "shift+tab" {
					m.focus--
				} else {
					m.focus++
				}

				if m.focus > len(m.inputs) {
					m.focus = 0
				}
				if m.focus < 0 {
					m.focus = len(m.inputs)
				}

				cmds := make([]tea.Cmd, len(m.inputs))
				for i := range m.inputs {
					if i == m.focus {
						cmds[i] = m.inputs[i].Focus()
					} else {
						m.inputs[i].Blur()
					}
				}
				return m, tea.Batch(cmds...)

			case "enter":
				if m.focus == len(m.inputs) {
					term := strings.TrimSpace(m.inputs[0].Value())
					location := strings.TrimSpace(m.inputs[1].Value())
					filename := strings.TrimSpace(m.inputs[2].Value())

					if term == "" {
						m.errText = "O termo de busca é obrigatório."
						return m, nil
					}

					m.errText = ""
					m.state = stateRunning
					m.progress = "Iniciando..."
					return m, m.runScraperCmd(term, location, filename)
				}
			}
		}

	case progressMsg:
		m.progress = string(msg)
		return m, nil

	case scrapeFinishedMsg:
		if msg.err != nil {
			m.state = stateDone
			m.errText = msg.err.Error()
			return m, nil
		}

		m.state = stateDone
		m.result = fmt.Sprintf("%d leads salvos em %s", len(msg.leads), msg.filePath)
		return m, nil
	}

	cmds := make([]tea.Cmd, len(m.inputs))
	for i := range m.inputs {
		m.inputs[i], cmds[i] = m.inputs[i].Update(msg)
	}
	return m, tea.Batch(cmds...)
}

func (m Model) runScraperCmd(term, location, filename string) tea.Cmd {
	return func() tea.Msg {
		s := scraper.NewMapsScraper(m.cfg)

		leads, err := s.Search(term, location, nil)
		if err != nil {
			return scrapeFinishedMsg{err: err}
		}

		path, err := exporter.SaveLeadsCSV(leads, filename)
		if err != nil {
			return scrapeFinishedMsg{err: err}
		}

		return scrapeFinishedMsg{
			leads:    leads,
			filePath: path,
		}
	}
}

func (m Model) View() tea.View {
	if m.quitting {
		return tea.NewView("Saindo...\n")
	}

	switch m.state {
	case stateRunning:
		return tea.NewView(boxStyle.Render(
			titleStyle.Render("🎯 Leads Finder") + "\n\n" +
				"Extraindo leads do Google Maps...\n\n" +
				hintStyle.Render(m.progress) + "\n",
		))

	case stateDone:
		if m.errText != "" {
			return tea.NewView(boxStyle.Render(
				titleStyle.Render("❌ Falha") + "\n\n" +
					errStyle.Render(m.errText) + "\n\n" +
					hintStyle.Render("Pressione esc para sair") + "\n",
			))
		}

		return tea.NewView(boxStyle.Render(
			titleStyle.Render("✅ Concluído") + "\n\n" +
				okStyle.Render(m.result) + "\n\n" +
				hintStyle.Render("Pressione esc para sair") + "\n",
		))
	}

	var b strings.Builder
	b.WriteString(boxStyle.Render(
		titleStyle.Render("🎯 Leads Finder") + "\n\n" +
			labelStyle.Render("Termo de busca") + "\n" +
			m.inputs[0].View() + "\n\n" +
			labelStyle.Render("Localização") + "\n" +
			m.inputs[1].View() + "\n\n" +
			labelStyle.Render("Nome do CSV") + "\n" +
			m.inputs[2].View() + "\n\n",
	))

	if m.errText != "" {
		b.WriteString(errStyle.Render(m.errText))
		b.WriteString("\n\n")
	}

	button := "[ Iniciar extração ]"
	if m.focus == len(m.inputs) {
		button = "> [ Iniciar extração ]"
	}

	b.WriteString(button)
	b.WriteString("\n\n")
	b.WriteString(hintStyle.Render("tab para navegar • enter para confirmar • esc para sair"))
	b.WriteString("\n")

	return tea.NewView(b.String())
}
