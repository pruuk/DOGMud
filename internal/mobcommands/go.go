package mobcommands

import (
	"fmt"
	"strconv"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/ambient"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/follow"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/rooms"
)

// isMoveAttempt reports whether rest asks the mob to move: the room-id form
// callforhelp issues, an exit of this room (aliases included), or a compass
// word with no exit behind it (a player's go bumps into the wall). The same
// words a player's go treats as an attempt, plus the mob-only room-id form.
func isMoveAttempt(rest string, room *rooms.Room) bool {
	if _, err := strconv.Atoi(rest); err == nil {
		return true
	}
	return actions.FindExit(room, rest).Found || actions.IsCompassDirection(rest)
}

func Go(rest string, mob *mobs.Mob, room *rooms.Room) (bool, error) {

	// Spec 1.2: a move attempt that ends without moving clears the mob's
	// pending follow step (a no-op when it has none). Only a move attempt:
	// Go is also the fallback for every unclaimed mob command.
	moved := false
	if isMoveAttempt(rest, room) {
		defer func() {
			if !moved {
				follow.StepRefused(follow.Who{MobInstanceId: mob.InstanceId})
			}
		}()
	}

	// #512, owner ruling A (2026-10-13): an ATTEMPTED move stops a craft or
	// salvage, as a player's go does, even when a wall, a lock, a root or
	// the price then stops the step. Asked before any of those checks, and
	// only for a word that is a move: Go is also the fallback for every mob
	// command nothing else claimed, which must not end work.
	if isMoveAttempt(rest, room) {
		actions.InterruptWorkOnMove(&mob.Character)
	}

	// If has a condition that prevents combat, skip the player
	if actions.MobMoveBlock(mob, nil) == actions.MoveBlockedNoMovement {
		return true, nil
	}

	// Special behavior allowed for mobs to travel to specific rooms, even if disconnected.
	if forceRoomId, err := strconv.Atoi(rest); err == nil {

		foundRoomExit := false
		for exitName, exitInfo := range room.Exits {
			if exitInfo.RoomId == forceRoomId {
				rest = exitName
				foundRoomExit = true
			}
		}

		if !foundRoomExit {
			if forceRoomId == room.RoomId {
				return true, nil
			}

			destRoom := rooms.LoadRoom(forceRoomId)
			if destRoom == nil {
				return true, nil
			}

			// actions.RunOffTo holds the lines (sneak rule D1, #456 departure
			// snapshot). Work was already interrupted above, on the attempt.
			if actions.RunOffTo(mob, destRoom) {
				moved = true
			}

			return true, nil

		}
	}

	if rest == `home` {
		mob.Command(`pathto home`)
		return true, nil
	}

	exitResult := actions.FindExit(room, rest)
	exitName := exitResult.ExitName
	goRoomId := exitResult.RoomId

	exitInfo, _ := room.GetExitInfo(exitName)
	if exitInfo.Lock.IsLocked() {

		// Sent here rather than queued as an `emote` command, so the line
		// and ruling 15 below judge each onlooker at the same moment.
		if actions.SendSeen(&actions.MobActor{Mob: mob, Room: room}, messaging.CategoryMobEmote,
			actions.FormatMobEmoteText(mob.Character.Name, fmt.Sprintf(`tries to go the <ansi fg="exit">%s</ansi> exit, but it's locked.`, exitName)), false) {
			// #781 ruling 15: whoever saw the mob try the exit learns it
			// when it is secret, judged as the line was.
			actions.LearnSecretExitWatchingNow(room, exitName, &mob.Character)
		}

		return true, nil
	}

	if exitName != `` {

		// Load current room details
		destRoom := rooms.LoadRoom(goRoomId)
		if destRoom == nil {
			return false, fmt.Errorf(`room %d not found`, goRoomId)
		}

		// Entering through the far side of a locked door would unlock it; for
		// now mobs do not do that.
		if back := destRoom.FindExitTo(room.RoomId); back != `` {
			if backInfo, _ := destRoom.GetExitInfo(back); backInfo.Lock.IsLocked() {
				return true, nil
			}
		}

		// Movement parity 4b, owner ruling 2: a mob pays the player's step
		// price, after the lock gates, silently on refusal (a mob has no one
		// to tell).
		mover := actions.NewMobActorInRoom(mob, room)
		if !actions.ChargeMove(mover, destRoom).OK() {
			return true, nil
		}

		sneaking := actions.MobIsSneaking(mob)

		if exitName == mobPortalExitName {
			ambient.CountMove(room.RoomId, ambient.MoveIdle)
		}
		actions.RelocateMob(mob, room, exitName, destRoom, sneaking, events.CauseWalk)
		moved = true

		// The rare Search roll and hidden detection on entry, both ways
		// (owner ruling 3), shared with players.
		arrived := actions.NewMobActorInRoom(mob, destRoom)
		actions.TrainSearchOnMove(arrived)
		actions.EntryDetection(arrived, destRoom, sneaking)

		// We want the `waypoint` onPath event triggered right after they enter the room.
		if currentStep := mob.Path.Current(); currentStep != nil && currentStep.Waypoint() {

			// Anytime a mob reaches a waypoint, introduce a 1 second delay before they can perform any additional commands.
			// This gives a more natural feel to mob behavior, and gives those following a moment to catch up before the mob does something.
			mob.Command("noop", 1)
		}

		return true, nil
	}

	return false, nil
}
