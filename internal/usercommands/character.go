package usercommands

import (
	"errors"
	"fmt"
	"sort"

	"github.com/GoMudEngine/GoMud/internal/casing"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/lightnotice"
	"github.com/GoMudEngine/GoMud/internal/menu"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/mudlog"
	"github.com/GoMudEngine/GoMud/internal/prompt"
	"github.com/GoMudEngine/GoMud/internal/refusal"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/skills"
	"github.com/GoMudEngine/GoMud/internal/species"
	"github.com/GoMudEngine/GoMud/internal/templates"
	"github.com/GoMudEngine/GoMud/internal/term"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/GoMud/internal/util"
)

func Character(rest string, user *users.UserRecord, room *rooms.Room, flags events.EventFlag) (bool, error) {

	if !room.IsCharacterRoom {
		return false, fmt.Errorf(`not in a IsCharacterRoom`)
	}

	altNames := []string{}
	nameToAlt := map[string]characters.Character{}

	for _, char := range characters.LoadAlts(user.UserId) {
		altNames = append(altNames, char.Name)
		nameToAlt[char.Name] = char
	}

	c := configs.GetGamePlayConfig()

	if c.MaxAltCharacters == 0 {
		user.SendText(messaging.CategoryRefusal, `<ansi fg="203">Alt characters are disabled on this server.</ansi>`)
		return true, errors.New(`alt characters disabled`)
	}

	if user.Character.GetTotalSkillRanks() < 20 && len(nameToAlt) < 1 {
		user.SendText(messaging.CategoryRefusal, `<ansi fg="203">You need more skill training before you can have alt characters.</ansi>`)
		return true, errors.New(`20 skill ranks minimum`)
	}

	// Form a set of all mobs currently charmed (and possibly hired)
	hiredOutChars := map[string]characters.Character{}
	for _, mobInstanceId := range user.Character.GetCharmIds() {
		mob := mobs.GetInstance(mobInstanceId)
		if mob == nil {
			continue
		}
		hiredOutChars[mob.Character.Name] = mob.Character
	}

	cmdPrompt, isNew := user.StartPrompt(`character`, rest)
	if cmdPrompt == nil {
		return true, nil // refused in a fight; StartPrompt said why (plan 3c O1)
	}
	cmdPrompt.NonModal = true

	if isNew {
		if len(nameToAlt) > 0 {
			altTblTxt := getAltTable(nameToAlt, hiredOutChars, user.UserId)
			user.SendBlankLine(messaging.CategorySystem)
			user.SendText(messaging.CategoryScreen, altTblTxt)
		}
	}

	question := cmdPrompt.AskMenu(characterMenu(altNames))
	if !question.Done {
		user.SendText(messaging.CategoryScreen, menu.Render(*question.Menu, user.WrapWidth()))
		return true, nil
	}

	if question.Response == `quit` {
		user.ClearPrompt()
		return true, nil
	}

	switch question.Response {
	case `new`:
		return cmdCharacterNew(user, room, cmdPrompt, nameToAlt, altNames, c)
	case `delete`:
		return cmdCharacterDelete(user, cmdPrompt, altNames, nameToAlt, hiredOutChars)
	case `change`:
		return cmdCharacterChange(user, room, cmdPrompt, altNames, nameToAlt, hiredOutChars, flags)
	case `view`:
		return cmdCharacterView(user, room, cmdPrompt, altNames, nameToAlt, hiredOutChars, flags)
	case `hire`:
		return cmdCharacterHire(user, room, cmdPrompt, altNames, nameToAlt, hiredOutChars)
	}

	return true, nil
}

// characterMenu is the character room's menu. Each Id is the word the old
// prompt took, so typing "new" or "delete" still picks it; Enter closes it.
func characterMenu(altNames []string) menu.Menu {
	m := menu.Menu{Heading: `What would you like to do?`, Default: `quit`}
	m.Entries = append(m.Entries, menu.Entry{Id: `new`, Label: `Make a new character`})
	if len(altNames) > 0 {
		m.Entries = append(m.Entries,
			menu.Entry{Id: `view`, Label: `Look at a character`},
			menu.Entry{Id: `change`, Label: `Change to a character`},
			menu.Entry{Id: `delete`, Label: `Delete a character`},
			menu.Entry{Id: `hire`, Label: `Hire a character to follow you`},
		)
	}
	m.Entries = append(m.Entries, menu.Entry{Id: `quit`, Label: `Close this menu`})
	return m
}

