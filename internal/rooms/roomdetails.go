package rooms

import (
	"fmt"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/colorpatterns"
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/exit"
	"github.com/GoMudEngine/GoMud/internal/gametime"
	"github.com/GoMudEngine/GoMud/internal/guilds"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/mutators"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/GoMud/internal/util"
)

type RoomTemplateDetails struct {
	VisiblePlayers []string
	VisibleMobs    []string
	VisibleCorpses []string
	VisibleExits   map[string]exit.RoomExit
	TemporaryExits map[string]exit.TemporaryRoomExit
	// ExitsDark is true when the viewer sees nothing in the room
	// (KnownExitList.Dark): both exit maps are empty because nothing is seen,
	// not because there is no way out, so no exits line may say "None" (#781).
	ExitsDark      bool
	UserId         int
	Character      *characters.Character
	RoomSymbol     string
	RoomLegend     string
	Nouns          []string
	Zone           string
	Title          string
	Description    string
	IsDark         bool
	IsNight        bool
	TrackingString string
	RoomAlerts     []string // Messages to show below room description as a special alert
	ShowPvp        bool     // Whether to display that the room is PVP
}

// minimapAboveWidth is the widest reader whose minimap goes above the room's
// prose instead of beside it: the widest narrow form a screen is drawn to
// (templates.FormWidths), where the prose beside the map would be 34 columns.
const minimapAboveWidth = 42

// The room alerts, as GetDetails lists them. Each is bare text: the room
// template centres it between two rules as wide as the reader's screen
// (owner, 2026-11-10).
const (
	AlertBank          = `<ansi fg="yellow-bold">This is a bank!</ansi> Type <ansi fg="command">bank</ansi> to deposit/withdraw.`
	AlertBankTouch     = `<ansi fg="yellow-bold">This is a bank!</ansi> Tap Interact > Bank to deposit/withdraw.`
	AlertStorage       = `<ansi fg="yellow-bold">This is an item storage location!</ansi> Type <ansi fg="command">storage</ansi> to store/unstore.`
	AlertStorageTouch  = `<ansi fg="yellow-bold">This is an item storage location!</ansi> Tap Interact > Storage to store/unstore.`
	AlertCharacterRoom = `<ansi fg="yellow-bold">This is a character room!</ansi> Type <ansi fg="command">character</ansi> to interact.`
	AlertStart         = `<ansi fg="yellow-bold">Type <ansi fg="command">start</ansi> to begin playing.</ansi>`
)

// GetDetails builds full room template details for user viewing r.
func GetDetails(r *Room, user *users.UserRecord, tinymap ...[]string) RoomTemplateDetails {
	return getDetails(r, user, false, tinymap...)
}

// GetDetailsBrief builds brief room template details for user revisiting r:
// first sentence of prose (with room nouns highlighted, TextReplace mutators
// applied, and TextPrepend/TextAppend prose omitted), while preserving
// NameModifier, RoomAlerts, TrackingString, and tinymap layout (#777).
func GetDetailsBrief(r *Room, user *users.UserRecord, tinymap ...[]string) RoomTemplateDetails {
	return getDetails(r, user, true, tinymap...)
}

