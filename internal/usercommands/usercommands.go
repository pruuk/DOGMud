package usercommands

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/behaviortree"
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/keywords"
	"github.com/GoMudEngine/GoMud/internal/lightnotice"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mudlog"
	"github.com/GoMudEngine/GoMud/internal/questengine"
	"github.com/GoMudEngine/GoMud/internal/quests"
	"github.com/GoMudEngine/GoMud/internal/refusal"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/spells"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/activity"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/GoMud/internal/util"
)

type CommandHelpItem struct {
	Command   string
	Type      string // command/skill
	Category  string
	AdminOnly bool
}

type CommandAccess struct {
	Func              UserCommand
	AllowedWhenDowned bool
	AllowedInCombat   bool
	AdminOnly         bool
}

// Signature of user command
type UserCommand func(rest string, user *users.UserRecord, room *rooms.Room, flags events.EventFlag) (bool, error)

type FunctionExporter interface {
	GetExportedFunction(funcName string) (any, bool)
}

func AddFunctionExporter(f FunctionExporter) {
	functionExporters = append(functionExporters, f)
}

var (
	functionExporters = []FunctionExporter{}

	// keepsSleep names the registered commands that do NOT run the
	// dispatcher's cancel-on-action wake (CancelConditionsWithFlag(
	// CancelOnAction) in TryCommand), keyed by the command after alias
	// expansion. Owner ruling 2026-10-19: a sleeping player who types sit or
	// rest stays asleep and is told to type 'wake' (actions.SitRefuseAsleep);
	// without this exemption the wake would run first and that refusal could
	// never be reached. Keep it to sit and rest (one command under two names,
	// as for mobs, owner 2026-11-07): every other command still wakes a sleeper.
	keepsSleep = map[string]bool{
		`sit`:  true,
		`rest`: true,
	}

	userCommands map[string]CommandAccess = map[string]CommandAccess{
		`alias`:           {Alias, true, true, false},
		`afk`:             {AFK, true, true, false},
		`appraise`:        {Appraise, false, true, false},
		`ask`:             {Ask, false, true, false},
		`assess`:          {Assess, false, true, false},
		`assist`:          {Assist, false, true, false},
		`attack`:          {Attack, false, true, false},
		`ai-flag`:         {AiFlag, true, true, true},      // Admin only
		`copyover`:        {Copyover, true, true, true},    // Admin only — live server restart
		`ai-list`:         {AiList, true, true, true},      // Admin only
		`badcommands`:     {BadCommands, true, true, true}, // Admin only
		`bash`:            {Bash, false, true, false},
		`bauble`:          {Bauble, true, true, true}, // Admin only: bauble catalog (docs/baubles)
		`bug`:             {Bug, true, true, false},
		`biome`:           {Biome, true, true, false},
		`ban`:             {Ban, true, true, true},       // Admin only — account/IP ban
		`boot`:            {Boot, true, true, true},      // Admin only — force-disconnect a player by name
		`unban`:           {Unban, true, true, true},     // Admin only — lift a ban
		`broadcast`:       {Broadcast, true, true, true}, // Admin only: an announcement to everyone (owner 2026-11-07)
		`chat`:            {Chat, true, true, false},
		`newbie`:          {Newbie, true, true, false},
		`trade`:           {Trade, true, true, false},
		`channels`:        {Channels, true, true, false},
		`character`:       {Character, true, true, false},
		`bank`:            {Bank, false, true, false},
		`build`:           {Build, false, true, true},        // Admin only
		`setcondition`:    {SetCondition, false, true, true}, // Admin only
		`earnmutation`:    {EarnMutation, false, true, true}, // Admin only
		`buy`:             {Buy, false, true, false},
		`caravan`:         {Caravan, true, true, true}, // Admin only
		`cancel`:          {Cancel, true, true, false},
		`cartcheck`:       {CartCheck, true, true, true}, // Admin only
		`cast`:            {Cast, false, true, false},
		`combatstats`:     {CombatStats, true, true, true}, // Admin only
		`craft`:           {Craft, false, false, false},    // Can't start crafting in combat
		`crime`:           {Crime, true, true, true},       // Admin only
		`cooldowns`:       {Cooldowns, true, true, false},
		`command`:         {Command, false, true, true}, // Admin only
		`conditions`:      {Conditions, true, true, false},
		`companion`:       {Companion, true, true, false},
		`companions`:      {Companion, true, true, false},
		`consider`:        {Consider, true, true, false},
		`deafen`:          {Deafen, true, true, true},   // Admin only
		`devtool`:         {Devtool, false, true, true}, // Admin only
		`default`:         {Default, false, true, false},
		`deletecharacter`: {DeleteCharacter, false, false, false}, // Player account deletion
		`defuse`:          {Defuse, false, true, false},
		`disenchant`:      {Disenchant, false, false, false}, // Can't disenchant in combat
		`dismiss`:         {Dismiss, false, false, false},    // Asks first, and no prompt opens in a fight (owner 2026-12-12)
		`drop`:            {Drop, true, false, false},        // Can't drop items in combat
		`drink`:           {Drink, true, true, false},
		`eat`:             {Eat, true, true, false},
		`emote`:           {Emote, true, true, false},
		`equip`:           {Equip, false, false, false}, // Can't equip in combat
		`faction`:         {Faction, true, true, true},  // Admin only
		`fact`:            {Fact, true, true, true},     // Admin only
		`fine`:            {Fine, true, false, false},
		`payfine`:         {PayFine, true, false, false},
		`flee`:            {Flee, false, true, false},
		`forage`:          {Forage, false, false, false}, // Can't forage in combat
		`gearup`:          {Gearup, false, false, false}, // Can't equip in combat
		`get`:             {Get, false, true, false},     // Pick up allowed in combat — wandering mobs can loot your kills otherwise
		`give`:            {Give, false, true, false},
		`go`:              {Go, false, true, false},
		`goal`:            {Goal, true, true, true}, // Admin only
		`grapple`:         {Grapple, false, true, false},
		`venom-coat`:      {VenomCoat, false, true, false},
		`cocoon`:          {Cocoon, false, true, false},
		`help`:            {Help, true, true, false},
		`hint`:            {Hint, true, true, false},
		`hood`:            {Hood, false, true, false},
		`keyring`:         {KeyRing, true, true, false},
		`kick`:            {Kick, false, true, false},
		`stomp`:           {Kick, false, true, false},
		`knee`:            {Kick, false, true, false},
		`killstats`:       {Killstats, true, true, false},
		`bounty`:          {Bounty, true, true, false},   // list/show for all; declare/withdraw/prune-expired admin-gated inside handler
		`knowledge`:       {Knowledge, true, true, true}, // Admin only
		`history`:         {History, true, true, false},
		`inbox`:           {Inbox, true, true, false},
		`achievements`:    {Achievements, true, true, false},
		`guild`:           {Guild, true, true, false},
		`gc`:              {Gc, true, true, false},
		`mail`:            {Mail, false, false, false},
		`inventory`:       {Inventory, true, true, false},
		`item`:            {Item, true, true, true}, // Admin only
		`title`:           {Title, true, true, false},
		`list`:            {List, false, true, false},
		`locate`:          {Locate, true, true, true}, // Admin only
		`lock`:            {Lock, false, true, false},
		`look`:            {Look, true, true, false},
		`loot`:            {Loot, false, true, false}, // Loot allowed in combat — wandering mobs can loot your kills otherwise
		`map`:             {Map, false, true, false},
		`macros`:          {Macros, true, true, false},
		`mob`:             {Mob, true, true, true},    // Admin only
		`modify`:          {Modify, true, true, true}, // Admin only
		`motd`:            {Motd, true, true, false},
		`mudmail`:         {Mudmail, true, true, true}, // Admin only
		`mute`:            {Mute, true, true, true},
		`mutations`:       {Mutations, true, true, false},
		`noop`:            {Noop, true, true, false},
		`offer`:           {Offer, false, true, false},
		`online`:          {Online, true, true, false},
		`opinion`:         {Opinion, true, true, true}, // Admin only
		`party`:           {Party, true, true, false},
		`password`:        {Password, true, true, false},
		`paz`:             {Paz, true, true, true}, // Admin only
		`pet`:             {Pet, false, true, false},
		`pets`:            {Pets, true, true, false},
		`petition`:        {Petition, true, true, false}, // Player — contact staff into the moderation queue
		`petitions`:       {Petitions, true, true, true}, // Admin only — review the petition queue
		`picklock`:        {Picklock, false, true, false},
		`steal`:           {Steal, false, true, false},
		`plant`:           {Plant, false, true, false},
		`prepare`:         {Prepare, true, true, true}, // Admin only
		`print`:           {Print, true, true, false},
		`printline`:       {PrintLine, true, true, false},
		`put`:             {Put, false, false, false}, // Can't manipulate containers in combat
		`pvp`:             {Pvp, true, true, false},
		`quaff`:           {Quaff, true, true, false},
		`quests`:          {Quests, true, true, false},
		`quit`:            {Quit, true, true, false},
		`questdebug`:      {QuestDebug, false, true, true}, // Admin only
		`questtoken`:      {QuestToken, false, true, true}, // Admin only
		`drain`:           {Drain, false, true, false},
		`gore`:            {Gore, false, true, false},
		`maul`:            {Maul, false, true, false},
		`throttle`:        {Throttle, false, true, false},
		`pounce`:          {Pounce, false, true, false},
		`rake`:            {Rake, false, true, false},
		`read`:            {Read, false, true, false},
		`refine`:          {Refine, false, false, false},    // Can't refine in combat
		`reload`:          {Reload, false, true, false},     // Admin: data-file reload. Dispatchable by anyone on purpose, so a player typing it from muscle memory is redirected to `fire` rather than refused.
		`relationship`:    {Relationship, true, true, true}, // Admin only
		`rep`:             {Report, true, true, false},
		`reply`:           {Reply, true, true, false},
		`remove`:          {Remove, false, false, false}, // Can't remove equipment in combat
		`report`:          {Report, true, true, false},
		`rename`:          {RenameSelf, false, true, false}, // Player rename — cooldown-gated
		`renameitem`:      {Rename, false, true, true},      // Admin only — renames an item in inventory
		`redescribe`:      {Redescribe, false, true, true},  // Admin only
		`room`:            {Room, false, true, true},        // Admin only
		`save`:            {Save, true, true, false},
		`salvage`:         {Salvage, false, false, false}, // Can't salvage in combat
		`say`:             {Say, true, true, false},
		`scan`:            {Scan, false, true, false},
		`search`:          {Search, false, true, false},
		`sell`:            {Sell, false, true, false},
		`server`:          {Server, false, true, true}, // Admin only
		`set`:             {Set, true, true, false},
		`setdesc`:         {SetDesc, true, true, false},
		`sethome`:         {SetHome, true, true, false},
		`setmotd`:         {SetMotd, true, true, true}, // Admin only
		`share`:           {Share, false, true, false},
		`fire`:            {Fire, false, true, false},
		`shout`:           {Shout, true, true, false},
		`show`:            {Show, true, true, false},
		`skills`:          {Skills, true, true, false},
		`skillset`:        {Skillset, false, true, true}, // Admin only
		`shadow`:          {Shadow, false, false, false},
		`follow`:          {Follow, true, false, false},
		`sneak`:           {Sneak, false, false, false}, // Can't sneak in combat
		`spawn`:           {Spawn, false, true, true},   // Admin only
		`spell`:           {Spell, true, true, true},    // Admin only
		`spells`:          {Spells, true, true, false},
		`sort`:            {Sort, false, false, false},  // Can't sort items in combat
		`stash`:           {Stash, false, false, false}, // Can't manipulate stash in combat
		`status`:          {Status, true, true, false},
		`sit`:             {Sit, false, false, false},   // can't sit in combat (#637)
		`rest`:            {Sit, false, false, false},   // the same command as sit, for players and mobs alike (owner 2026-11-07)
		`sleep`:           {Sleep, false, false, false}, // Can't sleep in combat (actions.Sleep enforces)
		`wake`:            {Wake, false, false, false},  // wake <name> (owner 2026-11-07)
		`stand`:           {Stand, true, true, false},   // Can stand when downed
		`suggest`:         {Suggest, true, true, false},
		`storage`:         {Storage, false, false, false}, // Can't manipulate storage in combat
		`stow`:            {Stow, false, false, false},    // Can't manipulate storage in combat
		`syslogs`:         {SysLogs, true, true, true},    // Admin only
		`talk`:            {Talk, false, true, false},
		`target`:          {Target, false, true, false},
		`teleport`:        {Teleport, true, true, true}, // Admin only
		`throw`:           {Throw, false, true, false},
		`track`:           {Track, false, true, false},
		`taunt`:           {Taunt, false, true, false},
		`trip`:            {Trip, false, true, false},
		`warcry`:          {Warcry, false, true, false},
		`rally`:           {Rally, false, true, false},
		`tailsweep`:       {Trip, false, true, false},
		`unhood`:          {Unhood, false, true, false},
		`unlock`:          {Unlock, false, true, false},
		`undeafen`:        {UnDeafen, true, true, true}, // Admin only
		`unmute`:          {UnMute, true, true, true},   // Admin only
		`use`:             {Use, false, true, false},
		`whisper`:         {Whisper, true, true, false},
		`zap`:             {Zap, true, true, true},   // Admin only
		`zone`:            {Zone, false, true, true}, // Admin only
		// Special command only used upon creating a new account
		`start`:     {Start, false, true, false},
		`zombieact`: {ZombieAct, false, true, false},
		// `portalstake` (hidden, #375 R14) registers in portalstake.go's
		// init: its handler reads this map, which a literal entry here
		// would make an initialization cycle.
	}

	selfKeywords = []string{
		`me`,
		`self`,
		`myself`,
	}
)

