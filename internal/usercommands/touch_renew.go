package usercommands

import (
	"strconv"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/GoMud/internal/util"
)

// The touch deck's renew-offer shortcut (plan 3g-3, spec §10.1, D6, D30):
// out of combat it sits in CellShortcut2 on sideways phones and in the first
// spare extra cell on wide decks (after GroupHint, §9.2); in combat it feeds
// the top contextual rank in touch_combat_context.go (D9, P27).
//
// Tap renews immediately via ro.Line (never taking a set ctx.Target). Long
// press creates a server-owned condition-ended trigger. On screen-reader
// connections (D30), long press is suppressed and tap opens a two-item level
// ("Renew now", "Renew whenever it drops") with condition-scoped keys.

const (
	// kindDroppedCondition is the closed-list shortcut kind for renew offers.
	kindDroppedCondition = `dropped-condition`
	// renewKeyPrefix prefixes condition-scoped renew shortcut Face.Key values.
	renewKeyPrefix = `renew:`
)

// init registers the out-of-combat renew-offer shortcut on CellShortcut2.
func init() {
	buttons.Register(renewShortcutProvider{})
}

// renewKey is the condition-scoped shortcut Face.Key for a renew offer.
func renewKey(condId int) string {
	return renewKeyPrefix + strconv.Itoa(condId)
}

// renewTriggerSpec builds the server-owned condition-ended trigger for ro.
func renewTriggerSpec(ro buttons.RenewOffer) *users.UserTrigger {
	return &users.UserTrigger{
		Source:    `condition-ended`,
		Key:       strconv.Itoa(ro.ConditionId),
		Name:      `Renew ` + ro.Name,
		ThenCmds:  ro.Line,
		QueueMode: `back`,
		Enabled:   true,
	}
}

// renewOfferFace builds the shared top-level Face for ro (used by both
// CellShortcut2 out of combat and touch_combat_context.go in combat).
func renewOfferFace(ctx *buttons.Context, ro buttons.RenewOffer) buttons.Face {
	f := buttons.Face{
		Key:   renewKey(ro.ConditionId),
		Label: ro.Name,
		Aria:  `Renew ` + ro.Name,
	}
	if ctx != nil && ctx.ScreenReader {
		f.Opens = true
	} else {
		f.Long = true
		f.LongTrigger = true
	}
	return f
}

// renewLevelFace builds the D30 two-item screen-reader level for ro. Shortcut
// staleness when the offer expires or changes while open is enforced centrally
// by buttons.levelCurrent via Descriptor.Key; item keys are condition-scoped so
// each offer keeps distinct cell positions.
func renewLevelFace(ro buttons.RenewOffer) buttons.LevelFace {
	idStr := strconv.Itoa(ro.ConditionId)
	return buttons.LevelFace{
		Items: []buttons.Item{
			{
				Key:   `renew-now:` + idStr,
				Label: `Renew now`,
				Aria:  `Renew ` + ro.Name + ` now`,
				Line:  ro.Line,
			},
			{
				Key:     `renew-trigger:` + idStr,
				Label:   `Renew whenever it drops`,
				Aria:    `Create trigger to renew ` + ro.Name + ` whenever it drops`,
				Trigger: renewTriggerSpec(ro),
			},
		},
	}
}

// renewOfferByKey resolves a "renew:<ConditionId>" key against the player's
// currently active renew offers.
func renewOfferByKey(ctx *buttons.Context, key string) (buttons.RenewOffer, bool) {
	if ctx == nil || ctx.User == nil || !strings.HasPrefix(key, renewKeyPrefix) {
		return buttons.RenewOffer{}, false
	}
	condId, err := strconv.Atoi(strings.TrimPrefix(key, renewKeyPrefix))
	if err != nil || condId <= 0 {
		return buttons.RenewOffer{}, false
	}
	for _, ro := range buttons.RenewOffers(ctx.User.UserId, util.GetRoundCount()) {
		if ro.ConditionId == condId {
			return ro, true
		}
	}
	return buttons.RenewOffer{}, false
}

// newestRenewOffer returns the newest active renew offer for ctx in StateFree.
func newestRenewOffer(ctx *buttons.Context) (buttons.RenewOffer, bool) {
	if ctx == nil || ctx.User == nil || ctx.State != buttons.StateFree {
		return buttons.RenewOffer{}, false
	}
	offers := buttons.RenewOffers(ctx.User.UserId, util.GetRoundCount())
	if len(offers) == 0 {
		return buttons.RenewOffer{}, false
	}
	return offers[0], true
}

// renewShortcutProvider fills CellShortcut2 out of combat (StateFree only).
type renewShortcutProvider struct{}

// Slot is CellShortcut2.
func (renewShortcutProvider) Slot() string { return buttons.CellShortcut2 }

// Kind is the dropped-condition shortcut kind.
func (renewShortcutProvider) Kind() string { return kindDroppedCondition }

// Face shows the newest active renew offer in StateFree.
func (renewShortcutProvider) Face(ctx *buttons.Context) (buttons.Face, bool) {
	ro, ok := newestRenewOffer(ctx)
	if !ok {
		return buttons.Face{}, false
	}
	return renewOfferFace(ctx, ro), true
}

// Line returns ro.Line verbatim on tap (never taking ctx.Target).
func (renewShortcutProvider) Line(ctx *buttons.Context, long bool) (string, bool) {
	if long {
		return ``, false
	}
	ro, ok := newestRenewOffer(ctx)
	if !ok {
		return ``, false
	}
	return ro.Line, true
}

// LongTrigger returns the server-owned condition-ended trigger for ro.
func (renewShortcutProvider) LongTrigger(ctx *buttons.Context) (*users.UserTrigger, bool) {
	ro, ok := newestRenewOffer(ctx)
	if !ok {
		return nil, false
	}
	return renewTriggerSpec(ro), true
}

// Level builds the D30 two-item level for the exact condition named by d.Key.
func (renewShortcutProvider) Level(ctx *buttons.Context, d buttons.Descriptor) (buttons.LevelFace, bool) {
	if ctx == nil || !ctx.ScreenReader || ctx.State != buttons.StateFree || len(d.Path) > 0 {
		return buttons.LevelFace{}, false
	}
	ro, ok := renewOfferByKey(ctx, d.Key)
	if !ok {
		return buttons.LevelFace{}, false
	}
	return renewLevelFace(ro), true
}
