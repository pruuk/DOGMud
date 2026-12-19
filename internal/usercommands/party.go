package usercommands

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/follow"
	"github.com/GoMudEngine/GoMud/internal/menu"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/parties"
	"github.com/GoMudEngine/GoMud/internal/refusal"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/templates"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/GoMud/internal/util"
)

func Party(rest string, user *users.UserRecord, room *rooms.Room, flags events.EventFlag) (bool, error) {
	// A refusal on the run that answers disband's question leaves no prompt open.
	defer user.ClearFinishedPrompt()

	args := util.SplitButRespectQuotes(rest)

	partyCommand := `list`
	if len(args) > 0 {
		partyCommand = strings.ToLower(args[0])
		rest, _ = strings.CutPrefix(rest, args[0])
		rest = strings.TrimSpace(rest)
	}

	currentParty := parties.Get(user.UserId)

	if partyCommand == `admin` {
		return cmdPartyAdmin(user, rest)
	}

	if partyCommand == `create` || partyCommand == `new` || partyCommand == `start` {
		return cmdPartyCreate(user, currentParty)
	}

	if partyCommand == `invite` {
		return cmdPartyInvite(user, room, currentParty, rest)
	}

	// Answering an invitation comes before the party check: a player in no
	// party has no invitation, and reads the same line as a member with none.
	if partyCommand == `accept` || partyCommand == `join` || partyCommand == `decline` {
		if currentParty == nil {
			refusal.NoPartyInvite(user)
			return true, nil
		}
	}

	//
	// what follows doesn't mamke sense unless they are in a party
	//

	if currentParty == nil {
		refusal.NotInParty(user)
		return true, nil
	}

	if partyCommand == `accept` || partyCommand == `join` {
		return cmdPartyAccept(user, currentParty)
	}

	if partyCommand == `decline` {
		return cmdPartyDecline(user, currentParty)
	}

	if partyCommand == `list` {
		cmdPartyList(user, currentParty)
	}

	if currentParty.Invited(user.UserId) {
		user.SendText(messaging.CategoryRefusal, `You haven't accepted an invitation to the party.`)
		return true, nil
	}

	//
	// Everything after this point you must be in a party
	//
	if partyCommand == `autoattack` {
		cmdPartyAutoattack(user, currentParty, rest)
	}

	if partyCommand == `leave` || partyCommand == `quit` {
		return cmdPartyLeave(user, currentParty)
	}

	if partyCommand == `disband` || partyCommand == `stop` {
		return cmdPartyDisband(user, currentParty)
	}

	if partyCommand == `kick` {
		cmdPartyKick(user, currentParty, rest)
	}

	if partyCommand == `promote` {
		cmdPartyPromote(user, currentParty, rest)
	}

	if partyCommand == `loot` {
		return cmdPartyLoot(user, currentParty, rest)
	}

	if partyCommand == `gold` {
		return cmdPartyGold(user, currentParty, rest)
	}

	if partyCommand == `chat` || partyCommand == `say` {
		cmdPartyChat(user, currentParty, rest)
	}

	return true, nil
}

func dispatchPartyEvent(party *parties.Party, action string) {
	events.AddToQueue(events.PartyUpdated{
		Action:  action,
		UserIds: append(party.GetMembers(), party.GetInvited()...),
	})
}

// fightsNow reports whether u or a creature with u is in a fight. A charmed
// creature's damage counts as its owner's when a kill's loot is shared out. So
// does a shot into another room, which starts no fight: the shooter counts as
// fighting while the creature lives and remembers it (owner 2026-12-19).
func fightsNow(u *users.UserRecord) bool {
	if u.Character.IsInCombat() {
		return true
	}
	for _, id := range u.Character.GetCharmIds() {
		if m := mobs.GetInstance(id); m != nil && m.Character.IsInCombat() {
			return true
		}
	}
	return slices.ContainsFunc(u.Character.DistantFoes, func(id int) bool { return remembersShot(u, id) })
}

// remembersShot reports whether the creature mobInstanceId lives and still
// remembers u hurting it.
func remembersShot(u *users.UserRecord, mobInstanceId int) bool {
	m := mobs.GetInstance(mobInstanceId)
	return m != nil && m.Character.RemembersDamageFrom(u.UserId)
}

// noteDistantFoe records a creature u's shot into another room hurt, and drops
// those that died or forgot.
func noteDistantFoe(u *users.UserRecord, mobInstanceId int) {
	c := u.Character
	c.DistantFoes = slices.DeleteFunc(c.DistantFoes, func(id int) bool { return id == mobInstanceId || !remembersShot(u, id) })
	c.DistantFoes = append(c.DistantFoes, mobInstanceId)
}

// partyFights reports whether any member of p is fighting, in any room. The
// kill decides who gets the loot and the gold from the party as it stands
// then, so kick, promote, loot and disband wait until nobody is (owner
// 2026-12-19). A member may not leave during their own fight alone: another
// member's fight elsewhere never holds them in the party.
func partyFights(p *parties.Party) bool {
	for _, id := range p.UserIds {
		if u := users.GetByUserId(id); u != nil && fightsNow(u) {
			return true
		}
	}
	return false
}

