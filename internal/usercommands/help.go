package usercommands

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/keywords"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/questengine"
	"github.com/GoMudEngine/GoMud/internal/refusal"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/species"
	"github.com/GoMudEngine/GoMud/internal/spells"
	"github.com/GoMudEngine/GoMud/internal/templates"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/GoMud/internal/util"
)

func Help(rest string, user *users.UserRecord, room *rooms.Room, flags events.EventFlag) (bool, error) {

	var helpTxt string
	var err error = nil

	args := util.SplitButRespectQuotes(rest)

	if len(args) == 0 {

		helpTxt, err = templates.ProcessHelp("help/help", helpIndexFor(user), user.WrapWidth(), user.HasTouchDeck())
		if err != nil {
			refusal.Failed(user, "help", err, "userId", user.UserId)
			return true, nil
		}
	} else {

		helpTxt, err = GetHelpContentsFor(rest, user.WrapWidth(), user.HasTouchDeck())
		if err != nil {
			adminTxt, ok := adminHelpFor(rest, user)
			if !ok {
				user.SendText(messaging.CategoryRefusal, fmt.Sprintf(`No help found for "%s"`, rest))
				return true, err
			}
			helpTxt, err = adminTxt, nil
		}

	}

	user.SendText(messaging.CategoryScreen, helpTxt)

	// Quest engine: command notification — the newbie Lore spoke reinforces the
	// in-game help system (Tier-1 teaching beat). Fires on a successful help
	// display. Mirrors forage/drink/throw/cast.
	questengine.NotifyCommand(user, room.RoomId, "help")

	return true, nil
}

// helpTopic is one topic of the help index: its name, its type (the colour
// the template draws it in) and whether it has no help page.
type helpTopic struct {
	Command string
	Type    string
	Missing bool
}

// helpIndex is the help index typed `help` renders (help/help.template) and
// the deck's More > Help reads (touch_more.go): each heading's topics by
// category, "" for none (keywords.yaml's `all`). The template ranges each
// map, so the categories show in sorted key order, and each category's
// topics in keywords.GetAllHelpTopicInfo's order.
type helpIndex struct {
	Commands map[string][]helpTopic
	Skills   map[string][]helpTopic
	Admin    map[string][]helpTopic
}

// helpPageExists is whether topic has a help page: the one check the help
// index uses for a topic's Missing and the deck uses for a category's own page.
func helpPageExists(topic string) bool {
	return templates.Exists(`help/` + keywords.TryHelpAlias(topic))
}

// helpIndexFor is user's help index: every topic keywords.yaml lists, the
// admin ones only for a user who may run them.
func helpIndexFor(user *users.UserRecord) helpIndex {
	idx := helpIndex{
		Commands: make(map[string][]helpTopic),
		Skills:   make(map[string][]helpTopic),
		Admin:    make(map[string][]helpTopic),
	}

	for _, command := range keywords.GetAllHelpTopicInfo() {

		category := command.Category
		if category == `all` {
			category = ``
		}

		if command.AdminOnly {
			if mayRunAdminCommand(user, command.Command) {
				idx.Admin[category] = append(idx.Admin[category],
					helpTopic{Command: command.Command, Type: "command-admin", Missing: false})
			}
			continue
		}

		topic := helpTopic{Command: command.Command, Type: command.Type, Missing: !helpPageExists(command.Command)}

		if command.Type == `skill` {
			idx.Skills[category] = append(idx.Skills[category], topic)
			continue
		}

		idx.Commands[category] = append(idx.Commands[category], topic)
	}
	return idx
}

// adminHelpNameStrip removes everything that cannot be in an admin command name.
// Help aliases (keywords.TryHelpAlias) are not applied: they map player topics
// to player help files, not to admin command names.
var adminHelpNameStrip = regexp.MustCompile(`[^a-z0-9\-]+`)

// adminHelpFor renders an admin command's own help file,
// admincommands/help/command.<name>, for a user allowed to run that command
// (#296). Everyone else, and any topic with no such file, gets false.
func adminHelpFor(topic string, user *users.UserRecord) (string, bool) {
	args := util.SplitButRespectQuotes(strings.ToLower(topic))
	if len(args) == 0 {
		return ``, false
	}
	name := adminHelpNameStrip.ReplaceAllString(args[0], ``)
	if name == `` || !mayRunAdminCommand(user, name) {
		return ``, false
	}
	tpl := `admincommands/help/command.` + name
	if !templates.Exists(tpl) {
		return ``, false
	}
	out, err := templates.Process(tpl, nil, user.UserId)
	if err != nil {
		return ``, false
	}
	return out, true
}

