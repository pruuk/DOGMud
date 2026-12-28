package usercommands

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/questengine"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// hintNoQuestText is the one line every "nothing to hint at" path sends (owner
// ruling 2026-10-21, #375): no current quest, so say how to find one. [!] is
// menu.MarkerQuest, the mark the room list prints beside a quest giver.
const hintNoQuestText = `You don't have any current quests. Look for someone with [!] next to their name. That mark means they have a quest for you. <touch>Tap Interact > Talk</touch><typed>Type <ansi fg="command">talk <name></ansi></typed> to speak with them.`

func Hint(rest string, user *users.UserRecord, room *rooms.Room, flags events.EventFlag) (bool, error) {

	allProgress := user.Character.GetQuestProgress()

	// Secret quests are hidden markers that `quests` never lists, so hint must
	// not name one by any route (no argument, a number, or a partial name).
	for questId := range allProgress {
		if characters.IsSecretQuest(questId) {
			delete(allProgress, questId)
		}
	}

	if len(allProgress) == 0 {
		user.SendText(messaging.CategoryTip, hintNoQuestText)
		return true, nil
	}

	rest = strings.TrimSpace(rest)

	// Resolve target quest ID from argument or last-progressed fallback.
	targetQuestId := 0

	if rest == "" {
		// Default: the focused quest (GetFocusQuestId, shared with the web
		// Quests panel and the minimap marker). HasActiveQuest is the one
		// test of "a quest to hint at", which the deck's Hint shortcut reads
		// too; with none, say how to find one (R23). Only `hint <name>`
		// reports a finished quest complete.
		if !user.Character.HasActiveQuest() {
			user.SendText(messaging.CategoryTip, hintNoQuestText)
			return true, nil
		}
		targetQuestId = user.Character.GetFocusQuestId()
	} else if numId, err := strconv.Atoi(rest); err == nil {
		// Numeric ID provided.
		if _, ok := allProgress[numId]; !ok {
			user.SendText(messaging.CategoryTip, `You don't have an active quest by that name.`)
			return true, nil
		}
		targetQuestId = numId
	} else {
		// Partial name match — case-insensitive.
		engine := questengine.GetEngine()
		searchLower := strings.ToLower(rest)
		for qid := range allProgress {
			qDef := engine.GetQuest(qid)
			if qDef == nil {
				continue
			}
			if strings.Contains(strings.ToLower(qDef.Name), searchLower) {
				targetQuestId = qid
				break
			}
		}
		if targetQuestId == 0 {
			user.SendText(messaging.CategoryTip, `You don't have an active quest by that name.`)
			return true, nil
		}
	}

	engine := questengine.GetEngine()
	qDef := engine.GetQuest(targetQuestId)
	if qDef == nil {
		user.SendText(messaging.CategoryTip, hintNoQuestText)
		return true, nil
	}

	currentStep := allProgress[targetQuestId]

	// Completed quests have step "end".
	if currentStep == "end" {
		user.SendText(messaging.CategoryTip, fmt.Sprintf(
			`<ansi fg="yellow">Quest Hint</ansi> <ansi fg="yellow-bold">(%s)</ansi>: <ansi fg="white-bold">This quest is complete!</ansi>`,
			qDef.Name,
		))
		return true, nil
	}

	// Find the hint for the current step (what the player should do now).
	hintText := ""
	if currentStep == "" {
		if len(qDef.Steps) > 0 {
			hintText = qDef.Steps[0].Hint
		}
	} else if step, ok := qDef.Step(currentStep); ok {
		hintText = step.Hint
	}

	if hintText == "" {
		hintText = "No hint available for this step."
	}

	user.SendText(messaging.CategoryTip, fmt.Sprintf(
		`<ansi fg="yellow">Quest Hint</ansi> <ansi fg="yellow-bold">(%s)</ansi>: <ansi fg="white-bold">%s</ansi>`,
		qDef.Name,
		hintText,
	))

	return true, nil
}
