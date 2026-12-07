//go:build linux
// +build linux

package runcexecutor

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/moby/buildkit/executor"
	"github.com/stretchr/testify/require"
)

func TestRunInvalidContainerID(t *testing.T) {
	parent := t.TempDir()
	root := filepath.Join(parent, "root")
	require.NoError(t, os.MkdirAll(root, 0o711))

	w := &runcExecutor{
		root:    root,
		running: make(map[string]chan error),
	}
	for _, id := range []string{"../escape", "foo/bar", ".."} {
		_, err := w.Run(context.TODO(), id, executor.Mount{}, nil, executor.ProcessInfo{}, nil)
		require.Error(t, err)
		require.Contains(t, err.Error(), "invalid container id")
	}
	require.Empty(t, w.running)

	// no bundle directory may be created outside of the executor root
	_, err := os.Lstat(filepath.Join(parent, "escape"))
	require.ErrorIs(t, err, os.ErrNotExist)
}
