package usercommands

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/bounties"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/factions"
	"github.com/GoMudEngine/GoMud/internal/knowledge"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/GoMud/internal/util"
	"github.com/stretchr/testify/require"
)

var anyTag = regexp.MustCompile(`</?ansi[^>]*>`)

// bountyRows is a creature's standing contract and a player's murder bounty.
func bountyRows(t *testing.T) []*bounties.Bounty {
	t.Helper()
	t.Cleanup(seedAllRegistries())
	useDogmudTemplates(t)
	t.Cleanup(func() { _ = factions.LoadAllDefinitions() }) // runs before the config is restored; the next test that needs factions loads its own
	require.NoError(t, factions.LoadAllDefinitions())
	user, _ := getTestUserAndRoom(t)
	return []*bounties.Bounty{
		{Id: 14, Issuer: bounties.FactionIssuer("thornwall_guards"), Target: knowledge.MobSubject(1), GoldReward: 1150, RepReward: 3,
			Status: bounties.StatusOpen, DeclaredReason: "Standing contract: the Chrysalis Phantom"},
		{Id: 42, Issuer: bounties.FactionIssuer("warren"), Target: knowledge.PlayerSubject(user.UserId), GoldReward: 339,
			ExpiryRound: 900, Status: bounties.StatusOpen, DeclaredReason: "Murder (faction warren)"},
	}
}

// Plan 3b-2a: the bounty screens fit every width and hold no id or round.
func TestBountyScreens_ReadInWordsAtEveryWidth(t *testing.T) {
	rows := bountyRows(t)
	gone := *rows[1]
	gone.Target = knowledge.PlayerSubject(987654)
	rows = append(rows, &gone)
	for _, width := range []int{26, 30, 42, 80} {
		for _, text := range []string{bountyListScreen(rows, width), bountyShowScreen(rows[0], width), bountyShowScreen(rows[1], width)} {
			for line := range strings.SplitSeq(text, "\n") {
				require.LessOrEqual(t, util.VisibleWidth(line), width, line)
			}
			for _, raw := range []string{"faction", "thornwall_guards", "round", "player:", "mob:"} {
				require.NotContains(t, anyTag.ReplaceAllString(text, ``), raw)
			}
		}
	}
	list := anyTag.ReplaceAllString(bountyListScreen(rows, 42), ``)
	require.Contains(t, list, "Open bounties: 3\n\n#14 ")
	require.Contains(t, list, "\n    1,150 gold and 3 reputation\n    from the Thornwall Guards\n    Standing contract\n")
	require.Contains(t, anyTag.ReplaceAllString(bountyShowScreen(rows[1], 42), ``), "\n    Reason: Murder\n")
	require.Contains(t, list, " (player)\n    339 gold\n    from the Warren\n    For a limited time\n")
}

// With player fighting off no player can kill the target, so a bounty on a
// player is the hunters' alone (owner 2026-12-19). A creature's never is.
func TestBountyShow_PlayerTargetFollowsPlayerFighting(t *testing.T) {
	rows := bountyRows(t)
	for pvp, end := range map[string]string{
		configs.PVPDisabled: "Only bounty hunters can collect this one.",
		configs.PVPLimited:  "Kill the target to collect.",
		configs.PVPEnabled:  "Kill the target to collect.",
	} {
		cfg := configs.GetConfig()
		cfg.GamePlay.PVP = configs.ConfigString(pvp)
		configs.SetConfigForTest(t, cfg)
		require.Contains(t, bountyShowScreen(rows[1], 80), end, pvp)
		require.Contains(t, bountyShowScreen(rows[0], 80), "Kill the target to collect.", pvp)
	}
}

// How a bounty ended takes the place of how to collect it.
func TestBountyShow_SaysHowItEnded(t *testing.T) {
	b := *bountyRows(t)[0]
	for status, end := range map[bounties.Status]string{
		bounties.StatusOpen:      "Kill the target to collect.",
		bounties.StatusClaimed:   "Someone has collected it.",
		bounties.StatusExpired:   "It has run out.",
		bounties.StatusWithdrawn: "It was taken down.",
	} {
		b.Status = status
		require.True(t, strings.HasSuffix(bountyShowScreen(&b, 42), "\n    "+end), status)
	}
}

// The justice system stores a faction's id in its reasons; a player reads
// its name.
func TestBountyReason_NamesTheFaction(t *testing.T) {
	rows := bountyRows(t)
	show := anyTag.ReplaceAllString(bountyShowScreen(rows[0], 80), ``)
	require.Contains(t, show, "\n    Standing contract: the Chrysalis Phantom\n    Kill the target to collect.")
	require.Equal(t, 1, strings.Count(show, "Standing contract"))
	require.Equal(t, "Murder", bountyReason(rows[1]))
	rows[1].DeclaredReason = "Crimes against warren"
	require.Equal(t, "Crimes against the Warren", bountyReason(rows[1]))
	rows[1].Issuer = bounties.FactionIssuer("long_gone")
	rows[1].DeclaredReason = "Crimes against long_gone"
	require.Equal(t, "Crimes", bountyReason(rows[1]), "a faction that is gone")
	rows[1].DeclaredReason = "He stole my pig"
	require.Equal(t, "He stole my pig", bountyReason(rows[1]))
}

