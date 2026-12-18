package lipglossutil

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// GetLipglossWidthFromLines returns the width of the widest line.
// ANSI escape sequences are not counted. It returns 0 for an empty slice.
func GetLipglossWidthFromLines(lines []string) int {
	width := 0
	for i := range lines {
		w := lipgloss.Width(lines[i])
		if w > width {
			width = w
		}
	}
	return width
}

// GetLipglossHeightFromLines returns the number of lines.
func GetLipglossHeightFromLines(lines []string) int {
	height := len(lines)
	return height
}

// GetRenderedTextMaximumWidth returns the width of the widest line of a multi-line text.
// ANSI escape sequences are not counted.
func GetRenderedTextMaximumWidth(text string) int {
	lines := strings.Split(text, "\n")
	return GetLipglossWidthFromLines(lines)
}

// GetLongestLineInMultilineText returns the longest line of a multi-line text and its length in runes.
// ANSI escape sequences are counted.
// Use GetRenderedTextMaximumWidth() if you want to ignore ANSI escape sequences.
func GetLongestLineInMultilineText(text string) (int, string) {
	lines := strings.Split(text, "\n")
	lenght := -1
	line := ""
	for _, tmp := range lines {
		if len([]rune(tmp)) > lenght {
			lenght = len([]rune(tmp))
			line = tmp
		}
	}
	return lenght, line
}
