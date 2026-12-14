// Example theme renders a panel with the focused and the unfocused styles of the default theme.
package main

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
	"github.com/end2endzone/go-tui-helper/tui/components/titledbox"
	"github.com/end2endzone/go-tui-helper/tui/theme"
)

func main() {
	t := theme.NewTheme()

	focused := titledbox.RenderBorderWithTitle(
		t.FocusedPanel.BorderStyle.Width(36), "Focused", t.FocusedPanel.TitleStyle,
		"Styled with theme.FocusedPanel")
	unfocused := titledbox.RenderBorderWithTitle(
		t.UnfocusedPanel.BorderStyle.Width(36), "Unfocused", t.UnfocusedPanel.TitleStyle,
		"Styled with theme.UnfocusedPanel")

	fmt.Println(lipgloss.JoinHorizontal(lipgloss.Top, focused, unfocused))
}
