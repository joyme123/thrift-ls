package format

import (
	"testing"

	"github.com/joyme123/thrift-ls/parser"
	"github.com/stretchr/testify/require"
)

func TestFormatAlignsEndLineCommentsWithFields(t *testing.T) {
	previous := Align
	t.Cleanup(func() { Align = previous })
	Align = AlignTypeField

	ast, err := parser.Parse("test.thrift", []byte(`struct A {
1: string a // first
2: i64 longer // second
}`))
	require.NoError(t, err)

	formatted, err := FormatDocument(ast.(*parser.Document))
	require.NoError(t, err)
	require.Equal(t, `struct A {
    1: string a      // first
    2: i64    longer // second
}`, formatted)
}

func TestFormatKeepsTabsInFieldsAndEnumValues(t *testing.T) {
	doc := "struct A {\n" +
		"# x\ty\n" +
		"1: string a = \"x\ty\" (k = \"x\ty\") // x\ty\n" +
		"2: i64 longer\n" +
		"}\n" +
		"enum E {\n" +
		"/* x\ty */\n" +
		"ONE = 1 (k = \"x\ty\") # x\ty\n" +
		"TWO_LONG = 2\n" +
		"}"

	for align, expected := range map[string]string{
		AlignTypeField: "struct A {\n" +
			"    # x\ty\n" +
			"    1: string a = \"x\ty\" (k = \"x\ty\") // x\ty\n" +
			"    2: i64    longer\n" +
			"}\n\n" +
			"enum E {\n" +
			"    /* x\ty */\n" +
			"    ONE      = 1 (k = \"x\ty\") # x\ty\n" +
			"    TWO_LONG = 2\n" +
			"}",
		AlignTypeAssign: "struct A {\n" +
			"    # x\ty\n" +
			"    1: string a = \"x\ty\" (k = \"x\ty\") // x\ty\n" +
			"    2: i64 longer\n" +
			"}\n\n" +
			"enum E {\n" +
			"    /* x\ty */\n" +
			"    ONE      = 1 (k = \"x\ty\") # x\ty\n" +
			"    TWO_LONG = 2\n" +
			"}",
	} {
		t.Run(align, func(t *testing.T) {
			previous := Align
			t.Cleanup(func() { Align = previous })
			Align = align

			ast, err := parser.Parse("test.thrift", []byte(doc))
			require.NoError(t, err)

			formatted, err := FormatDocumentWithValidation(ast.(*parser.Document), true)
			require.NoError(t, err)
			require.Equal(t, expected, formatted)
		})
	}
}

func TestFormatAlignsEnumAssignments(t *testing.T) {
	previous := Align
	t.Cleanup(func() { Align = previous })
	Align = AlignTypeAssign

	ast, err := parser.Parse("test.thrift", []byte(`enum A {
ONE = 1
TWO_LONG = 2
THREE = 333
}`))
	require.NoError(t, err)

	formatted, err := FormatDocument(ast.(*parser.Document))
	require.NoError(t, err)
	require.Equal(t, `enum A {
    ONE      = 1
    TWO_LONG = 2
    THREE    = 333
}`, formatted)
}