// refuseInFight says why doing must wait when fights is true, and reports
// whether it did. A creature's fight reads as its owner's own.
func refuseInFight(user *users.UserRecord, fights bool, doing string) bool {
	if !fights {
		return false
	}
	if fightsNow(user) {
		refusal.WhileFighting(user, doing)
	} else {
		refusal.PartyFighting(user, doing)
	}
	return true
}

func findPartyMemberByName(party *parties.Party, name string) (int, string, bool) {
	allMembers := []string{}
	memberIds := map[string]int{}
	for _, uid := range party.GetMembers() {
		u := users.GetByUserId(uid)
		if u == nil {
			continue
		}
		allMembers = append(allMembers, u.Character.Name)
		memberIds[u.Character.Name] = uid
	}

	matchUser, closeMatchUser := util.FindMatchIn(name, allMembers...)
	if matchUser == `` {
		matchUser = closeMatchUser
	}

	if matchUser == `` {
		return 0, ``, false
	}

	return memberIds[matchUser], matchUser, true
}

func cmdPartyCreate(user *users.UserRecord, currentParty *parties.Party) (bool, error) {
	// check if they are already part of a party
	if currentParty != nil {
		if currentParty.Invited(user.UserId) {
			user.SendText(messaging.CategoryRefusal, `You already have a pending party invite. Try <ansi fg="command">party accept/decline</ansi> first`)
		} else if currentParty.IsLeader(user.UserId) {
			user.SendText(messaging.CategoryRefusal, `You already lead a party. Try <ansi fg="command">party list</ansi>.`)
		} else {
			user.SendText(messaging.CategoryRefusal, `You are already in a party.`)
		}
		return true, nil
	}

	if currentParty = parties.New(user.UserId); currentParty != nil {
		user.EventLog.Add(`party`, `Started a new party`)
		user.SendText(messaging.CategorySystem, `You started a new party!`)

		dispatchPartyEvent(currentParty, `created`)

	} else {
		refusal.Failed(user, "", errors.New("party create failed"), "userId", user.UserId)
	}

	return true, nil
}

func cmdPartyInvite(user *users.UserRecord, room *rooms.Room, currentParty *parties.Party, rest string) (bool, error) {
	if rest == `` {
		refusal.Prompt(user, "invite", refusal.Whom, "party invite <name>")
		return true, nil
	}

	// A player already in a party must lead it to invite. A player in no
	// party gets one only once the invite is actually sent (#459), so a
	// refused invite does not leave them leading an empty party.
	if currentParty != nil && !currentParty.IsLeader(user.UserId) {
		refusal.NotPartyLeader(user, "invite others")
		return true, nil
	}

	// #454, owner call 2: the invitee is found among the room's occupants, so
	// a typed name resolves only at full sight, or inviting would confirm who
	// is there in the dark.
	name, aimRefusal := actions.AimBySight(user.Character, user.UserId, room, rest, `party invite`)
	if aimRefusal != `` {
		user.SendText(messaging.CategoryRefusal, aimRefusal)
		return true, nil
	}
	inviterSight := messaging.ParticipantSight(user.Character, room)

	target, err := actions.ResolveTargetActor(room, name, actions.ResolveTargetOptions{Viewer: user.Character})
	if err != nil {
		refusal.NotHereCreature(user)
		return true, nil
	}
	if !target.IsPlayer() {
		user.SendText(messaging.CategoryRefusal, `You can only invite players to your party.`)
		return true, nil
	}

	invitedUser := target.(*actions.UserActor).User
	invitePlayerId := invitedUser.UserId

	if invitePlayerId == user.UserId {
		user.SendText(messaging.CategoryRefusal, `You can't invite yourself.`)
		return true, nil
	}

	if invitedParty := parties.Get(invitePlayerId); invitedParty != nil {
		user.SendText(messaging.CategoryRefusal, `That player is already in a party.`)
		return true, nil
	}

	createdParty := false
	if currentParty == nil {
		currentParty = parties.New(user.UserId)
		createdParty = true
	}
	if currentParty == nil {
		refusal.Failed(user, "", errors.New("party invite: no party after create"), "userId", user.UserId)
		return true, nil
	}

	if currentParty.InvitePlayer(invitePlayerId) {
		user.SendText(messaging.CategorySystem, messaging.HideNames(
			fmt.Sprintf(`You invited <ansi fg="username">%s</ansi> to your party.`, invitedUser.Character.Name),
			[]string{invitedUser.Character.Name}, inviterSight))
		// The invitation is words from a person: "Someone" to a reader who
		// cannot see who, as speech reads (HideSpeakerNames).
		invitedUser.SendText(messaging.CategoryGroup, messaging.HideSpeakerNames(
			// Two lines: the invitation, then what to type (2026-10-17).
			fmt.Sprintf(`<ansi fg="username">%s</ansi> invited you to their party.`+"\n"+`Type <ansi fg="command">party accept</ansi> or <ansi fg="command">party decline</ansi> to respond.`, user.Character.Name),
			[]string{user.Character.Name}, messaging.ParticipantSight(invitedUser.Character, room)))
		// A leader with Followers off is warned (follow spec section 2).
		follow.PartyInvited(user)
	} else {
		// Backstop: do not leave behind a party this call created.
		if createdParty {
			currentParty.Disband()
		}
		refusal.Failed(user, "", errors.New("party invite failed"), "userId", user.UserId)
		return true, nil
	}

	dispatchPartyEvent(currentParty, `invited`)

	return true, nil
}

