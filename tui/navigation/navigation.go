package navigation

// Model holds the ordered list of focusable component ids and the one that has the focus.
// Set IDs in focus order. The first id has the focus until another one is selected.
type Model struct {
	IDs []int
	idx int // index of the current focused component id in the list
}

// CurrentFocusedComponent returns the id of the currently focused component.
// Returns -1 if no IDs is set/IDs is empty.
func (n *Model) CurrentFocusedComponent() int {
	if n.idx >= 0 && n.idx < len(n.IDs) {
		return n.IDs[n.idx]
	}
	return -1
}

// NextFocusedComponent moves the focus to the next id.
// If the last element is currently selected, it wraps around to the first element.
// Returns the ID if the newly focused element.
func (n *Model) NextFocusedComponent() int {
	n.idx++
	if n.idx >= len(n.IDs) {
		// Wrap around. Select first
		n.idx = 0
	}
	return n.CurrentFocusedComponent()
}

// PreviousFocusedComponent moves the focus to the previous element.
// If the first element is currently selected, it wraps around to the last element.
// Returns the ID if the newly focused element.
func (n *Model) PreviousFocusedComponent() int {
	n.idx--
	if n.idx < 0 || n.idx >= len(n.IDs) {
		// Wrap around. Select last
		n.idx = len(n.IDs) - 1
	}
	return n.CurrentFocusedComponent()
}

// FindComponentIndex returns the index of the given id in IDs
// Returns -1 if it is not found.
func (n *Model) FindComponentIndex(value int) int {
	for i, id := range n.IDs {
		if value == id {
			return i
		}
	}
	return -1
}

// SetFocusedComponentByValue gives the focus to the given id. Unknown ids are ignored.
func (n *Model) SetFocusedComponentByValue(value int) {
	index := n.FindComponentIndex(value)
	if index != -1 {
		n.idx = index
	}
}

// SetFocusedComponentByIndex gives the focus to the id at the given index in IDs.
// Out of range indexes are ignored.
func (n *Model) SetFocusedComponentByIndex(index int) {
	if index >= 0 && index < len(n.IDs) {
		n.idx = index
	}
}
