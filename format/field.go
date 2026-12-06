package format

import (
	"bytes"
	"fmt"
	"strings"
	"text/tabwriter"

	"github.com/joyme123/thrift-ls/parser"
)

type fieldGroup []string

func MustFormatFields(fields []*parser.Field, indent string) string {
	buf := bytes.NewBuffer(nil)

	fmtCtx := &fmtContext{}

	var fieldGroups []fieldGroup
	var fg fieldGroup
	for _, field := range fields {
		if needAddtionalLineForFields(fmtCtx.preNode, field) {
			fieldGroups = append(fieldGroups, fg)
			fg = make(fieldGroup, 0)
		}
		fg = append(fg, MustFormatField(field, fieldSpace(), indent, false))
		fmtCtx.preNode = field
	}

	if len(fg) > 0 {
		fieldGroups = append(fieldGroups, fg)
	}

	for i, fg := range fieldGroups {
		w := new(tabwriter.Writer)
		w.Init(buf, 1, 8, 1, ' ', tabwriter.TabIndent|tabwriter.StripEscape)
		for _, field := range fg {
			fmt.Fprintln(w, field)
		}
		w.Flush()

		if i < len(fieldGroups)-1 {
			buf.WriteString("\n")
		}

	}

	return buf.String()
}

var escapedTab = string([]byte{tabwriter.Escape, '\t', tabwriter.Escape})

// escapeTabs keeps the tabs in s from ending a cell of a tabwriter that has the StripEscape flag
func escapeTabs(s string) string {
	return strings.ReplaceAll(s, "\t", escapedTab)
}

func fieldSpace() string {
	if Align == AlignTypeField {
		return "\t"
	}
	return " "
}

func MustFormatOneLineFields(fields []*parser.Field) string {
	buf := bytes.NewBuffer(nil)
	for i, field := range fields {
		buf.WriteString(MustFormatField(field, " ", "", true))
		if i < len(fields)-1 {
			buf.WriteString(" ")
		}
	}

	return buf.String()
}

func MustFormatField(field *parser.Field, space string, indent string, oneline bool) string {
	// MustFormatFields aligns fields with a tabwriter, so a tab in the field's own text,
	// such as in a comment or a string literal, must not end a cell
	text := escapeTabs
	if oneline {
		text = func(s string) string { return s }
	}

	comments, annos := formatCommentsAndAnnos(field.Comments, field.Annotations, indent)
	if len(field.Comments) > 0 && lineDistance(field.Comments[len(field.Comments)-1], field.Index) > 1 {
		comments = comments + "\n"
	}

	buf := bytes.NewBuffer([]byte(text(comments)))
	required := ""
	if field.RequiredKeyword != nil {
		required = text(MustFormatKeyword(field.RequiredKeyword.Keyword)) + space
	}

	// a plain space, not `space`: the marker must not add a tabwriter column
	reference := ""
	if field.ReferenceKeyword != nil {
		reference = text(MustFormatKeyword(field.ReferenceKeyword.Keyword)) + " "
	}

	value := ""
	if field.ConstValue != nil {
		equalSpace := space
		if Align == AlignTypeAssign {
			equalSpace = "\t"
		}
		value = fmt.Sprintf("%s%s%s%s", equalSpace, text(MustFormatKeyword(field.EqualKeyword.Keyword)), equalSpace, text(MustFormatConstValue(field.ConstValue, indent, false)))
	}
	str := fmt.Sprintf("%s%d:%s%s%s%s%s%s%s", indent, field.Index.Value, space, required, text(MustFormatFieldType(field.FieldType)), space, reference, text(MustFormatIdentifier(field.Identifier, "")), value)
	buf.WriteString(str)
	buf.WriteString(text(annos))
	if FieldLineComma == FieldLineCommaAdd && !oneline {
		buf.WriteString(",")
	} else if FieldLineComma == FieldLineCommaDisable || oneline {
		buf.WriteString(text(formatListSeparator(field.ListSeparatorKeyword)))
	}

	if len(field.EndLineComments) > 0 {
		endLineSpace := " "
		if Align == AlignTypeField {
			endLineSpace = "\t"
		}
		buf.WriteString(endLineSpace + text(MustFormatEndLineComments(field.EndLineComments, "", "")))
	}

	// remove space at end of line
	return strings.TrimRight(buf.String(), " ")
}

func MustFormatFieldType(ft *parser.FieldType) string {
	if ft == nil {
		return ""
	}

	annos := ""
	if ft.Annotations != nil {
		annos = MustFormatAnnotations(ft.Annotations)
		if len(ft.Annotations.Annotations) > 0 {
			annos = " " + annos
		}
	}

	tn := MustFormatTypeName(ft.TypeName)

	switch ft.TypeName.Name {
	case "map":
		return fmt.Sprintf("%s<%s,%s>%s", tn, MustFormatFieldType(ft.KeyType), MustFormatFieldType(ft.ValueType), annos)
	case "set":
		return fmt.Sprintf("%s<%s>%s", tn, MustFormatFieldType(ft.KeyType), annos)
	case "list":
		return fmt.Sprintf("%s<%s>%s", tn, MustFormatFieldType(ft.KeyType), annos)
	default:
		return tn + annos
	}
}

func MustFormatTypeName(tn *parser.TypeName) string {
	comments := MustFormatComments(tn.Comments, "")
	if len(tn.Comments) > 0 {
		comments = comments + " "
	}

	return comments + tn.Name
}

func needAddtionalLineForFields(preNode, curNode parser.Node) bool {
	if preNode == nil {
		return false
	}

	curField := curNode.(*parser.Field)

	var curStartLine int
	if len(curField.Comments) > 0 {
		curStartLine = curField.Comments[0].Pos().Line
	} else {
		if curField.Index != nil {
			curStartLine = curField.Index.Pos().Line
		} else if curField.RequiredKeyword != nil {
			curStartLine = curField.RequiredKeyword.Pos().Line
		} else {
			curStartLine = curField.FieldType.Pos().Line
		}
	}

	return curStartLine-preNode.End().Line > 1
}
