// Example colors prints a text sample for each of the 16 ANSI colors of the colors package.
package main

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
	"github.com/end2endzone/go-tui-helper/tui/colors"
)

func main() {
	palette := []struct {
		name  string
		color lipgloss.ANSIColor
	}{
		{"Black", colors.Black},
		{"Red", colors.Red},
		{"Green", colors.Green},
		{"Yellow", colors.Yellow},
		{"Blue", colors.Blue},
		{"Magenta", colors.Magenta},
		{"Cyan", colors.Cyan},
		{"White", colors.White},
		{"BrightBlack", colors.BrightBlack},
		{"BrightRed", colors.BrightRed},
		{"BrightGreen", colors.BrightGreen},
		{"BrightYellow", colors.BrightYellow},
		{"BrightBlue", colors.BrightBlue},
		{"BrightMagenta", colors.BrightMagenta},
		{"BrightCyan", colors.BrightCyan},
		{"BrightWhite", colors.BrightWhite},
	}

	sample := lipgloss.NewStyle().Width(6)
	for _, p := range palette {
		fmt.Printf("%s %-14s %s\n",
			sample.Background(p.color).Render(""),
			p.name,
			lipgloss.NewStyle().Foreground(p.color).Render("sample text"))
	}
}
