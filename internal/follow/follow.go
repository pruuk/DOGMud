package follow

import (
	"fmt"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/gametime"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/parties"
	"github.com/GoMudEngine/GoMud/internal/refusal"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/GoMud/internal/util"
)

// Every follow line lives in this file: the narration guard keys them by
// follow/follow.go.

// alreadyFollows reports whether source already follows target: by `follow`,
// or as a member of the party target leads, whom party auto-follow moves
// with the leader (usercommands.Go).
func alreadyFollows(source, target Who) bool {
	if target == (Who{}) {
		return false
	}
	if current, ok := Following(source); ok && current == target {
		return true
	}
	if source.UserId > 0 && target.UserId > 0 {
		if p := parties.Get(source.UserId); p != nil && p.IsMember(source.UserId) &&
			p.IsLeader(target.UserId) && !p.IsLeader(source.UserId) {
			return true
		}
	}
	return false
}

// readerSight is what u makes out of their own room, the sight a follow line
// told to u hides the other party's name at (#454).
func readerSight(u *users.UserRecord) messaging.SightDecision {
	room := rooms.LoadRoom(u.Character.RoomId)
	if room == nil {
		return messaging.SightNone
	}
	return messaging.ParticipantSight(u.Character, room)
}

// partyMemberLine is what a party member who is not the leader reads after
// follow stop: they still follow the leader until they leave the party
// (owner 2026-12-15). Empty for anyone else. The leader's name is hidden at
// the member's sight.
func partyMemberLine(user *users.UserRecord, sight messaging.SightDecision) string {
	p := parties.Get(user.UserId)
	if p == nil || p.LeaderUserId == 0 || p.LeaderUserId == user.UserId || !p.IsMember(user.UserId) {
		return ``
	}
	leader := users.GetByUserId(p.LeaderUserId)
	if leader == nil {
		return ``
	}
	return messaging.HideNames(
		fmt.Sprintf(`You're in <ansi fg="username">%s</ansi>'s party, so you still follow them. Type <ansi fg="command">party leave</ansi> to stop.`, leader.Character.Name),
		[]string{leader.Character.Name}, sight)
}

// PartyLostLine is what a party member reads when the leader leaves and they
// cannot see them go (owner ruling 2026-10-17); they stay in the party.
const PartyLostLine = `You can't see where the party leader went, so you stay here.`

// ShadowSpottedLine is what a shadower reads when it arrives in its quarry's
// room no longer hidden.
const ShadowSpottedLine = "You've been spotted. Your shadow ends."

// ShadowLostSightLine is what a player shadower reads when it cannot see its
// quarry leave (answer 3; the words approved with answer 9).
const ShadowLostSightLine = "You lose sight of your quarry. Your shadow ends."

// The Followers setting's lines (spec section 2, answer 9). The %s lines take
// the leader's name, tagged and hidden at the reader's sight. Companions are
// never held (owner, 2026-12-16), so answer 9's companions line is not used.
const (
	FollowersOffPartyLine  = "Your party leader has turned followers off. You stay put when they leave."
	FollowersOnPartyLine   = "Your party leader has turned followers on. You walk with them again."
	followersOffFollowLine = "%s has turned followers off. You stay put when they leave."
	followersOnFollowLine  = "%s has turned followers on. You walk with them again."
	followersRefusedLine   = "%s isn't taking followers right now."
)

// FollowersOffNewLeaderLine goes to a player who becomes party leader with
// Followers off (owner, 2026-12-16, F3b review: "B").
const FollowersOffNewLeaderLine = "Your followers are OFF: your party stays put when you leave."

// sendLostLine tells a player follower who could not see the leader leave that
// they stay where they are. The follow is kept (owner 2026-12-15).
func sendLostLine(u *users.UserRecord, kind Kind, leader *characters.Character, leaderIsMob bool) {
	if kind == KindParty {
		u.SendText(messaging.CategoryRoomExit, PartyLostLine)
		return
	}
	tag := `username`
	if leaderIsMob {
		tag = `mobname`
	}
	u.SendText(messaging.CategoryRoomExit, messaging.HideNames(
		fmt.Sprintf(`You can't see where <ansi fg="%s">%s</ansi> went, so you stay here.`, tag, leader.Name),
		[]string{leader.Name}, readerSight(u)))
}

// sendGoAfterLine tells a follower they are catching up with a leader one
// room away (spec 1.5a). The leader's name is hidden at the follower's sight.
func sendGoAfterLine(u *users.UserRecord, leader *characters.Character) {
	u.SendText(messaging.CategoryRoomExit, messaging.HideNames(
		fmt.Sprintf(`You go after <ansi fg="username">%s</ansi>.`, leader.Name),
		[]string{leader.Name}, readerSight(u)))
}