func GetExportedFunction(fName string) (any, bool) {
	for _, x := range functionExporters {
		if f, ok := x.GetExportedFunction(fName); ok {
			return f, ok
		}
	}
	return nil, false
}

// Returns a list of close match commands
func GetCmdSuggestions(text string, includeAdmin bool) []string {

	text = strings.ToLower(text)

	results := []string{}

	for _, info := range keywords.GetAllHelpTopicInfo() {
		if info.AdminOnly && !includeAdmin {
			continue
		}

		testCmd := strings.ToLower(info.Command)
		if testCmd != text && strings.HasPrefix(testCmd, text) {
			results = append(results, info.Command[len(text):])
		}
	}

	for alias, targetCmd := range keywords.GetAllCommandAliases() {
		if !includeAdmin && IsAdminCommand(targetCmd) {
			continue
		}

		testCmd := strings.ToLower(alias)
		if testCmd != text && strings.HasPrefix(testCmd, text) {
			results = append(results, alias[len(text):])
		}
	}

	return results
}

func GetHelpSuggestions(text string, includeAdmin bool) []string {

	results := []string{}

	for _, cmd := range keywords.GetAllHelpTopics() {
		testCmd := strings.ToLower(cmd)
		if testCmd != text && strings.HasPrefix(testCmd, text) {
			results = append(results, cmd[len(text):])
		}
	}

	for alias := range keywords.GetAllHelpAliases() {
		testCmd := strings.ToLower(alias)
		if testCmd != text && strings.HasPrefix(testCmd, text) {
			results = append(results, alias[len(text):])
		}
	}

	return results
}

