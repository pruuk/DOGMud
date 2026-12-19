package usercommands

import (
	"fmt"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/behaviortree"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/combat"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/movenarration"
	"github.com/GoMudEngine/GoMud/internal/opinions"
	"github.com/GoMudEngine/GoMud/internal/parties"
	"github.com/GoMudEngine/GoMud/internal/questengine"
	"github.com/GoMudEngine/GoMud/internal/refusal"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/perception"
	"github.com/GoMudEngine/GoMud/internal/targeting"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/GoMud/internal/util"
)

// Shoot fires a loaded ranged weapon at a target. The shot resolves
// immediately (one shot per command) — same-room `shoot <target>` or
// cross-room `shoot <target> <direction>`. Firing chambers the next round
// itself, and a shot waits for the shared special-move cooldown (#265).
//
// This is the loaded-weapon model (ranged-weapons T6). It REPLACES the
// legacy remote-aggro behavior where a single `shoot` set up a continuous
// round-loop auto-attack into the adjacent room.
// questNotifyCommand is the command name the quest engine is told about when a
// shot resolves.
//
// ⚠️ IT IS HARDCODED RATHER THAN TAKEN FROM WHAT THE PLAYER TYPED, because
// `shoot` is an alias of `fire` and still arrives here. Quests 50, 51 and 59
// gate their beats on this exact string, and a quest whose trigger stops
// matching simply stops granting with nothing in any log. If you change it,
// change their `command:` triggers in the same commit --
// ranged_quest_contract_test.go fails if the two ever disagree.
const questNotifyCommand = "fire"

// ambushQuestTargets is the `command ambush` quest event a shot raises (#375
// phase 7, quest 100): a same-room shot from hiding (FireResult.Revealed) is
// an ambush aimed at what it was fired at. Any other shot raises none.
func ambushQuestTargets(userId int, result actions.FireResult) ([]questengine.Target, bool) {
	if !result.Revealed {
		return nil, false
	}
	return []questengine.Target{questengine.TargetActor(userId, result.TargetUserId, result.TargetMobInstanceId)}, true
}

