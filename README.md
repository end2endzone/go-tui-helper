A helper library written in Go for building console UIs (TUI) with the Bubble Tea framework.

# Usage

Add the module as a dependency of your TUI project:

```
go get github.com/end2endzone/go-tui-helper
```

Then import the packages you need, for example:

```go
import (
	"github.com/end2endzone/go-tui-helper/tui / components / titledborderedpanels/textpanel"
	"github.com/end2endzone/go-tui-helper/tui/layout"
	"github.com/end2endzone/go-tui-helper/tui/navigation"
)
```

# Packages

| Package | Description |
|---|---|
| `tui` | Rendering of titled bordered boxes. |
| `tui / components / titledborderedpanels` | Base types and themes for titled bordered panels. |
| `tui / components / titledborderedpanels / textpanel` | A titled bordered panel that displays scrollable text. |
| `tui / components / titledborderedpanels / textpanelwithscrollbar` | Same as `textpanel` with a vertical scrollbar. |
| `tui / layout` | A layout manager that splits the terminal into resizable cells. |
| `tui/lipglossutil` | Utility functions around lipgloss styles, boxes, viewports and scrollbars. |
| `tui / navigation` | Focus navigation between UI components. |

# Examples

## Books

A book selection demo TUI. It features a layout that automatically resizes based on the terminal size. The app display 3 panels: `Books`, `Summary` and `Search`. The first column is a fixed width of 60 characters. The second column fill the remaining space. On the left column, the bottom cell shows the ***Search*** panel that is a fixed height of 3 lines while the ***Books*** panel fill the remaining height. 

The example loads `books.json` from the current directory. Run it with:

```
cd examples/books
go run .
```

Screenshot:
![](examples/books/screenshot.png)

## Simple

A minimal Bubble Tea application that embeds a component sized from its parent. Run it with:

```
go run ./examples/simple
```
