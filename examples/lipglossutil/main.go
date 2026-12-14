// Example lipglossutil demonstrates a few of the helper functions of the lipglossutil package.
package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/end2endzone/go-tui-helper/tui/lipglossutil"
)

func main() {
	rendered := lipgloss.NewStyle().Border(lipgloss.NormalBorder()).Foreground(lipgloss.Color("205")).Render("Hello\nWorld!")

	// StripStyles removes ANSI escape sequences, leaving only the visible characters.
	plain := lipglossutil.StripStyles(rendered)
	fmt.Println("StripStyles:")
	fmt.Println(plain)

	// GetRenderedTextMaximumWidth returns the width of the widest line, ignoring styles.
	fmt.Println("GetRenderedTextMaximumWidth:", lipglossutil.GetRenderedTextMaximumWidth(rendered))

	// BoxOutputString surrounds a block of text with a symbol. Useful to see trailing spaces in tests.
	fmt.Println("BoxOutputString:")
	fmt.Println(lipglossutil.BoxOutputString("ab \nc  ", "#"))

	// IsStyleBordered tells if a style has at least one border.
	bordered := lipgloss.NewStyle().Border(lipgloss.RoundedBorder())
	fmt.Println("IsStyleBordered:", lipglossutil.IsStyleBordered(&bordered))

	// ScrollBarModel appends a vertical scrollbar to the right of some lines.
	scrollBar := lipglossutil.NewScrollBarModel()
	lines := strings.Split("line 1\nline 2\nline 3\nline 4", "\n")
	fmt.Println("ScrollBarModel.RenderLinesContent:")
	fmt.Println(scrollBar.RenderLinesContent(lines, 1)) // thumb on the second line
}