// expireFollows ends every follow whose typed period ran out by round, with a
// line to each side.
func expireFollows(round uint64) {

	for fId, rNum := range followLimits {
		if rNum > round {
			continue
		}

		wasFollowing := stopFollowing(fId)

		followTargetUser, followTargetMob := wasFollowing.User(), wasFollowing.Mob()
		followSourceUser, followSourceMob := fId.User(), fId.Mob()

		// user being followed?
		if followTargetUser != nil {

			// user doing the following? Tell both users, each with the
			// other's name hidden at their own sight, as `follow stop` does.
			if followSourceUser != nil {
				followTargetUser.SendText(messaging.CategoryEmote, messaging.CapitalizeStart(messaging.HideSpeakerNames(
					fmt.Sprintf(`<ansi fg="username">%s</ansi> stopped following you.`, followSourceUser.Character.Name),
					[]string{followSourceUser.Character.Name}, readerSight(followTargetUser))))
				followSourceUser.SendText(messaging.CategorySystem, messaging.HideNames(
					fmt.Sprintf(`You are no longer following <ansi fg="username">%s</ansi>.`, followTargetUser.Character.Name),
					[]string{followTargetUser.Character.Name}, readerSight(followSourceUser)))
				continue
			}

			// mob doing the following? tell the target user
			if followSourceMob != nil {
				followTargetUser.SendText(messaging.CategoryMobEmote, messaging.CapitalizeStart(messaging.HideNames(
					fmt.Sprintf(`<ansi fg="mobname">%s</ansi> stopped following you.`, followSourceMob.Character.Name),
					[]string{followSourceMob.Character.Name}, readerSight(followTargetUser))))
				continue
			}

			continue
		}

		// mob being followed?
		if followTargetMob != nil {

			// user doing the following? Tell the following user
			if followSourceUser != nil {
				followSourceUser.SendText(messaging.CategorySystem, messaging.HideNames(
					fmt.Sprintf(`You are no longer following <ansi fg="mobname">%s</ansi>.`, followTargetMob.Character.Name),
					[]string{followTargetMob.Character.Name}, readerSight(followSourceUser)))
			}

			continue
		}

	}
}

//
// Commands
//

