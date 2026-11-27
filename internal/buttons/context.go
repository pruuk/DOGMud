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

	sight   *messaging.SightDecision
	visible *actions.Visible
}

// NewContext is u's context in room, on the deck u's connection reported.
func NewContext(u *users.UserRecord, room *rooms.Room) *Context {
	return &Context{User: u, Room: room, State: StateOf(u), Deck: connections.GetClientSettings(u.ConnectionId()).Deck}
}

// Fresh is a new context for the same player, room and deck, with the state
// read again and nothing cached: a press is checked against the world as it
// is now, not as the level was built.
func (c *Context) Fresh() *Context {
	return &Context{User: c.User, Room: c.Room, State: StateOf(c.User), Deck: c.Deck}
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
