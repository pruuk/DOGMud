package usercommands

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/follow"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/pager"
	"github.com/GoMudEngine/GoMud/internal/questengine"
	"github.com/GoMudEngine/GoMud/internal/refusal"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/GoMud/internal/util"
)

func Set(rest string, user *users.UserRecord, room *rooms.Room, flags events.EventFlag) (bool, error) {

	args := util.SplitButRespectQuotes(strings.ToLower(rest))

	if len(args) == 0 {
		displaySetStatus(user)
		return true, nil
	}

	setTarget := args[0]
	args = args[1:]

	switch setTarget {
	case `description`:
		return cmdSetDescription(user, rest, setTarget)
	case `auction`:
		return cmdSetToggle(user, `auction`, `Auctions`, true)
	case `shortadjectives`:
		return cmdSetToggle(user, `shortadjectives`, `Short Adjectives`, false)
	case `tinymap`:
		return cmdSetToggle(user, `tinymap`, `Tinymap`, true)
	case `tips`, `hints`: // `hints` kept as an alias: the setting was renamed in 0.18.0
		return cmdSetTips(user, args)
	case `screenreader`:
		return cmdSetScreenReader(user, args)
	case `followers`:
		return cmdSetFollowers(user, args)
	case `charset`:
		return cmdSetCharset(user)
	case `prompt`:
		return cmdSetPrompt(user, rest, setTarget, args)
	case `fprompt`:
		return cmdSetFprompt(user, rest, setTarget, args)
	case `wimpy`:
		return cmdSetWimpy(user, rest, setTarget, args)
	case `submission`:
		return cmdSetSubmission(user, args)
	case `surrender`:
		return cmdSetSurrender(user, args)
	case `arrest`:
		return cmdSetArrest(user, args)
	case `linewidth`:
		return cmdSetLineWidth(user, args)
	case `pagesize`:
		return cmdSetPageSize(user, args)
	case `brief`:
		return cmdSetBrief(user, args)
	case `combatverbosity`:
		return cmdSetCombatVerbosity(user, args)
	default:
		// Are they setting a macro? // setTarget should be "=1" etc
		if len(setTarget) == 2 && setTarget[0] == '=' {
			return cmdSetMacro(user, setTarget, args)
		}
	}

	return true, nil
}

// wrapPrompt wraps a raw prompt string to width, breaking only at a space or
// just before a `{` so no {token} is split across lines. Continuation lines
// start with indent. A single piece wider than width stays whole.
func wrapPrompt(prompt string, width int, indent string) string {
	var pieces []string
	start := 0
	for i := 1; i < len(prompt); i++ {
		if prompt[i] == '{' || prompt[i-1] == ' ' {
			pieces = append(pieces, prompt[start:i])
			start = i
		}
	}
	pieces = append(pieces, prompt[start:])

	var lines []string
	cur := ``
	for _, p := range pieces {
		if cur != `` && utf8.RuneCountInString(cur)+utf8.RuneCountInString(p) > width {
			lines = append(lines, strings.TrimRight(cur, ` `))
			cur = ``
		}
		cur += p
	}
	lines = append(lines, cur)
	return strings.Join(lines, "\n"+indent)
}

