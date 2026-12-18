package theme

import (
	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/lipgloss"
	"github.com/end2endzone/go-tui-helper/tui/colors"
)

// PanelStyles groups the styles of a panel's title, border and table.
type PanelStyles struct {
	TitleStyle  lipgloss.Style
	BorderStyle lipgloss.Style
	TableStyles table.Styles
}

// Theme holds the panel styles to use when a panel is focused or unfocused.
type Theme struct {
	FocusedPanel   PanelStyles
	UnfocusedPanel PanelStyles
}

// NewTheme returns the default theme.
func NewTheme() Theme {
	theme := Theme{
		FocusedPanel: PanelStyles{
			BorderStyle: lipgloss.NewStyle().Padding(0, 1).Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("63")),
			TitleStyle:  lipgloss.NewStyle().Padding(0, 1).Background(lipgloss.Color("63")).Bold(true),
			TableStyles: table.DefaultStyles(),
		},
		UnfocusedPanel: PanelStyles{
			BorderStyle: lipgloss.NewStyle().Padding(0, 1).Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("240")),
			TitleStyle:  lipgloss.NewStyle().Padding(0, 1).Foreground(lipgloss.Color("205")),
			TableStyles: table.DefaultStyles(),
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
		theme.FocusedPanel.TableStyles = tmp
	}

	// Set table.Styles for unfocused tables
	// Basicaly, remove background colors when unselected.
	theme.UnfocusedPanel.TableStyles.Header = theme.FocusedPanel.TableStyles.Header
	theme.UnfocusedPanel.TableStyles.Selected = theme.FocusedPanel.TableStyles.Selected.
		Foreground(colors.BrightBlue).
		UnsetBackground()

	return theme
}