func Fire(rest string, user *users.UserRecord, room *rooms.Room, flags events.EventFlag) (bool, error) {

	// --- Pre-fire target resolution & guards ---
	// ExecuteFire applies damage the instant it is called, so every guard that
	// must PREVENT a shot (friendly-fire, PvP legality, self-target) has to run
	// here, before firing. We re-resolve the would-be target (mirroring
	// ExecuteFire's parse) without applying damage. The duplicated resolution is
	// the deliberate price of safe pre-fire gating.
	//
	// #454: an aimed shot needs full sight of the room it is aimed into, and
	// that is judged BEFORE any name resolves. Resolving first let the guards
	// below ("X is in your party!", "You can't shoot yourself.") and the
	// later too-dark refusal answer differently for a creature that is there,
	// which told a shooter in the dark who was present. Every name, a shape
	// included, is refused below full sight with the same lines ExecuteFire
	// would give.
	if strings.TrimSpace(rest) != `` {
		if actions.ShotSight(user.Character, room, rest) != messaging.SightFull {
			if user.Character.Perception != nil && user.Character.Perception.State() == perception.Blinded {
				user.SendText(messaging.CategoryRefusal, actions.ShotBlindedLine)
			} else {
				user.SendText(messaging.CategoryRefusal, actions.ShotTooDarkLine)
			}
			return true, nil
		}
	}
	tUserId, _, tRoom, _ := resolveShootTarget(room, rest, user.Character, &actions.UserActor{User: user, Room: room})

	// Issue 3 (self-target): room.FindByName can resolve the shooter.
	if tUserId > 0 && tUserId == user.UserId {
		user.SendText(messaging.CategoryRefusal, `You can't shoot yourself.`)
		return true, nil
	}

	// Player-target guards: party friendly-fire + PvP legality.
	if tUserId > 0 {
		if p := users.GetByUserId(tUserId); p != nil {
			if partyInfo := parties.Get(user.UserId); partyInfo != nil && partyInfo.IsMember(tUserId) {
				user.SendText(messaging.CategoryRefusal, fmt.Sprintf(`<ansi fg="username">%s</ansi> is in your party!`, p.Character.Name))
				return true, nil
			}
			// Issue 1 (PvP bypass): gate BEFORE firing, exactly as melee's
			// attack.go does via room.CanPvp. CanPvp's limited-mode branch keys
			// off the RECEIVER room's IsPvp(), so for a cross-room shot we also
			// require the TARGET's room to permit PvP — you must not be able to
			// snipe into a sanctuary from a lawless room outside it.
			if pvpErr := room.CanPvp(user, p); pvpErr != nil {
				user.SendText(messaging.CategoryRefusal, pvpErr.Error())
				return true, nil
			}
			if tRoom != nil && tRoom != room {
				if pvpErr := tRoom.CanPvp(user, p); pvpErr != nil {
					user.SendText(messaging.CategoryRefusal, pvpErr.Error())
					return true, nil
				}
			}
		}
	}

	result := actions.ExecuteFire(&actions.UserActor{User: user, Room: room}, rest)

	if result.Cost.Status == characters.CostRefused {
		refusal.Cost(user, result.Cost)
		return true, nil
	}

	// --- Early exits (no shot fired) ---
	if result.Crafting {
		refusal.WhileBusy(user, "shoot")
		return true, nil
	}
	if result.OnCooldown {
		// A shot waits for the shared special-move timer (#265), so it gets
		// the same refusal bash and trip give.
		refusal.CooldownAfterCost(user, "shoot", result.Cost)
		return true, nil
	}
	if result.NoWeapon {
		user.SendText(messaging.CategoryRefusal, `You don't have a ranged weapon equipped.`)
		return true, nil
	}
	if result.NotLoaded {
		// Firing chambers its own next round, so an empty weapon is never a
		// forgotten step. Pointing at `reload` here would name a command that no
		// longer exists.
		//
		// ⚠️ It does NOT follow that the shooter is out of ammunition. Chambering
		// also declines when they are too spent to work it, or when the weapon
		// or bundle changed underneath the last shot. Naming a cause here would
		// be a guess, and the wrong guess reads as a bug to a player who can see
		// arrows in their pack.
		user.SendText(messaging.CategoryRefusal, fmt.Sprintf(`Your <ansi fg="itemname">%s</ansi> is empty. You may be out of ammunition, or too winded.`, result.WeaponName))
		return true, nil
	}
	if result.BadSyntax {
		user.SendText(messaging.CategoryUsage, `Syntax: <ansi fg="command">shoot <target> [direction]</ansi>`)
		return true, nil
	}
	if result.ExitLocked {
		user.SendText(messaging.CategoryRefusal, fmt.Sprintf(`The <ansi fg="exit">%s</ansi> exit is locked.`, result.ExitName))
		return true, nil
	}
	if result.NoTarget {
		refusal.NotHereCreature(user)
		return true, nil
	}
	if result.Blinded {
		user.SendText(messaging.CategoryRefusal, actions.ShotBlindedLine)
		return true, nil
	}
	if result.TooDarkToAim {
		user.SendText(messaging.CategoryRefusal, actions.ShotTooDarkLine)
		return true, nil
	}
	if result.IsCharmed {
		user.SendText(messaging.CategoryRefusal, fmt.Sprintf(`<ansi fg="mobname">%s</ansi> is your friend!`, result.TargetName))
		return true, nil
	}
	if result.IsNonCombatant {
		user.SendText(messaging.CategoryRefusal, fmt.Sprintf(`You can't attack <ansi fg="mobname">%s</ansi>.`, result.TargetName))
		return true, nil
	}

	if !result.Executed {
		return true, nil
	}

	// --- Messaging ---
	sendShootMessages(user, room, result)

	hit := result.MoveResult.Hit
	// Dealt is true on a clean hit AND on a defended shot that still drew
	// blood. A partial draws evidence just like a hit does (the victim's own
	// message names the shooter), so it reveals and is attributed the same
	// way. Only a true zero-damage miss leaves no trace.
	dealt := hit || result.MoveResult.Damage > 0

	// Issue 5 (cross-room hidden reveal): same-room shots reveal the shooter
	// through the normal aggro→combat path (CancelCombatConditions in the combat
	// round handler, set up by the pre-fire aggro above). A cross-room shooter
	// never enters that loop, so a hidden sniper would stay hidden forever.
	// Mirror melee's reveal-on-engage: a cross-room shot that deals ANY
	// damage (a clean hit or a defended partial) drops stealth. Only a
	// zero-damage cross-room miss stays hidden — the sniper gets exactly one
	// free clean miss, not one free hit. (Same-room shooter aggro is set inside
	// ExecuteFire, AFTER cost admission, so a refused shot never engages.)
	if result.CrossRoom && dealt {
		user.Character.CancelCombatConditions()
	}

	// --- Retaliation + crime (mob targets only) ---
	if result.IsTargetMob {
		// The mob (and its faction) only react if the shot was noticed: any
		// damage dealt (hit or partial) always reveals the shooter; a
		// zero-damage miss from stealth does not. A visible shooter is
		// always noticed.
		noticed := dealt || !result.IsSneaking
		if m := mobs.GetInstance(result.TargetMobInstanceId); m != nil && noticed {

			if dealt {
				m.Character.TrackPlayerDamage(user.UserId, result.MoveResult.Damage)
				// mob_hurt behavior tree — same trigger the unified combat
				// handler fires (fireDefenderBehaviorTrigger).
				behaviortree.TryMobBehavior(m.InstanceId, behaviortree.EventContext{
					EventType: "mob_hurt",
					RoomId:    m.Character.RoomId,
					UserId:    user.UserId,
				})
			}

			if result.CrossRoom {
				if dealt {
					noteDistantFoe(user, m.InstanceId)
				}
				// Aggro alone won't make a mob chase cross-room — the unified
				// combat handler drops a mob attacker's aggro the moment its
				// target isn't in the room. Cross-room pursuit instead runs
				// through the revenge-mob GOAL: the PlayerAttackedMob event
				// (below) seeds it, and CombatMemory is what lets that goal's
				// context score see the shooter as "recently seen" so the
				// goal planner emits `pathto` toward the shooter's room.
				m.CombatMemory = mobs.SetCombatMemory(user.UserId, 0, user.Character.RoomId, util.GetRoundCount())
			} else if !m.Character.IsInCombat() {
				targeting.Commit(&m.Character, state.ActorRef{UserId: user.UserId}, targeting.ReasonAttack)
			}

			// Seed revenge + disposition + faction crime — mirrors the melee
			// fresh-aggression block in attack.go. PlayerAttackedMob drives
			// the revenge-mob seeder (the cross-room pursuit machinery);
			// recordAssaultCrime lets IdentifiedPerp attribute the shot.
			events.AddToQueue(events.PlayerAttackedMob{
				UserId:        user.UserId,
				MobInstanceId: m.InstanceId,
			})
			opinions.Bump(int(m.MobId), user.UserId, int(configs.GetBalanceConfig().OpinionAttackBump))
			actions.RecordAssaultCrime(user, m, rooms.LoadRoom(result.TargetRoomId))
		}
	}

	// Progression for a shot is awarded by actions.awardFireProgression inside
	// ExecuteFire. The explicit perception roll that stood here was a second
	// roll of ranged-combat's own primary stat.

	// Notify the quest engine of the `shoot` command so quests can gate a step
	// on the act of shooting (Spoke G's "shoot the practice butt" / "shoot the
	// foe across the canyon" beats). Mirrors forage/drink/throw/cast. RoomId is
	// the SHOOTER's room — for a cross-room shot the quest gates on the room the
	// player shoots FROM, not the target's room.
	questengine.NotifyCommand(user, room.RoomId, questNotifyCommand,
		questengine.TargetActor(user.UserId, result.TargetUserId, result.TargetMobInstanceId))
	if targets, ok := ambushQuestTargets(user.UserId, result); ok {
		questengine.NotifyCommand(user, room.RoomId, "ambush", targets...)
	}

	// The chambering that followed the shot. This is the ONLY place a player
	// learns they are dry: firing readies the next round silently when it can,
	// so the states worth speaking are the ones where it could not, or where it
	// just spent the last projectile.
	//
	// ⚠️ Running out must be SPOKEN HERE, not discovered on the next `fire`. The
	// retired `reload` command carried this copy; folding it into the shot
	// without carrying the words over would have left the player to find out by
	// pulling a trigger on an empty weapon.
	switch {
	case result.Chambered.Loaded:
		if line := shotRecoveryLine(result.Chambered.AmmoTag); line != "" {
			user.SendText(messaging.CategoryHitRanged, line)
		}
		if result.Chambered.BundleEmptied {
			user.SendText(messaging.CategorySystem,
				fmt.Sprintf(`That was the last of your <ansi fg="itemname">%s</ansi>.`, result.Chambered.AmmoName))
		}
	case result.Chambered.NoAmmo:
		// ⚠️ AmmoTag is PLURAL ("arrows", "bolts", "shot"), so this sentence is
		// built around the plural. "You reach for another arrows" is what an
		// `another %s` phrasing produces, and it shipped that way briefly.
		user.SendText(messaging.CategorySystem,
			fmt.Sprintf(`You reach for more <ansi fg="item">%s</ansi> and find none. Your <ansi fg="itemname">%s</ansi> is empty.`,
				result.Chambered.AmmoTag, result.Chambered.WeaponName))

	default:
		// EVERY OTHER OUTCOME. Chambering admits its own small stamina cost and
		// re-checks the weapon and bundle by identity afterwards, so it can end
		// with neither Loaded nor NoAmmo set: too spent to work the action, or
		// the weapon or ammunition changed underneath it.
		//
		// ⚠️ Silence here is WORSE than no message. The weapon is left empty and
		// the next shot reports "you have nothing left to load it with", which
		// is a LIE to a player who is merely winded and still carrying ammo.
		// Say which it was.
		user.SendText(messaging.CategoryRefusal,
			fmt.Sprintf(`You cannot work another round into your <ansi fg="itemname">%s</ansi> just now. It stays empty.`,
				result.Chambered.WeaponName))
	}

	// U6b Task 11: the counter renders AFTER the move's own outcome.
	actions.DispatchCounterMessages(&actions.UserActor{User: user, Room: room}, result.Counter)

	return true, nil
}