func cmdPartyAccept(user *users.UserRecord, currentParty *parties.Party) (bool, error) {
	// parties.Get also returns a party the player already belongs to; only an
	// invited player has anything to accept.
	if !currentParty.Invited(user.UserId) {
		refusal.NoPartyInvite(user)
		return true, nil
	}

	// Settle the shared pool to the EXISTING members before the new member
	// joins, so the joiner doesn't collect a share of gold pooled pre-join.
	settlePartyGold(currentParty)

	if currentParty.AcceptInvite(user.UserId) {

		user.EventLog.Add(`party`, `Joined a party`)
		user.SendText(messaging.CategorySystem, `You joined the party!`)
		for _, uid := range currentParty.UserIds {
			if uid == user.UserId {
				continue
			}
			if u := users.GetByUserId(uid); u != nil {
				u.SendText(messaging.CategoryGroup, fmt.Sprintf(`<ansi fg="username">%s</ansi> joined the party!`, user.Character.Name))
			}
		}

		dispatchPartyEvent(currentParty, `joined`)
		follow.PartyJoined(currentParty, user.UserId)

	} else {
		refusal.Failed(user, "", errors.New("party accept failed"), "userId", user.UserId)
	}
	return true, nil
}

func cmdPartyDecline(user *users.UserRecord, currentParty *parties.Party) (bool, error) {
	if !currentParty.Invited(user.UserId) {
		refusal.NoPartyInvite(user)
		return true, nil
	}

	dispatchPartyEvent(currentParty, `declined`)

	if currentParty.DeclineInvite(user.UserId) {

		if u := users.GetByUserId(currentParty.LeaderUserId); u != nil {
			u.SendText(messaging.CategoryGroup, fmt.Sprintf(`<ansi fg="username">%s</ansi> declined the invitation.`, user.Character.Name))
		}
		user.SendText(messaging.CategorySystem, `You decline the invitation.`)

	} else {
		refusal.Failed(user, "", errors.New("party decline failed"), "userId", user.UserId)
	}
	return true, nil
}

