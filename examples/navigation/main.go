// Example navigation shows three panels side by side and moves the focus between them.
// The panels are handled through the titledborderedpanels.TitledBorderedPanel interface.
// Press tab/shift+tab to change the focused panel, arrow keys to scroll it and q to quit.
package main

import (
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/end2endzone/go-tui-helper/tui/components/titledborderedpanels"
	"github.com/end2endzone/go-tui-helper/tui/components/titledborderedpanels/textpanel"
	"github.com/end2endzone/go-tui-helper/tui/components/titledborderedpanels/textpanelwithscrollbar"
	"github.com/end2endzone/go-tui-helper/tui/navigation"
	"github.com/end2endzone/go-tui-helper/tui/theme"
)

type model struct {
	panels     []titledborderedpanels.TitledBorderedPanel
	navigation navigation.Model
	theme      theme.Theme
}

func newModel() *model {
	m := &model{theme: theme.NewTheme()}

	for i := 0; i < 3; i++ {
		var p titledborderedpanels.TitledBorderedPanel
		if i == 1 {
			tmp := textpanelwithscrollbar.New()
			p = &tmp
		} else {
			tmp := textpanel.New()
			p = &tmp
		}
		p.SetTitle(fmt.Sprintf("Panel %d", i+1))

		var lines []string
		for l := 1; l <= 50; l++ {
			lines = append(lines, fmt.Sprintf("Panel %d, line %d", i+1, l))
		}
		p.SetContent(strings.Join(lines, "\n"))

		m.panels = append(m.panels, p)
		m.navigation.IDs = append(m.navigation.IDs, i) // the id of a panel is its index
	}

	m.navigation.SetFocusedComponentByIndex(0)
	m.applyFocus()
	return m
}

// applyFocus focuses the current panel of the navigation model and blurs the others.
func (m *model) applyFocus() {
	focused := m.navigation.CurrentFocusedComponent()
	for i, p := range m.panels {
		styles := m.theme.UnfocusedPanel
		p.Blur()
		if i == focused {
			styles = m.theme.FocusedPanel
			p.Focus()
		}
		p.SetPanelStyle(styles.BorderStyle)
		p.SetTitleStyle(styles.TitleStyle)
	}
}

func (m *model) Init() tea.Cmd { return nil }

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		width := msg.Width / len(m.panels)
		for _, p := range m.panels {
			p.SetSize(width, msg.Height-1) // keep one line for the help
		}
		return m, nil
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "tab":
			m.navigation.NextFocusedComponent()
			m.applyFocus()
			return m, nil
		case "shift+tab":
			m.navigation.PreviousFocusedComponent()
			m.applyFocus()
			return m, nil
		}
		// Only the focused panel receives the keys.
		_, cmd := m.panels[m.navigation.CurrentFocusedComponent()].Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m *model) View() string {
	var views []string
	for _, p := range m.panels {
		views = append(views, p.View())
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, views...) + "\ntab/shift+tab: change focus • ↑/↓: scroll • q: quit"
}

func main() {
	if _, err := tea.NewProgram(newModel(), tea.WithAltScreen()).Run(); err != nil {
		fmt.Println("Error running program:", err)
		os.Exit(1)
	}
}