func TryCommand(cmd string, rest string, userId int, flags events.EventFlag) (bool, error) {

	// Load user early so we can resolve user aliases before room scripts
	user := users.GetByUserId(userId)
	if user == nil {
		return false, fmt.Errorf(`user %d not found`, userId)
	}

	// Tell the player about any light crossing since they last acted, before
	// this command's own output. It runs before scripts, behaviour trees and
	// quest intercepts so an intercepted command still gets it. A party
	// member's follow step skips it: the light that just left was the
	// leader's, and the member walks on with it (#620).
	if !flags.Has(events.CmdFollowStep) {
		lightnotice.Check(user, lightnotice.TriggerCommand)
	}

	// Do not allow scripts to intercept server commands
	if cmd != `server` {

		// Resolve system aliases (e.g., n→north) and user aliases (e.g.,
		// cs→cast conviction-spike) so room scripts see the actual command,
		// not the alias. Shared with the client action-readiness probe
		// (internal/actions.ActionReadiness) via actions.ExpandAliases so the
		// two paths cannot drift apart on which verb a command resolves to.
		cmd, rest = actions.ExpandAliases(cmd, rest, commandAliasFor(user, flags))
		alias := cmd

		skipScript := flags.Has(events.CmdSkipScripts)
		if info, ok := userCommands[alias]; ok && info.AdminOnly {
			skipScript = true
		}

		// Room behavior tree: check before room scripts and command dispatch
		if !skipScript {
			if behaviortree.TryRoomBehavior(user.Character.RoomId, behaviortree.EventContext{
				EventType: "room_command",
				UserId:    user.UserId,
				RoomId:    user.Character.RoomId,
				Command:   cmd,
				Rest:      rest,
			}) {
				return true, nil // room tree intercepted the command
			}
		}

		// Quest engine: look_at for the look family (#375 phase 3a, owner
		// ruling 5: look and search are the only interaction verbs; l,
		// examine and exam expand to look before this runs). read raises it
		// itself when nothing carried matches, and search raises search_at
		// after the search runs (skill.search.go), so a cooldown refusal
		// sends nothing.
		if !skipScript && alias == `look` {
			if room := rooms.LoadRoom(user.Character.RoomId); room != nil {
				lookedAt := rooms.TrimLookFiller(strings.TrimSpace(rest))
				if notifyRoomFeature(user, room, quests.EventLookAt, lookedAt, room.NounNamedBy(lookedAt)) {
					return true, nil
				}
			}
		}

	}

	userDisabled := false

	room := rooms.LoadRoom(user.Character.RoomId)
	if room == nil {
		return false, fmt.Errorf(`room %d not found`, user.Character.RoomId)
	}

	rest = strings.TrimSpace(rest)

	// Figure out whether it was an exit entered
	exitName, _ := room.FindKnownExitByName(user.Character, cmd)
	if exitName != `` {
		rest = cmd
		cmd = "go"
	} else {

		userDisabled = user.Character.IsDisabled()

	}

	// Cancel any conditions they have that get cancelled based on them doing
	// anything at all, except for the commands keepsSleep exempts.
	if !keepsSleep[cmd] {
		wakeOnAction(user)
		user.Character.CancelConditionsWithFlag(conditions.CancelOnAction)
	}

	// Fold-casting intercept: while holding folds, most action commands are blocked.
	// Informational commands (AllowedWhenDowned=true) pass through.
	// 'cancel' always allowed (to stop casting).
	// 'flee' clears the cast only when there is a live combat to flee. An
	// out-of-combat rejection must not destroy an otherwise valid pending cast.
	if user.Character.Activity != nil && user.Character.Activity.IsCasting() {
		if cmd == `flee` && user.Character.IsInCombat() {
			_ = user.Character.Activity.TransitionToFree(state.TransitionReason{
				Trigger: activity.TriggerCastCancel,
				Actor:   state.ActorRef{UserId: user.UserId},
			})
			user.SendText(messaging.CategorySpellDisruption,
				`<ansi fg="cyan">You lose your concentration as you flee!</ansi>`)
			// Seen by sight, heard by a reader who sees nothing, in the
			// shared spell-disruption wording (#242, owner ruling R4).
			// A hidden caster (an admin's setcondition 9 mid-fight) reads
			// "Something", as the mob flee line and the hooks lines do.
			subject := `<ansi fg="username">` + user.Character.Name + `</ansi>`
			if user.Character.IsHidden() {
				subject = messaging.HideNames(subject, []string{user.Character.Name}, messaging.SightNone)
			}
			room.SendTextVisualWithAudio(messaging.CategorySpellDisruption,
				subject+"'s concentration breaks.", messaging.SoundChantBreaksOff, user.UserId)
			// Fall through — let the flee command execute normally
		} else if cmd != `cancel` && cmd != `flee` {
			if cmdInfo, hasCmdInfo := userCommands[cmd]; !hasCmdInfo || !cmdInfo.AllowedWhenDowned {
				refusal.WhileBusy(user, "do that")
				return true, nil
			}
		}
	}

	// Experimental, not sure if will have unexpected consequences.
	// Turn keywords for targetting self into actual string of self
	if cmd == `look` || cmd == `cast` {
		for _, selfWord := range selfKeywords {
			wordLen := len(selfWord)
			if rest == selfWord {
				rest = user.Character.Name
				break
			} else if len(rest) >= wordLen+1 && rest[len(rest)-(wordLen+1):] == ` `+selfWord {
				rest = rest[:len(rest)-(wordLen+1)] + ` ` + user.Character.Name
				break
			}
		}
	}

	// Chunk 5 (Presence): any non-`afk` command wakes Idle/AFK back to
	// Active and (if previously manual-AFK) sends the "no longer AFK"
	// notice. The `afk` command itself toggles state via its own handler;
	// exempting it here prevents the double-message bug where the wake
	// fires the clear-message and then `afk` sets the state right back.
	if cmd != "afk" {
		user.WakePresence()
	}

	if user.HasPlaintextPassword() && cmd != `password` {
		user.SendText(messaging.CategoryRefusal, `<ansi fg="alert-5">You must change your password before doing anything else.</ansi>`)
		user.SendText(messaging.CategoryRefusal, `<ansi fg="yellow">Type <ansi fg="yellow-bold">password</ansi> to set a new password.</ansi>`)
		return true, nil
	}

	if cmdInfo, ok := userCommands[cmd]; ok {

		if !cmdInfo.AllowedWhenDowned {

			// If dead (Health<=0, awaiting the respawn sweep), prevent it
			// (unless admin). AllowedWhenDowned is the legacy field name for
			// "may be run while dead" — there is no "downed but alive" state.
			if userDisabled && !cmdInfo.AdminOnly {
				user.SendText(messaging.CategoryRefusal, "You can't do that while you're dead. Hold on; you'll be pulled back to safety.")
				return true, nil
			}

			// Disabled input affects commands which can't be performed while dead.
			if user.InputBlocked() {
				return true, nil
			}
		}

		// Check if command is allowed during combat
		if !cmdInfo.AllowedInCombat {
			// If in combat, prevent it (unless admin)
			if user.Character.IsInCombat() && !cmdInfo.AdminOnly {
				refusal.WhileFighting(user, "do that")
				return true, nil
			}
		}

		if !cmdInfo.AdminOnly || mayRunAdminCommand(user, cmd) {

			start := time.Now()
			defer func() {
				util.TrackTime(`usr-cmd[`+cmd+`]`, time.Since(start).Seconds())
			}()

			if cmdInfo.AdminOnly {
				mudlog.Info("Admin Command", "cmd", cmd, "rest", rest, "userId", user.UserId)
			}

			// Run the command here
			handled, err := cmdInfo.Func(rest, user, room, flags)
			// Quest engine: non-intercepting "command_issued" — the player typed
			// this command (distinct from the action-success "command" event).
			// Lets any quest gate a step on a command without instrumenting each
			// handler. Fire only on a clean dispatch; ignore the result (the
			// command already ran — this never intercepts).
			if handled && err == nil {
				// Match the TEMPLATE id for an ephemeral room so room-scoped
				// command triggers work in the tutorial/dungeon instances
				// (OriginalRoomId is a no-op for normal rooms); the bridge keeps
				// the real id for mob/exit resolution.
				matchRoom, _ := rooms.OriginalRoomId(room.RoomId)
				bridge := questengine.NewGameBridge(user, room.RoomId)
				questengine.GetEngine().Notify("command_issued", questengine.EventDetails{
					UserId:   user.UserId,
					RoomId:   matchRoom,
					Command:  cmd,
					Noun:     strings.ToLower(rest),
					RoomNoun: room.NounNamedBy(rest),
				}, bridge, bridge)
			}
			return handled, err

		}
	}

	switch fallbackRoute(user, room, cmd) {
	case routeEmote:
		handled, err := Emote(cmd, user, room, flags)
		return handled, err
	case routeSpell:
		castCmd := cmd
		if len(rest) > 0 {
			castCmd += ` ` + rest
		}
		return Cast(castCmd, user, room, flags)
	}

	// "go" attempt
	start := time.Now()
	defer func() {
		util.TrackTime(`usr-cmd[go]`, time.Since(start).Seconds())
	}()

	if handled, err := Go(cmd, user, room, flags); handled {
		return handled, err
	}
	// end "go" attempt

	// No command runs this. When the words after it name a feature of the
	// room ("pry floorboard"), point at the two verbs that work on features
	// instead of the "not recognized" line (#375 phase 3a).
	if noun := featureNamedBy(user, room, rest); noun != `` {
		user.SendText(messaging.CategoryUsage, InteractNudgeText(noun))
		return true, nil
	}

	return false, nil
}

