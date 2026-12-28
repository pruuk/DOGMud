package usercommands

import (
	"fmt"
	"strings"
	"time"

	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/menu"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/templates"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// RenameSelf lets a player change their character name once per
// CharacterRenameCooldownHours. Runs a yes/no default-no confirmation
// before applying the change.
func RenameSelf(rest string, user *users.UserRecord, room *rooms.Room, flags events.EventFlag) (bool, error) {
	newName := strings.TrimSpace(rest)
	if newName == `` {
		infoOutput, _ := templates.ProcessHelp("help/rename", nil, user.WrapWidth(), user.HasTouchDeck())
		user.SendText(messaging.CategorySystem, infoOutput)
		return true, nil
	}

	if strings.EqualFold(newName, user.Character.Name) {
		user.SendText(messaging.CategoryRefusal, `That's already your name.`)
		return true, nil
	}

	cooldownHours := int(configs.GetBalanceConfig().CharacterRenameCooldownHours)
	if cooldownHours > 0 && !user.LastRenameAt.IsZero() {
		elapsed := time.Since(user.LastRenameAt)
		cooldown := time.Duration(cooldownHours) * time.Hour
		if elapsed < cooldown {
			nextAt := user.LastRenameAt.Add(cooldown)
			user.SendText(messaging.CategoryRefusal, fmt.Sprintf(
				`You renamed yourself recently. You can rename again on %s.`,
				nextAt.Format(`2006-01-02 at 15:04`)))
			return true, nil
		}
	}

	if err := users.ValidateActorName(newName, users.ValidateActorOpts{ExcludeUserId: user.UserId}); err != nil {
		user.SendText(messaging.CategoryRefusal, err.Error())
		return true, nil
	}

	cmdPrompt, _ := user.StartPrompt(`rename`, rest)
	if cmdPrompt == nil {
		return true, nil // refused in a fight; StartPrompt said why (plan 3c O1)
	}
	cmdPrompt.NonModal = true

	days := cooldownHours / 24
	var confirmText string
	if cooldownHours == 0 {
		confirmText = fmt.Sprintf(
			`Rename yourself from <ansi fg="username">%s</ansi> to <ansi fg="username">%s</ansi>?`,
			user.Character.Name, newName)
	} else {
		confirmText = fmt.Sprintf(
			`Rename yourself from <ansi fg="username">%s</ansi> to <ansi fg="username">%s</ansi>?`+
				` You won't be able to rename again for %d days.`,
			user.Character.Name, newName, days)
	}

	// A rename frees the old name for anyone to claim, so the labels name it.
	q := cmdPrompt.AskConfirm(confirmText, `Yes, rename me`, `No, keep my name`)
	if !q.Done {
		user.SendText(messaging.CategoryScreen, menu.Render(*q.Menu, user.WrapWidth()))
		return true, nil
	}
	if q.Response != `yes` {
		user.SendText(messaging.CategorySystem, `Aborted.`)
		user.ClearPrompt()
		return true, nil
	}

	oldName := user.Character.Name
	if err := users.RenameUser(user, newName); err != nil {
		// RenameUser's only error is the race for the name: the player lost
		// it, which is a refusal rather than a server fault.
		user.SendText(messaging.CategoryRefusal, `Someone else just took that name.`)
		user.ClearPrompt()
		return true, err
	}

	user.LastRenameAt = time.Now()
	users.SaveUser(user)

	user.EventLog.Add(`char`, fmt.Sprintf(
		`Renamed from <ansi fg="username">%s</ansi> to <ansi fg="username">%s</ansi>`,
		oldName, newName))

	user.SendText(messaging.CategorySystem, `The world ripples briefly. You are now known as <ansi fg="username">`+newName+`</ansi>.`)
	room.SendTextVisual(messaging.CategoryMobEmote,
		fmt.Sprintf(`<ansi fg="username">%s</ansi> shimmers and is now known as <ansi fg="username">%s</ansi>.`,
			oldName, newName),
		user.UserId)

	user.ClearPrompt()
	return true, nil
}