// displaySetStatus is the `set` status screen: one "label: value" row per
// setting, sent as one block on CategoryScreen (#614). On CategorySystem the
// normalizer stopped every label and value ("ScreenReader:.", "OFF.") and
// each sat on its own line. CategoryScreen neither normalizes nor wraps, so
// the screen wraps its own long values (the description, a long fight prompt)
// to the reader's width.
func displaySetStatus(user *users.UserRecord) {
	c := configs.GetTextFormatsConfig()
	width := user.WrapWidth()

	var rows []string
	row := func(label, value string) {
		rows = append(rows, `<ansi fg="yellow-bold">`+label+`:</ansi> `+value)
	}
	promptRow := func(label, prompt string) {
		indent := strings.Repeat(` `, len(label)+2)
		row(label, wrapPrompt(prompt, width-len(indent), indent))
	}
	onOff := func(on bool) string {
		if on {
			return `<ansi fg="green">ON</ansi>`
		}
		return `<ansi fg="red">OFF</ansi>`
	}
	boolSetting := func(settingName string) {
		on := user.GetConfigOption(settingName)
		row(settingName, onOff(on == nil || on.(bool)))
	}

	rows = append(rows, `<ansi fg="yellow-bold">description:</ansi>`)
	if user.Character.Description != `` {
		rows = append(rows, `<ansi fg="yellow">`+messaging.WrapAnsi(user.Character.Description, width)+`</ansi>`)
	}
	rows = append(rows, ``)

	row(`ScreenReader`, onOff(user.ScreenReader))
	if user.AsciiMode {
		row(`charset`, `<ansi fg="red">ASCII</ansi> (legacy client mode)`)
	} else {
		row(`charset`, `<ansi fg="green">UTF-8</ansi>`)
	}

	boolSetting(`auction`)
	boolSetting(`shortadjectives`)
	boolSetting(`tinymap`)
	tipsColor := `green`
	if !user.TipsInComms() {
		tipsColor = `red`
	}
	row(`tips`, fmt.Sprintf(`<ansi fg="%s">%s</ansi>`, tipsColor, user.TipsLabel()))
	row(`followers`, onOff(!user.Character.FollowersAreOff()))

	currentPrompt := user.GetConfigOption(`prompt`)
	if currentPrompt == nil {
		currentPrompt = c.Prompt.String()
	}
	promptRow(`prompt`, currentPrompt.(string))

	currentPrompt = user.GetConfigOption(`fprompt`)
	if currentPrompt == nil {
		currentPrompt = c.FightPrompt.String()
	}
	promptRow(`fprompt`, currentPrompt.(string))

	currentWimpy := user.GetConfigOption(`wimpy`)
	if currentWimpy == nil {
		currentWimpy = 0
	}
	row(`wimpy`, fmt.Sprintf(`%d%%`, currentWimpy.(int)))

	row(`submission`, fmt.Sprintf(`<ansi fg="green">%s</ansi>`, user.Character.SubmissionPolicy))
	row(`brief`, fmt.Sprintf(`<ansi fg="green">%s</ansi>`, user.BriefModeLabel()))
	row(`combatverbosity`, fmt.Sprintf(`<ansi fg="green">%s</ansi>`, user.CombatVerbosityLabel()))

	rows = append(rows, ``, `See: <ansi fg="command">help set</ansi>`)
	user.SendText(messaging.CategoryScreen, strings.Join(rows, "\n"))
}

func cmdSetDescription(user *users.UserRecord, rest string, setTarget string) (bool, error) {
	rest = strings.TrimSpace(rest[len(setTarget):])
	if len(rest) > 1024 {
		rest = rest[:1024]
	}
	// Rendered inside <ansi> markup for anyone who looks at this character.
	// Escaped after truncation so the cap cannot slice a tag in half.
	rest = util.EscapeAnsiTags(rest)
	user.Character.Description = rest

	user.SendText(messaging.CategorySystem, "Description set. Look at yourself to confirm.")

	events.AddToQueue(events.UserSettingChanged{
		UserId: user.UserId,
		Name:   `description`,
	})

	return true, nil
}

func cmdSetToggle(user *users.UserRecord, settingName string, displayName string, defaultVal bool) (bool, error) {
	on := user.GetConfigOption(settingName)
	if on == nil {
		on = defaultVal
	}
	if !on.(bool) {
		on = true
		user.SendText(messaging.CategorySystem, displayName+` toggled <ansi fg="red">ON</ansi>.`)
	} else {
		on = false
		user.SendText(messaging.CategorySystem, displayName+` toggled <ansi fg="red">OFF</ansi>.`)
	}

	user.SetConfigOption(settingName, on)

	events.AddToQueue(events.UserSettingChanged{
		UserId: user.UserId,
		Name:   settingName,
	})

	return true, nil
}

// parseOnOff reads a setting's on/off word (V45): none toggles current, `on`
// and `off` set it. ok is false for any other word; the caller refuses it.
func parseOnOff(args []string, current bool) (want bool, ok bool) {
	if len(args) == 0 {
		return !current, true
	}
	switch args[0] {
	case `on`:
		return true, true
	case `off`:
		return false, true
	}
	return current, false
}

