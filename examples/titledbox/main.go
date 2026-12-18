// Example titledbox renders content inside a bordered box with a title embedded in its top border.
package main

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
	"github.com/end2endzone/go-tui-helper/tui/components/titledbox"
)

func main() {
	boxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("63")).
		Padding(0, 1).
		Width(40)
	titleStyle := lipgloss.NewStyle().
		Padding(0, 1).
		Bold(true).
		Foreground(lipgloss.Color("205"))

	fmt.Println(titledbox.RenderBorderWithTitle(boxStyle, "Hello", titleStyle, "A box with a title in its top border."))

	// Titles that are too long for the box are shortened to fit.
	narrow := boxStyle.Width(20)
	fmt.Println(titledbox.RenderBorderWithTitle(narrow, "A title that is way too long", titleStyle, "Narrow box."))
}
