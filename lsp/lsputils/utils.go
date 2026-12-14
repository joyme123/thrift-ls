package lsputils

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/joyme123/protocol"
	"github.com/joyme123/thrift-ls/parser"
	"go.lsp.dev/uri"
)

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func ASTNodeToRange(node parser.Node) protocol.Range {
	return protocol.Range{
		Start: protocol.Position{
			Line:      uint32(node.Pos().Line - 1),
			Character: uint32(node.Pos().Col - 1),
		},
		End: protocol.Position{
			Line:      uint32(node.End().Line - 1),
			Character: uint32(node.End().Col - 1),
		},
	}
}

// GetIncludeName return include name by file uri
// for example: file uri is file:///base.thrift, then `base` is include name
func GetIncludeName(file uri.URI) string {
	fileName := file.Filename()
	index := strings.LastIndexByte(fileName, filepath.Separator)
	if index == -1 {
		return fileName
	}
	fileName = string(fileName[index+1:])

	index = strings.LastIndexByte(fileName, '.')
	if index == -1 {
		return fileName
	}
	return string(fileName[0:index])
}

// includeName: base.User. `base` is the includeName. returns ../../base.thrift
// if doesn't match, return empty string
func GetIncludePath(ast *parser.Document, includeName string) string {
	var fallback string
	ambiguous := false
	for _, inc := range ast.Includes {
		name, alias := includeNames(inc)
		if name == "" {
			continue
		}
		path := inc.Path.Value.Text
		if name == includeName {
			return path
		}
		if alias != "" && alias == includeName {
			if fallback != "" && fallback != path {
				ambiguous = true
			}
			fallback = path
		}
	}
	if ambiguous {
		return ""
	}
	return fallback
}

// Names depend only on the include spelling, never on file system state.
func includeNames(inc *parser.Include) (name, alias string) {
	if inc == nil || inc.BadNode || inc.Path == nil || inc.Path.BadNode || inc.Path.Value == nil {
		return
	}
	path := filepath.ToSlash(inc.Path.Value.Text)
	if !strings.HasSuffix(path, ".thrift") {
		return
	}
	name = strings.TrimSuffix(filepath.Base(path), ".thrift")
	if dir, _, ok := strings.Cut(path, "/"); ok && dir != "." && dir != ".." && dir != name {
		alias = dir
	}
	return
}

func IncludeURI(cur uri.URI, includePath string, roots ...string) uri.URI {
	u, _ := resolveInclude(cur, includePath, roots)
	return u
}

func IncludeExists(cur uri.URI, includePath string, roots ...string) bool {
	_, exists := resolveInclude(cur, includePath, roots)
	return exists
}

func resolveInclude(cur uri.URI, includePath string, roots []string) (uri.URI, bool) {
	relative := filepath.Join(filepath.Dir(cur.Filename()), includePath)
	if fileExists(relative) {
		return uri.File(relative), true
	}
	for _, root := range roots {
		candidate := filepath.Join(root, includePath)
		if fileExists(candidate) {
			return uri.File(candidate), true
		}
	}
	return uri.File(relative), false
}

// ParseIdent parse an identifier. identifier format:
//  1. identifier
//  2. include.identifier
//
// it returns include, ident
func ParseIdent(cur uri.URI, includes []*parser.Include, identifier string) (include, ident string) {
	// Prefer the longest matching prefix for names like user.extra.
	for _, name := range IncludeNames(cur, includes) {
		if len(name) > len(include) && strings.HasPrefix(identifier, name+".") {
			include = name
		}
	}
	if include != "" {
		return include, identifier[len(include)+1:]
	}
	return "", identifier
}

func IncludeNames(_ uri.URI, includes []*parser.Include) (names []string) {
	for _, inc := range includes {
		name, alias := includeNames(inc)
		if name != "" {
			names = append(names, name)
		}
		if alias != "" {
			names = append(names, alias)
		}
	}
	return names
}
