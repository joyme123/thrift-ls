package test

import (
	"testing"

	"github.com/joyme123/thrift-ls/parser"
	"github.com/stretchr/testify/assert"
)

func Test_ParseAnnotationWithoutValue(t *testing.T) {
	tests := []struct {
		name    string
		content string
	}{
		{
			name:    "namespace",
			content: "namespace go demo (go.package)\n",
		},
		{
			name:    "typedef",
			content: "typedef string Name (cpp.indirect)\n",
		},
		{
			name:    "enum",
			content: "enum E {\nA = 1,\n} (deprecated)\n",
		},
		{
			name:    "enum value",
			content: "enum E {\nA (deprecated),\nB = 2 (go.name)\n}\n",
		},
		{
			name:    "struct",
			content: "struct A {\n1: string a\n} (final)\n",
		},
		{
			name:    "union",
			content: "union A {\n1: string a\n} (final)\n",
		},
		{
			name:    "exception",
			content: "exception A {\n1: string a\n} (final)\n",
		},
		{
			name:    "field",
			content: "struct A {\n1: required string name (go.tag),\n}\n",
		},
		{
			name:    "field type",
			content: "struct A {\n1: list<string> (cpp.template) names\n}\n",
		},
		{
			name:    "service",
			content: "service S {\nvoid ping()\n} (deprecated)\n",
		},
		{
			name:    "function",
			content: "service S {\nvoid ping() (readonly)\n}\n",
		},
		{
			name:    "function argument",
			content: "service S {\nvoid set(1: string name (sensitive))\n}\n",
		},
		{
			name:    "mixed with annotations with a value",
			content: "struct A {\n1: string a (x, y = \"2\"; z)\n}\n",
		},
		{
			name:    "one per line",
			content: "struct A {\n1: string a (\nx\ny = \"2\"\n)\n}\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ast, err := parser.Parse("test.thrift", []byte(tt.content))
			if !assert.NoError(t, err) {
				return
			}
			assert.False(t, ast.(*parser.Document).ChildrenBadNode())
		})
	}
}

func Test_ParseAnnotationValue(t *testing.T) {
	ast, err := parser.Parse("test.thrift", []byte("struct A {\n1: string a (cpp.indirect, go.tag = \"json\")\n}\n"))
	if !assert.NoError(t, err) {
		return
	}

	annos := ast.(*parser.Document).Structs[0].Fields[0].Annotations.Annotations
	assert.Len(t, annos, 2)

	assert.Equal(t, "cpp.indirect", annos[0].Identifier.Name.Text)
	assert.Nil(t, annos[0].EqualKeyword)
	assert.Nil(t, annos[0].Value)
	assert.NotNil(t, annos[0].ListSeparatorKeyword)
	assert.Len(t, annos[0].Children(), 2)

	assert.Equal(t, "go.tag", annos[1].Identifier.Name.Text)
	assert.NotNil(t, annos[1].EqualKeyword)
	assert.Equal(t, "json", annos[1].Value.Value.Text)
}
