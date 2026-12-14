package lipglossutil

import (
	"fmt"
	"strings"
)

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
