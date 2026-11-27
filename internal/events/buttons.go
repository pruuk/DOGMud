package events

// ButtonLineDone is queued once a line a touch button sent has been handled
// (world.processInput, events.CmdButton), whatever came of it: a press in a
// level that stays open is answered by that level rebuilt from what the
// command left (touch arc spec 3, P1). modules/gmcp listens.
type ButtonLineDone struct {
	UserId int
}

// Type names the event for the listener registry.
func (b ButtonLineDone) Type() string { return `ButtonLineDone` }
