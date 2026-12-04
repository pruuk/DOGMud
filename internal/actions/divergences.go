package actions

import (
	"fmt"

	"github.com/GoMudEngine/GoMud/internal/mudlog"
)

// userOnlyCommands lists user commands that intentionally have no mob equivalent,
// along with the reason category. Any user command absent from the mob registry
// but present in this map is expected and will not trigger a parity warning.
var userOnlyCommands = map[string]string{
	// --- Admin-only commands ---
	"ai-flag":      "admin",
	"ai-list":      "admin",
	"badcommands":  "admin",
	"bounty":       "admin",
	"build":        "admin",
	"caravan":      "admin",
	"command":      "admin",
	"combatstats":  "admin",
	"copyover":     "admin", // live server restart (hot-reboot)
	"crime":        "admin",
	"deafen":       "admin",
	"devtool":      "admin",
	"earnmutation": "admin",
	"fact":         "admin",
	"faction":      "admin",
	"goal":         "admin", // admin.goal.go: inspect/seed mob goals (Phase 4)
	"item":         "admin",
	"knowledge":    "admin",
	"locate":       "admin",
	"mob":          "admin",
	"modify":       "admin",
	"mudmail":      "admin",
	"mute":         "admin",
	"opinion":      "admin",
	"paz":          "admin",
	"prepare":      "admin",
	"questdebug":   "admin",
	"questtoken":   "admin",
	"redescribe":   "admin",
	"relationship": "admin",
	"reload":       "admin",
	"renameitem":   "admin",
	"room":         "admin",
	"server":       "admin",
	"setcondition": "admin",
	"setmotd":      "admin",
	"skillset":     "admin",
	"spawn":        "admin",
	"spell":        "admin",
	"syslogs":      "admin",
	"ban":          "admin",
	"unban":        "admin",
	"boot":         "admin",
	"bauble":       "admin",
	"broadcast":    "admin: an announcement to everyone (owner 2026-11-07)",
	"cartcheck":    "admin",
	"petitions":    "admin: the moderation queue",
	"teleport":     "admin",
	"undeafen":     "admin",
	"unmute":       "admin",
	"zap":          "admin",
	"zone":         "admin",

	// --- UI / display / config commands (no game action) ---
	// Includes commands registered by modules (auction, checkclient, discord,
	// leaderboard, mudletmap, mudletui, time) that are injected after the
	// static userCommands map is built.
	"afk":             "ui",
	"alias":           "ui",
	"appraise":        "ui",
	"auction":         "ui", // module: auctions
	"bank":            "ui",
	"achievements":    "ui",
	"biome":           "ui",
	"bug":             "ui",
	"cancel":          "ui",
	"character":       "ui",
	"checkclient":     "ui", // module: gmcp/mudlet
	"companion":       "ui",
	"companions":      "ui",
	"conditions":      "ui",
	"consider":        "ui",
	"cooldowns":       "ui",
	"default":         "ui",
	"deletecharacter": "ui",
	"discord":         "ui", // module: gmcp/mudlet
	"dismiss":         "ui",
	"help":            "ui",
	"hint":            "ui",
	"history":         "ui",
	"inbox":           "ui",
	"inventory":       "ui",
	"keyring":         "ui",
	"killstats":       "ui",
	"leaderboard":     "ui", // module: leaderboards
	"list":            "ui",
	"macros":          "ui",
	"map":             "ui",
	"motd":            "ui",
	"mudletmap":       "ui", // module: gmcp/mudlet
	"mudletui":        "ui", // module: gmcp/mudlet
	"mutations":       "ui",
	"online":          "ui",
	"password":        "ui",
	"pet":             "ui",
	"pets":            "ui",
	"print":           "ui",
	"printline":       "ui",
	"pvp":             "ui",
	"quests":          "ui",
	"quit":            "ui",
	"read":            "ui",
	"rename":          "ui",
	"rep":             "ui",
	"report":          "ui",
	"save":            "ui",
	"set":             "ui",
	"setdesc":         "ui",
	"sethome":         "ui",
	"skills":          "ui",
	"spells":          "ui",
	"status":          "ui",
	"storage":         "ui",
	"suggest":         "ui",
	"time":            "ui", // module: time
	"title":           "ui",
	"tutorial":        "ui",
	"weather":         "ui",
	"channels":        "ui: turns a player's chat channels on and off",
	"mail":            "ui: the player's mailbox",

	// --- Player-only mechanics ---
	"ask":        "player-mechanic",
	"assess":     "player-mechanic",
	"assist":     "player-mechanic",
	"disenchant": "player-mechanic",
	"fine":       "player-mechanic: jailed-player justice interaction (5.1)",
	"gc":         "player-mechanic: guild chat",
	"guild":      "player-mechanic",
	"offer":      "player-mechanic",
	"payfine":    "player-mechanic: jailed-player justice interaction (5.1)",
	"party":      "player-mechanic",
	"wake":       "player-mechanic: waking a sleeper by name; NPCs wake others by shouting",
	"picklock":   "player-mechanic: wontfix per chunk 2.10 deferred-gaps review — interactive minigame is intentional player-only design",
	"reply":      "player-mechanic",
	"sell":       "player-mechanic",
	"share":      "player-mechanic",
	"sort":       "player-mechanic",
	"stand":      "player-mechanic",
	"start":      "player-mechanic",
	"stash":      "player-mechanic",
	"talk":       "player-mechanic",
	"target":     "player-mechanic",
	"use":        "player-mechanic",
	"zombieact":  "player-mechanic",
	"chat":       "player-mechanic: a world-wide chat channel; NPCs speak with say and shout",
	"newbie":     "player-mechanic: a world-wide chat channel",
	"trade":      "player-mechanic: a world-wide chat channel",
	"petition":   "player-mechanic: a player contacting staff",
	"hood":       "player-mechanic: raising a worn hood",
	"unhood":     "player-mechanic: lowering a worn hood",
	"stow":       "player-mechanic: the player's storage",
	"loot":       "player-mechanic: companions loot through companion-loot under their owner's rights",

	// Hidden: re-run by the instance-zone amount prompt (#375 R14).
	"portalstake": "player-mechanic",

	// --- Intentionally NOT allowlisted ---
	// "throw" is deliberately omitted so the CommandParity boot audit keeps
	// surfacing it as the single standing reminder that the ranged-weapon
	// system (and a mob throw equivalent) is still owed. See
	// [[project_throwable_mobs_ranged_dependency]]. Do not allowlist it until
	// that system lands.

	// --- AI companion (modules/aicompanion): a player's side of a bonded
	// companion. Registered only while that module is enabled; there is no
	// mob equivalent because a mob has no owner to give it orders. ---
	"aicompanion":        "module: aicompanion admin",
	"companion-ask":      "module: aicompanion",
	"companion-boundary": "module: aicompanion",
	"companion-court":    "module: aicompanion",
	"companion-part":     "module: aicompanion",
	"companion-ai":       "module: aicompanion",
	"companion-stay":     "module: aicompanion",
	"companion-unstick":  "module: aicompanion",

	// --- Aliases (remapped to another command, no separate mob equivalent needed) ---
	"knee":      "alias",
	"stomp":     "alias",
	"tailsweep": "alias",

	// --- Shared actions (implemented on both user and mob sides) ---
	// These are intentionally NOT in either allowlist because they should exist on both.
	// If they appear in any allowlist, it's a sign they were miscategorized.
	// craft: shared crafting action (substage 5)
	// sneak: shared stealth action (substage 5)

}

