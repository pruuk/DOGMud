package actions

import (
	"fmt"
	"slices"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/combat"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/contest"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/questengine"
	"github.com/GoMudEngine/GoMud/internal/refusal"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/skills"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// ShadowingConditionId is condition 87, "Shadowing": held while a shadow is
// live. It is named here and nowhere else (internal/guards/shadow_follow_guard_test.go).
const ShadowingConditionId = 87

// The two misc-data keys that hold a shadow's quarry. At most one is set.
// Only this file reads or writes them (internal/guards/shadow_follow_guard_test.go); every
// other package goes through ShadowTargetOf, ClearShadow and EndShadow.
const (
	shadowTargetUserKey = "shadow-target-user"
	shadowTargetMobKey  = "shadow-target-mob"
)

// shadowSensedLine is what a player target reads when it senses a shadower.
const shadowSensedLine = "You sense someone following close behind you."

// ShadowOptions parameterizes a shadow attempt.
// Exactly one of TargetMobInstanceId / TargetUserId must be set.
type ShadowOptions struct {
	TargetMobInstanceId int
	TargetUserId        int
}

// ShadowResult is the structured outcome of a shadow attempt.
type ShadowResult struct {
	Succeeded  bool   // target id was stored and shadow tracking began
	Detected   bool   // target won the initial sense roll
	TargetName string // display name of the target
	OnCooldown bool   // attempt was blocked by shadow cooldown
	Reason     string // when Succeeded==false and !OnCooldown, why
}

// Shadow attempts to track a target while hidden. The actor must be hidden
// (Character.IsHidden). On success it stores the target's id (ShadowTargetOf
// reads it back) and applies ShadowingConditionId, so
// the follow engine (internal/follow/shadow.go) moves the actor after its quarry. The target
// then makes the initial sense roll (ShadowSenseRoll), player or mob alike:
// if it wins it senses pursuit (Detected=true), but the shadow begins either
// way, unless the target is a player with Followers off: then one it senses
// ends at once, and one it has ever sensed is refused.
func Shadow(actor Actor, opts ShadowOptions) ShadowResult {
	char := actor.GetCharacter()

	// Must be hidden to shadow.
	if !char.IsHidden() {
		actor.SendText(messaging.CategoryRefusal,
			"You must be hidden to shadow someone. "+
				`Try <ansi fg="command">sneak</ansi> first.`)
		return ShadowResult{Reason: "not hidden"}
	}

	// Combat gate.
	if char.IsInCombat() {
		refusal.WhileFighting(actor, "shadow anyone")
		return ShadowResult{Reason: "in combat"}
	}

	// Require a target.
	if opts.TargetMobInstanceId == 0 && opts.TargetUserId == 0 {
		refusal.Prompt(actor, "shadow", refusal.Whom, "shadow <name>")
		return ShadowResult{Reason: "no target"}
	}

	// A quarry with Followers off that has sensed this actor refuses it. Asked
	// before the cooldown, so the refusal costs none.
	if opts.TargetMobInstanceId == 0 {
		if q := users.GetByUserId(opts.TargetUserId); q != nil && sensedUnderFollowersOff(NewUserActor(q), actor) {
			actor.SendText(messaging.CategoryRefusal, shadowRefusedLine)
			return ShadowResult{Reason: "sensed, followers off"}
		}
	}

	cfg := configs.GetBalanceConfig()
	cooldownKey := skills.Skullduggery.String(`shadow`)

	// Check cooldown before doing target resolution.
	if !char.TryCooldown(cooldownKey,
		fmt.Sprintf(`%d rounds`, cfg.ShadowCooldown)) {
		return ShadowResult{OnCooldown: true}
	}

	if opts.TargetMobInstanceId > 0 {
		return shadowMob(actor, opts.TargetMobInstanceId)
	}

	return shadowPlayer(actor, opts.TargetUserId)
}

// shadowMob handles the mob-target shadow path.
func shadowMob(actor Actor, mobInstanceId int) ShadowResult {
	m := mobs.GetInstance(mobInstanceId)
	if m == nil {
		refusal.NotHereCreature(actor)
		return ShadowResult{Reason: "target not found"}
	}

	char := actor.GetCharacter()
	char.SetMiscData(shadowTargetUserKey, nil)
	char.SetMiscData(shadowTargetMobKey, m.InstanceId)
	actor.AddCondition(ShadowingConditionId, "skill")

	actor.SendText(messaging.CategorySystem, fmt.Sprintf(
		`You begin shadowing <ansi fg="mobname">%s</ansi>, `+
			`moving silently in their wake.`,
		m.Character.Name))

	// Parity slice 6, ruling 5: a mob target makes the same sense roll a
	// player target does. Until then this path ran no contest and awarded a
	// win outright. The roll awards Skullduggery on both outcomes.
	room := actor.GetRoom()
	detected := ShadowSenseRoll(actor, NewMobActorInRoom(m, room), room)

	// Quest engine notification — player actors only.
	if actor.IsPlayer() {
		if u := users.GetByUserId(actor.GetUserId()); u != nil {
			questengine.NotifyCommand(u, room.RoomId, "shadow", questengine.TargetMob(m))

		}
	}

	return ShadowResult{
		Succeeded:  true,
		Detected:   detected,
		TargetName: m.Character.Name,
	}
}

// shadowPlayer handles the player-target shadow path. The target makes the
// initial sense roll (ShadowSenseRoll); the shadow begins either way, unless
// the target has Followers off and senses it. Detected reports the roll.
func shadowPlayer(actor Actor, targetUserId int) ShadowResult {
	targetUser := users.GetByUserId(targetUserId)
	if targetUser == nil {
		refusal.NotHereCreature(actor)
		return ShadowResult{Reason: "target not found"}
	}

	char := actor.GetCharacter()
	char.SetMiscData(shadowTargetUserKey, targetUser.UserId)
	char.SetMiscData(shadowTargetMobKey, nil)

	actor.SendText(messaging.CategorySystem, fmt.Sprintf(
		`You begin shadowing <ansi fg="username">%s</ansi>, `+
			`watching their every move.`,
		targetUser.Character.Name))

	// Quest engine notification — player actors only.
	if actor.IsPlayer() {
		if u := users.GetByUserId(actor.GetUserId()); u != nil {
			room := actor.GetRoom()
			questengine.NotifyCommand(u, room.RoomId, "shadow", questengine.TargetPlayer())

		}
	}

	room := actor.GetRoom()
	target := NewUserActorInRoom(targetUser, room)
	detected := ShadowSenseRoll(actor, target, room)
	result := ShadowResult{
		Detected:   detected,
		TargetName: targetUser.Character.Name,
	}
	// Decided before the Shadowing condition is queued: queued first, it would
	// land on a shadow that had already ended. EndShadow also drops the
	// condition an earlier shadow may still hold.
	if sensedUnderFollowersOff(target, actor) {
		EndShadow(actor, shadowShakenOffLine)
		result.Reason = "shaken off"
		return result
	}
	actor.AddCondition(ShadowingConditionId, "skill")
	result.Succeeded = true
	return result
}

// shadowSensedUsersKey holds, on a player quarry, the user ids of the players
// it has sensed shadowing it, each once. Saved for good (owner, answer 8).
const shadowSensedUsersKey = "shadow-sensed-users"

// sensedMobs holds the mob shadowers players have sensed: mob instance id,
// then the user ids that sensed it. Memory only, since an instance id does
// not outlive a restart. A mob removed with no death leaves its entry until
// something reads it; ids are never reused, so a leftover entry means nothing.
var sensedMobs = map[int]map[int]bool{}

// shadowSenseContest is the contest behind ShadowSenseRoll. Production never
// repoints it.
var shadowSenseContest = combat.RunContest

// SetShadowSenseContestForTest swaps the sense contest, so a test can force
// its outcome, and returns a restore func for t.Cleanup.
//
// FOR TEST USE ONLY.
func SetShadowSenseContestForTest(runner func(float64, []contest.Entry) contest.Result) (restore func()) {
	prev := shadowSenseContest
	shadowSenseContest = runner
	return func() { shadowSenseContest = prev }
}

// rememberSensed records that target sensed shadower. Only a player target's
// sense is kept: only a player has the Followers setting, and only a player's
// followers catch up.
func rememberSensed(target, shadower Actor) {
	if !target.IsPlayer() {
		return
	}
	if !shadower.IsPlayer() {
		id := shadower.GetMobInstanceId()
		if sensedMobs[id] == nil {
			sensedMobs[id] = map[int]bool{}
		}
		sensedMobs[id][target.GetUserId()] = true
		return
	}
	c := target.GetCharacter()
	ids := characters.MiscInts(c.GetMiscData(shadowSensedUsersKey))
	if !slices.Contains(ids, shadower.GetUserId()) {
		c.SetMiscData(shadowSensedUsersKey, append(ids, shadower.GetUserId()))
	}
}

// ShadowSensedBy reports whether target has ever sensed shadower following it
// (it read shadowSensedLine). Seeing a shadower revealed does not count
// (owner, answer 8). A mob that no longer exists is dropped when read.
func ShadowSensedBy(target, shadower Actor) bool {
	if !target.IsPlayer() {
		return false
	}
	if shadower.IsPlayer() {
		return slices.Contains(characters.MiscInts(target.GetCharacter().GetMiscData(shadowSensedUsersKey)), shadower.GetUserId())
	}
	id := shadower.GetMobInstanceId()
	if mobs.GetInstance(id) == nil {
		ForgetSensedShadower(id)
		return false
	}
	return sensedMobs[id][target.GetUserId()]
}

// ForgetSensedShadower drops a dead mob from the sensed record.
func ForgetSensedShadower(mobInstanceId int) {
	delete(sensedMobs, mobInstanceId)
}

// The Followers-off lines for a sensed shadower (spec section 2, answer 9).
const (
	shadowShakenOffLine = "Your quarry shakes you off. Your shadow ends."
	shadowRefusedLine   = "You can't get close enough to shadow them."
)

// sensedUnderFollowersOff: quarry has Followers off and has sensed shadower,
// so shadower may not shadow it (spec section 2).
func sensedUnderFollowersOff(quarry, shadower Actor) bool {
	return quarry.GetCharacter().FollowersAreOff() && ShadowSensedBy(quarry, shadower)
}

// ShakeOffSensed ends shadower's live shadow on quarry when quarry has
// Followers off and has sensed it: the cooldown and shadowShakenOffLine. The
// quarry reads nothing. Reports whether it did.
func ShakeOffSensed(shadower, quarry Actor) bool {
	if !sensedUnderFollowersOff(quarry, shadower) {
		return false
	}
	c := shadower.GetCharacter()
	if userId, _ := ShadowTargetOf(c); userId != quarry.GetUserId() || !c.HasCondition(ShadowingConditionId) {
		return false
	}
	EndShadow(shadower, shadowShakenOffLine)
	return true
}

// ShakeOffSensedShadowers is ShakeOffSensed for everyone quarry has sensed,
// wherever they are. It walks the record, never the world.
func ShakeOffSensedShadowers(quarry *users.UserRecord) {
	if quarry == nil || !quarry.Character.FollowersAreOff() {
		return
	}
	q := NewUserActor(quarry)
	for _, id := range characters.MiscInts(quarry.Character.GetMiscData(shadowSensedUsersKey)) {
		if u := users.GetByUserId(id); u != nil {
			ShakeOffSensed(NewUserActor(u), q)
		}
	}
	for id, by := range sensedMobs {
		if !by[quarry.UserId] {
			continue
		}
		if m := mobs.GetInstance(id); m != nil {
			ShakeOffSensed(NewMobActor(m), q)
		} else {
			ForgetSensedShadower(id)
		}
	}
}

// ShadowSenseRoll is the one contest a shadow runs: does the target sense
// the shadower? The TARGET is the attacker (it is the one trying to notice),
// its CalcDetectionScore against the shadower's CalcSneakScoreVsObserver,
// with the shadower paying its sight ramp in room's light. It is rolled when
// a shadow starts and each time the shadower arrives in its quarry's room
// (the follow engine, internal/follow/shadow.go, checks the arrival).
//
// It awards the shadower's Skullduggery on both outcomes, the resolved-contest
// convention (U10b-2): a win when the target did not sense it. A player
// target that senses it reads shadowSensedLine; a mob target learns nothing
// visible (Actor.SendText is a no-op for a mob). It reveals nothing: a reveal
// is entry detection's job. It returns whether the target sensed the shadower.
// A player target that senses it is remembered as having done so
// (ShadowSensedBy).
func ShadowSenseRoll(shadower, target Actor, room *rooms.Room) bool {
	sight := combat.SightRoom(room)
	shadowChar := shadower.GetCharacter()
	targetChar := target.GetCharacter()

	sneakScore := CalcSneakScoreVsObserver(shadowChar, targetChar, sight)
	// sight ramp (plan 5b): the shadower needs to see the quarry to keep on it.
	sneakScore *= messaging.SightMult(shadowChar, sight)
	senseScore := CalcDetectionScore(targetChar, sight)

	detected := shadowSenseContest(senseScore, []contest.Entry{{Score: sneakScore}}).Success
	shadower.AwardResolved(!detected, shadowChar.CandidateFor(string(skills.Skullduggery)))
	if detected {
		rememberSensed(target, shadower)
		target.SendText(messaging.EmoteCategoryFor(shadower.IsPlayer()), shadowSensedLine)
	}
	return detected
}

// ShadowTargetOf returns the quarry c is shadowing: a player's user id or a
// mob's instance id, the other zero, or both zero when c shadows no one. It
// reads the target only; whether the shadow is live is
// c.HasCondition(ShadowingConditionId).
func ShadowTargetOf(c *characters.Character) (userId, mobInstanceId int) {
	if c == nil {
		return 0, 0
	}
	userId, _ = c.GetMiscData(shadowTargetUserKey).(int)
	mobInstanceId, _ = c.GetMiscData(shadowTargetMobKey).(int)
	return userId, mobInstanceId
}

// ClearShadow drops c's shadow outright: both target keys and
// ShadowingConditionId. No cooldown and no message, which is what the
// stale-state guard and the target death and logoff cleanups want. A shadow
// that ENDS (spotted, or `shadow stop`) goes through EndShadow instead.
func ClearShadow(c *characters.Character) {
	if c == nil {
		return
	}
	c.SetMiscData(shadowTargetUserKey, nil)
	c.SetMiscData(shadowTargetMobKey, nil)
	c.RemoveCondition(ShadowingConditionId)
}

// DropShadow is ClearShadow without the Shadowing end line ("Your focus on
// the quarry breaks."): the condition is discarded, not expired, for a caller
// that tells the shadower why instead (#275, a quarry logging off; EndShadow,
// whose reason replaces that line, #1063). Reports whether c was shadowing at
// all.
func DropShadow(c *characters.Character) bool {
	if c == nil {
		return false
	}
	c.SetMiscData(shadowTargetUserKey, nil)
	c.SetMiscData(shadowTargetMobKey, nil)
	return c.DiscardCondition(ShadowingConditionId)
}

// EndShadow ends actor's shadow: DropShadow, then the shadow cooldown
// (Balance.ShadowCooldown rounds), then reason to the actor when it is not
// empty (a mob reads nothing). The Shadowing end line is not printed: the
// reason replaces it (#1063).
func EndShadow(actor Actor, reason string) {
	char := actor.GetCharacter()
	DropShadow(char)

	cfg := configs.GetBalanceConfig()
	char.TryCooldown(skills.Skullduggery.String(`shadow`),
		fmt.Sprintf(`%d rounds`, cfg.ShadowCooldown))

	if reason != "" {
		actor.SendText(messaging.CategorySystem, reason)
	}
}