// notifyRoomFeature raises a room feature event (quests.EventLookAt or
// quests.EventSearchAt), matched on the template room
// (rooms.OriginalRoomId, as command_issued is) so a trigger fires inside an
// instance; the bridge keeps the real room. It reports whether a trigger
// handled the event.
func notifyRoomFeature(user *users.UserRecord, room *rooms.Room, event, typed, roomNoun string) bool {
	matchRoom, _ := rooms.OriginalRoomId(room.RoomId)
	bridge := questengine.NewGameBridge(user, room.RoomId)
	return questengine.GetEngine().Notify(event, questengine.EventDetails{
		UserId:   user.UserId,
		RoomId:   matchRoom,
		Noun:     strings.ToLower(strings.TrimSpace(typed)),
		RoomNoun: roomNoun,
	}, bridge, bridge).Handled
}

// featureNamedBy returns the key of the room feature typed names, in look's
// order: a room noun or a hidden noun this character has already discovered,
// named in full (rooms.Room.NounNamedInFull; visible before hidden, and an
// undiscovered one is never confirmed), then a room noun every typed word
// names (NounNamedBy). "" when it names none. It stays strict, unlike look's
// lenient FindLookNoun: it answers an unknown verb's whole rest, so a
// sentence must name nothing.
func featureNamedBy(user *users.UserRecord, room *rooms.Room, typed string) string {
	if key, _, _, ok := room.NounNamedInFull(user.Character, typed); ok {
		return key
	}
	return room.NounNamedBy(typed)
}

