package actions

import (
	"fmt"

	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/refusal"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// SleepOptions is reserved for future authoring knobs (bed-item
// bonus, custom emote prose, etc.). Empty for chunk 3.3.
type SleepOptions struct{}

// SleepResult is the structured outcome of a Sleep call.
type SleepResult struct {
	Success bool   // true if the condition was applied (or was already applied — idempotent)
	Reason  string // empty on success; populated on failure (e.g., "in combat")
}

// Sleep applies the Sleeping condition (id 15) to the actor's character. Used by
// the player sleep command, the mob sleep command, and the schedule executor
// (via mob.Command("sleep")).
//
// A standing actor sits down first (Sit, its line and room line), then falls
// asleep; a sitter or an actor on the floor sleeps where it is (owner
// 2026-12-14).
//
// Fails when the actor is in combat or has Aggro, or stands and is busy.
// User actors receive a player-visible refusal (refusal.WhileFighting,
// refusal.WhileBusy); mob actors fail silently, and the schedule executor
// retries on the next idle tick.
//
// Idempotent: if the actor is already sleeping, returns Success without
// re-applying the condition or re-emitting the room emote.
func Sleep(actor Actor, opts SleepOptions) SleepResult {
	c := actor.GetCharacter()
	if c == nil {
		return SleepResult{Success: false, Reason: "no character"}
	}

	// Idempotent: already sleeping — nothing to do.
	if c.HasConditionFlag(conditions.Sleeping) {
		return SleepResult{Success: true}
	}

	// Combat gate.
	if c.IsInCombat() {
		if actor.IsPlayer() {
			refusal.WhileFighting(actor, "sleep")
		}
		return SleepResult{Success: false, Reason: "in combat"}
	}

	// Sleeping from your feet sits you down first (owner 2026-12-14), through
	// Sit, so the seat and its lines are sit's own. A sitter or a body on the
	// floor sleeps where it is. Standing, Sit's only refusal left to reach is
	// busy (asleep returned above, fighting refused above, a grapple is not
	// standing), so it is checked here and refused in sleep's own word; any
	// other failed seat refuses the sleep too, Sit having said why.
	if c.Position != nil && c.IsStanding() {
		if c.IsActing() {
			refusal.WhileBusy(actor, "sleep")
			return SleepResult{Success: false, Reason: "busy"}
		}
		if !Sit(actor) {
			return SleepResult{Success: false, Reason: "could not sit"}
		}
	}

	// Apply condition 15 (Sleeping) synchronously, on the character. It cannot go
	// through the user's event path because the idempotence check above reads
	// the Sleeping flag back, so a queued apply would let a second sleep in the
	// same tick emit the room emote twice. (The schedule executor is not the
	// reason: it reads the flag on a later tick, by which time an event would
	// have drained.) Condition 15 is therefore flagged silent-start, and the applier
	// owes the holder the start line: that is what the SendText below is for.
	// The condition YAML has no room text, so the third-person visual is also ours.
	if err := c.AddCondition(15, false); err != nil {
		// A server fault: Failed logs the cause and tells the player plainly,
		// never the raw error (it leaks the condition id). A mob actor's
		// SendText does nothing, so the log is all a mob sleeper leaves.
		refusal.Failed(actor, "sleep", err, "userId", actor.GetUserId())
		return SleepResult{Success: false, Reason: err.Error()}
	}

	// This add bypasses hooks.ApplyConditions, so a player's open menu is
	// closed here (#375 phase 0).
	if actor.IsPlayer() {
		if u := users.GetByUserId(actor.GetUserId()); u != nil {
			u.CheckMenuInterrupts()
		}
	}

	// The start line the silent-start flag makes ours to send. Read through
	// AuthoredStartLine, not StartUserNotice(), which is empty by design for a
	// silent-start condition. A mob holder has no client, so only a player gets it.
	if actor.IsPlayer() {
		if spec := conditions.GetConditionSpec(15); spec != nil {
			// Tagged for {actee}, plain for {actee_plain}: the holder is the
			// actee, and AuthoredStartLine puts it there. Condition 15's line
			// carries no token today, so this is for the day one is authored.
			line := spec.AuthoredStartLine(
				c.GetCharacterName(true),
				c.GetCharacterName(false))
			if line != "" {
				actor.SendText(messaging.CategoryConditionApply, line)
			}
		}
	}

	// Emit third-person room visual to other occupants.
	room := actor.GetRoom()
	if room != nil {
		room.SendTextVisual(messaging.CategoryMobEmote,
			fmt.Sprintf(`<ansi fg="mobname">%s</ansi> lies down to sleep.`,
				actor.GetName()),
			actor.GetUserId(),
		)
	}

	return SleepResult{Success: true}
}