// selectAltByName prompts for an alt name and returns the match and raw response.
// done=false means the question hasn't been answered yet.
func selectAltByName(cmdPrompt *prompt.Prompt, altNames []string, questionText string) (match string, rawResponse string, done bool) {
	question := cmdPrompt.Ask(questionText, []string{})
	if !question.Done {
		return ``, ``, false
	}

	m, closeMatch := util.FindMatchIn(question.Response, altNames...)
	if m == `` {
		m = closeMatch
	}

	return m, question.Response, true
}

// checkHiredOut checks if a character is currently hired out as a mob. Returns true if hired out (and sends message).
func checkHiredOut(user *users.UserRecord, char characters.Character, hiredOutChars map[string]characters.Character) bool {
	if friend, ok := hiredOutChars[char.Name]; ok && friend.Description == char.Description {
		user.SendText(messaging.CategoryRefusal, fmt.Sprintf(`<ansi fg="mobname">%s</ansi> is currently hired out.`, char.Name))
		user.ClearPrompt()
		return true
	}
	return false
}

func cmdCharacterNew(user *users.UserRecord, room *rooms.Room, cmdPrompt *prompt.Prompt, nameToAlt map[string]characters.Character, altNames []string, c configs.GamePlay) (bool, error) {

	if len(altNames) >= int(c.MaxAltCharacters) {
		user.SendText(messaging.CategoryRefusal, `<ansi fg="203">You already have too many alts.</ansi>`)
		user.SendText(messaging.CategoryRefusal, `<ansi fg="203">You'll need to delete one to create a new one.</ansi>`)

		// Reject the menu response so they can pick again. AskMenu with the
		// same heading returns the existing question.
		q := cmdPrompt.AskMenu(characterMenu(altNames))
		q.RejectResponse()
		user.SendText(messaging.CategoryScreen, menu.Render(*q.Menu, user.WrapWidth()))
		return true, nil
	}

	question := cmdPrompt.AskConfirm(`Are you SURE? (Your current character will be saved here to change back to later)`, `Yes`, `No`)
	if !question.Done {
		user.SendText(messaging.CategoryScreen, menu.Render(*question.Menu, user.WrapWidth()))
		return true, nil
	}

	if question.Response != `yes` {
		user.ClearPrompt()
		return true, nil
	}

	newAlts := []characters.Character{}
	for _, char := range nameToAlt {
		newAlts = append(newAlts, char)
	}
	newAlts = append(newAlts, *user.Character)
	characters.SaveAlts(user.UserId, newAlts)

	// Send them back to start with a fresh/empty character
	user.Character = characters.New()
	// characters.New() validates with userId 0, so without this the new
	// Character's ActorRef() is zero for the WHOLE session: SetAggro would
	// record no attacker against it, combatphase could not resolve it, and
	// prone auto-recovery would silently hand out free stands. SwapToAlt does
	// the same thing at users/userrecord.go:835.
	user.Character.SetUserId(user.UserId)
	user.Character.Name = user.TempName()

	room.RemovePlayer(user.UserId)
	rooms.MoveToRoom(user.UserId, -1)

	return true, nil
}

