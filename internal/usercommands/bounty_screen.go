package usercommands

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/bounties"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/factions"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/knowledge"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/GoMud/internal/util"
)

// The bounty screens a player reads (plan 3b-2a, owner 2026-12-19): one
// block per bounty in player words, the same at every width. Staff read ids
// and rounds in `bounty list --all` and their own `bounty show`.

// bountyIndent is the column a bounty's lines under its name start at.
const bountyIndent = 4

// standingContract is a bounty that never runs out, and how the reasons in
// bounties.standing.yaml open.
const standingContract = `Standing contract`

// bountyListScreen is `bounty list` for rows, wrapped at width.
func bountyListScreen(rows []*bounties.Bounty, width int) string {
	blocks := []string{fmt.Sprintf(`<ansi fg="yellow-bold">Open bounties</ansi>: %d`, len(rows))}
	for _, b := range rows {
		blocks = append(blocks, strings.Join(append(bountyBlock(b, width), bountyLine(bountyStands(b), width)...), "\n"))
	}
	blocks = append(blocks, strings.Join(messaging.PackUnits([]string{`Type`,
		fmt.Sprintf(`<ansi fg="command">bounty show %d</ansi>`, rows[0].Id), `to`, `read`, `more.`}, 0, 0, width), "\n"))
	return strings.Join(blocks, "\n\n")
}

// bountyShowScreen is `bounty show <id>` for b, wrapped at width: the list's
// block, why it was posted and how it ends. A standing contract's reason
// names its target in full, in place of the list's bare Standing contract.
func bountyShowScreen(b *bounties.Bounty, width int) string {
	lines := bountyBlock(b, width)
	why := bountyReason(b)
	if strings.HasPrefix(why, standingContract) {
		lines = append(lines, bountyLine(why, width)...)
	} else {
		lines = append(lines, bountyLine(bountyStands(b), width)...)
		if why != `` {
			lines = append(lines, bountyLine(`Reason: `+why, width)...)
		}
	}
	end := `Kill the target to collect.`
	if b.Target.Type == knowledge.SubjectPlayer && string(configs.GetGamePlayConfig().PVP) == configs.PVPDisabled {
		end = `Only bounty hunters can collect this one.` // owner 2026-12-19
	}
	switch b.Status {
	case bounties.StatusClaimed:
		end = `Someone has collected it.`
	case bounties.StatusExpired:
		end = `It has run out.`
	case bounties.StatusWithdrawn:
		end = `It was taken down.`
	}
	return strings.Join(append(lines, bountyLine(end, width)...), "\n")
}

// bountyBlock is b as the list shows it: its number and target, the reward
// and who pays.
func bountyBlock(b *bounties.Bounty, width int) []string {
	name := bountyTargetName(b.Target)
	tag := `mobname`
	units := []string{fmt.Sprintf(`<ansi fg="yellow">#%d</ansi>`, b.Id)}
	if b.Target.Type == knowledge.SubjectPlayer {
		tag = `username`
	}
	units = append(units, fmt.Sprintf(`<ansi fg="%s">%s</ansi>`, tag, name))
	if b.Target.Type == knowledge.SubjectPlayer {
		units = append(units, `(player)`)
	}
	lines := messaging.PackUnits(units, 0, bountyIndent, width)

	reward := fmt.Sprintf(`<ansi fg="gold">%s gold</ansi>`, util.FormatNumber(b.GoldReward))
	if b.RepReward > 0 {
		reward += fmt.Sprintf(` and %d reputation`, b.RepReward)
	}
	lines = append(lines, bountyLine(reward, width)...)
	if from := bountyIssuerLabel(b.Issuer); from != `` {
		lines = append(lines, bountyLine(`from `+from, width)...)
	}
	return lines
}

// bountyStands says whether b runs out or stands until collected.
func bountyStands(b *bounties.Bounty) string {
	if b.ExpiryRound > 0 {
		return `For a limited time`
	}
	return standingContract
}

// bountyTargetName is the target's name in words, also when the player is
// away or the account or creature is gone (bountyTargetLabel then gives
// staff its type and id).
func bountyTargetName(s knowledge.Subject) string {
	if name := bountyTargetLabel(s); name != fmt.Sprintf(`%s:%d`, s.Type, s.Id) {
		return name
	}
	if s.Type == knowledge.SubjectPlayer {
		if name := offlineCharacterName(s.Id); name != `` {
			return name
		}
		return `Someone long gone`
	}
	return `An unknown creature`
}

// bountyReason is why b was posted, in words: the justice system's reasons
// name a faction by its id (internal/justice/bounty.go), read here as its
// name.
func bountyReason(b *bounties.Bounty) string {
	why := b.DeclaredReason
	if b.Issuer.Type != bounties.IssuerFaction {
		return why
	}
	if why == `Crimes against `+b.Issuer.Id {
		if from := bountyIssuerLabel(b.Issuer); from != `` {
			return `Crimes against ` + from
		}
		return `Crimes`
	}
	return strings.TrimSuffix(why, ` (faction `+b.Issuer.Id+`)`)
}

// bountyLine is text wrapped under a bounty's name.
func bountyLine(text string, width int) []string {
	return messaging.PackUnits([]string{text}, bountyIndent, bountyIndent, width)
}

// bountyIssuerLabel names who pays, mid-sentence: "the Thornwall Guards".
// Empty when the faction or creature is gone.
func bountyIssuerLabel(i bounties.Issuer) string {
	switch i.Type {
	case bounties.IssuerFaction:
		if def := factions.GetDefinition(i.Id); def != nil && def.DisplayName != `` {
			return `the ` + items.NameWithoutArticle(def.DisplayName)
		}
	case bounties.IssuerNPC:
		id, _ := strconv.Atoi(i.Id)
		if spec := mobs.GetMobSpec(mobs.MobId(id)); spec != nil {
			return spec.Character.Name
		}
	case bounties.IssuerQuest:
		return `a quest`
	}
	return ``
}

// bountyFromFaction reports whether i is the faction filter names, by its id
// or by the name the screens show, with or without its article.
func bountyFromFaction(i bounties.Issuer, filter string) bool {
	if i.Type != bounties.IssuerFaction {
		return false
	}
	if i.Id == filter {
		return true
	}
	def := factions.GetDefinition(i.Id)
	return def != nil && strings.EqualFold(items.NameWithoutArticle(def.DisplayName), items.NameWithoutArticle(filter))
}

// offlineCharacterName is the character name of a player who is not here,
// read from their save; empty when there is none. Never the account name,
// which is what they log in with.
func offlineCharacterName(userId int) string {
	idx := users.NewUserIndex()
	if !idx.Exists() {
		return ``
	}
	account, ok := idx.FindByUserId(int64(userId))
	if !ok {
		return ``
	}
	u, err := users.LoadUser(account, true)
	if err != nil || u == nil || u.Character == nil {
		return ``
	}
	return u.Character.Name
}