// shotRecoveryLine returns the short line describing the shooter readying the
// next projectile, so the shot and its recovery read as one motion rather than
// as a silent state change.
//
// It is keyed on AMMO TAG because that is the only discriminator available:
// every ranged weapon shares `subtype: shooting`. That makes this FINER-grained
// than the attack messages it sits beside, which key on subtype alone -- a
// sling and a relic sidearm already share every attack line in
// combat-messages/shooting.yaml today.
//
// ⚠️ These live in Go rather than in that YAML on purpose. The file's schema is
// map[Intensity]AttackOptions, which has no slot for an ammo tag, so a
// `recovery:` block added there fails to load at boot: the AttackOptions
// decoder rejects every key but `together` (#541), and a top-level block
// trips the strict-decode probe in boot_smoke_test.go. The
// narration copy guard in shoot_narration_test.go covers every constant here,
// so these get the 80-column and no-raw-numbers checks for free.
func shotRecoveryLine(ammoTag string) string {
	switch ammoTag {
	case "arrows":
		return recoveryArrowsText
	case "bolts":
		return recoveryBoltsText
	case "shot":
		return recoveryShotText
	}
	// An ammo tag nobody has authored a line for stays silent rather than
	// narrating something wrong for the weapon in the player's hands.
	return ""
}

