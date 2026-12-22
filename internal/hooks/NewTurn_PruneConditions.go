package hooks

import (
	"slices"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/mudlog"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/GoMud/internal/util"
)

//
// Prune all conditions that have expired.
//

func PruneConditions(e events.Event) events.ListenerReturn {

	/*
		evt, typeOk := e.(events.NewTurn)
		if !typeOk {
			mudlog.Error("Event", "Expected Type", "NewTurn", "Actual Type", e.Type())
			return events.Cancel
		}
	*/

	roomsWithPlayers := rooms.GetRoomsWithPlayers()
	for _, roomId := range roomsWithPlayers {
		// Get rooom
		if room := rooms.LoadRoom(roomId); room != nil {

			// Handle outstanding player conditions
			logOff := false
			for _, uId := range room.GetPlayers(rooms.FindWithConditions) {

				user := users.GetByUserId(uId)

				logOff = false
				if conditionsToPrune := user.Character.Conditions.Prune(); len(conditionsToPrune) > 0 {
					reveal := revealFirst(conditionsToPrune)
					for _, conditionInfo := range conditionsToPrune {
						// Send the end notice (authored, or the generic line;
						// a secret condition is silent).
						endConditionSpec := conditions.GetConditionSpec(conditionInfo.ConditionId)
						if endConditionSpec != nil && endConditionSpec.Narration(conditions.PhaseEnd).Len() > 0 {
							roles := endConditionSpec.Narrate(conditions.PhaseEnd,
								user.Character.GetCharacterName(true),
								user.Character.GetCharacterName(false))
							if roles.Actee != "" {
								user.SendText(messaging.CategoryConditionExpire, roles.Actee)
							}
							if roles.Observer != "" {
								if r := rooms.LoadRoom(user.Character.RoomId); r != nil {
									// Only to the players who perceive the holder,
									// unless it is a hide's reveal or rides one (#458).
									sendConditionEndRoomText(r, rooms.TakeEndLineSnapshot(conditionInfo, r.RoomId), roles.Observer,
										[]string{user.Character.GetCharacterName(false)},
										append(pruneEndLineUnseenBy(r, user.Character, endConditionSpec, reveal), user.UserId)...)
								}
							}
						}

						if conditionInfo.ConditionId == 0 { // Log them out // logoff // logout
							if !user.Character.HasAdjective(`zombie`) { // if they are currently a zombie, we don't log them out from this condition being removed
								logOff = true
							}
						}
					}

					user.Character.Validate()

					// Push a Char update so the web client's Status &
					// Conditions panel refreshes immediately on condition
					// expiry. GMCP listens to ConditionsTriggered and queues
					// Char.Conditions; reusing it here (on
					// the removal batch) avoids a stale panel until some
					// unrelated Char event fires. Player-only — the mob
					// prune branch below has no UserId and is skipped.
					prunedIds := make([]int, 0, len(conditionsToPrune))
					for _, conditionInfo := range conditionsToPrune {
						prunedIds = append(prunedIds, conditionInfo.ConditionId)
					}
					events.AddToQueue(events.ConditionsTriggered{UserId: user.UserId, ConditionIds: prunedIds})

					// Emit ConditionsEnded for every pruned condition that did
					// not carry NoRenew (natural expiry or external dispel, D4).
					round := util.GetRoundCount()
					var ended []events.EndedCondition
					for _, conditionInfo := range conditionsToPrune {
						if conditionInfo.ConditionId <= 0 {
							continue
						}
						if conditionInfo.NoRenew {
							// Clear any prior dropped-buff offer (and family
							// rivals) so a synchronous renew followed by a
							// NoRenew removal cannot resurrect a stale offer.
							buttons.ClearDroppedBuff(user.UserId, conditionInfo.ConditionId)
							continue
						}
						// Enforce Listed() upfront: secret and Hidden-flagged
						// stealth conditions never emit ConditionsEnded or
						// dropped-buff offers (preserves stealth-lapse secrecy).
						spec := conditions.GetConditionSpec(conditionInfo.ConditionId)
						if spec == nil || !spec.Listed() {
							continue
						}
						if user.Character.Conditions.HasCondition(conditionInfo.ConditionId) {
							continue
						}
						// Exclusive family (ward/heal): if a stronger or newer
						// family rival is already active, do not offer or
						// auto-renew the superseded condition.
						if spec.Family != "" && user.Character.Conditions.HasFamily(spec.Family) {
							continue
						}
						ec := events.EndedCondition{
							ConditionId: conditionInfo.ConditionId,
							SpellId:     conditionInfo.SpellId,
							Source:      conditionInfo.Source,
						}
						if db, ok := buttons.QualifiesDroppedBuff(user, ec); ok {
							buttons.RecordDroppedBuff(user.UserId, db, round)
							ec.DroppedBuff = true
						}
						ended = append(ended, ec)
					}
					if len(ended) > 0 {
						events.AddToQueue(events.ConditionsEnded{
							UserId: user.UserId,
							Round:  round,
							Ended:  ended,
						})
					}

					if logOff {
						mudlog.Info("MEDITATION LOGOFF")
						events.AddToQueue(events.System{Command: "logoff", Data: uId})
					}
				}

			}
		}
	}

	// Handle outstanding mob conditions
	for _, mobInstanceId := range mobs.GetAllMobInstanceIds() {

		mob := mobs.GetInstance(mobInstanceId)

		if conditionsToPrune := mob.Character.Conditions.Prune(); len(conditionsToPrune) > 0 {
			reveal := revealFirst(conditionsToPrune)
			for _, conditionInfo := range conditionsToPrune {
				// Send YAML end text (if defined).
				endConditionSpec := conditions.GetConditionSpec(conditionInfo.ConditionId)
				if endConditionSpec != nil && len(endConditionSpec.Narration(conditions.PhaseEnd).Observer) > 0 {
					// The mob tag, not the player one: see conditionMobNames.
					// Visual, not audio, for the same reason as start text. The
					// holder line is rendered and dropped: a mob has no client.
					holderName, holderPlainName := conditionMobNames(mob)
					roles := endConditionSpec.Narrate(conditions.PhaseEnd,
						holderName, holderPlainName)
					if roles.Observer != "" {
						if r := rooms.LoadRoom(mob.Character.RoomId); r != nil {
							// Only to the players who perceive the mob, unless
							// it is a hide's reveal or rides one (#458).
							sendConditionEndRoomText(r, rooms.TakeEndLineSnapshot(conditionInfo, r.RoomId), roles.Observer,
								[]string{mob.Character.GetCharacterName(false)},
								pruneEndLineUnseenBy(r, &mob.Character, endConditionSpec, reveal)...)
						}
					}
				}
			}

			wokenSeated(mob, conditionsToPrune)
			mob.Character.Validate()
		}

	}

	// Every snapshot this prune did not narrate is stale: its record was
	// revived, pruned by some other path, or silent. See rooms.endLineSnapshots.
	rooms.ClearEndLineSnapshots()

	return events.Continue

}

