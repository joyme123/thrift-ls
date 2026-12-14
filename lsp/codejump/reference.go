package codejump

import (
	"context"
	"errors"
	"strings"

	"github.com/joyme123/protocol"
	"github.com/joyme123/thrift-ls/lsp/cache"
	"github.com/joyme123/thrift-ls/lsp/lsputils"
	"github.com/joyme123/thrift-ls/lsp/types"
	"github.com/joyme123/thrift-ls/parser"
	"go.lsp.dev/uri"
)

var validReferenceDefinitionType = map[string]struct{}{
	"Struct":    {},
	"Union":     {},
	"Enum":      {},
	"Exception": {},
	"Typedef":   {},
}

type reference struct {
	protocol.Location
	prefix string // Keep the spelling used at this site, including enum qualifiers.
}

func Reference(ctx context.Context, ss *cache.Snapshot, file uri.URI, pos protocol.Position) ([]protocol.Location, error) {
	refs, err := findReferences(ctx, ss, file, pos, false)
	locations := make([]protocol.Location, 0, len(refs))
	for _, ref := range refs {
		locations = append(locations, ref.Location)
	}
	return locations, err
}

type symbol struct {
	file       uri.URI
	name, kind string
	definition parser.Node
}

func resolveSymbol(ctx context.Context, ss *cache.Snapshot, file uri.URI, ast *parser.Document, path []parser.Node) (symbol, error) {
	target := path[len(path)-1]
	switch n := target.(type) {
	case *parser.TypeName:
		f, id, kind, err := TypeNameDefinitionIdentifier(ctx, ss, file, ast, n)
		if err != nil || id == nil || id.Name == nil {
			return symbol{}, err
		}
		return symbol{f, id.Name.Text, kind, id.Name}, nil
	case *parser.ConstValue:
		f, id, err := ConstValueTypeDefinitionIdentifier(ctx, ss, file, ast, n)
		if err != nil || id == nil || id.Name == nil {
			return symbol{}, err
		}
		_, name := lsputils.ParseIdent(file, ast.Includes, n.Value.(string))
		return symbol{f, name, "Const", id.Name}, nil
	case *parser.IdentifierName:
		if len(path) < 3 {
			break
		}
		parent := path[len(path)-3]
		kind, name := parent.Type(), n.Text
		switch kind {
		case "Service":
			if extends := parent.(*parser.Service).Extends; extends != nil && extends.Name == n {
				f, id, _, err := ServiceDefinitionIdentifier(ctx, ss, file, ast, n)
				if err != nil || id == nil || id.Name == nil {
					return symbol{}, err
				}
				return symbol{f, id.Name.Text, kind, id.Name}, nil
			}
		case "EnumValue":
			if len(path) < 4 {
				return symbol{}, nil
			}
			enum, ok := path[len(path)-4].(*parser.Enum)
			if !ok || enum.Name == nil || enum.Name.Name == nil {
				return symbol{}, nil
			}
			name = enum.Name.Name.Text + "." + name
		case "Const":
		default:
			if _, ok := validReferenceDefinitionType[kind]; !ok {
				return symbol{}, nil
			}
		}
		return symbol{file, name, kind, n}, nil
	}
	return symbol{}, nil
}

func findReferences(ctx context.Context, ss *cache.Snapshot, file uri.URI, pos protocol.Position, rename bool) ([]reference, error) {
	pf, err := ss.Parse(ctx, file)
	if err != nil {
		return nil, err
	}
	if pf.AST() == nil {
		return nil, errors.New("parse ast failed")
	}
	astPos, err := pf.Mapper().LSPPosToParserPosition(types.Position{Line: pos.Line, Character: pos.Character})
	if err != nil {
		return nil, err
	}
	path := parser.SearchNodePathByPosition(pf.AST(), astPos)
	if len(path) == 0 {
		return nil, nil
	}
	sym, err := resolveSymbol(ctx, ss, file, pf.AST(), path)
	if err != nil || sym.definition == nil {
		return nil, err
	}
	var refs []reference
	files := []uri.URI{sym.file}
	if node := ss.Graph().Get(sym.file); node != nil {
		files = append(files, node.InDegree()...)
	}
	seen := make(map[uri.URI]bool)
	for _, source := range files {
		if seen[source] {
			continue
		}
		seen[source] = true
		parsed, err := ss.Parse(ctx, source)
		if err != nil {
			return nil, err
		}
		ast := parsed.AST()
		if ast == nil {
			continue
		}
		if source == sym.file && (rename || sym.definition != path[len(path)-1]) {
			refs = append(refs, reference{Location: protocol.Location{
				URI: source, Range: parsed.Mapper().NodeRange(sym.definition),
			}})
		}
		// Resolve each candidate qualifier once per referencing document.
		qualifiers := make(map[string]bool)
		visit := func(text string, node parser.Node) {
			if source == sym.file {
				if text != sym.name {
					return
				}
			} else {
				qualifier := strings.TrimSuffix(text, "."+sym.name)
				if qualifier == text {
					return
				}
				matches, known := qualifiers[qualifier]
				if !known {
					include, _ := lsputils.ParseIdent(source, ast.Includes, text)
					path := lsputils.GetIncludePath(ast, qualifier)
					matches = include == qualifier && path != "" && ss.Graph().IncludeURI(source, path) == sym.file
					qualifiers[qualifier] = matches
				}
				if !matches {
					return
				}
			}
			refs = append(refs, reference{
				Location: protocol.Location{URI: source, Range: parsed.Mapper().NodeRange(node)},
				prefix:   text[:strings.LastIndexByte(text, '.')+1],
			})
		}
		switch sym.kind {
		case "Service":
			for _, svc := range ast.Services {
				if !svc.BadNode && svc.Extends != nil && svc.Extends.Name != nil {
					visit(svc.Extends.Name.Text, svc.Extends.Name)
				}
			}
		case "Const", "EnumValue":
			visitConstReferences(ast, visit)
		default:
			visitTypeReferences(ast, sym.kind, visit)
		}
	}
	return refs, nil
}

