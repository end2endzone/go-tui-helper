package testutil

import (
	"fmt"
	"strings"

	"github.com/end2endzone/go-tui-helper/tui/lipglossutil"
)

// AssertViewOutputString compares a rendered output with the expected multi-line text.
// See also AssertViewOutputLines.
func AssertViewOutputString(expected string, actual string) error {
	lines := strings.Split(expected, "\n")
	err := AssertViewOutputLines(lines, actual)
	return err
}

// AssertViewOutputLines compares a rendered output with the expected multi-line text.
// Returns nil if they are equals. Returns an error describing the first difference otherwise.
func AssertViewOutputLines(expectedLines []string, actual string) error {
	actualLines := strings.Split(actual, "\n")

	expectedWidth := lipglossutil.GetLipglossWidthFromLines(expectedLines)
	actualWidth := lipglossutil.GetLipglossWidthFromLines(actualLines)

	expectedHeight := lipglossutil.GetLipglossHeightFromLines(expectedLines)
	actualHeight := lipglossutil.GetLipglossHeightFromLines(actualLines)

	if expectedWidth != actualWidth {
		return fmt.Errorf("expectedWidth != actualWidth, expecting %d, got %d", expectedWidth, actualWidth)
	}
	if expectedHeight != actualHeight {
		return fmt.Errorf("expectedHeight != actualHeight, expecting %d, got %d", expectedHeight, actualHeight)
	}

	// compare line by line
	for i := range actualLines {
		expectedLine := expectedLines[i]
		actualLine := actualLines[i]
		if expectedLine != actualLine {
			return fmt.Errorf("line %d, expectedLine != actualLine, expecting `%s`, got `%s`", i, expectedLine, actualLine)
		}
	}

	return nil
}