func getSpeciesOptions(speciesRequest string) []species.Species {

	allSpecies := species.GetAllSpecies()
	sort.Slice(allSpecies, func(i, j int) bool {
		return allSpecies[i].SpeciesId < allSpecies[j].SpeciesId
	})

	speciesNames := strings.Split(speciesRequest, ` `)

	getAllSpecies := false
	if speciesRequest == `all` {
		getAllSpecies = true
	}

	speciesOptions := []species.Species{}
	for _, sp := range allSpecies {

		if len(speciesRequest) == 0 {
			if !sp.Selectable && !getAllSpecies {
				continue
			}
		} else if len(speciesNames) > 0 {
			lowerName := strings.ToLower(sp.Name)
			found := false
			for _, rName := range speciesNames {
				if strings.Contains(lowerName, strings.ToLower(rName)) {
					found = true
					break
				}
			}
			if !getAllSpecies && !found {
				continue
			}
		}
		speciesOptions = append(speciesOptions, sp)
	}

	return speciesOptions
}

// GetHelpContents renders the help page for input, laid out for a screen
// width columns wide in typed mode (web help pages, owner ruling 2026-11-12).
func GetHelpContents(input string, width int) (string, error) {
	return GetHelpContentsFor(input, width, false)
}

// GetHelpContentsFor renders the help page for input at width columns,
// resolving <touch>/<typed> copy variants for touch (#1040).
func GetHelpContentsFor(input string, width int, touch bool) (string, error) {

	args := util.SplitButRespectQuotes(input)

	helpName := args[0]
	helpRest := ``

	args = args[1:]
	if len(args) > 0 {
		helpRest = strings.Join(args, ` `)
	}

	// replace any non alpha/numeric characters in "rest"
	if fullSearchAlias := keywords.TryHelpAlias(input); fullSearchAlias != input {
		helpName = fullSearchAlias
	} else {
		helpName = regexp.MustCompile(`[^a-zA-Z0-9\\-]+`).ReplaceAllString(helpName, ``)
		helpName = keywords.TryHelpAlias(helpName)
	}

	// A help page answers to every name its command answers to (owner,
	// 2026-11-16): `quest` runs `quests`, so `help quest` opens the quests
	// page. Only when the word has no page of its own; a command alias with
	// arguments ("bank deposit") opens its command's page.
	if !templates.Exists(`help/` + helpName) {
		if target := keywords.TryCommandAlias(helpName); target != helpName {
			command, _, _ := strings.Cut(target, ` `)
			if templates.Exists(`help/` + command) {
				helpName = command
			}
		}
	}

	var helpVars any = nil

	if helpName == `emote` {
		helpVars = actions.EmoteAliases
	}

	// keywords.yaml aliases race and races to species, so the topic is always
	// `species` by here.
	if helpName == `species` {
		helpVars = getSpeciesOptions(helpRest)
	}

	if helpName == `spell` {
		// An empty name would prefix-match whichever spell the registry
		// map yields first, so a bare `help spell` shows the list instead.
		var sData *spells.SpellData
		if helpRest != `` {
			sData = spells.GetSpell(helpRest)
			if sData == nil {
				sData = spells.FindSpellByName(helpRest)
			}
		}

		if sData == nil {
			helpName = `spells`
		} else {
			// The pointer: help/spell calls pointer-receiver methods
			// (HelpOrHarmString, TargetTypeString, DefenceNames), which a
			// value cannot reach.
			helpVars = sData
		}
	}

	result, err := templates.ProcessHelp("help/"+helpName, helpVars, width, touch)
	if err != nil {
		// If no dedicated help template exists, check if the name matches a spell
		// and fall back to the generic spell template.
		if sData := spells.GetSpell(helpName); sData != nil {
			return templates.ProcessHelp("help/spell", sData, width, touch)
		}
		if sData := spells.FindSpellByName(helpName); sData != nil {
			return templates.ProcessHelp("help/spell", sData, width, touch)
		}
	}
	return result, err
}
