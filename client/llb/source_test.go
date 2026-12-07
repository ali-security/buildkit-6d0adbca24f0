package llb

import (
	"context"
	"testing"

	"github.com/moby/buildkit/solver/pb"
	"github.com/stretchr/testify/require"
)

func TestGitSubdir(t *testing.T) {
	t.Parallel()

	tcases := []struct {
		ref      string
		expected string
	}{
		{ref: "main", expected: "git://github.com/moby/buildkit.git#main"},
		{ref: "main:sub", expected: "git://github.com/moby/buildkit.git#main:sub"},
		{ref: "main:sub/dir/", expected: "git://github.com/moby/buildkit.git#main:sub/dir"},
		{ref: "main:../../escape", expected: "git://github.com/moby/buildkit.git#main:escape"},
		{ref: "main:sub/../../escape", expected: "git://github.com/moby/buildkit.git#main:escape"},
		{ref: "main:/absolute/path", expected: "git://github.com/moby/buildkit.git#main:absolute/path"},
		{ref: "main:../", expected: "git://github.com/moby/buildkit.git#main:"},
	}

	for _, tc := range tcases {
		tc := tc
		t.Run(tc.ref, func(t *testing.T) {
			t.Parallel()

			st := Git("https://github.com/moby/buildkit.git", tc.ref)
			def, err := st.Marshal(context.TODO())
			require.NoError(t, err)

			_, arr := parseDef(t, def.Def)
			require.Equal(t, 2, len(arr))

			src, ok := arr[0].Op.(*pb.Op_Source)
			require.True(t, ok)
			require.Equal(t, tc.expected, src.Source.Identifier)
		})
	}
}