func cmdPartyList(user *users.UserRecord, currentParty *parties.Party) {
	// No rank column: party ranks (Party.Position, GetRank) are hidden until
	// positioning is designed (#295, #600). No command can set one.
	headers := []string{"Name", "Status", "Health", "Location"}
	formatting := [][]string{}

	rows := [][]string{}

	if currentParty != nil {
		isInvited := currentParty.Invited(user.UserId)
		leaderId := currentParty.LeaderUserId

		charmedMobInstanceIds := []int{}
		// A charmed companion is in GetCharmIds too; it is listed once, with
		// the companions below, not also as a charmed friend (#244).
		companionInstanceIds := map[int]bool{}

		for _, uid := range currentParty.UserIds {
			uStatus := "In Party"
			if leaderId == uid {
				uStatus = "Leader"
			}

			u := users.GetByUserId(uid)
			if u == nil {
				continue
			}
			uRoom := rooms.LoadRoom(u.Character.RoomId)
			if uRoom == nil {
				continue
			}
			uHealthPct := int(math.Floor((float64(u.Character.Health) / float64(u.Character.HealthMax.Value)) * 100))
			uHealthPctStr := fmt.Sprintf(`%d%%`, uHealthPct)
			uLoc := uRoom.Title
			healthClass := util.HealthClass(u.Character.Health, u.Character.HealthMax.Value)

			if isInvited {
				uLoc = `-`
				uHealthPctStr = `-`
				healthClass = `black-bold`
			}

			rows = append(rows, []string{
				u.Character.Name,
				uStatus,
				uHealthPctStr,
				uLoc,
			})

			rowFormat := []string{`<ansi fg="username">%s</ansi>`,
				`<ansi fg="white-bold">%s</ansi>`,
				`<ansi fg="` + healthClass + `">%s</ansi>`,
				`<ansi fg="magenta-bold">%s</ansi>`}

			formatting = append(formatting, rowFormat)

			charmedMobInstanceIds = append(charmedMobInstanceIds, u.Character.GetCharmIds()...)
			for _, comp := range u.Character.Companions {
				if comp.InstanceId != 0 {
					companionInstanceIds[comp.InstanceId] = true
				}
			}
		}

		for _, mobInstanceId := range charmedMobInstanceIds {
			if companionInstanceIds[mobInstanceId] {
				continue
			}
			m := mobs.GetInstance(mobInstanceId)
			if m == nil {
				continue
			}
			mRoom := rooms.LoadRoom(m.Character.RoomId)
			if mRoom == nil {
				continue
			}
			mHealthPct := int(math.Floor((float64(m.Character.Health) / float64(m.Character.HealthMax.Value)) * 100))
			rows = append(rows, []string{
				m.Character.Name,
				`♥friend`,
				fmt.Sprintf(`%d%%`, mHealthPct),
				mRoom.Title,
			})

			rowFormat := []string{`<ansi fg="username">%s</ansi>`,
				`<ansi fg="white-bold">%s</ansi>`,
				`<ansi fg="` + util.HealthClass(m.Character.Health, m.Character.HealthMax.Value) + `">%s</ansi>`,
				`<ansi fg="magenta-bold">%s</ansi>`}

			formatting = append(formatting, rowFormat)
		}

		// Companions: show each party member's active companions.
		for _, uid := range currentParty.UserIds {
			u := users.GetByUserId(uid)
			if u == nil {
				continue
			}
			for _, comp := range u.Character.Companions {
				if comp.InstanceId == 0 {
					continue
				}
				m := mobs.GetInstance(comp.InstanceId)
				if m == nil {
					continue
				}
				mRoom := rooms.LoadRoom(m.Character.RoomId)
				if mRoom == nil {
					continue
				}
				mHealthPct := int(math.Floor((float64(m.Character.Health) / float64(m.Character.HealthMax.Value)) * 100))
				rows = append(rows, []string{
					m.Character.Name,
					`♦companion`,
					fmt.Sprintf(`%d%%`, mHealthPct),
					mRoom.Title,
				})
				rowFormat := []string{`<ansi fg="cyan">%s</ansi>`,
					`<ansi fg="cyan">%s</ansi>`,
					`<ansi fg="` + util.HealthClass(m.Character.Health, m.Character.HealthMax.Value) + `">%s</ansi>`,
					`<ansi fg="magenta-bold">%s</ansi>`}
				formatting = append(formatting, rowFormat)
			}
		}

		for _, uid := range currentParty.InviteUserIds {
			u := users.GetByUserId(uid)
			if u == nil {
				continue
			}
			rows = append(rows, []string{
				u.Character.Name,
				`Invited`,
				`-`,
				`-`,
			})

			rowFormat := []string{`<ansi fg="username">%s</ansi>`,
				`<ansi fg="white-bold">%s</ansi>`,
				`<ansi fg="black-bold">%s</ansi>`,
				`<ansi fg="magenta-bold">%s</ansi>`}

			formatting = append(formatting, rowFormat)

		}

		partyTableData := templates.GetTable(`Party Members`, headers, rows, formatting...)
		partyTxt, _ := templates.Process("tables/generic", partyTableData, user.UserId)
		user.SendText(messaging.CategoryScreen, partyTxt)

		if isInvited {
			user.SendText(messaging.CategorySystem, `Type <ansi fg="command">party accept/decline</ansi> to finalize your party membership.`)
		}
	}
}

func cmdPartyAutoattack(user *users.UserRecord, currentParty *parties.Party, rest string) {
	// Default is on — only "off" disables it
	wasOn := autoAssists(user)

	if rest == `on` {
		user.Character.SetSetting("autoattack", "")
		if wasOn {
			user.SendText(messaging.CategorySystem, `You already have auto-attack enabled.`)
		} else {
			user.SendText(messaging.CategorySystem, `You are now auto-attacking with your party.`)
		}
	} else if rest == `off` {
		user.Character.SetSetting("autoattack", "off")
		if wasOn {
			user.SendText(messaging.CategorySystem, `You are no longer auto-attacking with your party.`)
		} else {
			user.SendText(messaging.CategorySystem, `You already have auto-attacking disabled.`)
		}
	} else {
		user.SendText(messaging.CategoryUsage, `Usage: <ansi fg="command">party autoattack [on/off]</ansi>`)
		return
	}

	dispatchPartyEvent(currentParty, `behavior`)
}

