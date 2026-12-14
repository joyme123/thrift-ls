package format

import (
	"bytes"
	"strings"
	"text/tabwriter"
	"unicode/utf8"
)

type alignedRow struct {
	code, comment string
	lastLine      int
}

func alignmentSpace() string {
	if Align == AlignTypeField {
		return "\t"
	}
	return " "
}

// Expand field and assignment columns before measuring the comment column.
// A row can span multiple lines and may omit the assignment entirely.
func writeAlignedGroup(buf *bytes.Buffer, rows []alignedRow) {
	if len(rows) == 0 {
		return
	}
	var code bytes.Buffer
	w := tabwriter.NewWriter(&code, 1, 8, 1, ' ', tabwriter.TabIndent)
	for _, row := range rows {
		w.Write([]byte(row.code))
		w.Write([]byte("\n"))
	}
	w.Flush()
	lines := strings.Split(code.String(), "\n")
	line, width := 0, 0
	for i, row := range rows {
		line += strings.Count(row.code, "\n")
		rows[i].lastLine = line
		if Align == AlignTypeField && row.comment != "" {
			if n := utf8.RuneCountInString(lines[line]); n > width {
				width = n
			}
		}
		line++
	}
	for _, row := range rows {
		if row.comment == "" {
			continue
		}
		text := lines[row.lastLine]
		if width > 0 {
			text += strings.Repeat(" ", width-utf8.RuneCountInString(text))
		}
		lines[row.lastLine] = text + row.comment
	}
	buf.WriteString(strings.Join(lines, "\n"))
}