// mobOnlyCommands lists mob commands that intentionally have no user equivalent.
//
// Future work candidates (not mob-only forever):
//   - hamstring: shared action (ExecuteHamstring), future player species-gated ability
var mobOnlyCommands = map[string]string{
	// --- Mob AI behaviours ---
	"aid":            "mob-ai",
	"ambient":        "mob-ai: an idle emote or say counted against each listener's ambient budget (#317)",
	"befriend":       "mob-ai",
	"callforhelp":    "mob-ai",
	"charge":         "mob-ai",
	"consume":        "mob-ai",
	"converse":       "mob-ai",
	"despawn":        "mob-ai",
	"givequest":      "mob-ai",
	"hamstring":      "mob-ai: shared ExecuteHamstring action, future player ability",
	"howl":           "mob-ai: shared ExecuteTaunt action with mob flavor text",
	"lookforaid":     "mob-ai",
	"lookfortrouble": "mob-ai",
	"pathto":         "mob-ai",
	"portal":         "mob-ai",
	"replyto":        "mob-ai",
	"sayto":          "mob-ai",
	"saytoonly":      "mob-ai",
	"smother":        "mob-ai: the smoke elemental's special move; no player can be a smoke elemental",
	"suicide":        "content: a mob's death, and `suicide vanish` despawns one; the player command was removed (plan 3c O23)",
	"wander":         "mob-ai",

	// --- AI companion (modules/aicompanion): the few things a bonded
	// companion needs that the engine has no mob command for. Each takes an
	// exact identity chosen by the module, not a name, so they are of no use
	// to anything else. Registered only while that module is enabled. ---
	"companion-buy":     "module: aicompanion, buys from one exact merchant",
	"companion-follow":  "module: aicompanion, the delayed step that trails an owner out of a room",
	"companion-loot":    "module: aicompanion, loots under its owner's rights",
	"companion-takeout": "module: aicompanion, takes one exact item from a container",
	"companion-unlock":  "module: aicompanion, opens a door with a key it carries",
}

