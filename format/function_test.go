package format

import (
	"testing"

	"github.com/joyme123/thrift-ls/parser"
	"github.com/stretchr/testify/require"
)

func TestFormatCommentsInFunctionFields(t *testing.T) {
	previousAlign, previousComma := Align, FieldLineComma
	t.Cleanup(func() { Align, FieldLineComma = previousAlign, previousComma })
	Align, FieldLineComma = AlignTypeField, FieldLineCommaDisable

	tests := []struct {
		name string
		doc  string
		want string
	}{
		{
			name: "comment between throws",
			doc: `service S {
void a() throws (
1: E e1,
// about e2
2: E e2,
)
}`,
			want: `service S {
    void a() throws (
        1: E e1,
        // about e2
        2: E e2,
    )
}`,
		},
		{
			name: "comment as the only throws",
			doc: `service S {
void a() throws (
// 1: E e1,
)
}`,
			want: `service S {
    void a() throws (
        // 1: E e1,
    )
}`,
		},
		{
			name: "comment after the last throws",
			doc: `service S {
void a() throws (
1: E e1,
// 2: E e2,
)
}`,
			want: `service S {
    void a() throws (
        1: E e1,
        // 2: E e2,
    )
}`,
		},
		{
			name: "comment before the first throws",
			doc: `service S {
void a() throws (
// 1: E e1,
2: E e2,
)
}`,
			want: `service S {
    void a() throws (
        // 1: E e1,
        2: E e2,
    )
}`,
		},
		{
			name: "line comment after an argument",
			doc: `service S {
void a(
1: i32 x, # about x
2: string y,
) throws (1: E e)
}`,
			want: `service S {
    void a(
        1: i32    x, # about x
        2: string y,
    ) throws (1: E e)
}`,
		},
		{
			name: "block comment after an argument",
			doc: `service S {
void a(1: i32 x, /* about x */ 2: string y)
}`,
			want: `service S {
    void a(1: i32 x, /* about x */ 2: string y)
}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ast, err := parser.Parse("test.thrift", []byte(tt.doc))
			require.NoError(t, err)

			formatted, err := FormatDocumentWithValidation(ast.(*parser.Document), true)
			require.NoError(t, err)
			require.Equal(t, tt.want, formatted)

			ast, err = parser.Parse("test.thrift", []byte(formatted))
			require.NoError(t, err)

			again, err := FormatDocumentWithValidation(ast.(*parser.Document), true)
			require.NoError(t, err)
			require.Equal(t, formatted, again)
		})
	}
}

func TestFormatOneLineFunctionFieldsWithoutTabs(t *testing.T) {
	previousAlign := Align
	t.Cleanup(func() { Align = previousAlign })

	for _, align := range []string{AlignTypeField, AlignTypeAssign} {
		t.Run(align, func(t *testing.T) {
			Align = align

			ast, err := parser.Parse("test.thrift", []byte(`service S {
void a(1: i32 x = 1, /* about x */ 2: string y = "y")
}`))
			require.NoError(t, err)

			formatted, err := FormatDocumentWithValidation(ast.(*parser.Document), true)
			require.NoError(t, err)
			require.Equal(t, `service S {
    void a(1: i32 x = 1, /* about x */ 2: string y = "y")
}`, formatted)
		})
	}
}
