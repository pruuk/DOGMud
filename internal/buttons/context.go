package buttons

import (
	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// Context is one build of a player's deck: who, where, in which state, on
// which grid. It reads the player's sight and what they can see once, when
// first asked, so one build asks each once.
type Context struct {
	User  *users.UserRecord
	Room  *rooms.Room
	State string
	Deck  connections.DeckReport
	// ScreenReader is true when the connection's Client.Display report says
	// a screen reader runs, or the account's screen reader setting is on
	// (D30, B4): no long press, so long levels fold into their tap's level.
	ScreenReader bool

	sight   *messaging.SightDecision
	visible *actions.Visible
}

// NewContext is u's context in room, on the deck u's connection reported,
// folded for a screen reader by the report or the account setting.
func NewContext(u *users.UserRecord, room *rooms.Room) *Context {
	cs := connections.GetClientSettings(u.ConnectionId())
	return &Context{User: u, Room: room, State: StateOf(u), Deck: cs.Deck, ScreenReader: cs.ScreenReader || u.ScreenReader}
}

// Fresh is a new context for the same player, room and deck, with the state
// read again and nothing cached: a press is checked against the world as it
// is now, not as the level was built.
func (c *Context) Fresh() *Context {
	return &Context{User: c.User, Room: c.Room, State: StateOf(c.User), Deck: c.Deck, ScreenReader: c.ScreenReader}
}

// Sight is messaging.ParticipantSight for the player in the room.
func (c *Context) Sight() messaging.SightDecision {
	if c.Room == nil {
		return messaging.SightNone
	}
	if c.sight == nil {
		s := messaging.ParticipantSight(c.User.Character, c.Room)
		c.sight = &s
	}
	return *c.sight
}

// Visible is actions.VisibleHere for the player in the room (D18).
func (c *Context) Visible() actions.Visible {
	if c.visible == nil {
		v := actions.VisibleHere(c.User, c.Room)
		c.visible = &v
	}
	return *c.visible
}
