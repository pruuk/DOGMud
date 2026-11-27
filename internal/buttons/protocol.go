package buttons

// The deck states (touch arc spec 3, D25), in the order StateOf tests them.
const (
	StatePrompt   = `prompt`
	StateDialogue = `dialogue`
	StateCombat   = `combat`
	StateAsleep   = `asleep`
	StateFree     = `free`
)

// Button kinds (spec section 6). A level's paging More is the client's own
// (P5), so the server sends no KindMore; it is named for the client.
const (
	KindMove       = `move`
	KindCommand    = `command`
	KindOtherExits = `other-exits`
	KindBack       = `back`
	KindMore       = `more`
)

// Homes (R16): a fixed button's tree is a command's one home; a shortcut
// brings a command forward for the moment, and guard 6 ignores it (P11).
const (
	HomeFixed    = `fixed`
	HomeShortcut = `shortcut`
)

// Button is one deck button as Char.Buttons and Char.Button.Level send it.
// The client draws it and sends back only Id. On the top level Cell is its
// place on the client's grid (row-major, 0-based); in a level it is its
// place in the level's list, which the client pages (decision A4 of plan
// 3a-1).
type Button struct {
	Id        string `json:"id"`
	Cell      int    `json:"cell"`
	Label     string `json:"label"`
	Aria      string `json:"aria"`
	Icon      string `json:"icon"`
	Kind      string `json:"kind"`
	Home      string `json:"home"`
	Dim       bool   `json:"dim"`
	Long      bool   `json:"long"`
	Opens     bool   `json:"opens"`
	LongOpens bool   `json:"longOpens"`
}

// Top is the Char.Buttons payload: the state, the top level's buttons, and
// whether the client must go back to the top level (a stale press, an
// expired level).
type Top struct {
	State string   `json:"state"`
	Top   []Button `json:"top"`
	Reset bool     `json:"reset"`
}

// Level is the Char.Button.Level payload, the answer to one
// Char.Button.Open. Seq echoes the Open's; Parent is the id that was opened;
// Back is the Back button (nil on a first level, whose Back is the
// client's, P4); More is true when the list runs past the cells the level
// owns; Stay keeps the level open after a press (P1); State and Room let the
// client drop a level that arrives after the deck moved on (P2).
type Level struct {
	Seq    int      `json:"seq"`
	Parent string   `json:"parent"`
	Back   *Button  `json:"back"`
	Items  []Button `json:"items"`
	More   bool     `json:"more"`
	Stay   bool     `json:"stay"`
	State  string   `json:"state"`
	Room   int      `json:"room"`
}
