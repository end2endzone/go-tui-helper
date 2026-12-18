package lipglossutil

import (
	"fmt"

	"github.com/charmbracelet/bubbles/table"
)

// GetTableColumnsWidth returns the total width of the table's columns.
// Note: each column is padded by 1 space character on each side of each column.
func GetTableColumnsWidth(t *table.Model) int {
	width := 0
	columns := t.Columns()
	for _, c := range columns {
		width += 1 + c.Width + 1 // each column is padded with 1 space. In other words, a 25 characters wide columns is 27 characters long.
	}
	return width
}

// ShrinkTableLastColumn removes the last column of the given table.
// The function can be used to auto-shrink a table (hide non-important columns) to match a targetted width.
// This allows a tables to be "responsive" and react dynamically based on available screen width.
func ShrinkTableLastColumn(t *table.Model) {
	// First remove the last column in rows.
	// Without this, there is an index out of range runtime error.
	rows := t.Rows()
	for i := range rows {
		// remove 1 column in the row
		rows[i] = rows[i][:len(rows[i])-1]
	}
	t.SetRows(rows)

	// Then remove the actual last column
	columns := t.Columns()
	columns = columns[:len(columns)-1]
	t.SetColumns(columns)
}

// TruncateValueAsPerTableColumn shortens values to fit in the column at columnIdx.
// A truncated value ends with "…". It returns an error if columnIdx is out of range.
func TruncateValueAsPerTableColumn(value string, table table.Model, columnIdx int) (string, error) {
	columns := table.Columns()

	// Assert columnIdx out of range
	if columnIdx < 0 || columnIdx >= len(columns) {
		err := fmt.Errorf("invalid column index %d on a table with %d columns", columnIdx, len(columns))
		return "", err
	}

	column := columns[columnIdx]

	width := column.Width
	substring := value[0:min(len(value), width)]

	// It is truncated? For example "Harry Potter and the Phi…"
	if len(substring) == width {
		// Potentially truncated.
		if len(value) > len(substring) {
			// Yes it is
			substring = value[0:width-1] + "…"
		}
	}

	return substring, nil
}
