package hooks

import (
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/tips"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// BroadcastTips sends the next gameplay tip (internal/tips) to every active
// player, deafened ones included (owner 2026-11-07), according to their
// device-aware tips setting (`set tips on|off|auto`, #782),
// every Balance.TipIntervalRounds rounds (75 is about 5 minutes at 4-second
// rounds; 0 turns tips off, #317).
func BroadcastTips(e events.Event) events.ListenerReturn {
	evt := e.(events.NewRound)

	interval := uint64(configs.GetBalanceConfig().TipIntervalRounds)
	if interval == 0 || evt.RoundNumber%interval != 0 {
		return events.Continue
	}

	tip := tips.Next()
	if tip == `` {
		return events.Continue
	}

	fullText := `<ansi fg="cyan-bold">[Tip]</ansi> ` + tip

	for _, u := range users.GetAllActiveUsers() {
		if u.TipsInScrollback() {
			u.SendText(messaging.CategoryTip, fullText)
		}

		// Also fire a Communication event for the web client's comms window,
		// aimed at this player alone so the opt-out above holds there too
		// (#496, #782): an untargeted broadcast reaches every online user.
		if u.TipsInComms() {
			events.AddToQueue(events.Communication{
				TargetUserId: u.UserId,
				CommType:     "broadcast",
				Name:         "Tip",
				Message:      messaging.SelectTouchVariant(tip, u.HasTouchDeck()),
			})
		}
	}

	return events.Continue
}