const (
	recoveryArrowsText = `You draw and nock another shaft in the same motion.`
	recoveryBoltsText  = `You crank the string back and seat another bolt.`

	// ⚠️ The `shot` tag covers a SLING and two firearms, so this line is worded
	// to fit a stone in a cradle and a ball in a barrel alike. Do not make it
	// sling-specific.
	recoveryShotText = `You settle another shot into place and steady the weapon.`
)

// U10d shooter-facing copy. Every one of these speaks a flag ExecuteFire
// already sets; none of them changes a mechanic.
//
// All are authored to render inside 80 columns with a p90 target name (20
// characters, measured across the authored mob set) and the longest damage band
// substituted, since the messaging pipeline's wrap stage is off (shouldWrap
// returns false for every Category) and the client is handed the line exactly as
// written. shoot_narration_test.go pins every composition.
//
// None of them carries the melee `*[SURPRISE ATTACK]*` banner. That marker
// exists for a line narrated by the generic weapon message pool, which says
// nothing about an ambush; these lines name the shot from cover themselves, and
// a 20-column marker plus a target name plus a damage band does not fit in 80.
const (
	// surpriseShotRevealedText speaks FireResult.Revealed. Losing stealth with
	// no line of text reads as a bug, and the present tense is doing real work:
	// this shot still narrated anonymously to the room and to the target (the
	// IsSneaking branches below), and the shooter is exposed from here on.
	surpriseShotRevealedText = `The shot gives your place away. You are no longer hidden.`

	// aimedWhileEngagedText speaks FireResult.AimedWhileEngaged. Spoken at most
	// once per engagement (see Character.RangedEngagedCueSpoken) -- damage that
	// silently drops to a fraction reads as a bug, but repeating the reason
	// every round is worse noise than the silence it fixes.
	aimedWhileEngagedText = `Someone is attacking you. You cannot steady your aim, so the shot is weak.`
)