func cmdPartyLeave(user *users.UserRecord, currentParty *parties.Party) (bool, error) {
	if refuseInFight(user, fightsNow(user), "leave the party") {
		return true, nil
	}

	// Settle the shared gold pool BEFORE the departing member is removed, so
	// they still receive their share.
	settlePartyGold(currentParty)

	if currentParty.IsLeader(user.UserId) {

		if len(currentParty.UserIds) <= 1 {

			dispatchPartyEvent(currentParty, `disbanded`)

			user.EventLog.Add(`party`, `Disbanded your party`)
			user.SendText(messaging.CategorySystem, `You disbanded the party.`)
			currentParty.Disband()

			return true, nil
		}

		currentParty.LeaderUserId = 0

		// promote someone else to leader
		for _, uid := range currentParty.UserIds {
			if uid == user.UserId {
				continue
			}

			newLeaderUser := users.GetByUserId(uid)

			if newLeaderUser == nil {
				continue
			}

			currentParty.LeaderUserId = uid

			break
		}

		if currentParty.LeaderUserId > 0 {
			newLeaderUser := users.GetByUserId(currentParty.LeaderUserId)
			for _, uid := range currentParty.UserIds {
				if u := users.GetByUserId(uid); u != nil {
					if currentParty.LeaderUserId == uid {
						u.EventLog.Add(`party`, `Promoted to party leader`)
						u.SendText(messaging.CategoryGroup, `You are now the leader of the party.`)
					} else {
						u.SendText(messaging.CategoryGroup, fmt.Sprintf(`<ansi fg="username">%s</ansi> is now the leader of the party.`, newLeaderUser.Character.Name))
					}
				}
			}

			dispatchPartyEvent(currentParty, `promotion`)
		}

		currentParty.Leave(user.UserId)
		follow.PartyLeaderChanged(currentParty, user.UserId)
		user.EventLog.Add(`party`, `Left the party`)
		user.SendText(messaging.CategorySystem, `You left the party.`)

		return true, nil
	}

	dispatchPartyEvent(currentParty, `left`)

	currentParty.Leave(user.UserId)
	user.EventLog.Add(`party`, `Left the party`)
	user.SendText(messaging.CategorySystem, `You left the party.`)

	for _, uid := range currentParty.UserIds {
		if uid == user.UserId {
			continue
		}
		if u := users.GetByUserId(uid); u != nil {
			u.SendText(messaging.CategoryGroup, fmt.Sprintf(`<ansi fg="username">%s</ansi> left the party.`, user.Character.Name))
		}
	}

	return true, nil
}

// confirmPartyDisband asks before disband acts (owner 2026-12-18), for typing
// and the deck alike, as dismiss does. It is true once the player
// answered Yes about this same party; a party changed since the question
// (the player disbanded by leaving and leads another) is not disbanded.
func confirmPartyDisband(user *users.UserRecord, currentParty *parties.Party) bool {
	p, _ := user.StartPrompt(`party`, `disband`)
	if p == nil {
		return false // refused (the player is dead or busy); StartPrompt said why
	}
	p.NonModal = true
	id := strconv.Itoa(currentParty.PartyIdInternal())
	if asked, ok := p.Recall(`party`); !ok {
		p.Store(`party`, id)
	} else if asked != id {
		user.ClearPrompt()
		user.SendText(messaging.CategoryRefusal, `Your party changed before you answered. Nothing was disbanded.`)
		return false
	}
	// One wording, whatever the pool holds: the prompt knows a question by its
	// text, so words that followed the gold could lose the answer.
	q := p.AskConfirm(`Disband the party? Everyone leaves it. Any shared gold is split first.`, `Yes`, `No`)
	if !q.Done {
		user.SendText(messaging.CategoryScreen, menu.Render(*q.Menu, user.WrapWidth()))
		return false
	}
	user.ClearPrompt()
	if q.Response != `yes` {
		user.SendText(messaging.CategorySystem, `You keep the party together.`)
		return false
	}
	return true
}

func cmdPartyDisband(user *users.UserRecord, currentParty *parties.Party) (bool, error) {
	if !currentParty.IsLeader(user.UserId) {
		refusal.NotPartyLeader(user, "disband the party")
		return true, nil
	}
	if refuseInFight(user, partyFights(currentParty), "disband the party") {
		return true, nil
	}
	if !confirmPartyDisband(user, currentParty) {
		return true, nil
	}

	// Settle the shared gold pool BEFORE disbanding, so every member gets
	// their share.
	settlePartyGold(currentParty)

	for _, uid := range currentParty.UserIds {
		if uid == user.UserId {
			continue
		}
		if u := users.GetByUserId(uid); u != nil {
			u.SendText(messaging.CategoryGroup, fmt.Sprintf(`<ansi fg="username">%s</ansi> disbanded the party.`, user.Character.Name))
		}
	}
	for _, uid := range currentParty.InviteUserIds {
		if u := users.GetByUserId(uid); u != nil {
			u.SendText(messaging.CategoryGroup, fmt.Sprintf(`<ansi fg="username">%s</ansi> disbanded the party.`, user.Character.Name))
		}
	}

	dispatchPartyEvent(currentParty, `disbanded`)

	currentParty.Disband()
	user.EventLog.Add(`party`, `Disbanded the party`)
	user.SendText(messaging.CategorySystem, `You disbanded the party.`)

	return true, nil
}

