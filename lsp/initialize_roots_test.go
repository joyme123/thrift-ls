package lsp

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/joyme123/protocol"
	"github.com/joyme123/thrift-ls/lsp/cache"
	"github.com/joyme123/thrift-ls/lsp/memoize"
	"github.com/stretchr/testify/require"
	"go.lsp.dev/uri"
)

func TestSessionIncludeRoots(t *testing.T) {
	shared := cache.New(&memoize.Store{})
	roots := []string{t.TempDir(), t.TempDir()}
	servers := make([]*Server, len(roots))
	for i, root := range roots {
		require.NoError(t, os.WriteFile(filepath.Join(root, "base.thrift"), []byte("struct Base {}"), 0600))
		servers[i] = NewServer(shared, nil)
		_, err := servers[i].Initialize(context.Background(), &protocol.InitializeParams{RootURI: uri.File(root)})
		require.NoError(t, err)
	}
	for i, root := range roots {
		file := uri.File(filepath.Join(root, "nested", "app.thrift"))
		view, err := servers[i].session.ViewOf(file)
		require.NoError(t, err)
		snap, release := view.Snapshot()
		defer release()
		graph := snap.Graph().Clone()
		require.Equal(t, uri.File(filepath.Join(root, "base.thrift")), graph.IncludeURI(file, "base.thrift"))
	}
}