// AuditCommandParity compares the user and mob command registries and logs a
// warning for every unexpected gap — i.e. a command present on one side but
// absent on the other that is not listed in the intentional allowlists above.
//
// Call this once at server startup after both registries are fully populated.
// It returns the gaps it warned about, so a test can hold the real registries
// to the allowlists (internal/guards/command_parity_guard_test.go).
func AuditCommandParity(userCmds []string, mobCmds []string) []string {
	gaps := []string{}

	userSet := make(map[string]struct{}, len(userCmds))
	for _, c := range userCmds {
		userSet[c] = struct{}{}
	}

	mobSet := make(map[string]struct{}, len(mobCmds))
	for _, c := range mobCmds {
		mobSet[c] = struct{}{}
	}

	warnings := 0

	// Check every user command against the mob registry.
	for _, cmd := range userCmds {
		if _, inMob := mobSet[cmd]; inMob {
			continue // present on both sides — fine
		}
		if _, allowed := userOnlyCommands[cmd]; allowed {
			continue // intentional user-only divergence
		}
		msg := fmt.Sprintf("user command %q has no mob equivalent and is not in the user-only allowlist", cmd)
		mudlog.Warn("CommandParity", "msg", msg)
		gaps = append(gaps, msg)
		warnings++
	}

	// Check every mob command against the user registry.
	for _, cmd := range mobCmds {
		if _, inUser := userSet[cmd]; inUser {
			continue // present on both sides — fine
		}
		if _, allowed := mobOnlyCommands[cmd]; allowed {
			continue // intentional mob-only divergence
		}
		msg := fmt.Sprintf("mob command %q has no user equivalent and is not in the mob-only allowlist", cmd)
		mudlog.Warn("CommandParity", "msg", msg)
		gaps = append(gaps, msg)
		warnings++
	}

	if warnings == 0 {
		mudlog.Info("CommandParity",
			"msg", fmt.Sprintf("registries balanced — %d user commands, %d mob commands, no unexpected gaps",
				len(userCmds), len(mobCmds)))
	}
	return gaps
}
