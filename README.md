A helper library written in Go for building console UIs (TUI) with the Bubble Tea framework.

# Usage

Add the module as a dependency of your TUI project:

```
go get github.com/end2endzone/go-tui-helper
```

Then import the packages you need, for example:

```go
import (
	"github.com/end2endzone/go-tui-helper/tui/components/titledborderedpanels/textpanel"
	"github.com/end2endzone/go-tui-helper/tui/layout"
	"github.com/end2endzone/go-tui-helper/tui/navigation"
)
```

# Packages

| Package | Description | Example |
|---|---|---|
| `tui/colors` | Constants for the 16 ANSI colors. | [colors](examples/colors/main.go) |
| `tui/theme` | Focused and unfocused panel styles. | [theme](examples/theme/main.go) |
| `tui/components/titledbox` | Renders a bordered box with a title embedded in its top border. | [titledbox](examples/titledbox/main.go) |
| `tui/components/titledborderedpanels` | The `TitledBorderedPanel` interface implemented by all panels. | [navigation](examples/navigation/main.go) |
| `tui/components/titledborderedpanels/textpanel` | A titled bordered panel that displays scrollable text. | [textpanel](examples/textpanel/main.go) |
| `tui/components/titledborderedpanels/textpanelwithscrollbar` | Same as `textpanel` with a vertical scrollbar. | [textpanelwithscrollbar](examples/textpanelwithscrollbar/main.go) |
| `tui/layout` | A layout manager that splits the terminal into resizable cells. | [layout](examples/layout/main.go) |

# Examples

Each package has a short example. Run one from the root of the repository, for example:

```
go run ./examples/layout
```

Some example prints their output and exit. Other are interactive. Press `q` to quit them.

## Books

A book selection demo TUI. It features a layout that automatically resizes based on the terminal size. The app display 3 panels: `Books`, `Summary` and `Search`. The first column is a fixed width of 60 characters. The second column fill the remaining space. On the left column, the bottom cell shows the ***Search*** panel that is a fixed height of 3 lines while the ***Books*** panel fill the remaining height. 

The example loads `books.json` from the current directory.

Run it with:
```
cd examples/books
go run .
```

Screenshot:  
![](examples/books/screenshot.png)


# Colors

Example colors prints a text sample for each of the 16 ANSI colors of the colors package.

Run it with:
```
go run ./examples/colors
```

Screenshot:  
![](examples/colors/screenshot.png)

# Layout

Example layout splits the terminal into a header, a sidebar, a body and a footer. The following layout is build:

```
+----------------------+
|        header        |  fixed height of 3
+---------+------------+
| sidebar |    body    |  sidebar is 25% of the width, between 15 and 40 cells wide, body uses the remaining space
+---------+------------+
|        footer        |  fixed height of 3
+----------------------+
```

Resize the terminal to see the cells adapt. Press q to quit.

Run it with:
```
go run ./examples/layout
```

Screenshot:  
![](examples/layout/screenshot.png)

# Navigation

Example navigation shows three panels side by side and moves the focus between them. The panels are handled through the titledborderedpanels.TitledBorderedPanel interface. Press tab/shift+tab to change the focused panel, arrow keys to scroll it and q to quit.

Run it with:
```
go run ./examples/navigation
```

Screenshot:  
![](examples/navigation/screenshot.png)

## Simple

A minimal Bubble Tea application that embeds a component sized from its parent.

Run it with:
```
go run ./examples/simple
```

## Text panel

Example textpanel shows a full screen titled panel with scrollable text. Use the arrow keys, page up/down to scroll. Press q to quit.

Run it with:
```
go run ./examples/textpanel
```

Screenshot:  
![](examples/textpanel/screenshot.png)

## textpanelwithscrollbar

Example textpanelwithscrollbar shows a full screen titled panel with scrollable text and a vertical scrollbar. Use the arrow keys, page up/down, home/end to scroll. Press q to quit.

Run it with:
```
go run ./examples/textpanelwithscrollbar
```

Screenshot:  
![](examples/textpanelwithscrollbar/screenshot.png)

## theme

Example theme renders a panel with the focused and the unfocused styles of the default theme.

Run it with:
```
go run ./examples/theme
```

Screenshot:  
![](examples/theme/screenshot.png)

## titledbox

Example titledbox renders content inside a bordered box with a title embedded in its top border.

Run it with:
```
go run ./examples/titledbox
```

Screenshot:  
![](examples/titledbox/screenshot.png)
