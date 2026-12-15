package usercommands

import (
	"errors"
	"fmt"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/ambient"
	"github.com/GoMudEngine/GoMud/internal/behaviortree"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/conversationadapter"
	"github.com/GoMudEngine/GoMud/internal/conversations"
	"github.com/GoMudEngine/GoMud/internal/dialogue"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/exit"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/keywords"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/parties"
	"github.com/GoMudEngine/GoMud/internal/questengine"
	"github.com/GoMudEngine/GoMud/internal/refusal"
	"github.com/GoMudEngine/GoMud/internal/relationships"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/state/activity"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/GoMud/internal/util"
)

// unlockExit performs the shared tail of a successful exit unlock: it tells the
// actor, narrates to the room, plays the unlock sound, and clears the lock on
// both the caller's local exitInfo copy and the room's real exit.
//
// The three unlock paths in Go() (known lockpick sequence, key ring, and a
// loose key in the backpack) each repeated this exact sequence, differing only
// in the two messages — so a change to one, e.g. the sound or the SetExitLock
// call, silently diverged the others.
//
// exitInfo is a pointer because GetExitInfo returns a copy and Lock.SetUnlocked
// has a pointer receiver: the backpack path re-reads exitInfo.Lock.IsLocked()
// afterwards to decide whether to show the failure message, so the local copy
// must reflect the unlock.
func unlockExit(user *users.UserRecord, room *rooms.Room, exitName string, exitInfo *exit.RoomExit, playerMsg, roomMsg string) {
	user.SendText(messaging.CategorySystem, playerMsg)
	room.SendTextVisual(messaging.CategoryMobEmote, roomMsg, user.UserId)
	// #781 ruling 15: whoever saw the lock opened learns the secret exit,
	// judged as the line was. Not the lock's sequence: that is the keyring's.
	actions.LearnSecretExitWatchingNow(room, exitName, user.Character)
	room.PlaySound(`change`, `other`)
	exitInfo.Lock.SetUnlocked()
	room.SetExitLock(exitName, false)
}

// voidStartExit is the name of The Void's (room -1's) one exit. Go runs
// Start for it instead of moving, so every way of taking it (typed `start`,
// `go start`, the deck's other-exits button) begins the game (spec 3b
// section 1.3, owner 2026-12-09).
const voidStartExit = "start"

// PartyFollowLostLine is what a party member reads when the leader leaves
// and the member cannot see them go (owner ruling 2026-10-17).
const PartyFollowLostLine = `You can't see where the party leader went, so you stay here.`

// noteDarkTry records a dark mark when the player, seeing nothing here, tried
// direction and was answered mark (#781, owner ruling 4): a cross after
// "You're bumping into walls.", a padlock after the locked line. Typed and
// tapped tries both come through Go, so both mark. Room.Info carries the
// marks; RoomExitsChanged sends it now rather than at the next round. A guess
// at a secret exit the player has not found never reaches the locked line
// (FindKnownExit hides it), so it marks a cross as a wall does.
func noteDarkTry(user *users.UserRecord, room *rooms.Room, direction, mark string) {
	if messaging.ParticipantSight(user.Character, room) != messaging.SightNone {
		return
	}
	if buttons.RecordDarkMark(user.UserId, room.RoomId, direction, mark) {
		events.AddToQueue(events.RoomExitsChanged{UserId: user.UserId})
	}
}