func cmdPartyKick(user *users.UserRecord, currentParty *parties.Party, rest string) {
	if !currentParty.IsLeader(user.UserId) {
		refusal.NotPartyLeader(user, "remove members")
		return
	}
	if refuseInFight(user, partyFights(currentParty), "kick anyone") {
		return
	}

	if rest == `` {
		refusal.Prompt(user, "kick", refusal.Whom, "party kick <name>")
		return
	}

	// Settle the shared gold pool BEFORE the kicked member is removed, so
	// they still receive their share.
	settlePartyGold(currentParty)

	kickUserId, matchUser, found := findPartyMemberByName(currentParty, rest)
	if !found {
		refusal.NotPartyMember(user, rest)
		return
	}

	dispatchPartyEvent(currentParty, `left`)

	// A leader who kicks themselves is promoted away by Party.Leave, so the
	// old leader is read before it (V67).
	oldLeader := currentParty.LeaderUserId
	currentParty.Leave(kickUserId)

	if u := users.GetByUserId(kickUserId); u != nil {
		u.SendText(messaging.CategoryGroup, `You were kicked from the party.`)
	}

	for _, uid := range currentParty.UserIds {
		if u := users.GetByUserId(uid); u != nil {
			u.SendText(messaging.CategoryGroup, fmt.Sprintf(`<ansi fg="username">%s</ansi> was kicked from the party.`, matchUser))
		}
	}

	follow.PartyLeaderChanged(currentParty, oldLeader)
}

func cmdPartyPromote(user *users.UserRecord, currentParty *parties.Party, rest string) {
	if !currentParty.IsLeader(user.UserId) {
		refusal.NotPartyLeader(user, "promote a member")
		return
	}
	if refuseInFight(user, partyFights(currentParty), "promote anyone") {
		return
	}

	if rest == `` {
		refusal.Prompt(user, "promote", refusal.Whom, "party promote <name>")
		return
	}

	promoteUserId, matchUser, found := findPartyMemberByName(currentParty, rest)
	if !found {
		refusal.NotPartyMember(user, rest)
		return
	}

	dispatchPartyEvent(currentParty, `promotion`)

	currentParty.LeaderUserId = promoteUserId

	if u := users.GetByUserId(promoteUserId); u != nil {
		u.EventLog.Add(`party`, `Promoted to party leader`)
		u.SendText(messaging.CategoryGroup, `You have been promoted to party leader.`)
	}

	for _, uid := range currentParty.UserIds {
		if uid != promoteUserId {
			if u := users.GetByUserId(uid); u != nil {
				u.SendText(messaging.CategoryGroup, fmt.Sprintf(`<ansi fg="username">%s</ansi> is now the party leader.`, matchUser))
			}
		}
	}

	follow.PartyLeaderChanged(currentParty, user.UserId)
}

// lootModeOf is p's loot mode, ffa until one is set.
func lootModeOf(p *parties.Party) string {
	if p.LootMode == `` {
		return `ffa`
	}
	return p.LootMode
}

// cmdPartyLoot sets the party's corpse-loot distribution mode. Leader-only.
// Accepts several aliases for each of the three canonical modes and announces
// the change to the whole party.
func cmdPartyLoot(user *users.UserRecord, currentParty *parties.Party, rest string) (bool, error) {
	if !currentParty.IsLeader(user.UserId) {
		refusal.NotPartyLeader(user, "set the loot mode")
		return true, nil
	}

	// Canonicalize the requested mode from its aliases.
	mode := ``
	switch strings.ToLower(strings.TrimSpace(rest)) {
	case `ffa`, `free`, `freeforall`, `free-for-all`:
		mode = `ffa`
	case `roundrobin`, `rr`, `round-robin`, `round`:
		mode = `roundrobin`
	case `leaderhold`, `leader`, `hold`, `master`:
		mode = `leaderhold`
	}

	if mode == `` {
		// Unrecognized or empty: show usage + the current mode without changing.
		current := lootModeOf(currentParty)
		user.SendText(messaging.CategoryUsage, `Usage: <ansi fg="command">party loot [ffa/roundrobin/leaderhold]</ansi>`)
		user.SendText(messaging.CategoryUsage, `  <ansi fg="command">ffa</ansi>         - Free-for-all: anyone can loot corpses.`)
		user.SendText(messaging.CategoryUsage, `  <ansi fg="command">roundrobin</ansi>  - Loot rights rotate through party members.`)
		user.SendText(messaging.CategoryUsage, `  <ansi fg="command">leaderhold</ansi>  - Only the leader may loot corpses.`)
		user.SendText(messaging.CategorySystem, fmt.Sprintf(`The current loot mode is <ansi fg="magenta-bold">%s</ansi>.`, current))
		return true, nil
	}

	// Asking for the rule (above) is fine in a fight; changing it is not.
	if refuseInFight(user, partyFights(currentParty), "change the loot rule") {
		return true, nil
	}

	currentParty.LootMode = mode

	// Friendly label for the announcement.
	label := mode
	switch mode {
	case `ffa`:
		label = `free-for-all`
	case `roundrobin`:
		label = `round-robin`
	case `leaderhold`:
		label = `leader-only`
	}

	for _, uid := range currentParty.UserIds {
		u := users.GetByUserId(uid)
		if u == nil {
			continue
		}
		if uid == user.UserId {
			user.SendText(messaging.CategorySystem, fmt.Sprintf(`You set the party loot mode to <ansi fg="magenta-bold">%s</ansi>.`, label))
		} else {
			u.SendText(messaging.CategoryGroup, fmt.Sprintf(`<ansi fg="username">%s</ansi> set the party loot mode to <ansi fg="magenta-bold">%s</ansi>.`, user.Character.Name, label))
		}
	}

	dispatchPartyEvent(currentParty, `behavior`)

	return true, nil
}

