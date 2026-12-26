package events

// ScreenSizeChanged notifies MainWorker that a telnet connection's screen
// dimensions changed (via NAWS or an ANSI cursor report), so MainWorker can
// deliver a one-time small-screen defaults notice if a user is logged in (#777).
type ScreenSizeChanged struct {
	ConnectionId uint64
}

// Type names the event for the listener registry.
func (s ScreenSizeChanged) Type() string { return `ScreenSizeChanged` }