func Go(rest string, user *users.UserRecord, room *rooms.Room, flags events.EventFlag) (bool, error) {

	// `go w` answers as typing `w` does: the dispatcher expands w to west
	// before it calls Go, so a direction alias is expanded here too, before
	// the compass check below. Any other word (a named or temporary exit)
	// comes back unchanged.
	rest = keywords.TryDirectionAlias(rest)

	exitResult := actions.FindKnownExit(room, user.Character, rest)
	exitName, goRoomId := exitResult.ExitName, exitResult.RoomId

	// If no valid exit, check if it's a recognized cardinal direction (handled below
	// as "bumping into walls"). Otherwise return false so the dispatcher shows
	// "not recognized" instead of a confusing "can't do that in combat" message.
	if exitName == `` && !actions.IsCompassDirection(rest) {
		return false, nil
	}

	// The Void's one exit is `start` (spec 3b section 1.3, owner
	// 2026-12-09): taking it, typed, by `go start` or by its button,
	// begins the game rather than moving. Typed `start` reaches here too,
	// since a word that names an exit becomes `go <exit>` first.
	if room.RoomId == -1 && exitName == voidStartExit {
		return Start(``, user, room, flags)
	}

	if user.Character.IsInCombat() {
		// The death-recovery escape hatch that sat here was removed on
		// 2026-08-31. It let a player walk out of combat while standing in the
		// Shadow Realm, because stale aggro must never trap someone in a room
		// they were teleported into and could not fight their way out of.
		//
		// There is no Shadow Realm any more: death teleports to the player's
		// home, an ordinary room they can flee from normally. And with
		// DeathRecoveryRoom now 0 the hatch would have opened in room 0
		// instead, letting anyone standing there ignore combat entirely.
		refusal.WhileFighting(user, "move")
		return true, nil
	}

	// Block movement during quest sequences (e.g., Awakening Rite ceremony)
	if lockMsg, ok := user.GetTempData(`questSequenceLock`).(string); ok && lockMsg != "" {
		user.SendText(messaging.CategoryRefusal, lockMsg)
		return true, nil
	}

	// Movement cancels crafting and salvaging through the helper every mob
	// move shares (#512). Casting is NOT interrupted by movement (policy).
	switch actions.InterruptWorkOnMove(user.Character) {
	case activity.Crafting:
		user.SendText(messaging.CategoryCraft, `<ansi fg="red">Your movement interrupts your crafting.</ansi>`)
	case activity.Salvaging:
		user.SendText(messaging.CategoryCraft, `<ansi fg="red">Your movement interrupts your salvaging.</ansi>`)
	}
	// If has a condition that prevents combat, skip the player
	if user.Character.HasConditionFlag(conditions.NoMovement) {
		user.SendText(messaging.CategoryRefusal, "You can't move right now.")
		return true, nil
	}

	c := configs.GetTextFormatsConfig()

	// Check both the condition flag (set by event queue on next tick) and the
	// misc-data flag (set synchronously by sneak command). This handles
	// the case where the player sneaks then immediately moves before the
	// condition event processes.
	isSneaking := user.Character.IsHidden()
	if !isSneaking {
		if sneakFlag, ok := user.Character.GetMiscData(`sneaking`).(bool); ok && sneakFlag {
			isSneaking = true
		}
	}

	handled := false

	if exitName != `` {

		if user.Character.IsDisabled() {
			user.SendText(messaging.CategoryRefusal, "You can't do that while you're dead. Hold on; you'll be pulled back to safety.")
			return true, nil
		}

		destRoom := rooms.LoadRoom(goRoomId)
		if destRoom == nil {
			return false, fmt.Errorf(`room %d not found`, goRoomId)
		}

		originRoomId := user.Character.RoomId

		exitInfo, _ := room.GetExitInfo(exitName)

		if exitInfo.Lock.IsLocked() {

			lockId := fmt.Sprintf(`%d-%s`, room.RoomId, exitName)

			hasKey, hasSequence := user.Character.HasKey(lockId, exitInfo.Lock)

			lockpickItm := items.Item{}
			// Only look for a lockpick kit if they know the sequence
			if hasSequence {
				for _, itm := range user.Character.GetAllBackpackItems() {
					if itm.GetSpec().Type == items.Lockpicks {
						lockpickItm = itm
						break
					}
				}
			}

			if lockpickItm.ItemId > 0 && hasSequence {

				unlockExit(user, room, exitName, &exitInfo,
					`You know this lock well, you quickly pick it.`,
					fmt.Sprintf(`<ansi fg="username">%s</ansi> quickly picks the lock on the <ansi fg="exit">%s</ansi> exit.`, user.Character.Name, exitName))

			} else if hasKey {

				unlockExit(user, room, exitName, &exitInfo,
					fmt.Sprintf(`You use the key on your key ring to unlock the <ansi fg="exit">%s</ansi> exit.`, exitName),
					fmt.Sprintf(`<ansi fg="username">%s</ansi> uses a key to unlock the <ansi fg="exit">%s</ansi> exit.`, user.Character.Name, exitName))

			} else {

				// check for a key item on their person
				if backpackKeyItm, hasBackpackKey := user.Character.FindKeyInBackpack(lockId); hasBackpackKey {

					itmSpec := backpackKeyItm.GetSpec()

					// Key entries look like:
					// "key-<roomid>-<exitname>": "<itemid>"
					user.Character.SetKey(`key-`+lockId, fmt.Sprintf(`%d`, backpackKeyItm.ItemId))
					user.Character.RemoveItem(backpackKeyItm)

					events.AddToQueue(events.ItemOwnership{
						UserId: user.UserId,
						Item:   backpackKeyItm,
						Gained: false,
					})

					unlockExit(user, room, exitName, &exitInfo,
						fmt.Sprintf(`You use your <ansi fg="item">%s</ansi> to unlock the <ansi fg="exit">%s</ansi> exit, and add it to your key ring for the future.`, itmSpec.Name, exitName),
						fmt.Sprintf(`<ansi fg="username">%s</ansi> uses a key to unlock the <ansi fg="exit">%s</ansi> exit.`, user.Character.Name, exitName))
				}

				if exitInfo.Lock.IsLocked() {
					user.SendText(messaging.CategoryRefusal, `That way is locked. You need a <ansi fg="item">key</ansi>, or <ansi fg="command">pick</ansi> the lock with <ansi fg="item">lockpicks</ansi>.`)
					noteDarkTry(user, room, exitName, buttons.MarkLocked)
					// Send GMCP message
					if f, ok := GetExportedFunction(`SendGMCPEvent`); ok {
						if gmcpSendFunc, ok := f.(func(int, string, any)); ok { // make sure the func definition is `func(int, string, any)`
							gmcpSendFunc(user.UserId, `Room.WrongDir`, fmt.Sprintf(`"%s"`, exitName))
						}
					}

					return true, nil
				}
			}

		}

		// A quest gate refuses the step before anything moves: no exit
		// message, no movement cost, no departure line, no arrival, so the
		// destination's creatures never notice a player who never arrived.
		// It used to be a room_enter trigger that teleported the player back,
		// so the player read the refusal, then "You head downward.", then the
		// destination's detection line (#558, 2026-10-17 playtest). Flee
		// shares the gate through actions.QuestGateBlocks (#588).
		if actions.QuestGateRefuses(user, room, destRoom) {
			return true, nil
		}

		if exitInfo.ExitMessage != `` && !flags.Has(events.CmdIsRequeue) {
			user.SendText(messaging.CategoryRoomDescription, exitInfo.ExitMessage)
			// CmdTyped is stripped: this delayed re-run is the engine's, and
			// it must not answer a prompt or menu opened in between (#375).
			// CmdFromClient too: the engine's re-run is not a client command,
			// so it neither counts against the pending inputs nor waits for
			// the client pace. CmdButton too: a pressed step re-runs as a
			// typed one does, not dropped by a prompt opened in between.
			// CmdButtonStay too: the press's line has run and answered.
			user.CommandFlagged(rest, (flags&^(events.CmdTyped|events.CmdFromClient|events.CmdButton|events.CmdButtonStay))|events.CmdIsRequeue|events.CmdBlockInputUntilComplete, 1)
			return true, nil
		}

		// Movement parity 4b: the step is paid here, after the lock and the
		// exit-message requeue, so a door that stays locked costs nothing and
		// a requeued step is charged once, not twice. The price and the charge
		// are actions.ChargeMove, shared with mobs. U5b-2: movement REFUSES
		// when unaffordable, leaving no debt behind.
		charge := actions.ChargeMove(actions.NewUserActorInRoom(user, room), destRoom)
		// Stamina is the whole price since #401: a heavy load costs more of
		// it per room through the encumbrance curve.
		if charge.Refusal == actions.MoveRefuseExhausted {
			user.SendText(messaging.CategoryRefusal, "You're too exhausted to move! Rest and recover your stamina.")
			return true, nil
		}
		if charge.Winded {
			user.SendText(messaging.CategorySystem, "<ansi fg=\"yellow\">You're feeling winded. Consider resting to recover your stamina.</ansi>")
		}

		// Grab the exit in the target room that leads to this room (if any).
		// exit.EntryPhrase turns it into the arrival words: "enters from
		// above" where "from the up" did not read (#430), and "arrives" when
		// no exit leads back (#620).
		enterFromExit := destRoom.FindExitTo(room.RoomId)

		if len(enterFromExit) > 0 {

			// Entering through the other side unlocks this side
			exitInfo := destRoom.Exits[enterFromExit]
			if exitInfo.Lock.IsLocked() {
				exitInfo.Lock.SetUnlocked()
				destRoom.SetExitLock(enterFromExit, false)
			}
		}

		behaviortree.TryRoomBehavior(room.RoomId, behaviortree.EventContext{
			EventType: "room_exit",
			UserId:    user.UserId,
			RoomId:    room.RoomId,
			Direction: exitName,
		})

		// #456, owner ruling 2026-10-09: a mover is seen by the light they
		// carry on their own way out, so the departure line below is judged
		// by the room before the move. Arrivals keep being judged after it.
		departSnap := room.VisualSnapshot()
		// The NPCs' view at the same moment: an onlooker who sees the leave
		// line learns a secret exit it names (#781, ruling 14). Taken only
		// when that line will be sent and the exit is secret, since it costs
		// light composition per occupant.
		var departNPCs rooms.MobVisualSnapshot
		if !isSneaking && room.IsSecretExit(exitName) {
			departNPCs = room.MobVisualSnapshot()
		}

		if err := rooms.MoveToRoomBy(user.UserId, destRoom.RoomId, events.CauseWalk); err != nil {
			// An instance not opened for the player is an ordinary refusal
			// MoveToRoom has already narrated; anything else is a fault.
			// Either way the player has been told, and the exit exists, so
			// nothing below ("bumping into walls") may answer it again.
			if !errors.Is(err, rooms.ErrInstanceAccessDenied) {
				refusal.Failed(user, "move", err, "userId", user.UserId)
			}
			return true, nil
		} else {

			// The quest engine's room_enter is raised for every player move
			// by hooks.QuestRoomEnter, off the RoomChange MoveToRoom queues.

			// Record this room on the fog-of-war web map, by its template id,
			// only if the player can make anything out there: a room walked
			// through in the dark stays off the map (#252, ruling R5).
			// A newly mapped room may finish an explore step (#375); the
			// check runs after the arrival look below, so its lines follow
			// the room the player just saw.
			newlyMapped := actions.MarkRoomMappedIfSeen(user.Character, destRoom)

			// U7 Task 10: a completed move rarely trains search. Inside the
			// MoveToRoom success branch on purpose: a refused or locked move
			// never reaches here. Shared with mobs (movement parity 4b).
			actions.TrainSearchOnMove(actions.NewUserActorInRoom(user, destRoom))

			// Tell the player they are moving
			if isSneaking {
				user.SendText(messaging.CategoryRoomExit,
					fmt.Sprintf(string(c.ExitRoomMessageWrapper),
						fmt.Sprintf(`You <ansi fg="black-bold">sneak</ansi> %s.`, exit.DeparturePhrase(exitName)),
					))
			} else {
				user.SendText(messaging.CategoryRoomExit,
					fmt.Sprintf(string(c.ExitRoomMessageWrapper),
						fmt.Sprintf(`You head %s.`, exit.DeparturePhrase(exitName)),
					))

				// Tell the old room they are leaving
				if user.Character.Pet.Exists() {

					room.SendTextVisualWithAudioToSnapshot(departSnap, messaging.CategoryRoomExit,
						fmt.Sprintf(string(c.ExitRoomMessageWrapper),
							fmt.Sprintf(`<ansi fg="username">%s</ansi> and %s leave %s.`, user.Character.Name, user.Character.Pet.DisplayName(), exit.DeparturePhrase(exitName)),
						),
						`You hear someone leave the room.`,
						user.UserId)

				} else {
					room.SendTextVisualWithAudioToSnapshot(departSnap, messaging.CategoryRoomExit,
						fmt.Sprintf(string(c.ExitRoomMessageWrapper),
							fmt.Sprintf(`<ansi fg="username">%s</ansi> leaves %s.`, user.Character.Name, exit.DeparturePhrase(exitName)),
						),
						`You hear someone leave the room.`,
						user.UserId)
				}
				// #781 ruling 14: whoever read the leave line learns the
				// secret exit it names, judged as the line was.
				actions.LearnSecretExitWatching(room, exitName, user.Character, departSnap, departNPCs)

				// The arrive line is judged by the room as it is now; one
				// snapshot of it serves both the line and ruling 14 below, so
				// the two cannot judge a reader differently.
				arriveSnap := destRoom.VisualSnapshot()

				// Tell everyone if the pet is following
				if user.Character.Pet.Exists() {

					user.SendText(messaging.CategoryRoomExit, fmt.Sprintf(`%s follows you.`, user.Character.Pet.DisplayName()))

					// A visual-with-audio sender, not SendText: the named line is
					// pure sight and used to reach a player in a pitch dark
					// cave complete with a compass direction. The room EXIT
					// lines above were already sight-gated, so entry and exit
					// disagreed about the same event.
					destRoom.SendTextVisualWithAudioToSnapshot(arriveSnap, messaging.CategoryRoomEntry,
						fmt.Sprintf(string(c.EnterRoomMessageWrapper),
							fmt.Sprintf(`<ansi fg="username">%s</ansi> and %s %s.`, user.Character.Name, user.Character.Pet.DisplayName(), exit.EntryPhrase(enterFromExit, true)),
						),
						`You hear someone enter the room.`,
						user.UserId)

				} else {

					// Tell the new room they have arrived
					destRoom.SendTextVisualWithAudioToSnapshot(arriveSnap, messaging.CategoryRoomEntry,
						fmt.Sprintf(string(c.EnterRoomMessageWrapper),
							fmt.Sprintf(`<ansi fg="username">%s</ansi> %s.`, user.Character.Name, exit.EntryPhrase(enterFromExit, false)),
						),
						`You hear someone enter the room.`,
						user.UserId)

				}
				// #781 ruling 14: whoever read the arrive line learns the
				// secret exit it names, the one here leading back ("arrives"
				// names none). Players are judged by arriveSnap, as the line
				// was; the NPCs' view is taken only for a secret exit.
				if destRoom.IsSecretExit(enterFromExit) {
					actions.LearnSecretExitWatching(destRoom, enterFromExit, user.Character, arriveSnap, destRoom.MobVisualSnapshot())
				}

				destRoom.SendTextToExits(`You hear someone moving around.`, true, room.GetPlayers(rooms.FindAll)...)
			}

			if currentParty := parties.Get(user.UserId); currentParty != nil {

				if currentParty.IsLeader(user.UserId) {

					for _, partyMemberId := range currentParty.UserIds {
						if partyMemberId == user.UserId {
							continue
						}
						if partyUser := users.GetByUserId(partyMemberId); partyUser != nil {
							if partyUser.Character.RoomId == room.RoomId {
								// Owner ruling 2026-10-17: a member follows a
								// leader they can see go, and the leader's own
								// light counts (room.DepartureSight), so an
								// unlit member follows a lit leader. Nobody
								// follows a leader lost in true darkness.
								if room.DepartureSight(partyUser.Character, user.Character) == messaging.SightNone {
									partyUser.SendText(messaging.CategoryRoomExit, PartyFollowLostLine)
									continue
								}
								actions.BreakOffMenuToFollow(partyUser, user.Character, user.UserId, room)
								partyUser.SendText(messaging.CategoryRoomExit, `You follow the party leader.`)
								// A member walking behind the leader through a
								// secret exit learns it (#781, owner ruling 2),
								// so their own step passes the known-exit rule.
								actions.LearnSecretExitFollowing(partyUser.Character, room, exitName)
								// CmdFollowStep: the room they leave has just
								// lost the leader's light, which they walk on
								// with, so it must not be announced (#620).
								partyUser.CommandFlagged(rest, events.CmdFollowStep)
							}
						}
					}

				}
			}

			for _, instId := range room.GetMobs(rooms.FindCharmed) {
				mob := mobs.GetInstance(instId)
				if mob == nil {
					continue
				}
				// They only follow if they're in the same room as the player
				if mob.Character.RoomId != originRoomId {
					continue
				}
				if mob.Character.IsCharmed(user.UserId) { // Charmed mobs follow
					// Companions interrupt casting to follow owner — Activity
					// cascade (Activity_Cascades.go movement interrupt) handles
					// the machine transition; no direct field manipulation needed.
					// A companion moving with its owner through a secret
					// exit learns it (#781, owner ruling 13).
					actions.LearnSecretExitFollowing(&mob.Character, room, exitName)
					mob.Command(rest)
				}
			}

			// Hidden detection on room entry, both directions: the sneaking
			// mover against the room, then the newcomer against the room's
			// hiders. Shared with mobs (movement parity 4b).
			isSneaking = actions.EntryDetection(actions.NewUserActorInRoom(user, destRoom), destRoom, isSneaking).StillSneaking

			if !isSneaking {
				// U10b-1 Task 19 DELETED the mob-follow roll that stood here.
				//
				// It was a bare util.Rand(100) against
				// 20 + Charisma + a dexterity delta, entirely off the contest core,
				// deciding whether an engaged mob chased a leaving player. The
				// arc's ruling is that MOB PURSUIT IS AUTHORED BEHAVIOUR, not a
				// roll: a mob pursues because its behaviour tree says to, and a
				// mob with no such behaviour does not pursue at all.
				//
				// ⚠️ CONSEQUENCE, and it is a real balance change rather than a
				// cleanup: a player who walks out of a fight is no longer
				// chased by default. Until pursuit behaviour is authored (the
				// behavior unification arc), fleeing by walking is strictly
				// safer than it was.
				//
				// Deliberately NOT deleted with it: this `if !isSneaking`
				// wrapper and the destination TryRoomBehavior below, which are
				// unrelated to the roll and are what actually fires room_enter.

				// Room behavior tree: fire room_enter for the destination room
				behaviortree.TryRoomBehavior(destRoom.RoomId, behaviortree.EventContext{
					EventType: "room_enter",
					UserId:    user.UserId,
					RoomId:    destRoom.RoomId,
					Direction: exitName,
				})

				// Behavior tree: notify mobs that a player entered
				if !isSneaking {
					for _, mobInstId := range destRoom.GetMobs(rooms.FindAll) {
						mob := mobs.GetInstance(mobInstId)
						if mob == nil || mob.Character.IsCharmed() {
							continue
						}
						behaviortree.TryMobBehavior(mobInstId, behaviortree.EventContext{
							EventType: "player_enter",
							UserId:    user.UserId,
							RoomId:    destRoom.RoomId,
						})
					}
				}

				//
				// When entering a room, mobs might be waiting to attack
				//
				// Declared here now rather than reused: the mob-follow loop that
				// used to declare mobInstanceIds was deleted by U10b-1 Task 19.
				mobInstanceIds := destRoom.GetMobs(rooms.FindAll)
				for _, mobInstanceId := range mobInstanceIds {
					mob := mobs.GetInstance(mobInstanceId)
					if mob == nil {
						continue
					}
					if mob.Character.IsInCombat() {
						continue
					}
					if mob.Character.IsCharmed() {
						continue
					}
					// Non-combatants never aggro on entry even if their
					// group has been flagged hostile by prior attacks.
					if mob.IsNonCombatant() {
						continue
					}

					if !mob.AutoAggro { // Is it automatically hostile?
						continue
					}

					// Hidden mobs attack silently — no "notices you" message.
					// They still trigger lookfortrouble for the surprise attack.
					if !mob.Character.IsHidden() {
						// Was an inline lit-or-nightvision check. Now the same
						// predicate the message pipeline itself uses, so this
						// site cannot drift from SendTextVisual and a blinded
						// player in a lit room stops reading names too.
						if messaging.CanSeeClearly(user.Character, destRoom) {
							user.SendText(messaging.CategoryMobEmote, messaging.CapitalizeStart(fmt.Sprintf(`<ansi fg="mobname">%s</ansi> notices you as you enter!`, mob.Character.Name)))
						} else {
							user.SendText(messaging.CategoryMobEmote, `<ansi fg="yellow">Something notices you in the darkness!</ansi>`)
						}
					}

					mob.Command(`lookfortrouble`, 4)

				}

			}

			// A sleeping shopkeeper wakes for a customer who is not hidden
			// (owner ruling 2026-11-07), light or no light. isSneaking, as left
			// by EntryDetection, also counts the sneak command's misc-data flag
			// before the Hidden condition lands.
			if !isSneaking {
				wakeKeepersOnEntry(destRoom, user)
			}

			// Chunk 3.3: a player arriving with a light source wakes any
			// sleepers in the destination room. False positives possible if
			// the room was already lit; acceptable for chunk 3.3 scope (most
			// NPC sleep rooms are dim/dark indoors).
			if user.Character.EmitsLight() {
				for _, otherUserId := range destRoom.GetPlayers() {
					if otherUserId == user.UserId {
						continue
					}
					if other := users.GetByUserId(otherUserId); other != nil &&
						other.Character.HasConditionFlag(conditions.Sleeping) {
						other.Character.CancelConditionsWithFlag(conditions.Sleeping)
						mobs.OnSleeperWoken(other.Character)
					}
				}
				for _, mobInstId := range destRoom.GetMobs() {
					if m := mobs.GetInstance(mobInstId); m != nil &&
						m.Character.HasConditionFlag(conditions.Sleeping) {
						// A keeper in their own shop wakes as for a customer
						// (lantern relit, the room told); no customer line,
						// since the light woke them, not a customer.
						if keeperInOwnShop(m) {
							wakeKeeper(m, destRoom, nil, false)
							continue
						}
						m.Character.CancelConditionsWithFlag(conditions.Sleeping)
						mobs.OnSleeperWoken(&m.Character)
					}
				}
			}

			// 5a: NPC greetings. The first unoccupied NPC with an authored
			// greeting for its current mood welcomes the arriving player —
			// once per mob instance per player per boot, at most one greeting
			// per entry, and never for a hidden player: being hailed by name
			// would silently defeat stealth. IsHidden() is checked fresh here
			// rather than reusing move-time isSneaking, because a reveal
			// during the move (spotted by a hidden-mob check) should restore
			// the greeting. Runs before the conversation boost so the player
			// is welcomed before NPCs start talking amongst themselves.
			if !user.Character.IsHidden() {
				for _, greeterInstId := range destRoom.GetMobs() {
					gMob := mobs.GetInstance(greeterInstId)
					if gMob == nil {
						continue
					}
					if dialogue.HasGreeted(greeterInstId, user.UserId) {
						continue
					}
					if !conversations.IsFullyIdle(conversationadapter.AdaptMob(gMob)) {
						continue
					}
					df := dialogue.Load(int(gMob.MobId), gMob.Zone)
					if df == nil || len(df.Greetings) == 0 {
						continue
					}
					text, ok := dialogue.PickGreeting(df.Greetings, dialogue.GetMood(greeterInstId, df.DefaultMood))
					if !ok {
						continue
					}
					dialogue.MarkGreeted(greeterInstId, user.UserId)
					gMob.Command(`say ` + text)
					break // at most one greeting per entry (measured: 9 two-greeter rooms, none higher)
				}
			}

			// Chunk 3.6: player-arrival conversation boost. When the player
			// lands in a room with 2+ NPCs that are related and fully idle,
			// roll once at the boosted chance for an opening exchange so the
			// player is more likely to witness conversations rather than
			// always arriving between them.
			{
				cfg := configs.GetBalanceConfig()
				boostPct := int(cfg.ConversationPlayerArrivalBoostPct)
				// Only if everyone here can hear it out without going over
				// their ambient budget (#317).
				if boostPct > 0 && util.Rand(100) < boostPct && ambient.AllHaveBudget(destRoom) {
					if pairs := findRelateableEligiblePairsInRoom(destRoom); len(pairs) > 0 {
						p := pairs[util.Rand(len(pairs))]
						conversations.TryStartBetween(
							conversationadapter.AdaptMob(p.A),
							conversationadapter.AdaptMob(p.B),
						)
					}
				}
			}

			handled = true

			// Skip onEnter scripts when hidden — NPCs shouldn't react
			// to a player they can't see. Still show the room via Look.
			if isSneaking {
				Look(``, user, destRoom, events.CmdSecretly)
			} else {
				Look(``, user, destRoom, events.CmdSecretly)
			}

			if newlyMapped {
				questengine.NotifyRoomMapped(user, destRoom.RoomId)
			}

			room.PlaySound(`room-exit`, `movement`, user.UserId)
			destRoom.PlaySound(`room-enter`, `movement`, user.UserId)

		}

	}

	if !handled {

		if rest == "north" || rest == "south" || rest == "east" || rest == "west" || rest == "up" || rest == "down" || rest == "northwest" || rest == "northeast" || rest == "southwest" || rest == "southeast" {
			user.SendText(messaging.CategoryRefusal, "You're bumping into walls.")
			noteDarkTry(user, room, rest, buttons.MarkWall)

			// Send GMCP message
			if f, ok := GetExportedFunction(`SendGMCPEvent`); ok {
				if gmcpSendFunc, ok := f.(func(int, string, any)); ok { // make sure the func definition is `func(int, string, any)`
					gmcpSendFunc(user.UserId, `Room.WrongDir`, fmt.Sprintf(`"%s"`, rest))
				}
			}

			if !user.Character.IsHidden() {

				room.SendTextVisual(messaging.CategoryMobEmote,
					fmt.Sprintf(string(c.ExitRoomMessageWrapper),
						fmt.Sprintf(`<ansi fg="username">%s</ansi> is bumping into walls.`, user.Character.Name),
					),
					user.UserId)
			}
			handled = true
		}

	}

	return handled, nil
}