// getDetails builds room template details for user viewing r, using brief prose
// when brief is true.
func getDetails(r *Room, user *users.UserRecord, brief bool, tinymap ...[]string) RoomTemplateDetails {

	c := configs.GetGamePlayConfig()

	// Per-room mapsymbol/maplegend take priority over the biome; see
	// Room.MapSymbolAndLegend (shared with the zone mapper's priority).
	roomSymbol, roomLegend := r.MapSymbolAndLegend()

	showPvp := false
	// Don't need to show the PVP flag if Pvp is globally enabled or globally disabled
	if c.PVP == configs.PVPLimited {
		showPvp = r.IsPvp()
	}

	zoneName := r.Zone
	if brief {
		zoneName = ``
	}

	details := RoomTemplateDetails{
		VisiblePlayers: []string{},
		VisibleMobs:    []string{},
		VisibleCorpses: []string{},
		VisibleExits:   make(map[string]exit.RoomExit),
		TemporaryExits: make(map[string]exit.TemporaryRoomExit),
		Zone:           zoneName,
		Title:          r.Title,
		Description:    r.GetDescription(),
		UserId:         user.UserId,    // Who is viewing the room
		Character:      user.Character, // The character of the user viewing the room
		RoomSymbol:     roomSymbol,
		RoomLegend:     roomLegend,
		IsDark:         !r.IsLit(),
		IsNight:        gametime.IsNight(),
		TrackingString: ``,
		ShowPvp:        showPvp,
	}

	//
	// Start Room Alerts
	//

	if r.IsBank {
		if user.HasTouchDeck() {
			details.RoomAlerts = append(details.RoomAlerts, AlertBankTouch)
		} else {
			details.RoomAlerts = append(details.RoomAlerts, AlertBank)
		}
	}

	if r.IsStorage {
		if user.HasTouchDeck() {
			details.RoomAlerts = append(details.RoomAlerts, AlertStorageTouch)
		} else {
			details.RoomAlerts = append(details.RoomAlerts, AlertStorage)
		}
	}

	if r.IsCharacterRoom {
		details.RoomAlerts = append(details.RoomAlerts, AlertCharacterRoom)
	}

	if r.RoomId == -1 {
		details.RoomAlerts = append(details.RoomAlerts, AlertStart)
	}

	//
	// End Room Alerts
	//
	// Noun highlighting is universal (2026-06-12). It was formerly gated
	// on the room.nouns role permission or a pet with the SeeNouns condition
	// flag — but the default user role can never hold permissions and no
	// dogmud-world condition carries see-nouns, so the gate made the feature
	// admin-only by accident. Discoverability for everyone beats a
	// vestigial perk.
	//
	// Nouns are lit on each part's unwrapped text (wrapDescriptionParts),
	// before any colour pattern and before the minimap joins the line: a
	// noun the description lacks ("water") otherwise matched inside a map
	// tag's attribute and broke the tag (#455).

	// A mutator's description modifier joins the description BEFORE the
	// wrap, so a long modifier wraps with the rest (#455). Brief mode applies
	// TextReplace mutators then takes the first sentence (#777).
	var descParts []descriptionPart
	if brief {
		descParts = briefDescriptionParts(r, details.Description)
	} else {
		descParts = descriptionWithModifiers(r, details.Description)
	}

	if len(tinymap) > 0 && user.WrapWidth() <= minimapAboveWidth {
		// A phone-width screen has no room for the map beside the prose
		// (owner, 2026-11-10): the map goes above it, at the left edge, and
		// the prose takes the full width. Only telnet reaches here; the web
		// client never draws the minimap (look.go).
		lines := append([]string{}, tinymap[0]...)
		lines = append(lines, wrapDescriptionParts(descParts, user.WrapWidth(), r)...)
		details.Description = strings.Join(lines, "\n")
	} else if len(tinymap) > 0 {
		desclineWidth := user.WrapWidth() - 7 // 7 is the width of the tinymap
		padding := 1
		description := wrapDescriptionParts(descParts, desclineWidth-padding, r)

		for i := 0; i < len(tinymap[0]); i++ {
			if i > len(description)-1 {
				description = append(description, strings.Repeat(` `, desclineWidth))
			}

			padWidth := max(desclineWidth-util.VisibleWidth(description[i]), 0)
			description[i] += strings.Repeat(` `, padWidth) + tinymap[0][i]
		}

		details.Description = strings.Join(description, "\n")
	} else {

		roomDesc := wrapDescriptionParts(descParts, user.WrapWidth(), r)

		details.Description = strings.Join(roomDesc, "\n")
	}

	for mut := range r.ActiveMutators {
		mutSpec := mut.GetSpec()

		if mutSpec.NameModifier != nil {

			if mutSpec.NameModifier.Behavior == mutators.TextPrepend {

				if mutSpec.NameModifier.Text != `` {
					details.Title = colorpatterns.ApplyColorPattern(mutSpec.NameModifier.Text, mutSpec.NameModifier.ColorPattern) + ` ` + details.Title
				}

			} else if mutSpec.NameModifier.Behavior == mutators.TextReplace {

				if mutSpec.NameModifier.Text != `` {
					details.Title = colorpatterns.ApplyColorPattern(mutSpec.NameModifier.Text, mutSpec.NameModifier.ColorPattern)
				} else {
					details.Title = colorpatterns.ApplyColorPattern(details.Title, mutSpec.NameModifier.ColorPattern)
				}

			} else if mutSpec.NameModifier.Behavior == mutators.TextAppend {

				if mutSpec.NameModifier.Text != `` {
					details.Title = details.Title + ` ` + colorpatterns.ApplyColorPattern(mutSpec.NameModifier.Text, mutSpec.NameModifier.ColorPattern)
				}

			}

		}

		// Description modifiers were applied before the wrap; see
		// descriptionWithModifiers.

		// Alert modifiers can only add to the list.
		// No current plans to allow them to overwrite existing alerts.
		if mutSpec.AlertModifier != nil {

			// Bare text; the room template centres it (see AlertBank).
			details.RoomAlerts = append(details.RoomAlerts, colorpatterns.ApplyColorPattern(mutSpec.AlertModifier.Text, mutSpec.AlertModifier.ColorPattern))

		}
	}

	// #283: no health percent in the roster; health is hidden from players.
	nameFlags := []characters.NameRenderFlag{}

	if useShortAdjectives := user.GetConfigOption(`shortadjectives`); useShortAdjectives != nil && useShortAdjectives.(bool) {
		nameFlags = append(nameFlags, characters.RenderShortAdjectives)
	}

	for _, playerId := range r.players {
		if playerId != user.UserId {

			renderFlags := append([]characters.NameRenderFlag{}, nameFlags...)

			player := users.GetByUserId(playerId)
			if player != nil {

				// Sneaking or camo, and the viewer has no see-hidden. One rule,
				// shared with naming a creature (Room.FindByNameSeenBy).
				if !user.Character.Perceives(player.Character) {
					continue
				}

				pName := player.Character.GetPlayerName(user.UserId, renderFlags...)
				playerEntry := pName.String()
				if tag := guilds.TagForUser(playerId); tag != "" {
					playerEntry = fmt.Sprintf(`<ansi fg="cyan">[%s]</ansi> %s`, tag, playerEntry)
				}
				// Chunk 5 (Presence): read AFK status from canonical Presence machine.
				if player.Character != nil && player.Character.Presence != nil {
					if d, ok := player.Character.Presence.AFKData(); ok && d.Manual {
						if d.Message != "" {
							playerEntry += ` <ansi fg="8">(AFK: ` + d.Message + `)</ansi>`
						} else {
							playerEntry += ` <ansi fg="8">(AFK)</ansi>`
						}
					}
				}
				// Chunk 3.3: sleeping suffix
				if player.Character != nil && player.Character.HasConditionFlag(conditions.Sleeping) {
					playerEntry += ` <ansi fg="8">(asleep)</ansi>`
				} else if player.Character != nil && player.Character.IsSitting() {
					// #637: a sitter shows seated; asleep takes precedence.
					playerEntry += ` <ansi fg="8">(sitting)</ansi>`
				}
				details.VisiblePlayers = append(details.VisiblePlayers, playerEntry)
			}
		}
	}

	if user.Character.Pet.Exists() && r.RoomId == user.Character.RoomId {
		details.VisiblePlayers = append(details.VisiblePlayers, fmt.Sprintf(`%s (your pet)`, user.Character.Pet.DisplayName()))
	}

	visibleFriendlyMobs := []string{}

	// Read once: the talk marker below needs it, and so does the roster
	// rewrite after the loop.
	sight := messaging.ParticipantSight(user.Character, r)

	// Duplicate names are numbered among the mobs this viewer perceives, the
	// one count the touch deck's labels share (Room.PerceivedMobOrdinals,
	// D19).
	mobOrdinals := r.PerceivedMobOrdinals(user.Character)

	for idx, mobInstanceId := range r.mobs {
		if mob := mobs.GetInstance(mobInstanceId); mob != nil {

			// Defense-in-depth: a stale listing (mob moved away via schedule/
			// patrol but still listed here) must never render as a ghost.
			// PerceivedMobOrdinals skips the same mobs, so the numbering holds.
			if mob.Character.RoomId != r.RoomId {
				continue
			}

			// Sneaking or camo, and the viewer has no see-hidden.
			if !user.Character.Perceives(&mob.Character) {
				continue
			}

			tmpNameFlags := nameFlags

			mobName := mob.Character.GetMobName(user.UserId, tmpNameFlags...)

			// Check if this mob is targeting one of the player's companions.
			if tgt := mob.Character.CurrentCombatTarget(); mobName.Suffix == `` && tgt.MobInstanceId > 0 {
				if targetMob := mobs.GetInstance(tgt.MobInstanceId); targetMob != nil {
					if targetMob.Character.Charmed != nil && targetMob.Character.Charmed.UserId == user.UserId {
						mobName.Suffix = `aggro`
					}
				}
			}

			// Assign duplicate index when multiple mobs share the same name
			if n := mobOrdinals[mobInstanceId]; n > 0 {
				mobName.DuplicateIndex = n
			}

			if NpcMarker != nil && sight == messaging.SightFull {
				mobName.Marker = NpcMarker(user.UserId, mob)
			}

			// Build the mob name string once, then optionally decorate.
			mobNameStr := mobName.String()

			// Chunk 3.3: sleeping suffix
			if mob.Character.HasConditionFlag(conditions.Sleeping) {
				mobNameStr += ` <ansi fg="8">(asleep)</ansi>`
			} else if mob.Character.IsSitting() {
				// #637: a sitter shows seated; asleep takes precedence.
				mobNameStr += ` <ansi fg="8">(sitting)</ansi>`
			}

			if mob.Character.IsCharmed() {
				visibleFriendlyMobs = append(visibleFriendlyMobs, mobNameStr)
			} else {
				details.VisibleMobs = append(details.VisibleMobs, mobNameStr)
			}
		} else {
			r.mobs = append(r.mobs[:idx], r.mobs[idx+1:]...)
		}
	}

	// Add the friendly mobs to the end
	details.VisibleMobs = append(details.VisibleMobs, visibleFriendlyMobs...)

	// The roster follows the viewer's sight in THIS room (lighting plan 5c).
	// Perceives above only answers hiding; light was never consulted, so a
	// heat-sight caster in a pitch-dark cave read "Also here: Midroad Scout
	// (100%)" while every narrated line about the same scout said "A figure".
	//
	// Shapes: each creature is the same anonymous figure HideNames writes,
	// with no health, shop, guild, AFK or sleep adjective, and all of them in
	// one list, because the template colors mobs and players differently and
	// that color alone would sort them. The count stays. None: nobody is
	// listed. look refuses before it gets here, but who and peering into
	// the next room do not.
	switch sight {
	case messaging.SightShapes:
		figures := make([]string, 0, len(details.VisiblePlayers)+len(details.VisibleMobs))
		for range len(details.VisiblePlayers) + len(details.VisibleMobs) {
			figures = append(figures, messaging.UnseenFigure(messaging.SightShapes))
		}
		details.VisiblePlayers = figures
		details.VisibleMobs = []string{}
	case messaging.SightNone:
		details.VisiblePlayers = []string{}
		details.VisibleMobs = []string{}
	}

	// The exits line lists what the viewer knows of this room's exits, the
	// one rule Room.Info, the maps and the touch buttons read too (KnownExits,
	// #781): a secret exit once found, mutator and temporary exits, and
	// nothing at all in the dark, which ExitsDark tells apart from no exits.
	known := KnownExitsAt(r, user.Character, sight)
	details.ExitsDark = known.Dark
	for _, ke := range known.Exits {
		if ke.Kind == ExitTemporary {
			details.TemporaryExits[ke.Name] = ke.Temp
			continue
		}
		details.VisibleExits[ke.Name] = ke.Exit
	}

	// add any corpses present
	mobCorpses := map[string]int{}
	playerCorpses := map[string]int{}

	for i := range r.Corpses {
		c := &r.Corpses[i] // no copy: a Corpse holds a whole Character
		if !c.Listed() {
			continue
		}

		// Corpses follow the viewer's sight as the roster does (#428, and
		// the ground-listing half of #276). Shapes: one entry per corpse in
		// Corpse.NameAt's hidden form ("corpse of a figure"), the form every
		// corpse line takes for a reader who cannot see clearly, uncolored
		// by kind and never counted by name, so a mob's corpse and a
		// player's read alike. None: no corpses listed.
		switch sight {
		case messaging.SightShapes:
			details.VisibleCorpses = append(details.VisibleCorpses, c.NameAt(messaging.SightShapes))
			continue
		case messaging.SightNone:
			continue
		}

		if c.MobId > 0 {
			mobCorpses[c.Character.Name] = mobCorpses[c.Character.Name] + 1
		}

		if c.UserId > 0 {
			playerCorpses[c.Character.Name] = playerCorpses[c.Character.Name] + 1
		}

	}

	// corpseStem drops the name's own article: "4 Culvert Slime corpses",
	// not "4 A Culvert Slime corpses" (#572).
	for name, qty := range playerCorpses {
		if qty == 1 {
			details.VisibleCorpses = append(details.VisibleCorpses, fmt.Sprintf(`<ansi fg="user-corpse">%s</ansi>`, corpseStem(name)))
		} else {
			details.VisibleCorpses = append(details.VisibleCorpses, fmt.Sprintf(`<ansi fg="user-corpse">%d %ss</ansi>`, qty, corpseStem(name)))
		}
	}

	for name, qty := range mobCorpses {
		if qty == 1 {
			details.VisibleCorpses = append(details.VisibleCorpses, fmt.Sprintf(`<ansi fg="mob-corpse">%s</ansi>`, corpseStem(name)))
		} else {
			details.VisibleCorpses = append(details.VisibleCorpses, fmt.Sprintf(`<ansi fg="mob-corpse">%d %ss</ansi>`, qty, corpseStem(name)))
		}
	}

	if searchMobName := user.Character.GetMiscData(`tracking-mob`); searchMobName != nil {

		// Condition-absent cleanup: if tracking misc data was set but the
		// active-tracking condition expired or was removed, drop the misc
		// data so the render doesn't fire forever.
		if !user.Character.HasCondition(86) {
			user.Character.SetMiscData("tracking-mob", nil)
			user.Character.SetMiscData("tracking-user", nil)
			user.Character.SetMiscData("tracking-display-count", nil)
		} else if searchMobNameStr, ok := searchMobName.(string); ok {

			if r.isInRoom(searchMobNameStr, ``) {

				// Always show when target is found in the room
				details.TrackingString = `Tracking <ansi fg="mobname">` + searchMobNameStr + `</ansi>... They are here!`
				user.Character.RemoveCondition(86)
				user.Character.SetMiscData("tracking-display-count", nil)
				user.Character.SetMiscData("tracking-mob", nil)
				user.Character.SetMiscData("tracking-user", nil)

			} else {

				allNames := []string{}

				for mobInstId := range r.Visitors(VisitorMob) {
					if mob := mobs.GetInstance(mobInstId); mob != nil {
						allNames = append(allNames, mob.Character.Name)
					}
				}

				match, closeMatch := util.FindMatchIn(searchMobNameStr, allNames...)
				if match == `` && closeMatch == `` {

					// Always show when trail is lost
					details.TrackingString = `You lost the trail of <ansi fg="mobname">` + searchMobNameStr + `</ansi>`
					user.Character.RemoveCondition(86)
					user.Character.SetMiscData("tracking-display-count", nil)
					user.Character.SetMiscData("tracking-mob", nil)
					user.Character.SetMiscData("tracking-user", nil)

				} else {

					exitName := r.findMobExit(user.Character, 0, searchMobNameStr)
					if exitName == `` {

						// Always show when trail is lost
						details.TrackingString = `You lost the trail of <ansi fg="username">` + searchMobNameStr + `</ansi>`
						user.Character.RemoveCondition(86)
						user.Character.SetMiscData("tracking-display-count", nil)
						user.Character.SetMiscData("tracking-mob", nil)
						user.Character.SetMiscData("tracking-user", nil)

					} else {

						// Throttle ongoing direction hints to every 3rd room
						trackCount := 0
						if tc := user.Character.GetMiscData("tracking-display-count"); tc != nil {
							if tcInt, ok := tc.(int); ok {
								trackCount = tcInt
							}
						}
						trackCount++
						user.Character.SetMiscData("tracking-display-count", trackCount)
						if trackCount%3 == 1 {
							details.TrackingString = `Tracking <ansi fg="mobname">` + searchMobNameStr + `</ansi>... They went <ansi fg="exit">` + exitName + `</ansi>`
						}
					}

				}
			}
		}

	}

	if searchUserName := user.Character.GetMiscData(`tracking-user`); searchUserName != nil {

		// Condition-absent cleanup: if tracking misc data was set but the
		// active-tracking condition expired or was removed, drop the misc
		// data so the render doesn't fire forever.
		if !user.Character.HasCondition(86) {
			user.Character.SetMiscData("tracking-mob", nil)
			user.Character.SetMiscData("tracking-user", nil)
			user.Character.SetMiscData("tracking-display-count", nil)
		} else if searchUserNameStr, ok := searchUserName.(string); ok {

			if r.isInRoom(``, searchUserNameStr) {

				// Always show when target is found in the room
				details.TrackingString = `Tracking <ansi fg="username">` + searchUserNameStr + `</ansi>... They are here!`
				user.Character.RemoveCondition(86)
				user.Character.SetMiscData("tracking-display-count", nil)
				user.Character.SetMiscData("tracking-mob", nil)
				user.Character.SetMiscData("tracking-user", nil)

			} else {

				allNames := []string{}

				for userId := range r.Visitors(VisitorUser) {
					if u := users.GetByUserId(userId); u != nil {
						allNames = append(allNames, u.Character.Name)
					}
				}

				match, closeMatch := util.FindMatchIn(searchUserNameStr, allNames...)
				if match == `` && closeMatch == `` {

					// Always show when trail is lost
					details.TrackingString = `You lost the trail of <ansi fg="username">` + searchUserNameStr + `</ansi>`
					user.Character.RemoveCondition(86)
					user.Character.SetMiscData("tracking-display-count", nil)
					user.Character.SetMiscData("tracking-mob", nil)
					user.Character.SetMiscData("tracking-user", nil)

				} else {

					exitName := r.findUserExit(user.Character, 0, searchUserNameStr)
					if exitName == `` {

						// Always show when trail is lost
						details.TrackingString = `You lost the trail of <ansi fg="username">` + searchUserNameStr + `</ansi>`
						user.Character.RemoveCondition(86)
						user.Character.SetMiscData("tracking-display-count", nil)
						user.Character.SetMiscData("tracking-mob", nil)
						user.Character.SetMiscData("tracking-user", nil)

					} else {

						// Throttle ongoing direction hints to every 3rd room
						trackCount := 0
						if tc := user.Character.GetMiscData("tracking-display-count"); tc != nil {
							if tcInt, ok := tc.(int); ok {
								trackCount = tcInt
							}
						}
						trackCount++
						user.Character.SetMiscData("tracking-display-count", trackCount)
						if trackCount%3 == 1 {
							details.TrackingString = `Tracking <ansi fg="username">` + searchUserNameStr + `</ansi>... They went <ansi fg="exit">` + exitName + `</ansi>`
						}
					}

				}
			}

		}
	}

	return details

}

