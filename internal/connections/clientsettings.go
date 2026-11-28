package connections

const (
	// DefaultScreenWidth is the default width of the screen
	DefaultScreenWidth = 80
	// DefaultScreenHeight is the default height of the screen
	DefaultScreenHeight = 24
)

// ClientSettings are what a connection's client has told the server about
// itself. They belong to the connection, not the account.
type ClientSettings struct {
	Display           DisplaySettings
	MSPEnabled        bool // Do they accept sound in their client?
	SendTelnetGoAhead bool // Defaults false, should we send a IAC GA after prompts?
	AsciiMode         bool // Convert UTF-8 decorative chars to ASCII equivalents?
	// ScreenReader is true when the client said its player uses a screen
	// reader: the web client's "screen reader on" (Client.Display) or a
	// telnet client's MTTS bit 64.
	ScreenReader bool
	// MTTSReported is true once a telnet client answered MTTS, with the
	// screen reader bit set or not. Either way it answers the creation
	// question, so the question is not asked.
	MTTSReported bool
	// TermTypeReplies counts the client's terminal type replies, and
	// TermTypeLast is the latest one; the MTTS cycle stops on a repeat.
	TermTypeReplies int
	TermTypeLast    string
	// NAWSReported is true once a telnet client sent its window size by
	// NAWS. NAWS then owns the screen size: the one-off ANSI cursor report
	// asked for at connect fills it only when NAWS has not (#915).
	NAWSReported bool
	// Deck is the touch deck a web client reported in Client.Display (touch
	// arc spec 3, section 6): its grid and the cells it keeps. Zero until
	// reported; users.StoreReportedDeck writes it.
	Deck DeckReport
}

// DeckReport is a web client's touch deck as Client.Display reports it
// (touch arc spec 3, section 6, and P18).
type DeckReport struct {
	Reported  bool  // a deck was reported on this connection
	Rows      int   // grid rows
	Cols      int   // grid columns
	Reserved  []int // cells the client keeps for itself (row-major, 0-based), sorted
	Touch     bool  // the touch controls are showing
	CellChars int   // characters that fit on one line of a cell; 0 when not said
}

// Equal reports whether d and o describe the same deck.
func (d DeckReport) Equal(o DeckReport) bool {
	if d.Reported != o.Reported || d.Rows != o.Rows || d.Cols != o.Cols ||
		d.Touch != o.Touch || d.CellChars != o.CellChars || len(d.Reserved) != len(o.Reserved) {
		return false
	}
	for i := range d.Reserved {
		if d.Reserved[i] != o.Reserved[i] {
			return false
		}
	}
	return true
}

func (c ClientSettings) IsMsp() bool {
	return c.MSPEnabled
}

type DisplaySettings struct {
	ScreenWidth  uint32
	ScreenHeight uint32
}

func (c DisplaySettings) GetScreenWidth() int {
	if c.ScreenWidth == 0 {
		return DefaultScreenWidth
	}

	return int(c.ScreenWidth)
}

func (c DisplaySettings) GetScreenHeight() int {
	if c.ScreenHeight == 0 {
		return DefaultScreenHeight
	}
	return int(c.ScreenHeight)
}