func cmdCharacterDelete(user *users.UserRecord, cmdPrompt *prompt.Prompt, altNames []string, nameToAlt map[string]characters.Character, hiredOutChars map[string]characters.Character) (bool, error) {

	if len(nameToAlt) > 0 {
		altTblTxt := getAltTable(nameToAlt, hiredOutChars, user.UserId)
		user.SendBlankLine(messaging.CategorySystem)
		user.SendText(messaging.CategoryScreen, altTblTxt)
	}

	match, rawResponse, done := selectAltByName(cmdPrompt, altNames, `Enter the name of the character you wish to delete:`)
	if !done {
		return true, nil
	}

	if match != `` {

		delChar := nameToAlt[match]

		if checkHiredOut(user, delChar, hiredOutChars) {
			return true, nil
		}

		question := cmdPrompt.AskConfirm(`<ansi fg="red">Are you SURE you want to delete <ansi fg="username">`+delChar.Name+`</ansi>?</ansi>`, `Yes, delete them`, `No, keep them`)
		if !question.Done {
			user.SendText(messaging.CategoryScreen, menu.Render(*question.Menu, user.WrapWidth()))
			return true, nil
		}

		if question.Response != `yes` {
			user.SendText(messaging.CategorySystem, `<ansi fg="203">Okay. Aborting.</ansi>`)
			user.ClearPrompt()
			return true, nil
		}

		newAlts := []characters.Character{}
		for _, char := range nameToAlt {
			if char.Name != match {
				newAlts = append(newAlts, char)
			}
		}
		characters.SaveAlts(user.UserId, newAlts)

		user.EventLog.Add(`char`, `Deleted alt character: <ansi fg="username">`+match+`</ansi>`)

		user.SendText(messaging.CategorySystem, `<ansi fg="username">`+match+`</ansi> <ansi fg="red">is deleted.</ansi>`)
		user.ClearPrompt()
		return true, nil

	}

	user.SendText(messaging.CategoryRefusal, `<ansi fg="203">No character with the name <ansi fg="username">`+refusal.Echo(rawResponse)+`</ansi> found.</ansi>`)

	user.ClearPrompt()
	return true, nil
}

func cmdCharacterChange(user *users.UserRecord, room *rooms.Room, cmdPrompt *prompt.Prompt, altNames []string, nameToAlt map[string]characters.Character, hiredOutChars map[string]characters.Character, flags events.EventFlag) (bool, error) {

	if len(nameToAlt) > 0 {
		altTblTxt := getAltTable(nameToAlt, hiredOutChars, user.UserId)
		user.SendBlankLine(messaging.CategorySystem)
		user.SendText(messaging.CategoryScreen, altTblTxt)
	}

	match, rawResponse, done := selectAltByName(cmdPrompt, altNames, `Enter the name of the character you wish to change to:`)
	if !done {
		return true, nil
	}

	if match != `` {

		char := nameToAlt[match]

		if checkHiredOut(user, char, hiredOutChars) {
			return true, nil
		}

		question := cmdPrompt.AskConfirm(`<ansi fg="51">Are you SURE you want to change to <ansi fg="username">`+char.Name+`</ansi>?</ansi>`, `Yes`, `No`)
		if !question.Done {
			user.SendText(messaging.CategoryScreen, menu.Render(*question.Menu, user.WrapWidth()))
			return true, nil
		}

		if question.Response != `yes` {
			user.SendText(messaging.CategorySystem, `<ansi fg="203">Okay. Aborting.</ansi>`)
			user.ClearPrompt()
			return true, nil
		}

		oldName := user.Character.Name

		succes := user.SwapToAlt(match)
		if !succes {
			refusal.Failed(user, "", errors.New("SwapToAlt failed"), "userId", user.UserId, "alt", match)
			user.ClearPrompt()
			return true, nil
		}

		newRoom := rooms.LoadRoom(user.Character.RoomId)
		if newRoom == nil {
			user.Character.RoomId = 0
			newRoom = rooms.LoadRoom(user.Character.RoomId)
		}

		// SwapToAlt replaced user.Character in place: no MoveToRoom, no
		// RoomChange, no PlayerSpawn. The per-user lightnotice record from
		// before the swap is now stale (it still names the OLD character's
		// room and band), so without this the next command would see what
		// looks like a room change and could announce it with the movement
		// cause, even though nobody walked. TriggerQuiet resyncs the record
		// to the new character's room and band without ever speaking.
		lightnotice.Check(user, lightnotice.TriggerQuiet)

		// Remove from old room
		room.RemovePlayer(user.UserId)
		// add to new room
		newRoom.AddPlayer(user.UserId)

		users.SaveUser(user)

		user.EventLog.Add(`char`, `Changed from <ansi fg="username">`+oldName+`</ansi> to alt character: <ansi fg="username">`+char.Name+`</ansi>`)

		user.SendText(messaging.CategorySystem, term.CRLFStr+`You dematerialize as <ansi fg="username">`+oldName+`</ansi>. and rematerialize as <ansi fg="username">`+char.Name+`</ansi>!`+term.CRLFStr)
		room.SendTextVisual(messaging.CategoryMobEmote, `<ansi fg="username">`+oldName+`</ansi> vanishes, and <ansi fg="username">`+char.Name+`</ansi> appears in a shower of sparks!`, user.UserId)

		user.ClearPrompt()
		return true, nil

	}

	user.SendText(messaging.CategoryRefusal, `<ansi fg="203">No character with the name <ansi fg="username">`+refusal.Echo(rawResponse)+`</ansi> found.</ansi>`)

	user.ClearPrompt()
	return true, nil
}

