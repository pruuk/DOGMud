package connections

const (
	// DefaultScreenWidth is the default width of the screen
	DefaultScreenWidth = 80
	// DefaultScreenHeight is the default height of the screen
	DefaultScreenHeight = 24
	// SmallScreenMaxWidth is the exclusive column threshold below which a
	// connection is treated as a small screen (phones and narrow panes, #777).
	SmallScreenMaxWidth = 60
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
	// SmallScreenNoticed is true once the one-time small-screen auto-default
	// notice has been sent on this connection (in-memory only, #777).
	SmallScreenNoticed bool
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

// DeckGrid classifies a reported touch deck layout (#1040).
type DeckGrid int

const (
	// DeckGridNone is no deck, a hidden deck, or an unsupported grid shape.
	DeckGridNone DeckGrid = iota
	// DeckGridUpright is a 2x6 upright phone deck.
	DeckGridUpright
	// DeckGridSideways is a 5x3 sideways phone deck.
	DeckGridSideways
	// DeckGridWide is a 2x(>6) tablet or desktop deck.
	DeckGridWide
)

// Grid classifies d into a known deck layout, or DeckGridNone when unreported,
// hidden (Touch == false), or of an unsupported shape.
func (d DeckReport) Grid() DeckGrid {
	switch {
	case !d.Reported || !d.Touch:
		return DeckGridNone
	case d.Rows == 2 && d.Cols == 6:
		return DeckGridUpright
	case d.Rows == 2 && d.Cols > 6:
		return DeckGridWide
	case d.Rows == 5 && d.Cols == 3:
		return DeckGridSideways
	}
	return DeckGridNone
}

// HasTouchDeck reports whether this deck is active and uses a supported layout.
func (d DeckReport) HasTouchDeck() bool {
	return d.Grid() != DeckGridNone
}

// IsPhoneGrid reports whether d describes an upright (2x6) or sideways (5x3)
// phone touch deck (#777).
func (d DeckReport) IsPhoneGrid() bool {
	g := d.Grid()
	return g == DeckGridUpright || g == DeckGridSideways
}

// IsSmallScreen reports whether this connection is a phone or narrow screen
// (< SmallScreenMaxWidth columns, or a phone touch deck in either orientation).
func (c ClientSettings) IsSmallScreen() bool {
	if c.Deck.IsPhoneGrid() {
		return true
	}
	return c.Display.ScreenWidth > 0 && int(c.Display.ScreenWidth) < SmallScreenMaxWidth
}

// ClaimSmallScreenNotice atomically marks SmallScreenNoticed on id and returns
// true only on the first call for that registered connection (#777).
func ClaimSmallScreenNotice(id ConnectionId) bool {
	claimed := false
	UpdateClientSettings(id, func(cs *ClientSettings) {
		if !cs.SmallScreenNoticed {
			cs.SmallScreenNoticed = true
			claimed = true
		}
	})
	return claimed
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