// sendShootMessages emits the shooter line, room broadcasts, and the target's
// direct line for an executed shot. No raw numbers — damage is described via
// combat.GetDamageDescription.
func sendShootMessages(user *users.UserRecord, room *rooms.Room, result actions.FireResult) {

	hit := result.MoveResult.Hit
	partial := !hit && result.MoveResult.Damage > 0
	tier := combat.GetDamageDescription(result.MoveResult.Damage, result.MoveResult.TargetMaxHP)

	// Color the target name by type.
	targetColored := fmt.Sprintf(`<ansi fg="mobname">%s</ansi>`, result.TargetName)
	if !result.IsTargetMob {
		targetColored = fmt.Sprintf(`<ansi fg="username">%s</ansi>`, result.TargetName)
	}

	// U6b Task 9: a defended same-room shot speaks the channel defence triad
	// (dodge or block), naming what actually stopped or blunted it.
	// Cross-room shots keep their origin-anonymous arrival lines: the triad
	// names the shooter, which the target's room cannot see.
	var triadAtk, triadDef, triadRoom string
	if !result.CrossRoom && result.MoveResult.Defence.Defended {
		triad := combat.RenderChannelDefenceMessages(result.MoveResult.Defence, combat.ChannelDefenceIdentities{
			Attacker: user.Character.GetPlayerName(user.UserId).String(),
			Defender: targetColored,
		}, "aimed shot")
		triadAtk, triadDef, triadRoom = string(triad.ToAttacker), string(triad.ToDefender), string(triad.ToRoom)
	}

	// Shooter's own feedback. A fully stopped shot (a defensive crit) speaks
	// the triad; a defended partial keeps the damage-carrying line.
	//
	// U10d: a shot that carried the opener gets its own wording and its own
	// Category. CategorySurpriseAttack is in neither verbosity suppression
	// allowlist, so the one shot that decides an ambush survives medium and
	// light verbosity while the ordinary ranged band does not.
	//
	// ORDER: the triad case sits ABOVE partial here, unlike the ordinary arms
	// below. SkillMoveResult.Hit is `!Defended`, so `partial` (!hit && Damage >
	// 0) is BY CONSTRUCTION a defended shot, and Revealed implies same-room, so
	// triadAtk is always populated when it is true. Ordering partial first --
	// which is what the ordinary arms do, deliberately, to keep their
	// damage-carrying line -- would therefore shadow the triad on every
	// defended-partial ambush and never tell the shooter what stopped it. The
	// melee side names the defence on exactly this outcome; folding the damage
	// band onto the triad line mirrors that composite.
	//
	// The store event both switches below draw from: hit/partial/miss carry
	// the outcome for the shooter's own actor line AND the target's actee
	// line, since a player's shot narrates both from one event, unlike the
	// mob twin (which has no actor client at all).
	var moveEvent movenarration.EventKey
	switch {
	case hit:
		moveEvent = "hit"
	case partial:
		moveEvent = "partial"
	default:
		moveEvent = "miss"
	}

	ids := moveIdentities{
		Actor:      fmt.Sprintf(`<ansi fg="username">%s</ansi>`, user.Character.Name),
		ActorPlain: user.Character.Name,
		Actee:      targetColored,
		ActeePlain: result.TargetName,
	}
	damageTokens := map[string]string{movenarration.TokenDamage: tier}

	// Stealth is not darkness. The pipeline hides the shooter's name by the
	// reader's sight; a sneaking shooter is hidden from everyone regardless,
	// so the name never enters the text in the first place. This only
	// affects the ACTEE's own line (below): the shooter's own line never
	// names the shooter at all.
	targetIds := ids
	if result.IsSneaking {
		targetIds.Actor = messaging.StealthActor
	}
	roles, _ := renderMoveEvent("shoot", moveEvent, targetIds, damageTokens)

	var shooterLine messaging.Line
	switch {
	case result.Revealed:
		shooterLine = messaging.Say(messaging.CategorySurpriseAttack,
			surpriseShotShooterLine(hit, triadAtk, targetColored, tier, result.MoveResult.Damage > 0))
	case hit:
		shooterLine = lineOrNone(messaging.CategoryHitRanged, roles.Actor)
	case partial:
		shooterLine = lineOrNone(messaging.CategoryHitRanged, roles.Actor)
	case triadAtk != "":
		shooterLine = messaging.Say(messaging.CategoryDodge, triadAtk)
	default:
		shooterLine = lineOrNone(messaging.CategoryDodge, roles.Actor)
	}

	// The actee's line, built here so the shot reaches all three audiences in
	// one send. Its four-way switch and the shooter's five-way switch above
	// pick independently and with different categories, which is exactly why
	// the category rides on the Line rather than on the Trio.
	targetPlayer := (*users.UserRecord)(nil)
	if !result.IsTargetMob && result.TargetUserId > 0 {
		targetPlayer = users.GetByUserId(result.TargetUserId)
	}
	targetLine := messaging.NoLine
	if targetPlayer != nil {
		switch {
		case hit:
			targetLine = lineOrNone(messaging.CategoryHitRanged, roles.Actee)
		case partial:
			targetLine = lineOrNone(messaging.CategoryHitRanged, roles.Actee)
		case triadDef != "":
			personal := triadDef
			if result.IsSneaking {
				personal = messaging.Anonymize(personal)
			}
			targetLine = messaging.Say(messaging.CategoryHitRanged, personal)
		default:
			targetLine = lineOrNone(messaging.CategoryHitRanged, roles.Actee)
		}
	}

	// The shortage note precedes the shot for the defender, as it did when it
	// was sent from inside the target block below. It is a separate
	// at-most-once note, not part of the shot's narration.
	if targetPlayer != nil && result.MoveResult.Defence.Defended {
		if text := combat.ChannelDefenceShortageText(result.MoveResult.Defence, targetPlayer.Character); text != "" {
			targetPlayer.SendText(messaging.CategoryHitRanged, text)
		}
	}

	// Declared as the interface and left unset for a mob target. Assigning a
	// typed-nil *users.UserRecord would make it a non-nil interface value.
	var acteeRecipient messaging.Recipient
	if targetPlayer != nil {
		acteeRecipient = targetPlayer
	}
	aud := messaging.Audience{
		Actor:     user,
		ActorId:   user.UserId,
		ActorName: user.Character.Name,
		Actee:     acteeRecipient,
		ActeeId:   result.TargetUserId,
		ActeeName: result.TargetName,
		Room:      room,
	}

	// The reveal reads AFTER the shot it was caused by, and after the room and
	// target lines below still narrate this shot anonymously — that ordering is
	// the point: the shot itself was unseen, and the shooter is exposed from
	// here on.
	if result.Revealed {
		user.SendText(messaging.CategorySurpriseAttack, surpriseShotRevealedText)
	}

	// The engaged-aim cue, at most once per engagement. A shot taken with
	// nothing on the shooter clears the latch, so the next time they are pinned
	// down it is news again -- which is also what heals the one case EndAggro
	// cannot reach, a cross-room shooter who never held Aggro of their own.
	//
	// The cue rides the category of the shooter's own outcome line for this
	// shot (M7 slice 4, #371, rule N2: "Someone is attacking you" narrates
	// what is done to the shooter, so it is not CategorySystem); a shot whose
	// outcome line is silent falls back to CategoryHitRanged. (The defence
	// shortage note this function sends the defender rides the shot's
	// CategoryHitRanged since M7 slice 4: it reaches the defender, not the
	// shooter.)
	speak, nowSpoken := shouldSpeakEngagedCue(result.AimedWhileEngaged, user.Character.RangedEngagedCueSpoken)
	user.Character.RangedEngagedCueSpoken = nowSpoken
	if speak {
		cueCat := shooterLine.Cat
		if shooterLine == messaging.NoLine {
			cueCat = messaging.CategoryHitRanged
		}
		user.SendText(cueCat, aimedWhileEngagedText)
	}

	weapon := fmt.Sprintf(`<ansi fg="itemname">%s</ansi>`, result.WeaponName)

	if !result.CrossRoom {
		// Same-room broadcast (exclude shooter + player target, which the
		// Audience now does). Suppressed when sneaking. A defended shot's room
		// line comes from the triad.
		sameRoomLine := messaging.NoLine
		if !result.IsSneaking {
			if triadRoom != "" {
				sameRoomLine = messaging.Say(messaging.CategoryHitRanged, triadRoom)
			} else {
				announceRoles, _ := renderMoveEvent("shoot", "fire_announce", ids, map[string]string{movenarration.TokenWeapon: weapon})
				sameRoomLine = lineOrNone(messaging.CategoryHitRanged, announceRoles.Observer)
			}
		}
		messaging.SendTrio(messaging.Trio{
			Actor:    shooterLine,
			Actee:    targetLine,
			Observer: sameRoomLine,
		}, aud)
		return
	}

	// Cross-room: TWO rooms with two different exclusion lists, so two sends.
	// The shooter's room sees the shot leave (suppressed when sneaking); the
	// target's room sees it arrive.
	departLine := messaging.NoLine
	if !result.IsSneaking {
		departRoles, _ := renderMoveEvent("shoot", "fire_depart", ids, map[string]string{
			movenarration.TokenWeapon:   weapon,
			movenarration.TokenExitName: result.ExitName,
		})
		departLine = lineOrNone(messaging.CategoryHitRanged, departRoles.Observer)
	}
	messaging.SendTrio(messaging.Trio{
		Actor:    shooterLine,
		Actee:    targetLine,
		Observer: departLine,
	}, aud)
	// #781 ruling 15: whoever saw the shot leave learns the secret exit it
	// crossed, judged as the line was (SendTrio's observer line is judged by
	// the room now).
	if departLine.Text != "" {
		actions.LearnSecretExitWatchingNow(room, result.ExitName, user.Character)
	}

	// Target's room sees the shot arrive. The player target is excluded --
	// they already got their own line from the send above -- which is why
	// ActeeId is set here while Actee is not.
	if tr := rooms.LoadRoom(result.TargetRoomId); tr != nil {
		fromDir := tr.FindExitTo(room.RoomId)
		known := fromDir != ""

		// The six arms are spelled out rather than built by concatenating an
		// origin and an outcome, mirroring the mob twin
		// (internal/mobcommands/shoot.go): a composed key would be shorter
		// here and INVISIBLE to the root key-agreement guard, which finds
		// referenced events by matching literal sendMoveEvent/
		// renderMoveEvent call sites.
		var arrivalEvent movenarration.EventKey
		switch {
		case known && hit:
			arrivalEvent = "arrival_known_hit"
		case known && partial:
			arrivalEvent = "arrival_known_partial"
		case known:
			arrivalEvent = "arrival_known_miss"
		case hit:
			arrivalEvent = "arrival_unknown_hit"
		case partial:
			arrivalEvent = "arrival_unknown_partial"
		default:
			arrivalEvent = "arrival_unknown_miss"
		}

		arrivalTokens := map[string]string{}
		if known {
			arrivalTokens[movenarration.TokenExitName] = fromDir
		}
		arrivalRoles, _ := renderMoveEvent("shoot", arrivalEvent, ids, arrivalTokens)
		arrivalLine := lineOrNone(messaging.CategoryHitRanged, arrivalRoles.ActeeObserver)
		messaging.SendTrio(messaging.Trio{
			Actor:    messaging.NoLine,
			Actee:    messaging.NoLine,
			Observer: arrivalLine,
		}, messaging.Audience{ActorName: user.Character.Name, ActeeId: result.TargetUserId, ActeeName: result.TargetName, Room: tr})
		// Ruling 15 on the arrival side: whoever saw the shot come in
		// learns the secret exit here it came through. The target, left
		// out of that line, learns nothing by it.
		if known && arrivalLine.Text != "" {
			actions.LearnSecretExitWatchingNow(tr, fromDir, actions.ResolveCharacter(result.TargetUserId, result.TargetMobInstanceId))
		}
	}
}

