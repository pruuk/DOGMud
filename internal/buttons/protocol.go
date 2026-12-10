package buttons

// The deck states (touch arc spec 3, D25; plan 3f decision C1), in the order
// StateOf tests them. Prompt, pages and dialogue are the choice states: their
// top is the player's answers (choices.go), not the T and the roles.
const (
	StatePrompt   = `prompt`
	StatePages    = `pages`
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
// The client draws it and sends back only Id. On the top level of the free,
// combat and asleep states Cell is its place on the client's grid
// (row-major, 0-based); in a level, and on the top level of a choice state
// (prompt, pages, dialogue), it is its place in the list, which can run
// past the grid and which the client pages (decision A4 of plan 3a-1; plan
// 3f decision C2). A choice state's cell 0 is the back slot.
type Button struct {
	Id    string `json:"id"`
	Cell  int    `json:"cell"`
	Label string `json:"label"`
	Aria  string `json:"aria"`
	Icon  string `json:"icon"`
	// Item is the item the button stands for (an item's icon and count
	// badge); omitted for none.
	Item      *ItemFace `json:"item,omitempty"`
	Kind      string    `json:"kind"`
	Home      string    `json:"home"`
	Dim       bool      `json:"dim"`
	Long      bool      `json:"long"`
	Opens     bool      `json:"opens"`
	LongOpens bool      `json:"longOpens"`
	// Pin keeps a choice in one cell on every page while the client pages a
	// choice list: a menu's Leave, a card's Leave (plan 3f decisions C2, C3).
	Pin bool `json:"pin"`
	// Plain is a shortcut the client draws without the dotted shortcut
	// edge: a special attack, which a fight settles rather than the game
	// bringing it forward for the moment (plan 3c O6, K21). Home stays
	// shortcut. Omitted when false.
	Plain bool `json:"plain,omitempty"`
	// Health is the button's slot on the Health tab's grid beside the bars
	// (four rows of two, counted from 1 in reading order), or 0 when the
	// Health tab does not show it (plan 3c O3 to O5). The server names the
	// slot (healthSlots) so the client keeps no copy of the deck's places.
	// Omitted when 0.
	Health int `json:"health,omitempty"`
	// Flee marks the fight's Flee button (CellFlee's), which the web client
	// also draws in the Map tab's T (plan 3c K17), so the client finds it by
	// this mark rather than by its cell. Omitted when false.
	Flee bool `json:"flee,omitempty"`
	// Warn is the reason the client draws the hazard edge on the button.
	// "position": the player's position puts a cast at risk (plan 3e E8),
	// drawn on Cast and on the Stand brought forward. Omitted when empty.
	Warn string `json:"warn,omitempty"`
}

// Top is the Char.Buttons payload: the state, the top level's buttons,
// whether the client must go back to the top level (a stale press, an
// expired level), and a note the client shows over a choice deck ("Type your
// answer" over a greyed deck, "Page 1 of 3" at a page stop; plan 3f
// decisions C13, C14), omitted when there is none.
type Top struct {
	State string   `json:"state"`
	Top   []Button `json:"top"`
	Reset bool     `json:"reset"`
	Note  string   `json:"note,omitempty"`
	// Side is buttons the client draws beside the Health tab's bars, never
	// on the deck grid: out of a fight (free and asleep), the four special
	// attacks' cells (plan 3c O3, K29). Each carries its move cell's grid
	// cell and its content's shortcut id, so a press is the deck's press.
	// Omitted when empty: in a fight the moves are on the grid.
	Side []Button `json:"side,omitempty"`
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
