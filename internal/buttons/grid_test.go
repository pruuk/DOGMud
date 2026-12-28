package buttons

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/stretchr/testify/require"
)

func TestGridOf_AgreesWithConnectionsDeckGrid(t *testing.T) {
	cases := []struct {
		name string
		deck connections.DeckReport
		want Grid
	}{
		{"none", connections.DeckReport{}, GridNone},
		{"touch off", connections.DeckReport{Reported: true, Touch: false, Rows: 2, Cols: 6}, GridNone},
		{"upright", connections.DeckReport{Reported: true, Touch: true, Rows: 2, Cols: 6}, GridUpright},
		{"sideways", connections.DeckReport{Reported: true, Touch: true, Rows: 5, Cols: 3}, GridSideways},
		{"wide", connections.DeckReport{Reported: true, Touch: true, Rows: 2, Cols: 12}, GridWide},
		{"unsupported", connections.DeckReport{Reported: true, Touch: true, Rows: 3, Cols: 3}, GridNone},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := GridOf(tc.deck)
			require.Equal(t, tc.want, got)
			require.Equal(t, got != GridNone, tc.deck.HasTouchDeck())
		})
	}
}
