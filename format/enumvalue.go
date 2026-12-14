package format

import (
	"bytes"
	"fmt"

	"github.com/joyme123/thrift-ls/parser"
)

func MustFormatEnumValues(values []*parser.EnumValue, indent string) string {
	var buf bytes.Buffer
	var group []alignedRow
	for i, item := range values {
		if i > 0 && needAddtionalLineForEnumValues(values[i-1], item) {
			writeAlignedGroup(&buf, group)
			buf.WriteByte('\n')
			group = group[:0]
		}
		group = append(group, alignedRow{
			code:    formatEnumValueCode(item, alignmentSpace(), indent),
			comment: MustFormatEndLineComments(item.EndLineComments, ""),
		})
	}
	writeAlignedGroup(&buf, group)
	return buf.String()
}

func MustFormatEnumValue(enumValue *parser.EnumValue, space, indent string) string {
	return formatEnumValueCode(enumValue, space, indent) + MustFormatEndLineComments(enumValue.EndLineComments, "")
}

func formatEnumValueCode(enumValue *parser.EnumValue, space, indent string) string {
	comments, annos := formatCommentsAndAnnos(enumValue.Comments, enumValue.Annotations, indent)

	if len(comments) > 0 && lineDistance(enumValue.Comments[len(enumValue.Comments)-1], enumValue.Name) > 1 {
		comments = comments + "\n"
	}

	buf := bytes.NewBufferString(comments)
	buf.WriteString(indent + MustFormatIdentifier(enumValue.Name, ""))
	if enumValue.ValueNode != nil {
		equalSpace := space
		if Align == AlignTypeAssign {
			equalSpace = "\t"
		}
		buf.WriteString(fmt.Sprintf("%s%s%s%s", equalSpace, MustFormatKeyword(enumValue.EqualKeyword.Keyword), equalSpace, MustFormatConstValue(enumValue.ValueNode, indent, false)))
	}

	buf.WriteString(annos)

	if FieldLineComma == FieldLineCommaAdd {
		buf.WriteString(",")
	} else if FieldLineComma == FieldLineCommaDisable {
		if enumValue.ListSeparatorKeyword != nil {
			buf.WriteString(MustFormatKeyword(enumValue.ListSeparatorKeyword.Keyword))
		}
	}

	return buf.String()
}

func needAddtionalLineForEnumValues(preNode, curNode parser.Node) bool {
	if preNode == nil {
		return false
	}

	curValue := curNode.(*parser.EnumValue)

	var curStartLine int
	if len(curValue.Comments) > 0 {
		curStartLine = curValue.Comments[0].Pos().Line
	} else {
		curStartLine = curValue.Name.Pos().Line
	}

	return curStartLine-preNode.End().Line > 1
}