// FollowUser is the body of the player's `follow` command (usercommands.Follow).
func FollowUser(rest string, user *users.UserRecord, room *rooms.Room, flags events.EventFlag) (bool, error) {

	if rest == "" {
		refusal.Prompt(user, "follow", refusal.Whom, "follow <name>")
		return true, nil
	}

	// `follow` works inside a party (owner 2026-10-17): it once refused
	// there outright. A member's party leader is someone they already follow.

	args := util.SplitButRespectQuotes(strings.ToLower(rest))

	followTargetName := args[0]
	followAction := `follow`
	followEndRound := uint64(0)

	if rest == `stop` || rest == `lose` {
		followAction = rest
		followTargetName = ``
	}

	gd := gametime.GetDate(util.GetRoundCount())

	if len(args) > 1 {
		followEndRound = gd.AddPeriod(strings.Join(args[1:], ` `))
	}

	// followEndRound == 0 means no expiry: a follow ends only by a choice,
	// the follower's follow stop or the leader's follow lose, or when either
	// side leaves the game (owner 2026-12-15).

	// #454: a typed name resolves only at full sight, as for every command
	// that names a creature (actions.AimBySight). `stop` and `lose` name no
	// one and need no sight. A shape becomes the "@id" or "#id" it stands for.
	if len(followTargetName) > 0 {
		name, aimRefusal := actions.AimBySight(user.Character, user.UserId, room, followTargetName, `follow`)
		if aimRefusal != `` {
			user.SendText(messaging.CategoryRefusal, aimRefusal)
			return true, nil
		}
		followTargetName = name
	}
	followerSight := messaging.ParticipantSight(user.Character, room)

	userId, mobInstId := 0, 0
	if len(followTargetName) > 0 {
		userId, mobInstId = room.FindByNameSeenBy(user.Character, followTargetName)
	}

	followCommandTarget := Who{UserId: userId, MobInstanceId: mobInstId}
	followCommandSource := Who{UserId: user.UserId}

	if followCommandTarget.UserId == followCommandSource.UserId {
		user.SendText(messaging.CategoryRefusal, `You can't target yourself.`)
		return true, nil
	}

	// Lose any followers
	if followAction == `lose` {

		if lostFollowers := loseFollowers(followCommandSource); len(lostFollowers) > 0 {

			// Tell all the followers they
			for _, fId := range lostFollowers {
				if fId.UserId == 0 {
					continue
				}

				if followerUser := users.GetByUserId(fId.UserId); followerUser != nil {
					lostSight := readerSight(followerUser)
					followerUser.SendText(messaging.CategoryEmote, messaging.HideNames(
						fmt.Sprintf(`You are no longer following <ansi fg="username">%s</ansi>.`, user.Character.Name),
						[]string{user.Character.Name}, lostSight))
				}
			}

		}

		// Party members follow their leader without `follow`, so follow lose
		// does not stop them; say so rather than "Nobody" (owner 2026-12-15).
		if p := parties.Get(user.UserId); p != nil && p.IsLeader(user.UserId) && len(p.UserIds) > 1 {
			user.SendText(messaging.CategorySystem, `Your party still follows you.`)
		} else {
			user.SendText(messaging.CategorySystem, `Nobody is following you.`)
		}

		return true, nil
	}

	// Stop following someone?
	if followAction == `stop` {

		wasFollowing := stopFollowing(followCommandSource)

		// A party member still follows the party leader after follow stop;
		// tell them how that ends (owner 2026-12-15). Deferred, so it comes
		// after whichever line below is sent.
		partyLine := partyMemberLine(user, followerSight)
		if partyLine != `` {
			defer user.SendText(messaging.CategorySystem, partyLine)
		}

		if wasFollowing.UserId > 0 {

			if followUser := users.GetByUserId(wasFollowing.UserId); followUser != nil {
				// The followed user reads the FOLLOWER's name, hidden at the
				// followed user's own sight in their own room (#454); the
				// follower's line hides the followed name at the follower's
				// sight, as the start line does.
				followedSight := readerSight(followUser)
				followUser.SendText(messaging.CategoryEmote, messaging.CapitalizeStart(messaging.HideSpeakerNames(
					fmt.Sprintf(`<ansi fg="username">%s</ansi> stopped following you.`, user.Character.Name),
					[]string{user.Character.Name}, followedSight)))
				user.SendText(messaging.CategorySystem, messaging.HideNames(
					fmt.Sprintf(`You are no longer following <ansi fg="username">%s</ansi>.`, followUser.Character.Name),
					[]string{followUser.Character.Name}, followerSight))
				return true, nil
			}

		}

		if wasFollowing.MobInstanceId > 0 {

			if followMob := mobs.GetInstance(wasFollowing.MobInstanceId); followMob != nil {
				user.SendText(messaging.CategorySystem, messaging.HideNames(
					fmt.Sprintf(`You are no longer following <ansi fg="mobname">%s</ansi>.`, followMob.Character.Name),
					[]string{followMob.Character.Name}, followerSight))
				return true, nil
			}

		}

		if partyLine == `` {
			user.SendText(messaging.CategoryRefusal, `You aren't following anyone.`)
		}

		return true, nil
	}

	// Already following them, by `follow` or as their party member? Say so
	// rather than starting the same follow again.
	if alreadyFollows(followCommandSource, followCommandTarget) {
		name, tagged := ``, ``
		if targetUser := users.GetByUserId(followCommandTarget.UserId); followCommandTarget.UserId > 0 && targetUser != nil {
			name = targetUser.Character.Name
			tagged = fmt.Sprintf(`<ansi fg="username">%s</ansi>`, name)
		} else if targetMob := mobs.GetInstance(followCommandTarget.MobInstanceId); followCommandTarget.MobInstanceId > 0 && targetMob != nil {
			name = targetMob.Character.Name
			tagged = fmt.Sprintf(`<ansi fg="mobname">%s</ansi>`, name)
		}
		if name != `` {
			user.SendText(messaging.CategoryRefusal, messaging.HideNames(
				fmt.Sprintf(`You're already following %s.`, tagged), []string{name}, followerSight))
			return true, nil
		}
	}

	// Followers off refuses a new follow (spec section 2), after the
	// "already following" check: a follower of a leader who turned it off
	// is still following. The target's name hidden at the follower's sight.
	if followersOff(followCommandTarget) {
		if targetUser := followCommandTarget.User(); targetUser != nil {
			name := targetUser.Character.Name
			user.SendText(messaging.CategoryRefusal, messaging.CapitalizeStart(messaging.HideNames(
				fmt.Sprintf(followersRefusedLine, `<ansi fg="username">`+name+`</ansi>`), []string{name}, followerSight)))
		}
		return true, nil
	}

	// Default behavior is follow
	if followCommandTarget.UserId > 0 {

		startFollow(followCommandTarget, followCommandSource, followEndRound)

		targetUser := users.GetByUserId(followCommandTarget.UserId)

		// Each side's line hides the other's name at that reader's sight: a
		// follower who aimed at a shape never learned the name, and a target
		// who cannot see reads "Someone".
		user.SendText(messaging.CategorySystem, messaging.HideNames(
			fmt.Sprintf(`You start following <ansi fg="username">%s</ansi>.`, targetUser.Character.Name),
			[]string{targetUser.Character.Name}, followerSight))

		targetUser.SendText(messaging.CategoryEmote, messaging.CapitalizeStart(messaging.HideSpeakerNames(
			fmt.Sprintf(`<ansi fg="username">%s</ansi> is following you.`, user.Character.Name),
			[]string{user.Character.Name}, messaging.ParticipantSight(targetUser.Character, room))))

		return true, nil
	}

	if followCommandTarget.MobInstanceId > 0 {

		targetMob := mobs.GetInstance(followCommandTarget.MobInstanceId)

		startFollow(followCommandTarget, followCommandSource, followEndRound)

		user.SendText(messaging.CategorySystem, messaging.HideNames(
			fmt.Sprintf(`You start following <ansi fg="mobname">%s</ansi>.`, targetMob.Character.Name),
			[]string{targetMob.Character.Name}, followerSight))

		return true, nil
	}

	refusal.NotHereCreature(user)

	return true, nil
}