// settlePartyGold splits the party's shared gold pool evenly across members
// (remainder to the leader), credits each member's character gold, emits a
// gold-sync event so prompts/GMCP update, and tells each member their share.
// SettleGold is a pure computation in the parties package (which does not
// import internal/users); the crediting + announcement happen here in the
// command layer. Returns the total gold paid out (0 if the pool was empty).
func settlePartyGold(currentParty *parties.Party) int {
	payouts := currentParty.SettleGold()
	if len(payouts) == 0 {
		return 0
	}

	total := 0
	reserved := 0
	for uid, amount := range payouts {
		if amount <= 0 {
			continue
		}
		u := users.GetByUserId(uid)
		if u == nil {
			// Member is offline/unloaded; keep their share in the pool rather
			// than destroying it (SettleGold already zeroed the pool). Re-pooled
			// below so gold is conserved for when they next settle.
			reserved += amount
			continue
		}
		total += amount
		u.Character.Gold += amount
		// Reuse the solo/pool gold-sync event shape (Task 11 / get.go): a
		// credit is signalled with a negative GoldChange so prompts refresh.
		events.AddToQueue(events.EquipmentChange{
			UserId:     uid,
			GoldChange: -amount,
		})
		u.SendText(messaging.CategoryLoot,
			fmt.Sprintf(`Your share of the party pool: <ansi fg="yellow-bold">%s gold</ansi>.`, util.FormatNumber(amount)))
	}
	currentParty.GoldPool += reserved // conserve: undistributed shares stay pooled
	return total
}

// cmdPartyGold reports or splits the shared party gold pool. Any member may
// trigger a split. With no argument (or "split"), the pool is settled and
// paid out; otherwise the current pool balance is shown.
func cmdPartyGold(user *users.UserRecord, currentParty *parties.Party, rest string) (bool, error) {
	arg := strings.ToLower(strings.TrimSpace(rest))

	if arg == `` || strings.HasPrefix(arg, `split`) {
		if currentParty.GoldPool == 0 {
			user.SendText(messaging.CategoryRefusal, `The party pool is empty.`)
			return true, nil
		}
		settlePartyGold(currentParty)
		return true, nil
	}

	user.SendText(messaging.CategorySystem,
		fmt.Sprintf(`The party pool holds <ansi fg="yellow-bold">%s gold</ansi>.`, util.FormatNumber(currentParty.GoldPool)))
	user.SendText(messaging.CategorySystem, `Type <ansi fg="command">party gold split</ansi> to divide it among members.`)
	return true, nil
}

func cmdPartyChat(user *users.UserRecord, currentParty *parties.Party, rest string) {
	if len(rest) == 0 {
		refusal.Prompt(user, "party chat", refusal.What, "party chat <message>")
		return
	}

	// Neutralise <ansi> markup before interpolation.
	rest = util.EscapeAnsiTags(rest)

	for _, uId := range currentParty.GetMembers() {
		if uId == user.UserId {
			continue
		}
		if u := users.GetByUserId(uId); u != nil {
			msg := fmt.Sprintf(`<ansi fg="magenta">(party)</ansi> <ansi fg="username">%s</ansi> says, "<ansi fg="yellow">%s</ansi>"`, user.Character.Name, rest)
			u.SendText(messaging.CategoryBroadcast, msg)
		}
	}

	user.SendText(messaging.CategoryBroadcast, fmt.Sprintf(`<ansi fg="magenta">(party)</ansi> You say, "<ansi fg="yellow">%s</ansi>"`, rest))

	events.AddToQueue(events.Communication{
		SourceUserId: user.UserId,
		CommType:     `party`,
		Name:         user.Character.Name,
		Message:      rest,
	})
}

// cmdPartyAdmin dispatches party admin subcommands. All subcommands require
// the party.debug role permission (admin users always pass).
func cmdPartyAdmin(user *users.UserRecord, rest string) (bool, error) {
	if !user.HasRolePermission(`party.debug`) {
		user.SendText(messaging.CategoryRefusal, `You do not have <ansi fg="command">party.debug</ansi> permission.`)
		return true, nil
	}

	args := util.SplitButRespectQuotes(rest)
	sub := ``
	if len(args) > 0 {
		sub = strings.ToLower(args[0])
	}

	switch sub {
	case `list-npc`:
		cmdPartyAdminListNPC(user)
	case `show`:
		idStr := ``
		if len(args) > 1 {
			idStr = args[1]
		}
		cmdPartyAdminShow(user, idStr)
	default:
		user.SendText(messaging.CategoryUsage, `Usage: <ansi fg="command">party admin list-npc</ansi>`)
		user.SendText(messaging.CategoryUsage, `       <ansi fg="command">party admin show <id></ansi>`)
	}
	return true, nil
}

