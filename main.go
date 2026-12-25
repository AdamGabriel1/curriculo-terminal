//go:build !js

package main

import (
	"fmt"
	"os"

	"github.com/AdamGabriel1/curriculo-terminal/tela"
	tea "github.com/charmbracelet/bubbletea"
)

type modelo struct{ t *tela.Tela }

func (m modelo) Init() tea.Cmd { return nil }
func (m modelo) View() string  { return m.t.ANSI() }
func (m modelo) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.t.Tamanho(msg.Width, msg.Height)
	case tea.KeyMsg:
		if m.t.Tecla(msg.String()) {
			return m, tea.Quit
		}
	case tea.MouseMsg:
		if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonLeft {
			m.t.Clique(msg.X, msg.Y)
		}
	}
	return m, nil
}

func main() {
	if len(os.Args) > 1 {
		if os.Args[1] != "--texto" {
			fmt.Fprintln(os.Stderr, "uso: curriculo-terminal [--texto]")
			os.Exit(2)
		}
		fmt.Print(tela.Texto())
		return
	}
	t := tela.Nova()
	t.Sair = ", q sai"
	if _, err := tea.NewProgram(modelo{t}, tea.WithAltScreen(), tea.WithMouseCellMotion()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
