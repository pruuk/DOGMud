package events

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestScreenSizeChanged_Type(t *testing.T) {
	evt := ScreenSizeChanged{ConnectionId: 42}
	require.Equal(t, `ScreenSizeChanged`, evt.Type())
}
