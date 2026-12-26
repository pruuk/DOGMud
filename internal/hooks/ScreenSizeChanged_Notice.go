package hooks

import (
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/mudlog"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// ScreenSizeChangedNotice runs on MainWorker when a telnet connection updates
// its screen width (NAWS or ANSI cursor report) and sends the one-time
// small-screen defaults notice if a logged-in user is on that connection (#777).
func ScreenSizeChangedNotice(e events.Event) events.ListenerReturn {
	evt, ok := e.(events.ScreenSizeChanged)
	if !ok {
		mudlog.Error("Event", "Expected Type", "ScreenSizeChanged", "Actual Type", e.Type())
		return events.Cancel
	}
	if u := users.GetByConnectionId(evt.ConnectionId); u != nil {
		u.MaybeSendSmallScreenNotice()
	}
	return events.Continue
}