// InteractNudgeText answers an unknown verb typed at a room feature: look
// and search are the only verbs that work on one (owner ruling 5).
func InteractNudgeText(noun string) string {
	noun = util.EscapeAnsiTags(noun)
	return `Try <ansi fg="command">look ` + noun + `</ansi> or <ansi fg="command">search ` + noun + `</ansi>.`
}

// commandRoute is the branch TryCommand takes for a command that is not a
// registered command the player may run.
type commandRoute int

const (
	routeUnknown commandRoute = iota // "not recognized"
	routeEmote                       // an emote alias ("smile")
	routeSpell                       // a known spell typed by name
	routeGo                          // an exit or a compass direction (the "go" attempt)
)

// fallbackRoute names TryCommand's branch after the registry, in its order:
// emote, spell, then the go attempt. TryCommand dispatches on it and
// isKnownCommandLine reads it, so the two cannot drift.
func fallbackRoute(user *users.UserRecord, room *rooms.Room, cmd string) commandRoute {
	if _, ok := actions.EmoteAliases[cmd]; ok {
		return routeEmote
	}
	if spellId := spells.ResolveSpellId(cmd); spellId != "" && user.Character.HasSpell(spellId) {
		return routeSpell
	}
	if (room != nil && actions.FindKnownExit(room, user.Character, cmd).Found) || actions.IsCompassDirection(cmd) {
		return routeGo
	}
	return routeUnknown
}

