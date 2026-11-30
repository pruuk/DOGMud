package usercommands

import (
	"fmt"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/gamelock"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/refusal"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/GoMud/internal/util"
)

func Unlock(rest string, user *users.UserRecord, room *rooms.Room, flags events.EventFlag) (bool, error) {

	args := util.SplitButRespectQuotes(strings.ToLower(rest))

	if len(args) < 1 {
		refusal.Prompt(user, "unlock", refusal.What, "unlock <exit or container>")
		return true, nil
	}

	containerName := room.FindVisibleContainerByName(characterOf(user), args[0])
	exitName, _ := room.FindKnownExitByName(characterOf(user), args[0])

	if containerName != `` {

		container := room.Containers[containerName]

		if !container.Lock.IsLocked() {
			user.SendText(messaging.CategoryRefusal, "That's not locked.")
			notifyLockQuest(user, room, "unlock", containerName, ``)
			return true, nil
		}

		lockId := fmt.Sprintf(`%d-%s`, room.RoomId, containerName)
		hasKey, backpackKeyItm, hasBackpackKey := keyFor(user.Character, lockId, container.Lock)

		if hasKey {
			container.Lock.SetUnlocked()
			room.Containers[containerName] = container

			room.PlaySound(`change`, `other`)

			user.SendText(messaging.CategorySystem, fmt.Sprintf(`You use a key to unlock the <ansi fg="container">%s</ansi>.`, containerName))
			room.SendTextVisual(messaging.CategoryMobEmote, fmt.Sprintf(`<ansi fg="username">%s</ansi> uses a key to unlock the <ansi fg="container">%s</ansi>.`, user.Character.Name, containerName), user.UserId)
			notifyLockQuest(user, room, "unlock", containerName, ``)
		} else if hasBackpackKey {

			itmSpec := backpackKeyItm.GetSpec()

			container.Lock.SetUnlocked()
			room.Containers[containerName] = container

			// Key entries look like:
			// "key-<roomid>-<exitname>": "<itemid>"
			user.Character.SetKey(`key-`+lockId, fmt.Sprintf(`%d`, backpackKeyItm.ItemId))
			user.Character.RemoveItem(backpackKeyItm)

			events.AddToQueue(events.ItemOwnership{
				UserId: user.UserId,
				Item:   backpackKeyItm,
				Gained: false,
			})

			room.PlaySound(`change`, `other`)

			user.SendText(messaging.CategorySystem, fmt.Sprintf(`You use your <ansi fg="item">%s</ansi> to unlock the <ansi fg="container">%s</ansi>, and add it to your key ring for the future.`, itmSpec.Name, containerName))
			room.SendTextVisual(messaging.CategoryMobEmote,
				fmt.Sprintf(`<ansi fg="username">%s</ansi> uses a key to unlock the <ansi fg="container">%s</ansi>.`, user.Character.Name, containerName),
				user.UserId)
			notifyLockQuest(user, room, "unlock", containerName, ``)
		} else {
			user.SendText(messaging.CategoryRefusal, `You do not have the key for that. Maybe you could <ansi fg="command">picklock</ansi> the lock.`)
		}

		return true, nil

	} else if exitName != `` {

		exitInfo, _ := room.GetExitInfo(exitName)

		if !exitInfo.Lock.IsLocked() {
			user.SendText(messaging.CategoryRefusal, "That's not locked.")
			return true, nil
		}

		lockId := fmt.Sprintf(`%d-%s`, room.RoomId, exitName)
		hasKey, backpackKeyItm, hasBackpackKey := keyFor(user.Character, lockId, exitInfo.Lock)

		if hasKey {
			exitInfo.Lock.SetUnlocked()
			room.SetExitLock(exitName, false)

			room.PlaySound(`change`, `other`)

			user.SendText(messaging.CategorySystem, fmt.Sprintf(`You use a key to unlock the <ansi fg="exit">%s</ansi> lock.`, exitName))
			room.SendTextVisual(messaging.CategoryMobEmote, fmt.Sprintf(`<ansi fg="username">%s</ansi> uses a key to unlock the <ansi fg="exit">%s</ansi> lock`, user.Character.Name, exitName), user.UserId)
			// #781 ruling 15: onlookers who saw it learn a secret exit.
			actions.LearnSecretExitWatchingNow(room, exitName, user.Character)
			notifyLockQuest(user, room, "unlock", ``, exitName)
		} else if hasBackpackKey {

			itmSpec := backpackKeyItm.GetSpec()

			exitInfo.Lock.SetUnlocked()
			room.SetExitLock(exitName, false)

			// Key entries look like:
			// "key-<roomid>-<exitname>": "<itemid>"
			user.Character.SetKey(`key-`+lockId, fmt.Sprintf(`%d`, backpackKeyItm.ItemId))
			user.Character.RemoveItem(backpackKeyItm)

			events.AddToQueue(events.ItemOwnership{
				UserId: user.UserId,
				Item:   backpackKeyItm,
				Gained: false,
			})

			room.PlaySound(`change`, `other`)

			user.SendText(messaging.CategorySystem, fmt.Sprintf(`You use your <ansi fg="item">%s</ansi> to unlock the <ansi fg="exit">%s</ansi> exit, and add it to your key ring for the future.`, itmSpec.Name, exitName))
			room.SendTextVisual(messaging.CategoryMobEmote,
				fmt.Sprintf(`<ansi fg="username">%s</ansi> uses a key to unlock the <ansi fg="exit">%s</ansi> lock`, user.Character.Name, exitName),
				user.UserId)
			actions.LearnSecretExitWatchingNow(room, exitName, user.Character)
			notifyLockQuest(user, room, "unlock", ``, exitName)
		} else {
			user.SendText(messaging.CategoryRefusal, `You do not have the key for that. Maybe you could <ansi fg="command">picklock</ansi> the lock.`)
		}

		return true, nil

	}

	refusal.NotHereThing(user)
	return true, nil

}

// keyFor is the one key test unlock and lock make (and the touch deck's
// Open reads): onRing when the key ring holds lockId's key; otherwise the
// first key for it in the backpack, inBackpack true.
func keyFor(c *characters.Character, lockId string, lock gamelock.Lock) (onRing bool, backpackKey items.Item, inBackpack bool) {
	if onRing, _ = c.HasKey(lockId, lock); onRing {
		return true, items.Item{}, false
	}
	backpackKey, inBackpack = c.FindKeyInBackpack(lockId)
	return false, backpackKey, inBackpack
}