// wokenSeated gets up a mob whose sleep this prune dropped, when it is still
// seated and out of a fight (plan 3b-1b Task 10 addendum B, every wake gets a
// seated mob up). It catches a sleep that ran out on its own, and any cancel
// that skipped mobs.OnSleeperWoken: every other wake already stood the sitter
// through the hook, or stood it itself (the schedule's morning wake, a
// fight's RiseForCombat), so a mob still seated here was woken by nothing
// that stood it. It goes through mobs.StandWokenSitter, which stamps no
// re-sleep grace (no one roused the mob) and leaves a dying mob seated.
func wokenSeated(mob *mobs.Mob, pruned []*conditions.Condition) {
	c := &mob.Character
	if !c.IsSitting() || c.IsInCombat() || c.HasConditionFlag(conditions.Sleeping) {
		return
	}
	for _, rec := range pruned {
		if spec := conditions.GetConditionSpec(rec.ConditionId); spec != nil && slices.Contains(spec.Flags, conditions.Sleeping) {
			mobs.StandWokenSitter(mob)
			return
		}
	}
}

// revealFirst orders a holder's pruned records so the hidden-flag ones (a
// hide's end: the holder coming back into view) come first, keeping the
// rest in Prune's order, and reports whether there was one: a reveal this
// turn (#458). The holder's hiddenness is not cleared until the Validate
// after the loop, so without this an end line pruned in the same turn as a
// shroud ("stops meditating") was judged against the holder still hidden and
// reached none of the watchers who read the reveal.
func revealFirst(pruned []*conditions.Condition) bool {
	slices.SortStableFunc(pruned, func(a, b *conditions.Condition) int {
		switch ha, hb := isHideRecord(a), isHideRecord(b); {
		case ha == hb:
			return 0
		case ha:
			return -1
		default:
			return 1
		}
	})
	return isHideRecord(pruned[0])
}

// isHideRecord reports whether rec's spec carries the Hidden flag.
func isHideRecord(rec *conditions.Condition) bool {
	spec := conditions.GetConditionSpec(rec.ConditionId)
	return spec != nil && slices.Contains(spec.Flags, conditions.Hidden)
}

// pruneEndLineUnseenBy is conditionEndLineUnseenBy for the prune pass: in a
// turn that reveals the holder (revealFirst) every end line reaches every
// watcher, since the reveal line read first has brought the holder into view.
func pruneEndLineUnseenBy(r *rooms.Room, holder *characters.Character, spec *conditions.ConditionSpec, reveal bool) []int {
	if reveal {
		return nil
	}
	return conditionEndLineUnseenBy(r, holder, spec)
}

// sendConditionEndRoomText sends a condition's end room line on the visual
// channel. With a snapshot (a light or darkness record that ran out on the
// round tick or was cancelled, from rooms.TakeEndLineSnapshot) the line is
// judged against the room as it was just before the record ended: the owner
// rule of 2026-10-05, a line announcing a change is judged by the state
// before it. So a light's end line reaches the watchers who saw by it and not
// one who never could, and a darkness's does not reach a watcher who was
// blind in it. Every other end line is judged by the room as it is: right
// for a condition that is no light or darkness, and for a holder who moved
// since; for a light or darkness removed by a path that keeps no snapshot it
// is a known gap (see rooms.endLineSnapshots).
//
// names is the holder's PLAIN name. An end line may author a bare
// {actee_plain} (shipped conditions 1 and 9 both do), which tag-based
// Anonymize cannot see, so the name must be handed to HideNames explicitly.
// This is the End-phase twin of sendConditionStartRoomText.
func sendConditionEndRoomText(r *rooms.Room, snap rooms.VisualSnapshot, msg string, names []string, skip ...int) {
	if snap != nil {
		r.SendTextVisualToSnapshot(snap, messaging.CategoryConditionExpire, msg, names, skip...)
		return
	}
	r.SendTextVisualHidingNames(messaging.CategoryConditionExpire, msg, names, skip...)
}