// relateableMobPair holds an unordered pair of mobs that share a
// relationship edge and are both eligible to start a conversation.
type relateableMobPair struct {
	A *mobs.Mob
	B *mobs.Mob
}

// findRelateableEligiblePairsInRoom enumerates all unordered (a, b) mob
// pairs in the room where both mobs:
//   - have a relationship edge per chunk 1.6 (relationships.AreRelated)
//   - are not in combat and have no pending aggro
//   - are not sleeping
//   - have no in-flight path step
//   - are not already in a conversation (partner_id MiscData check)
//   - are not on conversation cooldown
func findRelateableEligiblePairsInRoom(room *rooms.Room) []relateableMobPair {
	if room == nil {
		return nil
	}
	mobIds := room.GetMobs()
	if len(mobIds) < 2 {
		return nil
	}

	mobList := make([]*mobs.Mob, 0, len(mobIds))
	for _, id := range mobIds {
		m := mobs.GetInstance(id)
		if m == nil {
			continue
		}
		if m.Character.IsInCombat() {
			continue
		}
		if m.Character.HasConditionFlag(conditions.Sleeping) {
			continue
		}
		if m.Path.Len() > 0 || m.Path.Current() != nil {
			continue
		}
		if pid, ok := m.Character.GetMiscData(conversations.MiscDataPartnerId).(int); ok && pid > 0 {
			continue
		}
		if until, ok := m.Character.GetMiscData(conversations.MiscDataCooldownUntilRound).(uint64); ok &&
			uint64(util.GetRoundCount()) < until {
			continue
		}
		mobList = append(mobList, m)
	}

	var out []relateableMobPair
	for i := 0; i < len(mobList); i++ {
		for j := i + 1; j < len(mobList); j++ {
			a, b := mobList[i], mobList[j]
			if relationships.AreRelated(int(a.MobId), int(b.MobId)) {
				out = append(out, relateableMobPair{A: a, B: b})
			}
		}
	}
	return out
}