// surpriseShotShooterLine composes the shooter's own line for a shot that
// carried the U10d opener. Pure, so the branch ORDER can be pinned by a truth
// table instead of by standing up a hidden archer and a defended target.
//
// THE ORDER IS THE POINT. combat.SkillMoveResult.Hit is `!Defended`, so
// "defended but some damage got through" is `!hit && dealtDamage` -- and the
// ordinary shot arms in sendShootMessages test exactly that combination BEFORE
// they test the defence triad, deliberately, to keep their damage-carrying
// line. Copying that order here shadowed the triad on every defended-partial
// ambush: the shooter was told the shot clipped the target and never told what
// stopped it, on the one shot where that matters most. The triad goes FIRST,
// and the damage band is folded onto it, mirroring what the melee composite
// does for the identical outcome.
//
// triad is combat.RenderChannelDefenceMessages' attacker line; it names the
// dodge or block that answered the shot. It is non-empty whenever the shot was
// defended and the shooter shares the room, which a revealed shot always does.
// The empty-triad arm is therefore the clean miss.
//
// targetColored and triad arrive already ANSI-tagged; tags render as zero
// columns, which is what lets these lines stay inside 80.
func surpriseShotShooterLine(hit bool, triad, targetColored, tier string, dealtDamage bool) string {
	// 🪤 The event keys stay LITERAL at a renderMoveEvent call the root
	// key-agreement guard recognises. An earlier draft routed both through a
	// surpriseShotStoreLine(event, ...) helper, which reads better and made
	// both keys invisible to that guard: it reported them as authored-but-
	// unreachable dead content. A key a guard cannot see is a key nothing
	// protects.
	switch {
	case hit:
		roles, ok := renderMoveEvent(`shoot`, `surprise_hit`,
			moveIdentities{Actee: targetColored},
			map[string]string{movenarration.TokenDamage: tier})
		if !ok {
			return ""
		}
		return roles.Actor
	case triad != "":
		if !dealtDamage {
			// A defensive crit deals exactly 0. Appending "(negligible damage)"
			// to a shot that was stopped dead would be the same
			// self-contradiction U6 Task 16b removed from the melee side.
			return triad
		}
		return triad + fmt.Sprintf(` (<ansi fg="damage">%s</ansi>)`, tier)
	default:
		roles, ok := renderMoveEvent(`shoot`, `surprise_miss`,
			moveIdentities{Actee: targetColored}, nil)
		if !ok {
			return ""
		}
		return roles.Actor
	}
}