// commandAliasFor is the player-alias lookup TryCommand expands a line with:
// the player's own aliases, except for a line a touch button sent
// (events.CmdButton), which runs as the server built it (touch arc spec 3,
// section 6: a player's alias named like a button's verb never runs from a
// tap). System aliases apply either way (actions.ExpandAliases).
func commandAliasFor(user *users.UserRecord, flags events.EventFlag) func(string) string {
	if flags.Has(events.CmdButton) {
		return nil
	}
	return user.TryCommandAlias
}

// isKnownCommandLine reports whether TryCommand would run line as typed:
// split as the input loop splits it (SplitInput), aliases expanded, then a
// registered command the player may run, an emote, a known spell, an exit
// or a compass direction. Room-tree and quest intercepts are not counted.
func isKnownCommandLine(user *users.UserRecord, room *rooms.Room, line string) bool {
	return knownLine(user, room, line, 0)
}

// isKnownButtonLine is isKnownCommandLine for a line a touch button sends:
// TryCommand runs it with events.CmdButton, so the player's aliases are not
// expanded (guards 1 and 6 of the touch arc).
func isKnownButtonLine(user *users.UserRecord, room *rooms.Room, line string) bool {
	return knownLine(user, room, line, events.CmdButton)
}

// knownLine is the check behind both, with the alias rule flags give.
func knownLine(user *users.UserRecord, room *rooms.Room, line string, flags events.EventFlag) bool {
	verb, rest := SplitInput(strings.TrimSpace(line))
	if verb == `` {
		return false
	}
	cmd, _ := actions.ExpandAliases(verb, rest, commandAliasFor(user, flags))
	if info, ok := userCommands[cmd]; ok && cmd != behaviortree.PortalStakeCommand {
		if !info.AdminOnly || mayRunAdminCommand(user, cmd) {
			return true
		}
	}
	return fallbackRoute(user, room, cmd) != routeUnknown
}