// descriptionPart is one block of a room description: the room's own text
// or a mutator's description modifier, with the colour pattern to apply
// after it is wrapped.
type descriptionPart struct {
	text         string
	colorPattern string
}

// descriptionWithModifiers applies every active mutator's description
// modifier (prepend, append or replace) to the room's description, as
// parts still to be wrapped. GetDetails used to add them after the wrap,
// so a long modifier printed as one unwrapped line (#455). A replace with
// no text recolours every part that has no pattern of its own yet, as the
// old in-place ApplyColorPattern left already coloured text alone.
func descriptionWithModifiers(r *Room, description string) []descriptionPart {
	parts := []descriptionPart{{text: description}}
	for mut := range r.ActiveMutators {
		mutSpec := mut.GetSpec()
		if mutSpec == nil || mutSpec.DescriptionModifier == nil {
			continue
		}
		mod := mutSpec.DescriptionModifier
		switch mod.Behavior {
		case mutators.TextPrepend:
			if mod.Text != `` {
				parts = append([]descriptionPart{{text: mod.Text, colorPattern: mod.ColorPattern}}, parts...)
			}
		case mutators.TextReplace:
			if mod.Text != `` {
				parts = []descriptionPart{{text: mod.Text, colorPattern: mod.ColorPattern}}
				continue
			}
			for i := range parts {
				if parts[i].colorPattern == `` {
					parts[i].colorPattern = mod.ColorPattern
				}
			}
		case mutators.TextAppend:
			if mod.Text != `` {
				parts = append(parts, descriptionPart{text: mod.Text, colorPattern: mod.ColorPattern})
			}
		}
	}
	return parts
}