func visitTypeReferences(ast *parser.Document, definitionType string, visit func(string, parser.Node)) {
	var searchFieldType func(fieldType *parser.FieldType)
	searchFieldType = func(fieldType *parser.FieldType) {
		if fieldType.KeyType != nil && !fieldType.KeyType.BadNode {
			searchFieldType(fieldType.KeyType)
		}
		if fieldType.ValueType != nil && !fieldType.ValueType.BadNode {
			searchFieldType(fieldType.ValueType)
		}

		if fieldType.TypeName != nil {
			visit(fieldType.TypeName.Name, fieldType.TypeName)
		}
	}

	jumpField := func(field *parser.Field) {
		if field.BadNode || field.FieldType == nil || field.FieldType.BadNode || field.FieldType.TypeName == nil {
			return
		}
		searchFieldType(field.FieldType)
	}

	for _, svc := range ast.Services {
		for _, fn := range svc.Functions {
			if fn.BadNode {
				continue
			}

			if fn.FunctionType != nil && !fn.FunctionType.BadNode {
				searchFieldType(fn.FunctionType)
			}

			for i := range fn.Arguments {
				jumpField(fn.Arguments[i])
			}

			if fn.Throws != nil {
				for i := range fn.Throws.Fields {
					jumpField(fn.Throws.Fields[i])
				}
			}
		}
	}
	if definitionType == "Exception" {
		return
	}

	for _, st := range ast.Structs {
		if st.BadNode {
			continue
		}

		for _, field := range st.Fields {
			jumpField(field)
		}
	}

	for _, st := range ast.Unions {
		if st.BadNode {
			continue
		}

		for _, field := range st.Fields {
			jumpField(field)
		}
	}

	for _, st := range ast.Exceptions {
		if st.BadNode {
			continue
		}

		for _, field := range st.Fields {
			jumpField(field)
		}
	}

	for _, typedef := range ast.Typedefs {
		if typedef.BadNode || typedef.T == nil || typedef.T.BadNode {
			continue
		}
		searchFieldType(typedef.T)
	}

	for _, cst := range ast.Consts {
		if cst.BadNode || cst.ConstType == nil || cst.ConstType.BadNode {
			continue
		}
		searchFieldType(cst.ConstType)
	}
}

func visitConstReferences(ast *parser.Document, visit func(string, parser.Node)) {
	jumpField := func(field *parser.Field) {
		if field.BadNode || field.ConstValue == nil || field.ConstValue.TypeName != "identifier" {
			return
		}
		visit(field.ConstValue.Value.(string), field.ConstValue)
	}

	for _, st := range ast.Structs {
		if st.BadNode {
			continue
		}
		for _, field := range st.Fields {
			jumpField(field)
		}
	}

	for _, union := range ast.Unions {
		if union.BadNode {
			continue
		}
		for _, field := range union.Fields {
			jumpField(field)
		}
	}

	for _, excep := range ast.Exceptions {
		if excep.BadNode {
			continue
		}
		for _, field := range excep.Fields {
			jumpField(field)
		}
	}

	for _, cst := range ast.Consts {
		if cst.BadNode || cst.Value == nil || cst.Value.TypeName != "identifier" {
			continue
		}
		visit(cst.Value.Value.(string), cst.Value)
	}

	for _, enum := range ast.Enums {
		if enum.BadNode {
			continue
		}
		for _, enumValue := range enum.Values {
			if enumValue.ValueNode == nil || enumValue.ValueNode.TypeName != "identifier" {
				continue
			}

			visit(enumValue.ValueNode.Value.(string), enumValue.ValueNode)
		}
	}

	for _, svc := range ast.Services {
		for _, fn := range svc.Functions {
			for _, field := range fn.Arguments {
				jumpField(field)
			}
			if fn.Throws != nil {
				for _, field := range fn.Throws.Fields {
					jumpField(field)
				}
			}
		}
	}
}