// SplitInput splits a typed line into its command and the rest, as the
// input loop does: the say and broadcast shortcuts ('.hello', '`hello')
// take a space after the mark, and a command followed by a space is
// lowercased (TryCommand lowercases through alias expansion either way).
func SplitInput(inputText string) (command string, rest string) {
	if len(inputText) > 1 {
		if inputText[0] == '`' || inputText[0] == '.' {
			inputText = fmt.Sprintf(`%s %s`, string(inputText[0]), inputText[1:])
		}
	}
	if index := strings.Index(inputText, " "); index != -1 {
		return strings.ToLower(inputText[0:index]), inputText[index+1:]
	}
	return inputText, ``
}

// GetAllUserCommands returns the names of all registered user commands.
func GetAllUserCommands() []string {
	result := []string{}
	for cmd := range userCommands {
		result = append(result, cmd)
	}
	return result
}

// IsAdminCommand reports whether the named command is admin-only.
func IsAdminCommand(cmd string) bool {
	if info, ok := userCommands[cmd]; ok {
		return info.AdminOnly
	}
	return false
}

// subKeyGatedCommands names the admin commands whose handlers check a role
// sub-key (`room.info`, `teleport.roomid`) on every path that acts, so a
// role holding only some of those sub-keys may reach the command and be
// refused inside it. A command belongs here only when every path through
// its handler that reads or changes game state checks a key at or below the
// command's own name; any other admin command needs its own key or a parent.
var subKeyGatedCommands = map[string]bool{
	`item`:     true,
	`mob`:      true,
	`modify`:   true,
	`room`:     true,
	`spell`:    true,
	`teleport`: true,
}

