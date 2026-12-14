package format

import (
	"testing"

	"github.com/joyme123/thrift-ls/parser"
	"github.com/stretchr/testify/assert"
)

func TestMustFormatAnnotations(t *testing.T) {

	doc := `struct a {}/* xxx */ ( /* xxx */ key /* xxx */ = /* xxx */ "value", key2 = "value2", key3 = "value3" ) /* xxx */`
	ast, err := parser.Parse("test.thrift", []byte(doc))
	assert.NoError(t, err)
	assert.NotNil(t, ast)

	type args struct {
		annotations *parser.Annotations
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{
			name: "normal",
			args: args{
				annotations: ast.(*parser.Document).Structs[0].Annotations,
			},
			want: `/* xxx */ (/* xxx */ key /* xxx */ = /* xxx */ "value", key2 = "value2", key3 = "value3")`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, MustFormatAnnotations(tt.args.annotations))
		})
	}
}

func Test_FormatAnnotationWithoutValue(t *testing.T) {
	tests := []struct {
		name string
		doc  string
		want string
	}{
		{
			name: "every position",
			doc: `namespace go demo (go.package)

typedef string Name (cpp.indirect)

enum E {
A (deprecated),
B = 2 (go.name)
} (final)

struct S {
1: string a (go.tag),
2: list<string> (cpp.template) b
} (final)

service Svc {
void ping(1: string a (sensitive)) (readonly)
} (deprecated)`,
			want: `namespace go demo (go.package)

typedef string Name (cpp.indirect)

enum E {
    A (deprecated),
    B = 2 (go.name)
} (final)

struct S {
    1: string                      a (go.tag),
    2: list<string> (cpp.template) b
} (final)

service Svc {
    void ping(1: string a (sensitive)) (readonly)
} (deprecated)`,
		},
		{
			name: "mixed with annotations with a value, separators kept",
			doc:  "struct A {\n1: string a (x, y = \"2\"; z)\n}",
			want: "struct A {\n    1: string a (x, y = \"2\"; z)\n}",
		},
		{
			name: "one per line",
			doc:  "struct A {\n1: string a (\nx\ny = \"2\"\n)\n}",
			want: "struct A {\n    1: string a (\n        x\n        y = \"2\"\n    )\n}",
		},
		{
			name: "comment kept",
			doc:  "struct A {\n1: string a (/* c */ x, y)\n}",
			want: "struct A {\n    1: string a (/* c */ x, y)\n}",
		},
	}

	FieldLineComma = FieldLineCommaDisable

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ast, err := parser.Parse("test.thrift", []byte(tt.doc))
			assert.NoError(t, err)
			assert.NotNil(t, ast)

			formated, err := FormatDocument(ast.(*parser.Document))
			assert.NoError(t, err)
			assert.Equal(t, tt.want, formated)

			// self validation reparses the formatted result and compares it against
			// the original ast, so it fails if an annotation is dropped or gains a value
			_, err = FormatDocumentWithValidation(ast.(*parser.Document), true)
			assert.NoError(t, err)

			// formatting is a fixed point
			reparsed, err := parser.Parse("test.thrift", []byte(formated))
			assert.NoError(t, err)
			again, err := FormatDocumentWithValidation(reparsed.(*parser.Document), true)
			assert.NoError(t, err)
			assert.Equal(t, formated, again)
		})
	}
}

func TestMustFormatAnnotationsInvalidCase(t *testing.T) {

	doc := `
struct Foo {
  // 用户名列表
  2: list<string> strings (
    custom_tag_1 = "1"
    custom_tag_2 = "2"
  )
}
`
	ast, err := parser.Parse("test.thrift", []byte(doc))
	assert.NoError(t, err)
	assert.NotNil(t, ast)

	type args struct {
		annotations *parser.Annotations
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{
			name: "normal",
			args: args{
				annotations: ast.(*parser.Document).Structs[0].Fields[0].Annotations,
			},
			want: `(
        custom_tag_1 = "1"
        custom_tag_2 = "2"
    )`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, MustFormatAnnotations(tt.args.annotations))
		})
	}
}

func TestTrailingAnnotationComment(t *testing.T) {
	for _, input := range []string{`struct A {} (x = "1" /* keep */,)`, `struct A {} (final /* keep */;)`} {
		ast, err := parser.Parse("test.thrift", []byte(input))
		if !assert.NoError(t, err) {
			continue
		}
		doc := ast.(*parser.Document)
		out, err := FormatDocumentWithValidation(doc, true)
		assert.NoError(t, err)
		assert.Contains(t, out, "/* keep */")
		again, err := parser.Parse("test.thrift", []byte(out))
		if !assert.NoError(t, err) {
			continue
		}
		second, err := FormatDocumentWithValidation(again.(*parser.Document), true)
		assert.NoError(t, err)
		assert.Equal(t, out, second)
		doc.Structs[0].Annotations.Annotations[0].ListSeparatorKeyword = nil
		assert.False(t, doc.Equals(again.(*parser.Document)))
	}
}
