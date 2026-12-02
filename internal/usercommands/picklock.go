package usercommands

import (
	"fmt"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/gamelock"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/menu"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/questengine"
	"github.com/GoMudEngine/GoMud/internal/refusal"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/skills"
	"github.com/GoMudEngine/GoMud/internal/statmods"
	"github.com/GoMudEngine/GoMud/internal/templates"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/GoMud/internal/util"
)

func Picklock(rest string, user *users.UserRecord, room *rooms.Room, flags events.EventFlag) (bool, error) {

	skillLevel := user.Character.GetSkillLevel(skills.Skullduggery)
	if skillLevel < 1 {
		return false, nil
	}

	if refuseWhileBusy(user, `pick a lock`) {
		return true, nil
	}

	lockpickItm, _ := findLockpicks(user.Character)

	if lockpickItm.ItemId < 1 {
		user.SendText(messaging.CategoryRefusal, `You need <ansi fg="item">lockpicks</ansi> to pick a lock.`)
		return true, nil
	}

	args := util.SplitButRespectQuotes(strings.ToLower(rest))

	if len(args) < 1 {
		refusal.Prompt(user, "pick", refusal.What, "picklock <exit or container>")
		return true, nil
	}

	if room.MatchesSealedCrate(args[0]) {
		user.SendText(messaging.CategoryRefusal, `The shipping crate has no lock. The caravan's binding seals it.`)
		return true, nil
	}

	lockId := ``
	lockStrength := 0
	lockTrap := []int{}
	var lock gamelock.Lock

	containerName := room.FindVisibleContainerByName(characterOf(user), args[0])
	exitName, _ := room.FindKnownExitByName(characterOf(user), args[0])

	if containerName != `` {

		container := room.Containers[containerName]

		if !container.HasLock() {
			user.SendText(messaging.CategoryRefusal, "There is no lock there.")
			return true, nil
		}

		if !container.Lock.IsLocked() {
			user.SendText(messaging.CategoryRefusal, "It's already unlocked.")
			return true, nil
		}

		args = args[1:]
		lockStrength = int(container.Lock.Difficulty)
		lockTrap = container.Lock.TrapConditionIds
		lock = container.Lock
		lockId = fmt.Sprintf(`%d-%s`, room.RoomId, containerName)

	} else if exitName != `` {

		// get the first entry int he slice and shorten the slice
		args = args[1:]

		exitInfo, _ := room.GetExitInfo(exitName)

		if !exitInfo.HasLock() {
			user.SendText(messaging.CategoryRefusal, "There is no lock there.")
			return true, nil
		}

		if !exitInfo.Lock.IsLocked() {
			user.SendText(messaging.CategoryRefusal, "It's already unlocked.")
			return true, nil
		}

		lockStrength = int(exitInfo.Lock.Difficulty)
		lockTrap = exitInfo.Lock.TrapConditionIds
		lock = exitInfo.Lock
		lockId = fmt.Sprintf(`%d-%s`, room.RoomId, exitName)

	} else {

		user.SendText(messaging.CategoryRefusal, "There is no such exit or container.")
		return true, nil
	}

	//
	// Most of what follows shouldn't reference an exit or a chest, but rather lock details.
	//
	keyring_sequence := user.Character.GetKey(lockId)

	sequence := lock.Sequence(lockId)

	// Calculate any presolve from conditions, gear, pet perks, etc.
	if len(keyring_sequence) == 0 {
		if presolve := user.Character.StatMod(string(statmods.Picklock)); presolve > 0 {
			// All locks bottom out at 3 pins
			if presolve > lockStrength-3 {
				presolve = max(lockStrength-3, 0)
			}

			if len(keyring_sequence) < presolve {
				keyring_sequence = strings.Repeat(`*`, presolve)
			}
		}
	}

	if sequenceMatches(keyring_sequence, sequence) {
		user.SendBlankLine(messaging.CategorySystem)
		user.SendText(messaging.CategorySystem, "Your keyring already has this lock on it.")

		user.ClearPrompt()

		user.SendBlankLine(messaging.CategorySystem)
		user.SendText(messaging.CategorySystem, `<ansi fg="yellow-bold">***</ansi> <ansi fg="green-bold">You Successfully picked the lock!</ansi> <ansi fg="yellow-bold">***</ansi>`)
		user.SendText(messaging.CategorySystem, `<ansi fg="yellow-bold">***</ansi> <ansi fg="green-bold">You can automatically pick this lock any time as long as you carry <ansi fg="item">lockpicks</ansi>!</ansi> <ansi fg="yellow-bold">***</ansi>`)
		user.SendBlankLine(messaging.CategorySystem)

		// U10b-1 Task 18: WIN-ONLY, deliberately. Picking a lock is a pin
		// minigame rather than a contest -- there is no opposing score and no
		// losing roll to pay a fraction on; a failed pin simply is not this
		// branch. Also converted off the direct CheckSkillProgression call,
		// which bypassed every entry point and so never tracked the use,
		// granted mutation drift, or emitted SkillUsed.
		user.Character.AwardResolved(user.UserId, true,
			user.Character.CandidateFor(string(skills.Skullduggery)))

		room.PlaySound(`change`, `other`)

		if containerName != `` {

			room.SendTextVisual(messaging.CategoryMobEmote, fmt.Sprintf(`<ansi fg="username">%s</ansi> picks the <ansi fg="container">%s</ansi> lock`, user.Character.Name, containerName), user.UserId)

			container := room.Containers[containerName]
			container.Lock.SetUnlocked()
			room.Containers[containerName] = container
		} else {

			room.SendTextVisual(messaging.CategoryMobEmote, fmt.Sprintf(`<ansi fg="username">%s</ansi> picks the <ansi fg="exit">%s</ansi> lock`, user.Character.Name, exitName), user.UserId)
			// #781 ruling 15: onlookers who saw it learn a secret exit,
			// never the sequence, which stays on the picker's keyring.
			actions.LearnSecretExitWatchingNow(room, exitName, user.Character)

			room.SetExitLock(exitName, false)

		}
		notifyLockQuest(user, room, "picklock", containerName, exitName)
		return true, nil
	}

	// Get if already exists, otherwise create new
	cmdPrompt, isNew := user.StartPrompt(`picklock`, rest)
	if cmdPrompt == nil {
		return true, nil // refused in a fight; StartPrompt said why (plan 3c O1)
	}
	cmdPrompt.NonModal = true

	if isNew {
		user.SendText(messaging.CategoryScreen, GetLockRender(sequence, keyring_sequence, user.UserId))
	}

	entered := ``
	if len(keyring_sequence) > 0 {
		entered = keyring_sequence
	}

	question := cmdPrompt.AskMenu(picklockMenu())
	if !question.Done {
		user.SendText(messaging.CategoryScreen, menu.Render(*question.Menu, user.WrapWidth()))
		return true, nil
	}

	if question.Response == `quit` {
		user.ClearPrompt()
		user.SendText(messaging.CategorySystem, `Type '<ansi fg="command">help picklock</ansi>' for more information on picking locks.`)
		return true, nil
	}

	direction := question.Response

	question.RejectResponse() // Always reset this question, since we want to keep reusing it.

	r := strings.ToUpper(direction)
	r = string(r[0])

	if r != "U" && r != "D" {
		return true, nil
	}

	entered += r

	for i := 0; i < len(entered); i++ {
		if entered[i] == '*' {
			continue
		}
		if entered[i] != sequence[i] {
			// Mismatch! BREAKS!
			entered = ``
			user.Character.UseItem(lockpickItm)

			user.SendBlankLine(messaging.CategorySystem)
			user.SendText(messaging.CategorySystem, fmt.Sprintf(`<ansi fg="yellow-bold">***</ansi> <ansi fg="red-bold">Oops! Your <ansi fg="item">%s</ansi> break off in the lock, resetting the lock. You'll have to start all over.</ansi> <ansi fg="yellow-bold">***</ansi>`, lockpickItm.GetSpec().NameSimple))
			user.SendBlankLine(messaging.CategorySystem)

			room.SendTextVisual(messaging.CategoryMobEmote, fmt.Sprintf(`<ansi fg="alert-2"><ansi fg="username">%s</ansi> broke their lockpicks trying to pick a lock!</ansi>`, user.Character.Name), user.UserId)

			if len(lockTrap) > 0 {

				user.SendText(messaging.CategorySystem, `<ansi fg="yellow-bold">***</ansi> <ansi fg="alert-5">A trap was triggered!</ansi> <ansi fg="yellow-bold">***</ansi>`)
				user.SendBlankLine(messaging.CategorySystem)
				room.SendTextVisual(messaging.CategoryMobEmote, fmt.Sprintf(`<ansi fg="alert-3"><ansi fg="username">%s</ansi> triggered a trap!</ansi>`, user.Character.Name), user.UserId)

				for _, conditionId := range lockTrap {
					user.AddCondition(conditionId, `trap`)
				}
			}
		}
	}

	user.Character.SetKey(lockId, entered)

	if len(entered) > 0 {
		user.SendBlankLine(messaging.CategorySystem)
		user.SendText(messaging.CategorySystem, `<ansi fg="green-bold">A satisfying *click* tells you that you're making progress...</ansi>`)
	} else {
		user.ClearPrompt()
		return true, nil
	}

	user.SendText(messaging.CategoryScreen, GetLockRender(sequence, entered, user.UserId))

	if sequenceMatches(entered, sequence) {

		if entered != sequence {
			entered = sequence
			user.Character.SetKey(lockId, entered)
		}

		user.SendBlankLine(messaging.CategorySystem)
		user.SendText(messaging.CategorySystem, `<ansi fg="yellow-bold">***</ansi> <ansi fg="green-bold">You Successfully picked the lock!</ansi> <ansi fg="yellow-bold">***</ansi>`)
		user.SendText(messaging.CategorySystem, `<ansi fg="yellow-bold">***</ansi> <ansi fg="green-bold">You can automatically pick this lock any time as long as you carry <ansi fg="item">lockpicks</ansi>!</ansi> <ansi fg="yellow-bold">***</ansi>`)
		user.SendBlankLine(messaging.CategorySystem)

		// U10b-1 Task 18: WIN-ONLY, deliberately. Picking a lock is a pin
		// minigame rather than a contest -- there is no opposing score and no
		// losing roll to pay a fraction on; a failed pin simply is not this
		// branch. Also converted off the direct CheckSkillProgression call,
		// which bypassed every entry point and so never tracked the use,
		// granted mutation drift, or emitted SkillUsed.
		user.Character.AwardResolved(user.UserId, true,
			user.Character.CandidateFor(string(skills.Skullduggery)))

		room.PlaySound(`change`, `other`)

		if containerName != `` {

			room.SendTextVisual(messaging.CategoryMobEmote, fmt.Sprintf(`<ansi fg="username">%s</ansi> picks the <ansi fg="container">%s</ansi> lock`, user.Character.Name, containerName), user.UserId)

			container := room.Containers[containerName]
			container.Lock.SetUnlocked()
			room.Containers[containerName] = container
		} else {
			room.SendTextVisual(messaging.CategoryMobEmote, fmt.Sprintf(`<ansi fg="username">%s</ansi> picks the <ansi fg="exit">%s</ansi> lock`, user.Character.Name, exitName), user.UserId)
			actions.LearnSecretExitWatchingNow(room, exitName, user.Character)
			room.SetExitLock(exitName, false)
		}
		notifyLockQuest(user, room, "picklock", containerName, exitName)

		user.ClearPrompt()

		return true, nil

	} else {
		if containerName != `` {
			room.SendTextVisual(messaging.CategoryMobEmote, fmt.Sprintf(`<ansi fg="username">%s</ansi> tries to pick the <ansi fg="container">%s</ansi> lock`, user.Character.Name, containerName), user.UserId)
		} else {
			room.SendTextVisual(messaging.CategoryMobEmote, fmt.Sprintf(`<ansi fg="username">%s</ansi> tries to pick the <ansi fg="exit">%s</ansi> lock`, user.Character.Name, exitName), user.UserId)
			actions.LearnSecretExitWatchingNow(room, exitName, user.Character)
		}
	}

	// The question was reset above, so show the choices again.
	user.SendText(messaging.CategoryScreen, menu.Render(*question.Menu, user.WrapWidth()))
	return true, nil
}