// FollowMob is the body of the mob `follow` command (mobcommands.Follow).
func FollowMob(rest string, mob *mobs.Mob, room *rooms.Room) (bool, error) {

	if rest == "" {
		return true, nil
	}

	args := util.SplitButRespectQuotes(strings.ToLower(rest))

	followTargetName := args[0]
	followAction := `follow`
	followEndRound := uint64(0)

	if rest == `stop` || rest == `lose` {
		followAction = rest
		followTargetName = ``
	}

	gd := gametime.GetDate(util.GetRoundCount())

	if len(args) > 1 {
		followEndRound = gd.AddPeriod(strings.Join(args[1:], ` `))
	}

	// followEndRound == 0 means no expiry: a follow ends only by a choice,
	// the follower's follow stop or the leader's follow lose, or when either
	// side leaves the game (owner 2026-12-15).

	userId, mobInstId := 0, 0
	if len(followTargetName) > 0 {
		userId, mobInstId = room.FindByName(followTargetName)
	}

	followCommandTarget := Who{UserId: userId, MobInstanceId: mobInstId}
	followCommandSource := Who{MobInstanceId: mob.InstanceId}

	if followCommandTarget.MobInstanceId == followCommandSource.MobInstanceId {
		return true, nil
	}

	// Lose any followers
	if followAction == `lose` {

		if lostFollowers := loseFollowers(followCommandSource); len(lostFollowers) > 0 {

			// Tell all the followers they
			for _, fId := range lostFollowers {
				if fId.UserId == 0 {
					continue
				}

				if followerUser := users.GetByUserId(fId.UserId); followerUser != nil {
					followerUser.SendText(messaging.CategoryMobEmote, messaging.HideNames(
						fmt.Sprintf(`You are no longer following <ansi fg="mobname">%s</ansi>.`, mob.Character.Name),
						[]string{mob.Character.Name}, readerSight(followerUser)))
				}
			}

			return true, nil
		}

		return true, nil
	}

	// Stop following someone?
	if followAction == `stop` {

		wasFollowing := stopFollowing(followCommandSource)

		if wasFollowing.UserId > 0 {

			if followUser := users.GetByUserId(wasFollowing.UserId); followUser != nil {
				// The MOB's name, hidden at the followed player's sight. It
				// used to print the player's own name (#454).
				followUser.SendText(messaging.CategoryMobEmote, messaging.CapitalizeStart(messaging.HideNames(
					fmt.Sprintf(`<ansi fg="mobname">%s</ansi> stopped following you.`, mob.Character.Name),
					[]string{mob.Character.Name}, readerSight(followUser))))
				return true, nil
			}

		}

		return true, nil
	}

	// Followers off refuses a new follow silently (spec section 2), before
	// the path is cleared, so a refused mob is left as it was.
	if followersOff(followCommandTarget) {
		return true, nil
	}

	// Default behavior is follow

	// If they are on a path, clear it. The follow takes priority.
	mob.Path.Clear()

	if followCommandTarget.UserId > 0 {

		startFollow(followCommandTarget, followCommandSource, followEndRound)

		targetUser := users.GetByUserId(followCommandTarget.UserId)

		// The mob's name, hidden at the followed player's sight, as its
		// `follow stop` line is (#554).
		targetUser.SendText(messaging.CategoryMobEmote, messaging.CapitalizeStart(messaging.HideNames(
			fmt.Sprintf(`<ansi fg="mobname">%s</ansi> is following you.`, mob.Character.Name),
			[]string{mob.Character.Name}, readerSight(targetUser))))

		return true, nil
	}

	if followCommandTarget.MobInstanceId > 0 {

		startFollow(followCommandTarget, followCommandSource, followEndRound)

		return true, nil
	}

	return false, nil
}