// briefDescriptionParts builds the single-part brief description for
// GetDetailsBrief (#777): applies any TextReplace mutator first, then extracts
// the first sentence (omitting TextPrepend/TextAppend prose modifiers).
func briefDescriptionParts(r *Room, description string) []descriptionPart {
	part := descriptionPart{text: description}
	for mut := range r.ActiveMutators {
		mutSpec := mut.GetSpec()
		if mutSpec == nil || mutSpec.DescriptionModifier == nil {
			continue
		}
		mod := mutSpec.DescriptionModifier
		if mod.Behavior == mutators.TextReplace {
			if mod.Text != `` {
				part = descriptionPart{text: mod.Text, colorPattern: mod.ColorPattern}
			} else if part.colorPattern == `` {
				part.colorPattern = mod.ColorPattern
			}
		}
	}
	part.text = FirstSentence(part.text)
	return []descriptionPart{part}
}

// wrapDescriptionParts lights each part's nouns on its unwrapped text
// (r.HighlightText, the one highlighter), wraps it via messaging.WrapAnsi
// (which closes and reopens nested <ansi> tags across folds and keeps
// contractions/accents intact, #1012), then colours each line.
// ApplyColorPattern leaves whole noun tags alone, so a noun keeps its
// highlight in the description and in any modifier, coloured or not (#455).
func wrapDescriptionParts(parts []descriptionPart, width int, r *Room) []string {
	var lines []string
	for _, p := range parts {
		wrapped := messaging.WrapAnsi(r.HighlightText(p.text), width)
		if wrapped == `` {
			continue
		}
		for line := range strings.SplitSeq(wrapped, "\n") {
			lines = append(lines, colorpatterns.ApplyColorPattern(line, p.colorPattern))
		}
	}
	return lines
}
