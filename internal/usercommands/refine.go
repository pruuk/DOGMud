package usercommands

import (
	"fmt"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/refusal"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// Refine handles the `refine` command. Bare `refine` lists carried raw
// materials that can be refined; `refine [poor|fine] <material>` refines one
// unit at any crafting station (or anywhere with Walking Chrysalis).
func Refine(rest string, user *users.UserRecord, room *rooms.Room, flags events.EventFlag) (bool, error) {
	rest = strings.TrimSpace(rest)

	if rest == "" {
		return listRefinableMaterials(user), nil
	}

	if refuseWhileBusy(user, "refine") {
		return true, nil
	}

	actor := &actions.UserActor{User: user, Room: room}
	res := actions.Refine(actor, rest)

	switch {
	case res.CannotSee:
		user.SendText(messaging.CategoryRefusal, "You can't see well enough to refine materials here.")
	case res.WrongStation:
		user.SendText(messaging.CategoryRefusal, actions.StationRefusalText("refine"))
	case res.NotRefinable:
		user.SendText(messaging.CategoryRefusal, fmt.Sprintf("You cannot refine %s.", res.RawItemName))
	case res.NotFound:
		refusal.NotCarrying(user, rest)
	case res.Succeeded:
		user.SendText(messaging.CategoryCraft, fmt.Sprintf(
			`<ansi fg="green">You refine %s into %s<ansi fg="itemname">%s</ansi>.</ansi>`,
			res.RawItemName,
			items.ArticleFor(res.ItemId, res.ItemName),
			items.MidSentenceName(res.ItemName),
		))
		room.SendTextVisualHidingNames(
			messaging.CategoryCraftSeen,
			fmt.Sprintf(`<ansi fg="username">%s</ansi> refines some raw material into finished stock.`, user.Character.Name),
			[]string{user.Character.Name},
			user.UserId,
		)
	case res.RollHappened:
		user.SendText(messaging.CategoryCraft, fmt.Sprintf(
			`<ansi fg="red">Your attempt to refine %s fails, ruining the material.</ansi>`,
			res.RawItemName,
		))
		room.SendTextVisualHidingNames(
			messaging.CategoryCraftSeen,
			fmt.Sprintf(`<ansi fg="username">%s</ansi> tries to refine some raw material, but ruins the piece.`, user.Character.Name),
			[]string{user.Character.Name},
			user.UserId,
		)
	default:
		refusal.Failed(user, "refine", fmt.Errorf("%s", res.Reason), "userId", user.UserId)
	}

	return true, nil
}

// listRefinableMaterials prints a summary of carried refinable raw materials
// grouped by item and quality grade, or a hint when carrying none.
func listRefinableMaterials(user *users.UserRecord) bool {
	list := actions.ListRefinableMaterials(user.Character)
	if len(list) == 0 {
		user.SendText(messaging.CategoryCraft,
			"You are not carrying any raw materials that can be refined. Gather raw ore, hide, flax, or timber first.")
		return true
	}

	var sb strings.Builder
	sb.WriteString(`<ansi fg="yellow">Refinable materials you carry:</ansi>`)
	for _, entry := range list {
		target := entry.RefinedName
		if target == "" {
			target = "refined material"
		}
		fmt.Fprintf(&sb, "\n  <ansi fg=\"itemname\">%s</ansi> (x%d) -> <ansi fg=\"itemname\">%s</ansi>",
			entry.DisplayName, entry.Count, target)
	}
	sb.WriteString("\nType <ansi fg=\"command\">refine <material></ansi> at any crafting station to refine one unit.")
	user.SendText(messaging.CategoryCraft, sb.String())
	return true
}