func cmdCharacterView(user *users.UserRecord, room *rooms.Room, cmdPrompt *prompt.Prompt, altNames []string, nameToAlt map[string]characters.Character, hiredOutChars map[string]characters.Character, flags events.EventFlag) (bool, error) {

	if len(nameToAlt) > 0 {
		altTblTxt := getAltTable(nameToAlt, hiredOutChars, user.UserId)
		user.SendBlankLine(messaging.CategorySystem)
		user.SendText(messaging.CategoryScreen, altTblTxt)
	}

	match, rawResponse, done := selectAltByName(cmdPrompt, altNames, `Enter the name of the character you wish to view:`)
	if !done {
		return true, nil
	}

	if match != `` {

		char := nameToAlt[match]

		if checkHiredOut(user, char, hiredOutChars) {
			return true, nil
		}

		char.Validate()

		tmpChar := user.Character
		user.Character = &char

		Status(``, user, room, flags)

		user.Character = tmpChar

		m := mobs.NewMobByIdFresh(59, user.Character.RoomId)
		m.AdoptCharacter(char)
		room.AddMob(m.InstanceId)
		m.Character.Charm(user.UserId, -1, `suicide vanish`)

		user.ClearPrompt()
		return true, nil

	}

	user.SendText(messaging.CategoryRefusal, `<ansi fg="203">No character with the name <ansi fg="username">`+refusal.Echo(rawResponse)+`</ansi> found.</ansi>`)

	user.ClearPrompt()
	return true, nil
}

