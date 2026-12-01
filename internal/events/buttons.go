package events

// ButtonLineDone is queued once a line a touch press in a level that stays
// open sent has been handled (world.processInput, events.CmdButtonStay),
// whatever came of it: the press is answered by that level rebuilt from what
// the command left (touch arc spec 3, P1). Another button's line queues
// none, so it cannot spend the refresh a stay press waits for. modules/gmcp
// listens.
type ButtonLineDone struct {
	UserId int
}

// Type names the event for the listener registry.
func (b ButtonLineDone) Type() string { return `ButtonLineDone` }

// ButtonStale is queued when a touch choice press reaches
// world.processInput after what it answered has gone (plan 3f, C8): a line
// queued ahead of it answered, replaced or closed the menu, the question or
// the page stop it was issued for. modules/gmcp answers it as a stale press:
// the stale-button line and the deck back at its top.
type ButtonStale struct {
	UserId int
}

// Type names the event for the listener registry.
func (b ButtonStale) Type() string { return `ButtonStale` }
