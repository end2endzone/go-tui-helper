package lipglossutil

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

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

func GetLipglossHeightFromLines(lines []string) int {
	height := len(lines)
	return height
}

func GetRenderedTextMaximumWidth(text string) int {
	lines := strings.Split(text, "\n")
	return GetLipglossWidthFromLines(lines)
}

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