// cmdSetFollowers sets the character's Followers setting (follow spec
// section 2): `on` or `off`, or no word to toggle. The one writer of
// FollowersOff. The engine sends the lines to followers and party and
// settles the catch-ups (follow.FollowersSet). Setting the state it already
// has changes nothing and says so (owner, 2026-12-16).
func cmdSetFollowers(user *users.UserRecord, args []string) (bool, error) {
	on := !user.Character.FollowersAreOff()
	want, ok := parseOnOff(args, on)
	if !ok {
		user.SendText(messaging.CategoryRefusal, `Type <ansi fg="command">set followers on</ansi> or <ansi fg="command">set followers off</ansi>.`)
		return true, nil
	}
	state := `OFF`
	if want {
		state = `ON`
	}
	if want == on {
		user.SendText(messaging.CategorySystem, `Followers are already <ansi fg="red">`+state+`</ansi>.`)
		return true, nil
	}
	user.Character.FollowersOff = !want
	user.SendText(messaging.CategorySystem, `Followers toggled <ansi fg="red">`+state+`</ansi>.`)
	follow.FollowersSet(user)
	events.AddToQueue(events.UserSettingChanged{UserId: user.UserId, Name: `followers`})
	return true, nil
}

// cmdSetScreenReader sets the account's screen reader setting: "on" or
// "off" set it, and no word toggles it. Turning it on goes through
// TurnOnScreenReader, which also sets light combat text; turning it off
// leaves combat text as it is. Setting it to the state it already has
// changes nothing and says so.
func cmdSetScreenReader(user *users.UserRecord, args []string) (bool, error) {
	want, ok := parseOnOff(args, user.ScreenReader)
	if !ok {
		user.SendText(messaging.CategoryRefusal, `Type <ansi fg="command">set screenreader on</ansi> or <ansi fg="command">set screenreader off</ansi>.`)
		return true, nil
	}

	if want == user.ScreenReader {
		state := `OFF`
		if want {
			state = `ON`
		}
		user.SendText(messaging.CategorySystem, `ScreenReader mode is already <ansi fg="red">`+state+`</ansi>.`)
		return true, nil
	}

	if !want {
		// The flag goes off before the line is sent, so "OFF" itself is
		// rendered without screen reader stripping. It has no art, so it reads
		// the same either way.
		user.ScreenReader = false
		user.SendText(messaging.CategorySystem, `ScreenReader mode toggled <ansi fg="red">OFF</ansi>.`)
		events.AddToQueue(events.UserSettingChanged{
			UserId: user.UserId,
			Name:   `screenreader`,
		})
		return true, nil
	}

	combatChanged := user.TurnOnScreenReader()
	user.SendText(messaging.CategorySystem, `ScreenReader mode toggled <ansi fg="red">ON</ansi>.`)
	if combatChanged {
		for _, line := range users.ScreenReaderCombatLines {
			user.SendText(messaging.CategorySystem, line)
		}
	}
	return true, nil
}

func cmdSetPrompt(user *users.UserRecord, rest string, setTarget string, args []string) (bool, error) {
	c := configs.GetTextFormatsConfig()

	if len(args) < 1 {
		currentPrompt := user.GetConfigOption(`prompt`)
		if currentPrompt == nil {
			currentPrompt = c.Prompt.String()
		}
		user.SendText(messaging.CategorySystem, "Your current prompt:\n")
		user.SendText(messaging.CategorySystem, currentPrompt.(string))
		user.SendText(messaging.CategorySystem, "\n"+`Type <ansi fg="command">help set-prompt</ansi> for more info on customizing prompts.`+"\n")
		return true, nil
	}

	promptStr := rest[len(setTarget)+1:]

	if promptStr == `default` {
		user.SetConfigOption(`prompt`, nil)
		user.SetConfigOption(`prompt-compiled`, nil)
		user.SetConfigOption(`prompt`, c.Prompt.String())
		user.SetConfigOption(`prompt-compiled`, util.ConvertColorShortTags(c.Prompt.String()))
	} else if promptStr == `none` {
		user.SetConfigOption(`prompt`, ``)
		user.SetConfigOption(`prompt-compiled`, ``)
	} else {
		user.SetConfigOption(`prompt`, promptStr)
		user.SetConfigOption(`prompt-compiled`, util.ConvertColorShortTags(promptStr))
	}

	user.SendText(messaging.CategorySystem, "Prompt set.")

	events.AddToQueue(events.UserSettingChanged{
		UserId: user.UserId,
		Name:   `prompt`,
	})

	return true, nil
}