// mayRunAdminCommand reports whether the user's role reaches the admin
// command cmd: the role covers cmd itself, or cmd is in subKeyGatedCommands
// and the role holds a key below it. The command dispatcher, the help index
// and admin help all ask this, so a player sees help for exactly the admin
// commands they can reach.
func mayRunAdminCommand(user *users.UserRecord, cmd string) bool {
	if user.HasRolePermission(cmd, true) {
		return true
	}
	return subKeyGatedCommands[cmd] && user.HasRolePermissionBelow(cmd)
}

// GetCommandRegistry returns a snapshot of all registered commands for external use.
// Callers should filter AdminOnly entries as appropriate.
func GetCommandRegistry() map[string]CommandAccess {
	snapshot := make(map[string]CommandAccess, len(userCommands))
	maps.Copy(snapshot, userCommands)
	return snapshot
}

// Register mob commands from outside of the package
func RegisterCommand(command string, handlerFunc UserCommand, disabledWhenDowned bool, allowedInCombat bool, isAdminOnly bool) {
	userCommands[command] = CommandAccess{
		handlerFunc,
		disabledWhenDowned,
		allowedInCombat,
		isAdminOnly,
	}
}

// wakeOnAction wakes a sleeping player synchronously before their command runs
// (#1046). CancelConditionsWithFlag only marks Sleeping expired for the next
// NewTurn prune, so "You stir and wake." arrived after the command's own
// output (e.g. "You eat the Energy Bread."). Discarding the Sleeping+CancelOnAction
// record here, narrating its end line immediately, and emitting ConditionsTriggered
// puts "You stir and wake." before the command's lines and prevents a duplicate
// end notice on the next turn prune.
func wakeOnAction(user *users.UserRecord) {
	if !user.Character.HasConditionFlag(conditions.Sleeping) {
		return
	}
	var woken []int
	for _, b := range user.Character.Conditions.List {
		if b.Expired() {
			continue
		}
		spec := conditions.GetConditionSpec(b.ConditionId)
		if spec == nil {
			continue
		}
		if slices.Contains(spec.Flags, conditions.Sleeping) && slices.Contains(spec.Flags, conditions.CancelOnAction) {
			woken = append(woken, b.ConditionId)
		}
	}
	if len(woken) == 0 {
		return
	}
	for _, id := range woken {
		user.Character.Conditions.Discard(id)
	}
	_ = user.Character.Validate(true)
	for _, id := range woken {
		spec := conditions.GetConditionSpec(id)
		if spec != nil && spec.Narration(conditions.PhaseEnd).Len() > 0 {
			roles := spec.Narrate(conditions.PhaseEnd,
				user.Character.GetCharacterName(true),
				user.Character.GetCharacterName(false))
			if roles.Actee != `` {
				user.SendText(messaging.CategoryConditionExpire, roles.Actee)
			}
		}
	}
	events.AddToQueue(events.ConditionsTriggered{UserId: user.UserId, ConditionIds: woken})
}
