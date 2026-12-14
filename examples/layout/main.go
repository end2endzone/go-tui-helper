// Example layout splits the terminal into a header, a sidebar, a body and a footer.
// Resize the terminal to see the cells adapt. Press q to quit.
package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/end2endzone/go-tui-helper/tui/layout"
)

// newTree builds the following layout:
//
//	+----------------------+
//	|        header        |  fixed height of 3
//	+---------+------------+
//	| sidebar |    body    |  sidebar is 25% of the width, between 15 and 40 cells wide, body uses the remaining space
//	+---------+------------+
//	|        footer        |  fixed height of 3
//	+----------------------+
func newTree() *layout.Node {
	return layout.Col(layout.Policy{}, // the root's policy is ignored
		layout.Leaf("header", layout.Policy{Fixed: 3}),
		layout.Row(layout.Policy{Grow: 1},
			layout.Leaf("sidebar", layout.Policy{Grow: 1, Min: 15, Max: 40}),
			layout.Leaf("body", layout.Policy{Grow: 3}),
		),
		layout.Leaf("footer", layout.Policy{Fixed: 3}),
	)
}

type model struct {
	root *layout.Node
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		// Compute the dimension of every node for the new terminal size.
		layout.Resolve(m.root, msg.Width, msg.Height)
	case tea.KeyMsg:
		if msg.String() == "q" || msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m model) View() string {
	return renderLayoutNode(m.root)
}

// renderLayoutNode draws each leaf as a bordered box of its resolved size and joins containers' children.
func renderLayoutNode(n *layout.Node) string {
	if n.IsLeaf() {
		d := n.Dimension
		if d.W < 2 || d.H < 2 {
			return "" // node too small to render content, the borders takes all the space already
		}
		return lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			Width(d.W - 2). // lipgloss width/height exclude the border
			Height(d.H - 2).
			Render(fmt.Sprintf("%s: %dx%d at (%d,%d)", n.Name, d.W, d.H, d.X, d.Y))
	}

	var views []string
	for _, c := range n.Children {
		views = append(views, renderLayoutNode(c))
	}
	if n.NodeType == layout.RowNode {
		return lipgloss.JoinHorizontal(lipgloss.Top, views...)
	}
	return lipgloss.JoinVertical(lipgloss.Left, views...)
}

func main() {
	if _, err := tea.NewProgram(model{root: newTree()}, tea.WithAltScreen()).Run(); err != nil {
		fmt.Println("Error running program:", err)
		os.Exit(1)
	}
}
