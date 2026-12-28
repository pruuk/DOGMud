package connections

import "testing"

func TestDeckReport_GridAndHasTouchDeck(t *testing.T) {
	cases := []struct {
		name      string
		deck      DeckReport
		wantGrid  DeckGrid
		wantTouch bool
	}{
		{"unreported", DeckReport{Reported: false, Touch: true, Rows: 2, Cols: 6}, DeckGridNone, false},
		{"touch off", DeckReport{Reported: true, Touch: false, Rows: 2, Cols: 6}, DeckGridNone, false},
		{"upright phone 2x6", DeckReport{Reported: true, Touch: true, Rows: 2, Cols: 6}, DeckGridUpright, true},
		{"sideways phone 5x3", DeckReport{Reported: true, Touch: true, Rows: 5, Cols: 3}, DeckGridSideways, true},
		{"wide tablet 2x10", DeckReport{Reported: true, Touch: true, Rows: 2, Cols: 10}, DeckGridWide, true},
		{"unsupported 1x4", DeckReport{Reported: true, Touch: true, Rows: 1, Cols: 4}, DeckGridNone, false},
		{"unsupported 2x5", DeckReport{Reported: true, Touch: true, Rows: 2, Cols: 5}, DeckGridNone, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.deck.Grid(); got != tc.wantGrid {
				t.Errorf("Grid() = %v, want %v", got, tc.wantGrid)
			}
			if got := tc.deck.HasTouchDeck(); got != tc.wantTouch {
				t.Errorf("HasTouchDeck() = %v, want %v", got, tc.wantTouch)
			}
		})
	}
}