func cmdSetFprompt(user *users.UserRecord, rest string, setTarget string, args []string) (bool, error) {

	if len(args) < 1 {
		// One block on CategoryScreen, as the set status screen (#614).
		customPrompt := user.GetConfigOption(`fprompt`)
		width := user.WrapWidth()
		rows := []string{`<ansi fg="yellow-bold">Fight Prompt:</ansi>`}
		if customPrompt == nil {
			rows = append(rows, `  `+messaging.WrapAnsiPrefix(`<ansi fg="8">[system default - toggle-driven]</ansi>`, max(width-2, 1), `  `))
		} else {
			rows = append(rows, `  `+wrapPrompt(customPrompt.(string), width-2, `  `))
		}
		rows = append(rows, ``, messaging.WrapAnsi(`<ansi fg="yellow">Toggle Settings</ansi> <ansi fg="8">(set fprompt tog <name> to change):</ansi>`, width))
		toggleList := []struct{ name, desc string }{
			{"bars", "HP/SP/CP vital bars"},
			{"pos", "Your combat position"},
			{"target", "Target name"},
			{"targethealth", "Target health description"},
			{"targetpos", "Target position"},
			{"tank", "Who your target is fighting"},
		}
		for _, t := range toggleList {
			val := user.GetConfigOption(`fprompt-tog-` + t.name)
			on := val == nil || val.(bool)
			state := `<ansi fg="green">[ON] </ansi>`
			if !on {
				state = `<ansi fg="red">[OFF]</ansi>`
			}
			prefix := fmt.Sprintf(`  <ansi fg="magenta">%-14s</ansi> %s`, t.name, state)
			if width-23 >= 15 {
				rows = append(rows, prefix+` `+messaging.WrapAnsiPrefix(t.desc, width-23, `    `))
			} else {
				rows = append(rows, prefix+"\n    "+messaging.WrapAnsiPrefix(t.desc, max(width-4, 1), `    `))
			}
		}
		rows = append(rows, ``, messaging.WrapAnsi(`Type <ansi fg="command">help set-prompt</ansi> for more info on customizing prompts.`, width))
		user.SendText(messaging.CategoryScreen, strings.Join(rows, "\n"))
		return true, nil
	}

	promptStr := rest[len(setTarget)+1:]

	// Toggle subcommand: set fprompt tog <element>  (or just: set fprompt <element>)
	validToggles := map[string]string{
		"bars":         "HP/SP/CP vital bars",
		"pos":          "Your combat position",
		"target":       "Target name",
		"targethealth": "Target health description",
		"targetpos":    "Target position",
		"tank":         "Who your target is fighting",
	}
	var element string
	if strings.HasPrefix(promptStr, `tog `) {
		element = strings.TrimSpace(promptStr[4:])
	} else if _, ok := validToggles[promptStr]; ok {
		element = promptStr
	}
	if element != `` {
		desc, valid := validToggles[element]
		if !valid {
			user.SendText(messaging.CategoryRefusal, `Unknown toggle. Valid options: bars, pos, target, targethealth, targetpos, tank`)
			return true, nil
		}
		key := `fprompt-tog-` + element
		currentVal := user.GetConfigOption(key)
		current := true // default on
		if currentVal != nil {
			if b, ok := currentVal.(bool); ok {
				current = b
			}
		}
		user.SetConfigOption(key, !current)
		// Rebuild and cache the toggle-driven template immediately
		user.SetConfigOption(`fprompt-default-compiled`, util.ConvertColorShortTags(user.BuildFightPromptTemplate()))
		if !current {
			user.SendText(messaging.CategorySystem, fmt.Sprintf(`Fight prompt: %s <ansi fg="green">[ON]</ansi>`, desc))
		} else {
			user.SendText(messaging.CategorySystem, fmt.Sprintf(`Fight prompt: %s <ansi fg="red">[OFF]</ansi>`, desc))
		}
		return true, nil
	}

	if promptStr == `default` {
		user.SetConfigOption(`fprompt`, nil)
		user.SetConfigOption(`fprompt-compiled`, nil)
		user.SetConfigOption(`fprompt-default-compiled`, nil)
		for _, key := range []string{`bars`, `pos`, `target`, `targethealth`, `targetpos`, `tank`} {
			user.SetConfigOption(`fprompt-tog-`+key, nil)
		}
	} else if promptStr == `none` {
		user.SetConfigOption(`fprompt`, ``)
		user.SetConfigOption(`fprompt-compiled`, ``)
	} else {
		user.SetConfigOption(`fprompt`, promptStr)
		user.SetConfigOption(`fprompt-compiled`, util.ConvertColorShortTags(promptStr))
	}

	user.SendText(messaging.CategorySystem, "fprompt set.")

	events.AddToQueue(events.UserSettingChanged{
		UserId: user.UserId,
		Name:   `fprompt`,
	})

	return true, nil
}