func cmdCharacterHire(user *users.UserRecord, room *rooms.Room, cmdPrompt *prompt.Prompt, altNames []string, nameToAlt map[string]characters.Character, hiredOutChars map[string]characters.Character) (bool, error) {

	match, rawResponse, done := selectAltByName(cmdPrompt, altNames, `Enter the name of the character you wish to hire:`)
	if !done {
		return true, nil
	}

	if match != `` {

		char := nameToAlt[match]

		// Do they already have this mob hired??
		if friend, ok := hiredOutChars[char.Name]; ok && friend.Description == char.Description {
			user.SendText(messaging.CategoryRefusal, fmt.Sprintf(`<ansi fg="mobname">%s</ansi> is already hired out.`, char.Name))
			user.ClearPrompt()
			return true, nil
		}

		char.Validate()

		gearValue := char.GetGearValue()

		charValue := gearValue + (250 * char.GetTotalSkillRanks())

		mudlog.Debug(`Hire Alt`, `UserId`, user.UserId, `alt-name`, char.Name, `gear-value`, gearValue, `skill-ranks`, char.GetTotalSkillRanks(), `total`, charValue)

		question := cmdPrompt.AskConfirm(fmt.Sprintf(`<ansi fg="51">The price to hire <ansi fg="username">%s</ansi> is <ansi fg="gold">%s gold</ansi>. Are you sure?</ansi>`, char.Name, util.FormatNumber(charValue)), `Yes, hire them`, `No`)
		if !question.Done {
			user.SendText(messaging.CategoryScreen, menu.Render(*question.Menu, user.WrapWidth()))
			return true, nil
		}

		if question.Response != `yes` {
			user.ClearPrompt()
			return true, nil
		}

		if user.Character.Gold < charValue {
			user.SendText(messaging.CategoryRefusal, fmt.Sprintf(`You only have <ansi fg="gold">%s gold</ansi> and it would cost <ansi fg="gold">%s gold</ansi> to hire <ansi fg="username">%s</ansi>.`, util.FormatNumber(user.Character.Gold), util.FormatNumber(charValue), char.Name))
			user.ClearPrompt()
			return true, nil
		}

		// Prevent follower overage
		maxCharmed := user.Character.GetMaxCharmedCreatures()
		if len(hiredOutChars) >= maxCharmed {
			user.SendText(messaging.CategoryRefusal, fmt.Sprintf(`You can only have %d mobs following you at a time.`, maxCharmed))
			user.ClearPrompt()
			return true, nil
		}

		user.Character.Gold -= charValue

		m := mobs.NewMobByIdFresh(59, user.Character.RoomId)
		m.AdoptCharacter(char)

		// To prevent dupes/exploits, clear vulnerable copied data
		m.Character.Items = []items.Item{}   // Clear items
		m.Character.Gold = 0                 // Clear gold
		m.Character.Bank = 0                 // Clear bank
		m.Character.Shop = characters.Shop{} // Clear shop

		_ = m.Character.AddCondition(99, true) // Give a perma-gear condition, so that items can't be removed.
		// NOTE: dogmud renumbered the default condition set — the upstream "Alt
		// Character Mob" perma-gear condition was id 36, which here is psychic_anchor.
		// The perma-gear condition lives at id 99 (99-alt_character_mob.yaml).

		room.AddMob(m.InstanceId)

		// Anti-recursion: strip any companions the hired mob had before charming.
		for _, subId := range m.Character.GetCharmIds() {
			if subMob := mobs.GetInstance(subId); subMob != nil {
				subMob.Character.RemoveCharm()
				if subRoom := rooms.LoadRoom(subMob.Character.RoomId); subRoom != nil {
					subRoom.RemoveMob(subId)
				}
				mobs.DestroyInstance(subId)
			}
		}
		m.Character.CharmedMobs = nil

		m.Character.Charm(user.UserId, -1, `suicide vanish`)
		user.Character.TrackCharmed(m.InstanceId, true)

		user.EventLog.Add(`char`, `Hired an alt character to help you out: <ansi fg="username">`+m.Character.Name+`</ansi>`)

		user.SendText(messaging.CategoryMobEmote, messaging.CapitalizeStart(`<ansi fg="username">`+m.Character.Name+`</ansi> appears to help you out!`))
		room.SendTextVisual(messaging.CategoryMobEmote, `<ansi fg="username">`+m.Character.Name+`</ansi> appears to help <ansi fg="username">`+user.Character.Name+`</ansi>!`, user.UserId)

		m.Command(`emote waves sheepishly.`, 2)

		user.ClearPrompt()
		return true, nil

	}

	user.SendText(messaging.CategoryRefusal, `<ansi fg="203">No character with the name <ansi fg="username">`+refusal.Echo(rawResponse)+`</ansi> found.</ansi>`)

	user.ClearPrompt()
	return true, nil
}

func getAltTable(nameToAlt map[string]characters.Character, charmedChars map[string]characters.Character, viewingUserId int) string {

	headers := []string{"Name", "Species", "Title", "Status"}
	rows := [][]string{}

	for _, char := range nameToAlt {

		allRanks := char.GetAllSkillRanks()
		raceName := `Unknown`
		if speciesInfo := species.GetSpecies(char.SpeciesId); speciesInfo != nil {
			raceName = casing.Title(speciesInfo.Name)
		}

		mobBusy := ``
		if c, ok := charmedChars[char.Name]; ok {
			if c.Description == char.Description {
				mobBusy = `<ansi fg="210">busy</ansi>`
			}
		}

		rows = append(rows, []string{
			fmt.Sprintf(`<ansi fg="username">%s</ansi>`, char.Name),
			raceName,
			skills.GetTitle(char.Mutations, allRanks, char.Stats),
			mobBusy,
		})

	}

	sort.Slice(rows, func(i, j int) bool {
		return rows[i][0] < rows[j][0]
	})

	altTableData := templates.GetTable(fmt.Sprintf(`Your alt characters (%d/%d)`, len(nameToAlt), configs.GetGamePlayConfig().MaxAltCharacters), headers, rows)
	tplTxt, _ := templates.Process("tables/generic", altTableData, viewingUserId)

	return tplTxt
}
