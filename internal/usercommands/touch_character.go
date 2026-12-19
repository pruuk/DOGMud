package usercommands

import (
	"github.com/GoMudEngine/GoMud/internal/users"
)

// More > Character (spec 3b section 3.1, plan 3b-2a): the player's own
// screens, each one tap. Every button reads the player alone, so a sleeper
// has them too (moreGroupShown). achievements stays typed: the leaderboard
// ranks it (owner 2026-12-19).

// characterScreen is the act of a button that runs one of the player's own
// screens, offered always.
func characterScreen(key, label, aria, line string) []personAct {
	return []personAct{{key, label, aria, line, func(*users.UserRecord) bool { return true }}}
}

// Character's buttons, in deck order.
var (
	statusAct      = characterScreen(`status`, `Status`, `Your status`, `status`)
	skillsAct      = characterScreen(`skills`, `Skills`, `Your skills`, `skills`)
	cooldownsAct   = characterScreen(`cooldowns`, `Cooldowns`, `Your cooldowns`, `cooldowns`)
	mutationsAct   = characterScreen(`mutations`, `Mutations`, `Your mutations`, `mutations`)
	killStatsAct   = characterScreen(`killstats`, `Kill stats`, `Your kill stats`, `killstats`)
	bountiesAct    = characterScreen(`bounties`, `Bounties`, `Open bounties`, `bounty list`)
	leaderboardAct = []personAct{{`leaderboard`, `Leaderboard`, `The leaderboards`, `leaderboard`, leaderboardRuns}}
)

// leaderboardRuns reports whether the leaderboards module is on: it
// registers the command at boot.
func leaderboardRuns(*users.UserRecord) bool {
	_, ok := userCommands[`leaderboard`]
	return ok
}