func cmdSetWimpy(user *users.UserRecord, rest string, setTarget string, args []string) (bool, error) {

	if len(args) < 1 {
		currentWimpy := user.GetConfigOption(`wimpy`)
		if currentWimpy == nil {
			currentWimpy = 0
		}
		user.SendText(messaging.CategorySystem, "Your current wimpy:\n")
		user.SendText(messaging.CategorySystem, fmt.Sprintf(`%d%%`, currentWimpy.(int)))
		user.SendText(messaging.CategorySystem, "\n"+`Type <ansi fg="command">help wimpy</ansi> to learn about the wimpy setting.`+"\n")
		return true, nil
	}

	wimpyStr := rest[len(setTarget)+1:]
	wimpyInt, _ := strconv.Atoi(wimpyStr)

	if wimpyInt == 0 {
		user.SetConfigOption(`wimpy`, nil)
	} else {
		user.SetConfigOption(`wimpy`, wimpyInt)
	}

	user.SendText(messaging.CategorySystem, "wimpy set.")

	events.AddToQueue(events.UserSettingChanged{
		UserId: user.UserId,
		Name:   `wimpy`,
	})

	return true, nil
}

func cmdSetCharset(user *users.UserRecord) (bool, error) {
	user.AsciiMode = !user.AsciiMode

	// Apply to active connection immediately
	asciiMode := user.AsciiMode
	connections.UpdateClientSettings(user.ConnectionId(), func(cs *connections.ClientSettings) {
		cs.AsciiMode = asciiMode
	})

	if user.AsciiMode {
		user.SendText(messaging.CategorySystem, "Charset mode set to <ansi fg=\"red\">ASCII</ansi>.")
		user.SendText(messaging.CategorySystem, "Box-drawing characters will be converted to ASCII equivalents.")
		user.SendText(messaging.CategorySystem, "Use <ansi fg=\"command\">set charset</ansi> again to switch back to UTF-8.")
	} else {
		user.SendText(messaging.CategorySystem, "Charset mode set to <ansi fg=\"green\">UTF-8</ansi>.")
		user.SendText(messaging.CategorySystem, "Full Unicode box-drawing characters will be displayed.")
	}

	events.AddToQueue(events.UserSettingChanged{
		UserId: user.UserId,
		Name:   "charset",
	})

	return true, nil
}

func cmdSetSubmission(user *users.UserRecord, args []string) (bool, error) {
	if len(args) < 1 {
		user.SendText(messaging.CategorySystem, fmt.Sprintf("Your submission policy: <ansi fg=\"command\">%s</ansi>",
			user.Character.SubmissionPolicy))
		user.SendText(messaging.CategorySystem, "Set with: <ansi fg=\"command\">set submission <mercy|subdue|cripple|lethal></ansi>")
		user.SendText(messaging.CategorySystem, "See <ansi fg=\"command\">help submission</ansi> for details.")
		return true, nil
	}

	newPolicy, ok := characters.ParseSubmissionPolicy(args[0])
	if !ok {
		user.SendText(messaging.CategoryRefusal, fmt.Sprintf("Unknown submission policy: <ansi fg=\"red\">%s</ansi>", refusal.Echo(args[0])))
		user.SendText(messaging.CategoryRefusal, "Valid policies: mercy, subdue, cripple, lethal.")
		return true, nil
	}

	// First-time lethal confirmation: require the command twice before accepting.
	if newPolicy == characters.PolicyLethal && user.Character.SubmissionPolicy != characters.PolicyLethal {
		confirmed, _ := user.Character.GetMiscData("submission_lethal_confirmed").(string)
		if confirmed != "1" {
			pending, _ := user.Character.GetMiscData("submission_lethal_pending").(string)
			if pending != "1" {
				user.SendText(messaging.CategorySystem, `<ansi fg="yellow-bold">WARNING:</ansi> Setting your submission policy to`+
					` <ansi fg="red-bold">lethal</ansi> means your successful submissions will KILL`+
					` opponents, players included, with full deprogression and corpse loot.`)
				user.SendText(messaging.CategorySystem, "If you're sure, run the command again to confirm.")
				user.Character.SetMiscData("submission_lethal_pending", "1")
				return true, nil
			}
			user.Character.SetMiscData("submission_lethal_confirmed", "1")
			user.Character.SetMiscData("submission_lethal_pending", nil)
		}
	}

	user.Character.SubmissionPolicy = newPolicy
	user.SendText(messaging.CategorySystem, fmt.Sprintf("Submission policy set to <ansi fg=\"command\">%s</ansi>.", newPolicy))
	return true, nil
}