// cmdPartyAdminListNPC lists all parties whose leader is an NPC.
func cmdPartyAdminListNPC(user *users.UserRecord) {
	all := parties.ListAllParties()
	lines := []string{}
	for _, p := range all {
		if p.Leader == nil || p.Leader.IsPlayer() {
			continue
		}
		homeStr := `-`
		if p.HomeRoomId != 0 {
			homeStr = strconv.Itoa(p.HomeRoomId)
		}
		helpStr := `-`
		if p.HelpRoomId != 0 {
			helpStr = strconv.Itoa(p.HelpRoomId)
		}
		lines = append(lines, fmt.Sprintf(
			`  #%-3d  Leader: %-30s Members: %-3d HomeRoom: %-6s HelpRoom: %s`,
			p.PartyIdInternal(),
			fmt.Sprintf(`%s (mob %d)`, p.Leader.GetName(), p.Leader.GetMobInstanceId()),
			len(p.Members),
			homeStr,
			helpStr,
		))
	}
	if len(lines) == 0 {
		user.SendText(messaging.CategoryAdmin, `No active NPC parties.`)
		return
	}
	user.SendText(messaging.CategoryAdmin, `NPC Parties:`)
	for _, l := range lines {
		user.SendText(messaging.CategoryAdmin, l)
	}
}

// cmdPartyAdminShow dumps full state of one party by PartyIdInternal().
func cmdPartyAdminShow(user *users.UserRecord, idStr string) {
	if idStr == `` {
		user.SendText(messaging.CategoryUsage, `Usage: <ansi fg="command">party admin show <id></ansi>`)
		return
	}
	targetId, err := strconv.Atoi(idStr)
	if err != nil || targetId <= 0 {
		user.SendText(messaging.CategoryAdmin, fmt.Sprintf(`Invalid party id: %s`, idStr))
		return
	}

	var found *parties.Party
	for _, p := range parties.ListAllParties() {
		if p.PartyIdInternal() == targetId {
			found = p
			break
		}
	}
	if found == nil {
		user.SendText(messaging.CategoryAdmin, fmt.Sprintf(`No party with id %d.`, targetId))
		return
	}

	homeStr := `(none)`
	if found.HomeRoomId != 0 {
		homeStr = strconv.Itoa(found.HomeRoomId)
	}
	helpStr := `(none)`
	if found.HelpRoomId != 0 {
		helpStr = strconv.Itoa(found.HelpRoomId)
	}

	user.SendText(messaging.CategoryScreen, fmt.Sprintf(`Party #%d`, found.PartyIdInternal()))

	if found.Leader != nil {
		leaderRoom := 0
		if r := found.Leader.GetRoom(); r != nil {
			leaderRoom = r.RoomId
		}
		if found.Leader.IsPlayer() {
			user.SendText(messaging.CategoryAdmin, fmt.Sprintf(
				`  Leader: %s (player %d, room %d)`,
				found.Leader.GetName(),
				found.Leader.GetUserId(),
				leaderRoom,
			))
		} else {
			user.SendText(messaging.CategoryAdmin, fmt.Sprintf(
				`  Leader: %s (mob %d, room %d)`,
				found.Leader.GetName(),
				found.Leader.GetMobInstanceId(),
				leaderRoom,
			))
		}
	} else {
		user.SendText(messaging.CategoryAdmin, `  Leader: (none)`)
	}

	user.SendText(messaging.CategoryScreen, `  Members:`)
	for _, m := range found.Members {
		memberRoom := 0
		if r := m.GetRoom(); r != nil {
			memberRoom = r.RoomId
		}
		leaderTag := ``
		if found.Leader != nil && m == found.Leader {
			leaderTag = ` [LEADER]`
		}
		if m.IsPlayer() {
			user.SendText(messaging.CategoryAdmin, fmt.Sprintf(
				`    %s (player %d, room %d)%s`,
				m.GetName(), m.GetUserId(), memberRoom, leaderTag,
			))
		} else {
			user.SendText(messaging.CategoryAdmin, fmt.Sprintf(
				`    %s (mob %d, room %d)%s`,
				m.GetName(), m.GetMobInstanceId(), memberRoom, leaderTag,
			))
		}
	}

	user.SendText(messaging.CategoryScreen, fmt.Sprintf(`  Home room: %s`, homeStr))
	user.SendText(messaging.CategoryScreen, fmt.Sprintf(`  Help room: %s`, helpStr))
}
