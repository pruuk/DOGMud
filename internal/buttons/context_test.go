package buttons

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// K20: Memo builds once per key per context, so the seven combat cells read
// one combat plan per round; a fresh context (a press, a rebuild) builds
// again.
func TestContextMemo_BuildsOncePerContext(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	ctx := ctxFor(viewer, room, upright)
	builds := 0
	build := func() any { builds++; return builds }
	require.Equal(t, 1, ctx.Memo("plan", build))
	require.Equal(t, 1, ctx.Memo("plan", build), "the same key reads the first build")
	require.Equal(t, 1, builds)
	require.Equal(t, 2, ctx.Memo("other", build), "another key builds its own")
	require.Equal(t, 3, ctx.Fresh().Memo("plan", build), "a fresh context builds again")
	require.Equal(t, 1, ctx.Memo("plan", build), "and leaves this one's alone")
}
