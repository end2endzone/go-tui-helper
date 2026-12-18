package testutil

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// BoxOutputString draws a frame of boxSymbol around a multi-line text.
// This makes leading and trailing spaces visible when printing a rendered output in a test failure.
func BoxOutputString(s string, boxSymbol string) string {
	lines := strings.Split(s, "\n")
	output := BoxOutputSlices(lines, boxSymbol)
	return output
}

// BoxOutputSlices draws a frame of boxSymbol around the given lines. See BoxOutputString.
func BoxOutputSlices(lines []string, boxSymbol string) string {
	emptyBox := boxSymbol + boxSymbol + "\n" + boxSymbol + boxSymbol
	if len(lines) == 0 {
		return emptyBox
	}
	length := GetExpectedOutputBlockWidth(lines)
	if length == -1 {
		return emptyBox
	}

	lines = append([]string(nil), lines...) // duplicate lines to prevent modifying original lines

	for i := range lines {
		lines[i] = boxSymbol + lines[i] + boxSymbol
	}

	headerFooter := strings.Repeat(boxSymbol, length+2*lipgloss.Width(boxSymbol))

	lines = append([]string{headerFooter}, lines...) // insert first
	lines = append(lines, headerFooter)              // insert last
	body := strings.Join(lines, "\n")
	return body
}

// GetExpectedOutputBlockWidth returns the width of the widest line, in terminal cells,
// or -1 if output is empty.
func GetExpectedOutputBlockWidth(output []string) int {
	totalWidth := -1
	for i := range output {
		w := lipgloss.Width(output[i])
		if w > totalWidth {
			totalWidth = w
		}
	}
	return totalWidth
}
