package codejump

import (
	"context"
	"errors"
	"fmt"

	"github.com/joyme123/protocol"
	"github.com/joyme123/thrift-ls/lsp/cache"
	"github.com/joyme123/thrift-ls/lsp/types"
	"github.com/joyme123/thrift-ls/parser"
	"go.lsp.dev/uri"
)

func PrepareRename(ctx context.Context, ss *cache.Snapshot, file uri.URI, pos protocol.Position) (res *protocol.Range, err error) {
	pf, err := ss.Parse(ctx, file)
	if err != nil {
		return
	}

	if pf.AST() == nil {
		err = errors.New("parse ast failed")
		return
	}

	astPos, err := pf.Mapper().LSPPosToParserPosition(types.Position{Line: pos.Line, Character: pos.Character})
	if err != nil {
		return
	}
	nodePath := parser.SearchNodePathByPosition(pf.AST(), astPos)
	if len(nodePath) == 0 {
		return nil, nil
	}
	targetNode := nodePath[len(nodePath)-1]

	switch targetNode.Type() {
	case "TypeName":
		if IsBasicType(targetNode.(*parser.TypeName).Name) {
			return nil, nil
		}
		fallthrough
	case "IdentifierName", "ConstValue":
		rg := pf.Mapper().NodeRange(targetNode)
		return &rg, nil
	default:
		err = fmt.Errorf("%s doesn't support rename", targetNode.Type())
		return
	}
}

func Rename(ctx context.Context, ss *cache.Snapshot, file uri.URI, pos protocol.Position, newName string) (res *protocol.WorkspaceEdit, err error) {
	refs, err := findReferences(ctx, ss, file, pos, true)
	if err != nil || len(refs) == 0 {
		return nil, err
	}
	changes := make(map[protocol.DocumentURI][]protocol.TextEdit)
	for _, ref := range refs {
		changes[ref.URI] = append(changes[ref.URI], protocol.TextEdit{Range: ref.Range, NewText: ref.prefix + newName})
	}
	return &protocol.WorkspaceEdit{Changes: changes}, nil
}