// Who pays, when it is not a faction: in words, never as type and id.
func TestBountyIssuerLabel_CreatureAndQuest(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	require.Equal(t, "Skeleton", bountyIssuerLabel(bounties.NPCIssuer(1)))
	require.Empty(t, bountyIssuerLabel(bounties.NPCIssuer(987654)))
	require.Equal(t, "a quest", bountyIssuerLabel(bounties.QuestIssuer(14)))
}

// A target whose account or creature is gone still reads in words.
func TestBountyTargetName_NeverAnId(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	require.Equal(t, "Someone long gone", bountyTargetName(knowledge.PlayerSubject(987654)))
	require.Equal(t, "An unknown creature", bountyTargetName(knowledge.MobSubject(987654)))
}

// bountyWorld is an empty world folder of its own with the faction names
// loaded: bounties and accounts written there never touch the repository.
func bountyWorld(t *testing.T) {
	t.Helper()
	bountyRows(t)
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, `users`), 0o755))
	cfg := configs.GetConfig()
	cfg.FilePaths.DataFiles = configs.ConfigString(dir)
	configs.SetConfigForTest(t, cfg)
}

// The real command: a player reads words, with or without --all; staff read
// ids and rounds in `bounty list --all` and `bounty show`.
func TestBounty_PlayersReadWordsStaffReadIds(t *testing.T) {
	bountyWorld(t)
	user, room := getTestUserAndRoom(t)
	role := user.Role
	t.Cleanup(func() { user.Role = role })
	declare := func(target knowledge.Subject, gold int) int {
		id, err := bounties.Declare(bounties.FactionIssuer("thornwall_guards"), target, bounties.ConditionKill, 0,
			bounties.DeclareOpts{GoldOverride: gold, DeclaredReason: "Standing contract: the Skeleton that walks the old north road"})
		require.NoError(t, err)
		t.Cleanup(func() { bounties.Withdraw(id) })
		return id
	}
	id := declare(knowledge.MobSubject(1), 99000)
	same := declare(knowledge.MobSubject(1), 99000)
	most := declare(knowledge.PlayerSubject(987654), 99500)
	gone := declare(knowledge.MobSubject(1), 99900)
	bounties.Withdraw(gone)
	run := func(rest string) string {
		return anyTag.ReplaceAllString(runScreen(t, user, room, 42, Bounty, rest), ``)
	}
	show := fmt.Sprintf(`show %d`, id)

	user.Role = users.RoleUser
	for _, rest := range []string{`list`, `list --all`, show, fmt.Sprintf(`show #%d`, id)} {
		for line := range strings.SplitSeq(run(rest), "\n") {
			require.LessOrEqual(t, util.VisibleWidth(line), 42, rest)
		}
		require.Contains(t, run(rest), "from the Thornwall Guards", rest)
		require.NotContains(t, run(rest), "thornwall_guards", rest)
	}

	at := func(text string, n int) int { return strings.Index(text, fmt.Sprintf(`#%d `, n)) }
	list := run(`list --all`)
	require.Equal(t, -1, at(list, gone), "a withdrawn bounty is not open")
	require.Less(t, at(list, most), at(list, id), "the most gold first")
	require.Less(t, at(list, id), at(list, same), "then by number")
	require.Equal(t, -1, at(run(`list mob thornwall guards`), most), "creatures only")
	require.Equal(t, -1, at(run(`list player`), id), "players only")
	for _, filter := range []string{`thornwall_guards`, `Thornwall Guards`, `the thornwall guards`, `mob`, `mob thornwall_guards`} {
		require.Contains(t, run(`list `+filter), "from the Thornwall Guards", filter)
	}
	require.Contains(t, run(`list warren`), "No bounties match that.")

	user.Role = users.RoleAdmin
	require.Contains(t, run(`list`), "from the Thornwall Guards", "staff see the players' list too")
	require.Contains(t, run(`list --all`), "faction:thornwall_g")
	require.Contains(t, run(`list --all`), "withdrawn")
	require.Contains(t, run(show), "faction:thornwall_guards")
	require.Contains(t, run(`list --all`), "player:987654", "staff declare by id")
	require.Contains(t, run(fmt.Sprintf(`show %d`, most)), "player:987654")
}

// A player who is not here is named by character, never by account: the
// account name is what they log in with.
func TestBountyTargetName_OfflinePlayerByCharacter(t *testing.T) {
	bountyWorld(t)
	away := users.NewUserRecord(7301, 0)
	away.Username = `secretlogin`
	away.Character.Name = `Wrenna`
	idx := users.NewUserIndex()
	require.NoError(t, idx.Create())
	require.NoError(t, idx.AddUser(7301, away.Username))
	require.NoError(t, users.SaveUser(away))
	save := filepath.Join(string(configs.GetFilePathsConfig().DataFiles), `users`, `7301.yaml`)
	was, err := os.ReadFile(save)
	require.NoError(t, err)
	was = append(was, "# a new save would drop this line\n"...)
	require.NoError(t, os.WriteFile(save, was, 0o644))
	require.Equal(t, "Wrenna", bountyTargetName(knowledge.PlayerSubject(7301)))
	now, err := os.ReadFile(save)
	require.NoError(t, err)
	require.Equal(t, string(was), string(now), "reading a name never writes the save")
	require.Equal(t, "player:7301", bountyTargetLabel(knowledge.PlayerSubject(7301)), "staff declare and withdraw by id")
}