func cmdSetSurrender(user *users.UserRecord, args []string) (bool, error) {
	if len(args) < 1 {
		user.SendText(messaging.CategorySystem, fmt.Sprintf("Your surrender policy: <ansi fg=\"command\">%s</ansi>",
			user.Character.SurrenderPolicy))
		user.SendText(messaging.CategorySystem, "Set with: <ansi fg=\"command\">set surrender <never|always|auto-tap-below <N>></ansi>")
		user.SendText(messaging.CategorySystem, "See <ansi fg=\"command\">help surrender</ansi> for details.")
		return true, nil
	}

	// Join remaining args so "auto-tap-below 25" works as two tokens.
	policyStr := strings.Join(args, " ")
	newPolicy, ok := characters.ParseSurrenderPolicy(policyStr)
	if !ok {
		user.SendText(messaging.CategoryRefusal, fmt.Sprintf("Unknown surrender policy: <ansi fg=\"red\">%s</ansi>", refusal.Echo(policyStr)))
		user.SendText(messaging.CategoryRefusal, "Valid policies: never, always, auto-tap-below <1-100>.")
		return true, nil
	}

	user.Character.SurrenderPolicy = newPolicy
	user.SendText(messaging.CategorySystem, fmt.Sprintf("Surrender policy set to <ansi fg=\"command\">%s</ansi>.", newPolicy))
	return true, nil
}

func cmdSetArrest(user *users.UserRecord, args []string) (bool, error) {
	if len(args) < 1 {
		cur := user.Character.ArrestPolicy
		if cur == "" {
			cur = characters.ArrestSurrender
		}
		user.SendText(messaging.CategorySystem, fmt.Sprintf("Your arrest policy: <ansi fg=\"command\">%s</ansi>", cur))
		user.SendText(messaging.CategorySystem, "Set with: <ansi fg=\"command\">set arrest <surrender|resist></ansi>")
		user.SendText(messaging.CategorySystem, "See <ansi fg=\"command\">help arrest</ansi> for details.")
		return true, nil
	}
	newPolicy, ok := characters.ParseArrestPolicy(strings.ToLower(args[0]))
	if !ok {
		user.SendText(messaging.CategoryRefusal, fmt.Sprintf("Unknown arrest policy: <ansi fg=\"red\">%s</ansi>", refusal.Echo(args[0])))
		user.SendText(messaging.CategoryRefusal, "Valid policies: surrender, resist.")
		return true, nil
	}
	user.Character.ArrestPolicy = newPolicy
	user.SendText(messaging.CategorySystem, fmt.Sprintf("Arrest policy set to <ansi fg=\"command\">%s</ansi>.", newPolicy))
	return true, nil
}

func cmdSetLineWidth(user *users.UserRecord, args []string) (bool, error) {
	if len(args) < 1 {
		user.SendText(messaging.CategorySystem, fmt.Sprintf("Line width is currently %d.", user.GetLineWidth()))
		return true, nil
	}
	n, err := strconv.Atoi(args[0])
	if err != nil || n < 40 || n > 240 {
		user.SendText(messaging.CategoryRefusal, "Line width must be a number between 40 and 240.")
		return true, nil
	}
	user.LineWidth = n
	user.SendText(messaging.CategorySystem, fmt.Sprintf("Line width set to %d.", n))

	events.AddToQueue(events.UserSettingChanged{
		UserId: user.UserId,
		Name:   `linewidth`,
	})

	return true, nil
}