// picklockMenu is the lockpick's choices. The Ids are the words the old
// prompt took, so "up" and "down" still work, and u and d are short forms.
func picklockMenu() menu.Menu {
	return menu.Menu{
		Heading: `Move your lockpick?`,
		Entries: []menu.Entry{
			{Id: `UP`, Label: `Up`, Aliases: []string{`u`}},
			{Id: `DOWN`, Label: `Down`, Aliases: []string{`d`}},
			{Id: `quit`, Label: `Stop picking`},
		},
	}
}

// lockStepsPerRow is how many lock steps fit a row at width: the template
// indents 2 and each step is 8 columns ("║ cell ") plus the closing "║".
func lockStepsPerRow(width int) int {
	return max(1, (width-3)/8)
}

func GetLockRender(sequence string, entered string, viewingUserId int) string {
	width, screenReader := templates.FullWidth, false
	if u := users.GetByUserId(viewingUserId); u != nil {
		width, screenReader = u.WrapWidth(), u.ScreenReader
	}
	return lockRenderAt(sequence, entered, width, screenReader)
}

// lockRenderAt draws the lock for a reader width columns wide: one table of
// as many steps as fit, then the next, so no lock is wider than the screen.
func lockRenderAt(sequence string, entered string, width int, screenReader bool) string {

	rows := [][]string{}

	if len(entered) > len(sequence) {
		entered = entered[:len(sequence)]
	}

	formatting := make([]string, len(sequence))

	row := []string{}
	for i := 0; i < len(sequence); i++ {
		if len(entered) > i && entered[i] == sequence[i] && entered[i] == 'U' {
			row = append(row, `  U  `)
			formatting[i] = `<ansi fg="green-bold">%s</ansi>`
		} else {
			row = append(row, `     `)
		}
	}
	rows = append(rows, row)

	row = []string{}
	for i := 0; i < len(sequence); i++ {
		if i < len(entered) && entered[i] == '*' {
			row = append(row, `FREE!`)
			formatting[i] = `<ansi fg="green-bold">%s</ansi>`
		} else if i >= len(entered) || entered[i] != sequence[i] {

			row = append(row, `  ?  `)

			formatting[i] = `<ansi fg="red-bold">%s</ansi>`
		} else {
			if entered[i] == 'U' {
				row = append(row, `  ↑  `)
			} else if entered[i] == 'D' {
				row = append(row, `  ↓  `)
			} else {
				row = append(row, `     `)
			}
		}
	}
	rows = append(rows, row)

	row = []string{}
	for i := 0; i < len(sequence); i++ {
		if len(entered) > i && entered[i] == sequence[i] && entered[i] == 'D' {
			row = append(row, `  D  `)
			formatting[i] = `<ansi fg="green-bold">%s</ansi>`
		} else {
			row = append(row, `     `)
		}
	}
	rows = append(rows, row)

	per := lockStepsPerRow(width)
	var out strings.Builder
	// An empty sequence still draws today's titled, empty table, once.
	for start := 0; start == 0 || start < len(sequence); start += per {
		end := min(start+per, len(sequence))
		// The template prints ".: " before the title, so a title has
		// width-3 columns. "Lock steps 28 to 32:" is the longest, 20.
		title := `The Lock Sequence Looks like:`
		switch {
		case len(sequence) == 0:
			// The empty table keeps today's title where it fits.
			if 3+len(title) > width {
				title = `The lock sequence:`
			}
		case end == start+1 && (len(sequence) > per || 3+len(title) > width):
			title = fmt.Sprintf(`Lock step %d:`, end)
		case len(sequence) > per || 3+len(title) > width:
			title = fmt.Sprintf(`Lock steps %d to %d:`, start+1, end)
		}
		part := make([][]string, len(rows))
		for i := range rows {
			part[i] = rows[i][start:end]
		}
		tbl := templates.GetTable(title, rows[0][start:end], part, formatting[start:end])
		txt, _ := templates.ProcessForWidth("tables/lockpicking", tbl, screenReader, width)
		out.WriteString(txt)
	}
	return out.String()
}

func sequenceMatches(input string, correctSequence string) bool {

	if len(input) != len(correctSequence) {
		return false
	}

	for i := 0; i < len(input); i++ {
		if input[i] != '*' && input[i] != correctSequence[i] {
			return false
		}
	}

	return true
}

// notifyLockQuest raises the `command` quest event for a lock just opened by
// command (picklock, unlock): a container lock is aimed at the container by
// name (`target: container`, `noun:` on a trigger); an exit lock is aimed at
// nothing, with the exit's name as its noun (#375 phase 7, quests 99 and 14).
func notifyLockQuest(user *users.UserRecord, room *rooms.Room, command string, containerName string, exitName string) {
	target := questengine.TargetContainer(containerName)
	if containerName == `` {
		target = questengine.NoTarget().WithNoun(exitName)
	}
	questengine.NotifyCommand(user, room.RoomId, command, target)
}

// findLockpicks is picklock's lockpick test (and the touch deck's Pick
// lock gate): the first backpack item of type lockpicks.
func findLockpicks(c *characters.Character) (items.Item, bool) {
	for _, itm := range c.GetAllBackpackItems() {
		if itm.GetSpec().Type == items.Lockpicks {
			return itm, true
		}
	}
	return items.Item{}, false
}
