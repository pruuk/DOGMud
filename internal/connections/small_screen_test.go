package connections

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDeckReport_IsPhoneGrid(t *testing.T) {
	tests := []struct {
		name string
		deck DeckReport
		want bool
	}{
		{"upright phone 2x6", DeckReport{Reported: true, Touch: true, Rows: 2, Cols: 6}, true},
		{"sideways phone 5x3", DeckReport{Reported: true, Touch: true, Rows: 5, Cols: 3}, true},
		{"wide tablet 2x12", DeckReport{Reported: true, Touch: true, Rows: 2, Cols: 12}, false},
		{"touch off", DeckReport{Reported: true, Touch: false, Rows: 2, Cols: 6}, false},
		{"not reported", DeckReport{Reported: false, Touch: true, Rows: 2, Cols: 6}, false},
		{"zero value", DeckReport{}, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, tc.deck.IsPhoneGrid())
		})
	}
}

func TestClientSettings_IsSmallScreen(t *testing.T) {
	tests := []struct {
		name string
		cs   ClientSettings
		want bool
	}{
		{"default unset width (0)", ClientSettings{}, false},
		{"desktop 80 cols", ClientSettings{Display: DisplaySettings{ScreenWidth: 80}}, false},
		{"boundary 60 cols", ClientSettings{Display: DisplaySettings{ScreenWidth: SmallScreenMaxWidth}}, false},
		{"narrow 59 cols", ClientSettings{Display: DisplaySettings{ScreenWidth: SmallScreenMaxWidth - 1}}, true},
		{"phone 38 cols", ClientSettings{Display: DisplaySettings{ScreenWidth: 38}}, true},
		{"upright phone deck even at 64 cols", ClientSettings{
			Display: DisplaySettings{ScreenWidth: 64},
			Deck:    DeckReport{Reported: true, Touch: true, Rows: 2, Cols: 6},
		}, true},
		{"sideways phone deck even at 64 cols", ClientSettings{
			Display: DisplaySettings{ScreenWidth: 64},
			Deck:    DeckReport{Reported: true, Touch: true, Rows: 5, Cols: 3},
		}, true},
		{"wide tablet 2x12 at 80 cols", ClientSettings{
			Display: DisplaySettings{ScreenWidth: 80},
			Deck:    DeckReport{Reported: true, Touch: true, Rows: 2, Cols: 12},
		}, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, tc.cs.IsSmallScreen())
		})
	}
}

func TestClaimSmallScreenNotice_AtomicOncePerConnection(t *testing.T) {
	const connId ConnectionId = 98711
	RegisterTestWebsocketConnection(connId)
	t.Cleanup(func() { UnregisterTestConnection(connId) })

	require.True(t, ClaimSmallScreenNotice(connId), "first claim succeeds")
	require.False(t, ClaimSmallScreenNotice(connId), "second claim returns false")
	require.False(t, ClaimSmallScreenNotice(98799), "unknown connection returns false")
}
