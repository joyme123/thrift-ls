package format

import (
	"bytes"

	"github.com/joyme123/thrift-ls/parser"
)

func MustFormatFunctions(fns []*parser.Function, indent string) string {
	buf := bytes.NewBuffer(nil)
	fmtCtx := &fmtContext{}
	for i := range fns {
		if needAddtionalLineForFuncs(fmtCtx.preNode, fns[i]) {
			buf.WriteString("\n")
		}
		buf.WriteString(MustFormatFunction(fns[i], indent))
		if i < len(fns)-1 {
			buf.WriteString("\n")
		}
		fmtCtx.preNode = fns[i]
	}

	return buf.String()
}

const functionTpl = "{{.Oneway}}{{.FunctionType}} {{.Identifier}}{{.LPAR}}{{.Args}}{{.RPAR}}{{.Throws}}{{.Annotations}}{{.ListSeparator}}{{.EndLineComments}}"

type FunctionFormatter struct {
	Oneway          string
	FunctionType    string
	Identifier      string
	LPAR            string
	Args            string
	RPAR            string
	Throws          string
	Annotations     string
	ListSeparator   string
	EndLineComments string
}

func MustFormatFunction(fn *parser.Function, indent string) string {
	comments, annos := formatCommentsAndAnnos(fn.Comments, fn.Annotations, indent)
	var firstNode parser.Node
	if fn.Void != nil {
		firstNode = fn.Void
	} else {
		firstNode = fn.FunctionType
	}
	if len(fn.Comments) > 0 && lineDistance(fn.Comments[len(fn.Comments)-1], firstNode) > 1 {
		comments = comments + "\n"
	}

	oneway := ""
	if fn.Oneway != nil {
		oneway = "oneway "
	}
	args, rpar := formatFieldList(fn.Arguments, fn.RParKeyword, indent)

	ft := ""
	if fn.Void != nil {
		ft = MustFormatKeyword(fn.Void.Keyword)
	} else {
		ft = MustFormatFieldType(fn.FunctionType)
	}

	sep := ""

	if FieldLineComma == FieldLineCommaAdd { // add comma always
		sep = ","
	} else if FieldLineComma == FieldLineCommaDisable { // add list separator
		if fn.ListSeparatorKeyword != nil {
			sep = MustFormatKeyword(fn.ListSeparatorKeyword.Keyword)
		}
	} // otherwise, sep will be removed

	throws := MustFormatThrows(fn.Throws, indent)
	if fn.Throws != nil {
		throws = " " + throws
	}

	f := &FunctionFormatter{
		Oneway:          oneway,
		FunctionType:    ft,
		Identifier:      MustFormatIdentifier(fn.Name, ""),
		LPAR:            MustFormatKeyword(fn.LParKeyword.Keyword),
		Args:            args,
		RPAR:            rpar,
		Throws:          throws,
		Annotations:     annos,
		ListSeparator:   sep,
		EndLineComments: MustFormatEndLineComments(fn.EndLineComments, ""),
	}

	fnStr := MustFormat(functionTpl, f)
	fnStr = comments + indent + fnStr

	return fnStr
}

const throwTpl = "{{.Throw}} {{.LPAR}}{{.Fields}}{{.RPAR}}"

type ThrowFormatter struct {
	Throw  string
	LPAR   string
	Fields string
	RPAR   string
}

// MustFormatThrows formats the throws of a function at indent
func MustFormatThrows(throws *parser.Throws, indent string) string {
	if throws == nil {
		return ""
	}

	args, rpar := formatFieldList(throws.Fields, throws.RParKeyword, indent)

	f := &ThrowFormatter{
		Throw:  MustFormatKeyword(throws.ThrowsKeyword.Keyword),
		LPAR:   MustFormatKeyword(throws.LParKeyword.Keyword),
		Fields: args,
		RPAR:   rpar,
	}

	return MustFormat(throwTpl, f)

}

// formatFieldList formats the arguments or the throws of a function at indent, and the
// parenthesis that closes them. They go on one line, unless a comment would end up in
// the middle of it: then each field goes on its own line, as in a struct.
func formatFieldList(fields []*parser.Field, rpar *parser.RParKeyword, indent string) (string, string) {
	if !needOwnLineForFields(fields, rpar) {
		return MustFormatOneLineFields(fields), MustFormatKeyword(rpar.Keyword)
	}

	closing := indent + rpar.Literal.Text
	if len(rpar.Comments) > 0 {
		closing = MustFormatComments(rpar.Comments, indent+Indent) + "\n" + closing
	}

	return "\n" + MustFormatFields(fields, indent+Indent), closing
}

// needOwnLineForFields reports whether a field list holds a comment above a field, a line
// comment after one, or a comment before the closing parenthesis
func needOwnLineForFields(fields []*parser.Field, rpar *parser.RParKeyword) bool {
	if len(rpar.Comments) > 0 {
		return true
	}

	for _, field := range fields {
		if len(field.Comments) > 0 {
			return true
		}
		for _, c := range field.EndLineComments {
			if c.Style != parser.CommentStyleMultiLine {
				return true
			}
		}
	}

	return false
}

func needAddtionalLineForFuncs(preNode, curNode parser.Node) bool {
	if preNode == nil {
		return false
	}

	curFunc := curNode.(*parser.Function)

	var curStartLine int
	if len(curFunc.Comments) > 0 {
		curStartLine = curFunc.Comments[0].Pos().Line
	} else {
		if curFunc.FunctionType != nil {
			curStartLine = curFunc.FunctionType.Pos().Line
		} else if curFunc.Void != nil {
			curStartLine = curFunc.Void.Pos().Line
		} else {
			curStartLine = curFunc.Name.Pos().Line
		}
	}

	return curStartLine-preNode.End().Line > 1
}