// shouldSpeakEngagedCue is the once-per-engagement latch for the engaged-aim
// cue, split out as a pure function so the truth table can be pinned without
// standing up a user, a room and a loaded bow.
//
// speak is true only on the FIRST shot of a run of engaged shots. nowSpoken is
// what the caller must store afterwards, and it is simply aimedWhileEngaged:
// a shot that went off with nothing on the shooter clears the latch, so being
// pinned down again later speaks the cue again. The other end of the
// engagement is Character.EndAggro, which clears the same field when combat
// finishes.
func shouldSpeakEngagedCue(aimedWhileEngaged, alreadySpoken bool) (speak bool, nowSpoken bool) {
	return aimedWhileEngaged && !alreadySpoken, aimedWhileEngaged
}

// resolveShootTarget mirrors ExecuteFire's target parsing to determine what a
// shoot command WOULD hit, without firing or applying damage. It powers the
// pre-fire guards (self-target, party friendly-fire, PvP legality) and the
// opening-shot aggro preset. Returns the resolved player id, mob instance id,
// the room the target stands in, and whether the shot is cross-room. Any id may
// be 0 when unresolved; targetRoom is the shooter's room for same-room / absent
// targets. An exit closed to the shooter resolves no one, so the guards answer
// nothing about who is behind it and ExecuteFire gives its refusal.
func resolveShootTarget(room *rooms.Room, rest string, viewer *characters.Character, shooter actions.Actor) (userId, mobInstanceId int, targetRoom *rooms.Room, crossRoom bool) {
	if room == nil {
		return 0, 0, nil, false
	}
	args := strings.Fields(rest)
	if len(args) < 1 {
		return 0, 0, room, false
	}
	targetRoom = room
	targetWords := args
	if len(args) >= 2 {
		if name, roomId := room.FindKnownExitByName(viewer, args[len(args)-1]); name != "" {
			if actions.ShotExitClosed(shooter, room, name, roomId) {
				return 0, 0, room, false
			}
			if adj := rooms.LoadRoom(roomId); adj != nil {
				crossRoom = true
				targetRoom = adj
				targetWords = args[:len(args)-1]
			}
		}
	}
	userId, mobInstanceId = targetRoom.FindByNameSeenBy(viewer, strings.Join(targetWords, " "))
	if userId == 0 && mobInstanceId == 0 && crossRoom && actions.ShotFallsBackHome(viewer, room) {
		// The trailing word may have been part of the target name after all;
		// retry as a same-room shot using the full argument string, only at
		// full sight of the shooter's own room (#454).
		crossRoom = false
		targetRoom = room
		userId, mobInstanceId = room.FindByNameSeenBy(viewer, strings.Join(args, " "))
	}
	return userId, mobInstanceId, targetRoom, crossRoom
}