// cmdSetPageSize sets how many lines a long reply shows before it stops for
// Enter (#842): a number, "off", or "auto" to follow the screen.
func cmdSetPageSize(user *users.UserRecord, args []string) (bool, error) {
	if len(args) < 1 {
		switch {
		case user.PageSize == pager.SettingOff:
			user.SendText(messaging.CategorySystem, "Paging is off.")
		case user.PageSize > 0:
			user.SendText(messaging.CategorySystem, fmt.Sprintf("Pages are %d lines.", user.PageSize))
		default:
			// The size the pager uses for this player now (20 for a screen
			// reader account).
			user.SendText(messaging.CategorySystem, fmt.Sprintf("Pages follow your screen (%d lines).", user.PageRows()))
		}
		return true, nil
	}
	switch strings.ToLower(args[0]) {
	case `off`:
		user.PageSize = pager.SettingOff
		user.SendText(messaging.CategorySystem, "Paging is off.")
	case `auto`:
		user.PageSize = 0
		user.SendText(messaging.CategorySystem, "Pages follow your screen.")
	default:
		n, err := strconv.Atoi(args[0])
		if err != nil || n < pager.MinSize || n > pager.MaxSize {
			user.SendText(messaging.CategoryRefusal, fmt.Sprintf(
				`Page size must be a number between %d and %d, or <ansi fg="command">off</ansi> or <ansi fg="command">auto</ansi>.`,
				pager.MinSize, pager.MaxSize))
			return true, nil
		}
		user.PageSize = n
		user.SendText(messaging.CategorySystem, fmt.Sprintf("Pages are %d lines.", n))
	}

	events.AddToQueue(events.UserSettingChanged{
		UserId: user.UserId,
		Name:   `pagesize`,
	})
	return true, nil
}

// cmdSetTips handles `set tips [on|off|auto]` (or bare toggle) for user (#782).
func cmdSetTips(user *users.UserRecord, args []string) (bool, error) {
	if len(args) < 1 {
		next := !user.TipsInScrollback()
		user.SetConfigOption(`tips`, next)
		if next {
			user.SendText(messaging.CategorySystem, `Tips turned <ansi fg="green">ON</ansi>.`)
		} else {
			user.SendText(messaging.CategorySystem, `Tips turned <ansi fg="red">OFF</ansi>.`)
		}
		events.AddToQueue(events.UserSettingChanged{
			UserId: user.UserId,
			Name:   `tips`,
		})
		return true, nil
	}
	choice := strings.ToLower(args[0])
	switch choice {
	case `on`:
		user.SetConfigOption(`tips`, true)
		user.SendText(messaging.CategorySystem, `Tips set to <ansi fg="yellow-bold">on</ansi>.`)
	case `off`:
		user.SetConfigOption(`tips`, false)
		user.SendText(messaging.CategorySystem, `Tips set to <ansi fg="yellow-bold">off</ansi>.`)
	case `auto`:
		user.SetConfigOption(`tips`, nil)
		user.SendText(messaging.CategorySystem,
			fmt.Sprintf(`Tips set to <ansi fg="yellow-bold">%s</ansi>.`, user.TipsLabel()))
	default:
		user.SendText(messaging.CategoryRefusal, `Tips must be <ansi fg="command">on</ansi>, <ansi fg="command">off</ansi>, or <ansi fg="command">auto</ansi>.`)
		return true, nil
	}
	events.AddToQueue(events.UserSettingChanged{
		UserId: user.UserId,
		Name:   `tips`,
	})
	return true, nil
}

// cmdSetBrief handles `set brief [on|off|auto]` for user.
func cmdSetBrief(user *users.UserRecord, args []string) (bool, error) {
	if len(args) < 1 {
		user.SendText(messaging.CategorySystem,
			fmt.Sprintf("Brief room mode is currently <ansi fg=\"yellow-bold\">%s</ansi>.", user.BriefModeLabel()))
		user.SendText(messaging.CategorySystem, `Options: <ansi fg="command">on</ansi> (first sentence when walking), <ansi fg="command">off</ansi> (always full), <ansi fg="command">auto</ansi> (brief on small screens). See <ansi fg="command">help brief</ansi>.`)
		return true, nil
	}
	choice := strings.ToLower(args[0])
	if choice != `on` && choice != `off` && choice != `auto` {
		user.SendText(messaging.CategoryRefusal, `Brief mode must be <ansi fg="command">on</ansi>, <ansi fg="command">off</ansi>, or <ansi fg="command">auto</ansi>.`)
		return true, nil
	}
	if choice == `auto` {
		user.BriefMode = ``
		user.SendText(messaging.CategorySystem,
			fmt.Sprintf("Brief room mode set to <ansi fg=\"yellow-bold\">%s</ansi>.", user.BriefModeLabel()))
	} else {
		user.BriefMode = choice
		user.SendText(messaging.CategorySystem,
			fmt.Sprintf("Brief room mode set to <ansi fg=\"yellow-bold\">%s</ansi>.", choice))
	}
	events.AddToQueue(events.UserSettingChanged{
		UserId: user.UserId,
		Name:   `brief`,
	})
	return true, nil
}

