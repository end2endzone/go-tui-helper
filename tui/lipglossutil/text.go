package lipglossutil

import (
	"fmt"
	"strings"
)

// SetRenderedTextLineValue replaces the line at index linenumber of a multi-line text.
// It returns an error if text has fewer lines, or linenumber is out of range.
func SetRenderedTextLineValue(text *string, linenumber int, value string) error {
	lines := strings.Split(*text, "\n")

	// Assert linenumber
	if linenumber >= len(lines) {
		err := fmt.Errorf("failed to set line %d to value %s in a text string that is only %d lines", linenumber, value, len(lines))
		return err
	}

	lines[linenumber] = value

	*text = strings.Join(lines, "\n")

	return nil
}
