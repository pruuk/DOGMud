package gmcp

import (
	"encoding/json"

	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/mudlog"
	"github.com/GoMudEngine/GoMud/internal/users"
)

func init() {
	registerClientDisplayListener()
}

// registerClientDisplayListener wires the handler to the event bus. Split from
// init so a test can register it against a swapped bus and drive it through
// DoListeners.
func registerClientDisplayListener() {
	events.RegisterListener(GMCPClientDisplay{}, clientDisplayHandler)
}

// GMCPClientDisplay carries a client's Client.Display report from the
// connection goroutine (HandleIAC) to MainWorker, where clientDisplayHandler
// judges it and stores the width on the connection.
type GMCPClientDisplay struct {
	ConnectionId uint64
	Payload      []byte
}

func (g GMCPClientDisplay) Type() string { return `GMCPClientDisplay` }

// clientDisplayHandler stores a web client's reported column count. The
// payload comes from the client: only a websocket connection is listened to,
// only a whole number counts, the value is clamped before it is stored, and
// it is written only when it differs. A client can change only its own
// connection, so a phone never changes the player's desktop or saved setting.
// It also stores the screenreader flag the client sends (the player typed
// screen reader on or off, or the device remembers it). It also stores the row
// count the client sends, and the touch deck (touch arc spec 3, section 6):
// its grid, the cells the client keeps, whether the controls show, and the
// characters that fit on one cell line (P18).
func clientDisplayHandler(e events.Event) events.ListenerReturn {
	evt, ok := e.(GMCPClientDisplay)
	if !ok {
		mudlog.Error("Event", "Expected Type", "GMCPClientDisplay", "Actual Type", e.Type())
		return events.Cancel
	}
	if !connections.IsWebsocket(evt.ConnectionId) {
		return events.Continue
	}
	sr, hasSR := reportedScreenReader(evt.Payload)
	if hasSR && users.StoreReportedScreenReader(evt.ConnectionId, sr) {
		// A screen reader turned on or off folds or unfolds every level
		// (D30), so the deck starts again as for a new deck.
		buttonsDeckChanged(evt.ConnectionId)
	}
	rows, hasRows := reportedRows(evt.Payload)
	if hasRows {
		users.StoreReportedRows(evt.ConnectionId, rows)
	}
	deck, hasDeck := reportedDeck(evt.Payload)
	if hasDeck && users.StoreReportedDeck(evt.ConnectionId, deck) {
		buttonsDeckChanged(evt.ConnectionId)
	}
	cols, ok := reportedCols(evt.Payload)
	if ok {
		users.StoreReportedCols(evt.ConnectionId, cols)
	} else if (!hasSR && !hasRows && !hasDeck) || hasColsKey(evt.Payload) {
		mudlog.Debug("gmcp.ClientDisplay", "connectionId", evt.ConnectionId, "ignored", "payload is not a whole column count")
	}
	if hasDeck || ok {
		if u := users.GetByConnectionId(evt.ConnectionId); u != nil {
			u.MaybeSendSmallScreenNotice()
		}
	}
	return events.Continue
}

// reportedCols reads {"cols": n}. A fraction, a string, a null, a missing key
// and malformed JSON all fail to decode into the *int and are refused.
func reportedCols(payload []byte) (int, bool) {
	var decoded struct {
		Cols *int `json:"cols"`
	}
	if err := json.Unmarshal(payload, &decoded); err != nil || decoded.Cols == nil {
		return 0, false
	}
	return *decoded.Cols, true
}

// reportedRows reads {"rows": n} the way reportedCols reads cols (#842).
func reportedRows(payload []byte) (int, bool) {
	var decoded struct {
		Rows *int `json:"rows"`
	}
	if err := json.Unmarshal(payload, &decoded); err != nil || decoded.Rows == nil {
		return 0, false
	}
	return *decoded.Rows, true
}

// reportedDeck reads {"deck": {"rows", "cols", "reserved", "touch",
// "cellChars"}} (#779). rows and cols must be whole numbers; a deck without
// them, or any field of the wrong type, is refused whole and the stored deck
// is kept. users.StoreReportedDeck cleans what it stores.
func reportedDeck(payload []byte) (connections.DeckReport, bool) {
	var decoded struct {
		Deck *struct {
			Rows      *int  `json:"rows"`
			Cols      *int  `json:"cols"`
			Reserved  []int `json:"reserved"`
			Touch     bool  `json:"touch"`
			CellChars int   `json:"cellChars"`
		} `json:"deck"`
	}
	if err := json.Unmarshal(payload, &decoded); err != nil || decoded.Deck == nil ||
		decoded.Deck.Rows == nil || decoded.Deck.Cols == nil {
		return connections.DeckReport{}, false
	}
	d := decoded.Deck
	return connections.DeckReport{Rows: *d.Rows, Cols: *d.Cols, Reserved: d.Reserved, Touch: d.Touch, CellChars: d.CellChars}, true
}

// reportedScreenReader reads {"screenreader": bool}. A missing key, a null,
// any other type and malformed JSON report false for ok, and the stored
// value is kept.
func reportedScreenReader(payload []byte) (on bool, ok bool) {
	var decoded struct {
		ScreenReader *bool `json:"screenreader"`
	}
	if err := json.Unmarshal(payload, &decoded); err != nil || decoded.ScreenReader == nil {
		return false, false
	}
	return *decoded.ScreenReader, true
}

// hasColsKey reports whether the payload is a JSON object with a cols key,
// whatever its value, so a bad width is logged even beside a screenreader flag.
func hasColsKey(payload []byte) bool {
	var decoded struct {
		Cols json.RawMessage `json:"cols"`
	}
	return json.Unmarshal(payload, &decoded) == nil && decoded.Cols != nil
}