func cmdSetCombatVerbosity(user *users.UserRecord, args []string) (bool, error) {
	if len(args) < 1 {
		user.SendText(messaging.CategorySystem,
			fmt.Sprintf("Combat verbosity is currently <ansi fg=\"yellow-bold\">%s</ansi>.", user.CombatVerbosityLabel()))
		user.SendText(messaging.CategorySystem, `Options: <ansi fg="command">full</ansi> (everything), <ansi fg="command">medium</ansi> (hits only), <ansi fg="command">light</ansi> (round summaries), <ansi fg="command">auto</ansi> (light on small screens, full on desktop). See <ansi fg="command">help combatverbosity</ansi>.`)
		return true, nil
	}
	choice := strings.ToLower(args[0])
	if choice != `full` && choice != `medium` && choice != `light` && choice != `auto` {
		user.SendText(messaging.CategoryRefusal, `Combat verbosity must be <ansi fg="command">full</ansi>, <ansi fg="command">medium</ansi>, <ansi fg="command">light</ansi>, or <ansi fg="command">auto</ansi>.`)
		return true, nil
	}
	if choice == `auto` {
		user.CombatVerbosity = ``
		user.SendText(messaging.CategorySystem,
			fmt.Sprintf("Combat verbosity set to <ansi fg=\"yellow-bold\">%s</ansi>.", user.CombatVerbosityLabel()))
	} else {
		user.CombatVerbosity = choice
		user.SendText(messaging.CategorySystem,
			fmt.Sprintf("Combat verbosity set to <ansi fg=\"yellow-bold\">%s</ansi>.", choice))
	}

	events.AddToQueue(events.UserSettingChanged{
		UserId: user.UserId,
		Name:   `combatverbosity`,
	})

	// Quest engine: command notification (logical command "combatverbosity",
	// even though it is reached via `set combatverbosity`). Lets combat
	// tutorials gate on the player tuning their output.
	questengine.NotifyCommand(user, user.Character.RoomId, "combatverbosity")

	return true, nil
}

func cmdSetMacro(user *users.UserRecord, setTarget string, args []string) (bool, error) {

	setVal := strings.Join(args, ` `)

	macroNum, _ := strconv.Atoi(string(setTarget[1]))
	if macroNum == 0 {
		user.SendText(messaging.CategoryRefusal, "Invalid macro number supplied.")
		return true, nil
	}

	if user.Macros == nil {
		user.Macros = make(map[string]string)
	}

	// Keep macros small enough.
	if len(setVal) > 128 {
		setVal = setVal[:128]
	}

	if len(setVal) == 0 {
		delete(user.Macros, setTarget)
		user.SendText(messaging.CategorySystem, fmt.Sprintf(`Macro <ansi fg="command">=%d</ansi> deleted.`, macroNum))
	} else {

		// A macro holds at most as many commands as the game will hold
		// waiting for the player (users.MaxCommandChain), counted as every
		// sender splits a chain: blank pieces are not commands.
		if users.CommandChainLength(setVal) > users.MaxCommandChain() {
			refusal.CommandChainTooLong(user, `macro`, users.MaxCommandChain())
			return true, nil
		}

		allComands := strings.Split(setVal, ";")
		finalMacroCommands := []string{}

		for _, cmd := range allComands {

			// Trimmed first, as the game trims a line before looking up a
			// macro: " =1" names a macro just as "=1" does. Stored trimmed.
			cmd = strings.TrimSpace(cmd)
			if cmd != `` {
				if cmd[0] == '=' {
					user.SendText(messaging.CategoryRefusal, `You cannot reference macros inside of a macro`)
					return true, nil
				}
				finalMacroCommands = append(finalMacroCommands, cmd)
			}

		}

		if len(finalMacroCommands) < 1 {
			user.SendText(messaging.CategoryRefusal, `Your macro has no commands in it.`)
			return true, nil
		}

		user.Macros[setTarget] = strings.Join(finalMacroCommands, `;`)

		user.SendText(messaging.CategorySystem, fmt.Sprintf(`Macro set. Type <ansi fg="command">=%d</ansi> or (if your terminal supports it) press <ansi fg="command">F%d</ansi> to use it.`, macroNum, macroNum))
	}

	events.AddToQueue(events.UserSettingChanged{
		UserId: user.UserId,
		Name:   `macro`,
	})

	events.AddToQueue(events.AutomationChanged{UserId: user.UserId})

	return true, nil
}
