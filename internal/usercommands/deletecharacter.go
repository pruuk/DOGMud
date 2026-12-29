package usercommands

import (
	"fmt"

	"github.com/GoMudEngine/GoMud/internal/bounties"
	"github.com/GoMudEngine/GoMud/internal/crimes"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/menu"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mudlog"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// DeleteCharacter permanently deletes the player's account. Two-stage
// confirmation: yes/no (default no) followed by case-sensitive
// type-the-name match.
func DeleteCharacter(rest string, user *users.UserRecord, room *rooms.Room, flags events.EventFlag) (bool, error) {
	cmdPrompt, _ := user.StartPrompt(`deletecharacter`, rest)
	if cmdPrompt == nil {
		return true, nil // refused in a fight; StartPrompt said why (plan 3c O1)
	}
	cmdPrompt.NonModal = true

	q1 := cmdPrompt.AskConfirm(
		`<ansi fg="red">This will permanently delete your account and free your name`+
			` for someone else to claim. This cannot be undone.</ansi> Continue?`,
		`Yes, delete my account`, `No, keep it`)
	if !q1.Done {
		user.SendText(messaging.CategoryScreen, menu.Render(*q1.Menu, user.WrapWidth()))
		return true, nil
	}
	if q1.Response != `yes` {
		user.SendText(messaging.CategorySystem, `Aborted.`)
		user.ClearPrompt()
		return true, nil
	}

	q2 := cmdPrompt.Ask(
		fmt.Sprintf(`To confirm, type your character's name exactly: <ansi fg="username">%s</ansi>`,
			user.Character.Name),
		[]string{})
	if !q2.Done {
		return true, nil
	}
	if q2.Response != user.Character.Name { // case-sensitive
		user.SendText(messaging.CategoryRefusal, `That doesn't match. Aborted.`)
		user.ClearPrompt()
		return true, nil
	}

	oldName := user.Character.Name
	user.EventLog.Add(`char`, `Account deleted by user.`)

	room.SendTextVisual(messaging.CategoryMobEmote,
		fmt.Sprintf(`<ansi fg="username">%s</ansi>'s form dissolves into shimmering dust.`, oldName),
		user.UserId)
	user.SendText(messaging.CategorySystem, fmt.Sprintf(
		`Your form dissolves into shimmering dust. Farewell, <ansi fg="username">%s</ansi>.`,
		oldName))

	// Withdraw open bounties and resolve open crimes on the deleted account
	// so they cannot linger on bounty boards or carry over if the userId is
	// ever reused (#1082).
	bounties.WithdrawForPlayer(user.UserId)
	crimes.ResolveForPlayer(user.UserId, `deleted`)

	if err := users.RemoveUserAndDisconnect(user.UserId); err != nil {
		mudlog.Error(`deletecharacter`, `error`, err, `userId`, user.UserId)
	}

	return true, nil
}
