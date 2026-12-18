package lipglossutil

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// ThumbSymbol is the default symbol showing the scroll position on a scrollbar.
var ThumbSymbol = "█"

// TrackSymbol is the default symbol for the rest of a scrollbar.
var TrackSymbol = "│"

// ScrollBarModel renders a vertical scrollbar on the right of some lines.
// Create one with NewScrollBarModel.
type ScrollBarModel struct {
	ThumbSymbol string
	TrackSymbol string
	ThumbStyle  lipgloss.Style
	TrackStyle  lipgloss.Style
}

// NewScrollBarModel returns a scrollbar with the default symbols and gray styles.
func NewScrollBarModel() ScrollBarModel {
	// Initialize with zero size safely
	return ScrollBarModel{
		ThumbSymbol: ThumbSymbol,
		TrackSymbol: TrackSymbol,
		ThumbStyle:  lipgloss.NewStyle().Foreground(lipgloss.ANSIColor(8)).Bold(true),
		TrackStyle:  lipgloss.NewStyle().Foreground(lipgloss.ANSIColor(8)),
	}
}

// Width returns the number of cells the scrollbar adds to each line: a space and the widest symbol.
func (m *ScrollBarModel) Width() int {
	renderedThumbSymbol := m.ThumbStyle.Render(m.ThumbSymbol)
	renderedTrackSymbol := m.TrackStyle.Render(m.TrackSymbol)
	thumbWidth := lipgloss.Width(renderedThumbSymbol)
	trackWidth := lipgloss.Width(renderedTrackSymbol)

	scrollBarWidth := 1 + max(thumbWidth, trackWidth) // a space then the scrollbar

	return scrollBarWidth
}

// RenderLinesContent appends a space and a scrollbar symbol to each line and joins them with newlines.
// The line at thumbIndex gets the thumb symbol, the others get the track symbol.
func (m *ScrollBarModel) RenderLinesContent(lines []string, thumbIndex int) string {
	renderedThumbSymbol := m.ThumbStyle.Render(m.ThumbSymbol)
	renderedTrackSymbol := m.TrackStyle.Render(m.TrackSymbol)

	// Append scrollbar characters at the end of each displayed line
	var buffer strings.Builder
	for i, line := range lines {
		var scrollSymbol string
		if i == thumbIndex {
			scrollSymbol = renderedThumbSymbol
		} else {
			scrollSymbol = renderedTrackSymbol
		}

		// Print the line itself and then the scrollbar
		buffer.WriteString(fmt.Sprintf("%s %s", line, scrollSymbol))

		isLast := (i + 1) == len(lines)
		if !isLast {
			buffer.WriteString("\n")
		}
	}

	output := buffer.String()

	return output
}
