// Package layout computes the position and size of panels in the terminal.
//
// A layout is a tree of nodes. Containers split their space between their children either side by side (Row) or stacked (Col).
// Leaves are the panels to render into.
//
// Each node has a Policy that sets a fixed size, a minimum, a maximum or a weight for sharing the remaining space (horizontal or vertical) with its siblings.
//
// Build the tree once, then call Resolve on each tea.WindowSizeMsg and read the Dimension of the leaves.
//
// For example:
//
//	root := layout.Row(layout.Policy{},
//		layout.Leaf("sidebar", layout.Policy{Fixed: 30}),
//		layout.Leaf("body", layout.Policy{Grow: 1}),
//	)
//	layout.Resolve(root, width, height)
//	body := root.Find("body").Dimension
package layout
