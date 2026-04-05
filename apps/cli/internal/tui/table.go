package tui

import (
	"fmt"
	"strings"
)

func RenderTable(headers []string, rows [][]string) string {
	colWidths := make([]int, len(headers))
	for idx, h := range headers {
		colWidths[idx] = len(h)
	}
	for _, row := range rows {
		for idx, cell := range row {
			if idx < len(colWidths) && len(cell) > colWidths[idx] {
				colWidths[idx] = len(cell)
			}
		}
	}

	var sb strings.Builder

	headerCells := make([]string, len(headers))
	for idx, h := range headers {
		headerCells[idx] = Header(fmt.Sprintf("%-*s", colWidths[idx], h))
	}
	sb.WriteString(strings.Join(headerCells, "  "))
	sb.WriteString("\n")

	separators := make([]string, len(headers))
	for idx, w := range colWidths {
		separators[idx] = DimStyle.Render(strings.Repeat("─", w))
	}
	sb.WriteString(strings.Join(separators, "  "))
	sb.WriteString("\n")

	for _, row := range rows {
		cells := make([]string, len(headers))
		for idx := range headers {
			val := ""
			if idx < len(row) {
				val = row[idx]
			}
			cells[idx] = fmt.Sprintf("%-*s", colWidths[idx], val)
		}
		sb.WriteString(strings.Join(cells, "  "))
		sb.WriteString("\n")
	}

	return sb.String()
}
