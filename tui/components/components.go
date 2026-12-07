package components

import (
	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/lipgloss"
	"github.com/end2endzone/go-tui-helper/tui/colors"
)

type PanelStyles struct {
	TitleStyle       lipgloss.Style
	BorderStyle      lipgloss.Style
	BooksTableStyles table.Styles
}

type Theme struct {
	FocusedPanel   PanelStyles
	UnfocusedPanel PanelStyles
}

func NewTheme() Theme {
	theme := Theme{
		FocusedPanel: PanelStyles{
			BorderStyle:      lipgloss.NewStyle().Padding(0, 1).Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("63")),
			TitleStyle:       lipgloss.NewStyle().Padding(0, 1).Background(lipgloss.Color("63")).Bold(true),
			BooksTableStyles: table.DefaultStyles(),
		},
		UnfocusedPanel: PanelStyles{
			BorderStyle:      lipgloss.NewStyle().Padding(0, 1).Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("240")),
			TitleStyle:       lipgloss.NewStyle().Padding(0, 1).Foreground(lipgloss.Color("205")),
			BooksTableStyles: table.DefaultStyles(),
		},
	}

	// Set table.Styles for focused tables
	{
		tmp := table.DefaultStyles()
		tmp.Header = tmp.Header.
			BorderStyle(lipgloss.NormalBorder()).
			BorderForeground(lipgloss.Color("240")).
			BorderBottom(true).
			Bold(true)
		tmp.Selected = tmp.Selected.
			Foreground(theme.FocusedPanel.TitleStyle.GetForeground()). // use same colors as the border
			Background(theme.FocusedPanel.TitleStyle.GetBackground()). // use same colors as the border
			Bold(true)
		theme.FocusedPanel.BooksTableStyles = tmp
	}

	// Set table.Styles for unfocused tables
	// Basicaly, remove background colors when unselected.
	theme.UnfocusedPanel.BooksTableStyles.Header = theme.FocusedPanel.BooksTableStyles.Header
	theme.UnfocusedPanel.BooksTableStyles.Selected = theme.FocusedPanel.BooksTableStyles.Selected.
		Foreground(colors.BrightBlue).
		UnsetBackground()

	return theme
}
