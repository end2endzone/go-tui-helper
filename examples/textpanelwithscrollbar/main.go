// Example textpanelwithscrollbar shows a full screen titled panel with scrollable text and a vertical scrollbar.
// Use the arrow keys, page up/down, home/end to scroll. Press q to quit.
package main

import (
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/end2endzone/go-tui-helper/tui/components/titledborderedpanels/textpanelwithscrollbar"
)

type model struct {
	panel textpanelwithscrollbar.Model
}

func newModel() model {
	m := model{panel: textpanelwithscrollbar.New()}
	m.panel.SetTitle("Text panel with scrollbar")
	m.panel.SetTitleStyle(lipgloss.NewStyle().Padding(0, 1).Bold(true))
	m.panel.SetPanelStyle(lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(0, 1))

	var lines []string
	for i := 1; i <= 100; i++ {
		lines = append(lines, fmt.Sprintf("This is line %d of the panel's content.", i))
	}
	m.panel.SetContent(strings.Join(lines, "\n"))
	return m
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.panel.SetSize(msg.Width, msg.Height-1) // keep one line for the help
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "home":
			m.panel.GotoTop()
			return m, nil
		case "end":
			m.panel.GotoBottom()
			return m, nil
		}
	}
	_, cmd := m.panel.Update(msg) // forwards scrolling keys to the panel
	return m, cmd
}

func (m model) View() string {
	return m.panel.View() + "\n↑/↓ pgup/pgdn home/end: scroll • q: quit"
}

func main() {
	if _, err := tea.NewProgram(newModel(), tea.WithAltScreen()).Run(); err != nil {
		fmt.Println("Error running program:", err)
		os.Exit(1)
	}
}
