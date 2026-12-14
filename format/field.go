package format

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/joyme123/thrift-ls/parser"
)

func MustFormatFields(fields []*parser.Field, indent string) string {
	var buf bytes.Buffer
	var group []alignedRow
	for i, item := range fields {
		if i > 0 && needAddtionalLineForFields(fields[i-1], item) {
			writeAlignedGroup(&buf, group)
			buf.WriteByte('\n')
			group = group[:0]
		}
		group = append(group, alignedRow{
			code:    formatFieldCode(item, alignmentSpace(), indent, false),
			comment: MustFormatEndLineComments(item.EndLineComments, ""),
		})
	}
	writeAlignedGroup(&buf, group)
	return buf.String()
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
	return formatFieldCode(field, space, indent, oneline) + MustFormatEndLineComments(field.EndLineComments, "")
}

func formatFieldCode(field *parser.Field, space string, indent string, oneline bool) string {
	comments, annos := formatCommentsAndAnnos(field.Comments, field.Annotations, indent)
	if len(field.Comments) > 0 && lineDistance(field.Comments[len(field.Comments)-1], field.Index) > 1 {
		comments = comments + "\n"
	}

	buf := bytes.NewBuffer([]byte(comments))
	required := ""
	if field.RequiredKeyword != nil {
		required = MustFormatKeyword(field.RequiredKeyword.Keyword) + space
	}

	// a plain space, not `space`: the marker must not add a tabwriter column
	reference := ""
	if field.ReferenceKeyword != nil {
		reference = MustFormatKeyword(field.ReferenceKeyword.Keyword) + " "
	}

	value := ""
	if field.ConstValue != nil {
		equalSpace := space
		if Align == AlignTypeAssign {
			equalSpace = "\t"
		}
		value = fmt.Sprintf("%s%s%s%s", equalSpace, MustFormatKeyword(field.EqualKeyword.Keyword), equalSpace, MustFormatConstValue(field.ConstValue, indent, false))
	}
	str := fmt.Sprintf("%s%d:%s%s%s%s%s%s%s", indent, field.Index.Value, space, required, MustFormatFieldType(field.FieldType), space, reference, MustFormatIdentifier(field.Identifier, ""), value)
	buf.WriteString(str)
	buf.WriteString(annos)
	if FieldLineComma == FieldLineCommaAdd && !oneline {
		buf.WriteString(",")
	} else if FieldLineComma == FieldLineCommaDisable || oneline {
		buf.WriteString(formatListSeparator(field.ListSeparatorKeyword))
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
