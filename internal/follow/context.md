# Follow Package Context

## Purpose

`internal/follow` is the one engine that moves a character because someone
else moved. It replaced `modules/follow` and Go's own party loop (spec
`docs/superpowers/specs/completed/2026-12-14-follow-unification-design.md`). It
moves all seven kinds. Six step after their leader's walk; a pack steps only
when its alpha wanders (`StepPack`). On a flee, only `fleeFollowers` steps
anyone: the fleer's companions.

## Files and exported surface

- `who.go`: `Who` (`UserId`, `MobInstanceId`; one value names a player or a
  mob) with `Who.User`, `Who.Mob` and `Who.Character`. Holds the link maps
  and the `pending` map (one queued step per follower). Test helpers
  `SetPendingForTest`, `HasPendingStepForTest`, `HasCatchUpForTest`,
  `ResetForTest`, `StartFollowForTest`, and for the companions' catch-up
  `StartTrackForTest`, `HasTrackForTest` and `TrackStartForTest`.
- `kinds.go`: `Kind` and its seven constants `KindShadow`, `KindParty`,
  `KindCompanion`, `KindCharmed`, `KindFollow`, `KindNPCParty`, `KindPack`
  (spec order); `Follower` (`Who`, `Kind`); `FollowersOf(leader, room)`, each
  follower listed once under its first kind; `LeaderOf(w)`, who `w` follows and
  why, in `kindOf` order (a live shadow target first, then the party leader);
  `Following(w)` (`who.go`) is whom `w` follows by `follow` alone, which
  `LeaderOf` cannot say for a party member (the deck's Unfollow reads it);
  `occupants(room)`, the players and mobs in a room as `Who` values.
- `shadow.go`: the shadow helpers (see Shadow below).
- `step.go`: `OnRoomChange`, the step rule (`stepAfter`, then `shadowArrival`); `StepRefused(w)`, which clears a
  follower's pending step when a `Go` ends without moving. Private
  `stepFollower` and `dispatchStep`.
- `pack.go`: `StepPack(alpha, room, exitName, toRoomId, canStep)`, called by
  `mobcommands.Wander` right after it queues the alpha's own go; returns how
  many packmates were sent. `mobs.PackmateMayStep` decides who may go.
- `follow.go`: `FollowUser` and `FollowMob`, the bodies of the `follow`
  command (`usercommands.Follow` and `mobcommands.Follow` are shells over
  them); `PartyLostLine`, the line a party member reads when it cannot see its
  leader go. Every follow line lives in this file (the narration guard keys
  them here), and the two shadow lines `ShadowSpottedLine` and
  `ShadowLostSightLine`.
- `catchup.go`: the one-room catch-up (spec 1.5a). `catchUps` holds one
  record per follower (a `step`: leader, exit, from and to rooms; memory only).
  `mayCatchUp` (followers of player leaders: players of kinds follow and
  party, charmed helpers, and shadowers the quarry has not sensed),
  `canWalk` (asks `actions.PlayerMoveBlock` silently), `keepCatchUp` (called
  from `step.go` when a step is refused or cleared by the backstop; keeps a
  record only if the follower cannot walk now, so a door refusal prints once),
  `tryCatchUp`, `sweepCatchUps`, `dropCatchUps`, `dropCatchUpsLedBy`
  (every record a leader leads; `dropCatchUps` calls it) and
  `dropHeldCatchUps` (Followers off: all but a shadower's). `follow.go` holds
  `sendGoAfterLine`, the line printed when a catch-up fires.
- `track.go`: the companions' catch-up (spec 1.5), separate from the
  one-room `catchUps`. `tracks` holds one record per companion (owner and
  start round; memory only). `startTrack` is the one catch-up start: it keeps
  an existing record's start round, skips a companion with a pending step or
  one the bonded module drives, and queues the route with `aimRoute`
  (`mobs.PathtoCommand(true, room)`, walked by `advanceMobPath`).
  `RouteToLeader(m, room)` is `aimRoute` for an NPC party member away from its
  leader (`behaviortree`'s `party_follow_leader`): no record, since the tree
  polls again when the member is idle, and nothing on top of a pending step.
  `sweepTracks` (each `NewRound`, after `sweepCatchUps`) ends a record when the
  owner is offline or dead, the mob is gone, `isCompanionOf` fails, the bonded
  module drives it, `HoldPosition` holds it or it is with its owner; rejoins it once
  `FollowRejoinRounds` have passed and it is not fighting; else re-queues a
  cleared route. `rejoinCompanion` (`actions.RunOffTo`, then "Your X finds its
  way back to you.") and `RejoinCompanions(userId)`, the bonded module's last
  resort. `endTrack` clears the record's route. `carryCompanions` is the one carry
  (see Companions below).
- `setting.go`: the Followers setting on the engine (see Followers below):
  `followersOff`, `FollowersSet`, `PartyJoined` and `PartyLeaderChanged`.
- `listeners.go`: `RegisterListeners`, called from `hooks.RegisterListeners`.
  Registers `RoomChange`, `PlayerDespawn`, `MobDeath`, `MobIdle`, `NewRound`,
  `CombatStateChanged` (`onCombatStateChanged`) and `ConditionsTriggered`
  (`onConditionsTriggered`). Nothing registers in `init`.

## Rules

- Followers step only after a walk (`events.CauseWalk`). A teleport or any
  other move steps no one and ends no link. A flee (`events.CauseFlee`) steps
  only the fleer's companions still in the old room (`fleeFollowers`, by
  `isCompanionOf`, held or not, fighting or not), as kind companion, with no
  catch-up.
- `steppedKinds` holds the kinds `stepFollower` moves on a walk: shadow,
  follow, party, companion, charmed and npc-party. `KindPack` is left out on
  purpose: packmates step only from `StepPack`, or a pack would chase its
  alpha through hunts and flights.
- An NPC party member or a packmate in a fight stays (`staysToFight`), with no
  catch-up: those are for followers of a player. A member stepped along drops
  any found-only route it holds (its way back to the leader, or a goal
  planner's errand, which is planned again); a plain `pathto` is kept.
- A mob's step is sent as `go <exit>` (`mobs.GoCommand`), since a mob command
  with the exit's name would win over the exit. A player's is the bare exit.
- Kind charmed is stepped on a walk by `stepFollower` (`steppedKinds`). A
  charmed helper that is fighting is not dispatched; it gets a catch-up
  record instead and goes after its player once it is no longer fighting.
- Only a choice (`follow stop`, `follow lose`) or leaving the game (player
  despawn, mob death) ends a link. A follower who cannot go (a player who
  cannot see the leader leave, an NPC at a secret exit it has not found) stays
  where it is and keeps the link. The exception is a shadow: lost sight ends a
  player's shadow, a mob refused a secret exit drops it, and Followers off
  shakes off one the quarry has sensed.
- One pending step per follower. `dispatchStep` is the single function that
  issues a step, and stamps it with the round it is issued in (a catch-up
  reuses the leader's walk, so the backstop must not count from that walk);
  the follower's own `RoomChange`, `StepRefused` or the second `NewRound`
  after it clears it. A catch-up waits while its follower has a step pending.
- Catch-up: a follower who could not walk when their step ended (fighting,
  too tired, a quest lock, a NoMovement condition) goes after the leader as
  soon as they can walk, if the leader is still in the room the step led to.
  Tried when the fight ends (`CombatStateChanged`), when conditions change
  (`ConditionsTriggered`) and on each `NewRound` (the backstop for states that
  raise no event). Followers of a player leader only: kinds follow and party
  (players) and charmed (mobs, `mayCatchUp`; no line is sent for a helper, and
  `canWalk` asks `actions.MobMoveBlock` plus `staysToFight`, the
  fight rule `stepFollower` asks too). A helper's catch-up asks
  `actions.NPCMayFollowThrough` at dispatch, so it learns a secret exit it
  takes then (ruling 13); a refusal drops the record and keeps the link. A
  shadower, player or mob, gets one too while its quarry has never sensed it
  (`sensedBy`), and a player shadower goes with no line. Walks
  only, never a flee. A record is dropped when either side moves, the link ends (checked
  with `kindOf`) or either leaves the game; dropping never ends the link.
- The step uses `Room.DepartureSight`, so the leader's own light counts.
- Party events (invite, loot rule) never touch a `follow` link.

## Shadow

- `shadow.go` holds the helpers: `shadowTarget` (the engine's one
  `actions.ShadowTargetOf` read), `shadowsLive`, `clearStaleShadows`,
  `loseShadowToSight`, `dropShadowAtExit`, `shadowArrival`, `sensedBy` and
  `actorIn`.
  Shadow state stays in `internal/actions`; this file only calls it.
- Kind shadow is stepped on a walk by `stepFollower` (`steppedKinds`). Walks
  only: a flee or any other move steps no shadower.
- A player shadower who cannot see its quarry leave loses the shadow:
  `loseShadowToSight` ends it with `ShadowLostSightLine` and the cooldown. A
  shadower is never broken off by a menu.
- A mob shadower refused a secret exit (`actions.NPCMayFollowThrough`) drops
  the shadow quietly (`dropShadowAtExit`: no line, no cooldown).
- Stale shadows (condition 87 gone) naming a quarry that walks or flees out by
  an exit (other moves return earlier) are cleared by `clearStaleShadows`.
- The arrival check runs on every move, after the step (`OnRoomChange` calls
  `shadowArrival`): a shadower no longer hidden when it reaches its quarry's
  room ends the shadow with `ShadowSpottedLine`; a hidden one makes the quarry
  roll `actions.ShadowSenseRoll`, and one sensed under Followers off is shaken
  off there (`actions.ShakeOffSensed`).
- `onMobDeath` forgets a dead mob as a sensed shadower
  (`actions.ForgetSensedShadower`).
- Tests: `internal/hooks/follow_shadow_test.go`,
  `follow_shadow_secret_test.go`, `follow_engine_shadow_test.go` and
  `internal/usercommands/follow_shadower_test.go`.

## Companions

- Kind companion is stepped on a walk (`steppedKinds`) like charmed and party,
  and on a flee by `fleeFollowers`. Its walk lines are the mob's own ordinary
  leave and arrive lines; nothing prints "rejoins you" for a walked step.
- `companionai.HoldPosition` is asked once per companion per owner move: in
  `OnRoomChange`'s walk loop, `trackAwayCompanions`, `carryCompanions` or
  `RejoinCompanions`; once per companion swept, in `SweptAway`; and once per
  record per round, in `sweepTracks`, where a hold ends the record. The hold
  has no side effect. A held companion gets no step and no record.
- `track.go` is the catch-up for a companion that is away: `startTrack` makes
  the record (an existing one keeps its start round) and queues the route
  to the owner's room. Starts: `keepCatchUp` (a step that did not land),
  `companionLanded` (the step landed but the owner has already walked on) and
  `trackAwayCompanions` (after a player's walk or flee, a companion in
  neither room) and `companionWalkedOff` (a live, non-bonded-driven companion
  with no step pending and no record walks itself into a room other than its
  owner's, as a stale queued route search or exit does after a carry or
  rejoin ended its record). `sweepTracks` checks, per record in this order: the end
  conditions (owner offline or dead, mob gone, `isCompanionOf` false, bonded
  module drives it, held, with its owner); the rejoin once `FollowRejoinRounds`
  have passed and the companion is not fighting; else it re-queues a cleared
  route. A companion with a step pending gets no record and no rejoin
  (`startTrack` and `rejoinCompanion` skip it): its step would walk it away
  from where the carry or rejoin put it.
- `SweptAway(ownerUserId, m)` is the sweep's start, called by
  `hooks.PushCompanionsToRoom` for each companion a move that landed pushed
  away from its owner. It makes a fresh record from the sweep round (an
  existing one is replaced, the only start that resets the start round),
  drops the companion's pending entry (that step was for the room it was
  swept from) and tolerates the exit that step queued: the record survives
  it and `advanceMobPath` re-paths. A mob that is no live companion of the
  owner, or that is held, gets no record. The hold also ends a record in
  `sweepTracks`. The companion walks back at once, and `FollowRejoinRounds`
  later it rejoins if it is not fighting itself, whatever its owner is doing.
- `carryCompanions` is the one carry. It runs for a player's move that is not
  a walk (recall, respawn, quest move, boarding), and for a walk with no exit
  leading to the new room, never for a flee. Every live companion not already
  there, not held and with no step pending arrives at once, with the old
  transport's "follows" and "rejoins you" lines, through `actions.RelocateMobTo`.
- `RejoinCompanions(userId)` is the bonded module's last resort
  (`companionai.Rejoin`, via `hooks.RejoinBondedCompanions`): every live
  companion not with its owner and not held rejoins now by `rejoinCompanion`.

## Followers

- `set followers off` (spec section 2; `usercommands.cmdSetFollowers`) holds
  the player's party members, `follow` followers and charmed helpers where
  they are when the player walks, and refuses a new `follow`; no link ends.
  The setting is `characters.Character.FollowersOff`, read only through
  `FollowersAreOff`.
- `followersOff(leader)` in `setting.go` is the one gate: true for a player
  leader whose `FollowersAreOff()` is true, never for a mob. Its consumers:
  `stepAfter` (the walk loop skips every kind but companion and shadow),
  `keepCatchUp` and `tryCatchUp` (no one-room record but an unsensed
  shadower's), and the refusals in `FollowUser` (`followersRefusedLine`, after
  the "already following" check) and `FollowMob` (silent, before
  `mob.Path.Clear()`).
- Companions are never held (owner, 2026-12-16): no function in `track.go`
  asks the gate, so the carry, the companions' catch-up and
  `RejoinCompanions` run as they do with Followers on; nor does
  `fleeFollowers`, so a flee takes the companions in the room.
- A shadower the player has sensed is shaken off: at off (`FollowersSet`), on
  arrival (`shadowArrival`), and at the player's next walk (`stepAfter`, before
  it lists the followers) for one who was out of the game at off. One never
  sensed carries on, catch-up included, and nobody is told. `tryCatchUp` asks
  the gate because a shadower revealed while waiting may be a party member,
  whom off holds.
- `FollowersSet(u)` runs after `set followers` flips the setting: at off it
  shakes off the sensed shadowers, then ends the one-room catch-ups the player
  leads but an unsensed shadower's (`dropHeldCatchUps`); party
  members read `FollowersOffPartyLine` or `FollowersOnPartyLine`
  (`CategoryGroup`), and player `follow` followers not in the party read
  `followersOffFollowLine` or `followersOnFollowLine` (`CategoryEmote`, the
  name hidden at their sight).
- `PartyInvited(leader)` runs after a successful `party invite`
  (`cmdPartyInvite`): a leader with Followers off reads
  `FollowersOffNewLeaderLine` (owner, 2026-12-16, hands-on test).
- `PartyJoined(p, uid)` runs at a party join (`cmdPartyAccept`): the joiner
  reads the off line when the leader has Followers off, even one who already
  follows the leader by `follow` (owner, 2026-12-16, hands-on test: both are
  warned as the party forms).
  `PartyLeaderChanged(p, oldLeaderId)` runs at every leader change
  (`cmdPartyLeave`, `cmdPartyKick`, `cmdPartyPromote`, `hooks.HandleLeave`):
  a new leader with Followers off reads `FollowersOffNewLeaderLine`
  (owner, 2026-12-16); when the old and new leader's settings differ, every
  member but the two leaders reads the new leader's line, and the old leader, if still a member,
  is treated as a joiner.
- Tests: `internal/usercommands/follow_setting_test.go` and
  `internal/hooks/companion_followers_off_test.go`.

## Guards and tests

- Fork guard: `internal/guards/follow_fork_guard_test.go` fails if a follow
  path forks out of this package again (deleted names, who sends a step, one
  dispatch function plus `aimRoute`'s `mobs.PathtoCommand` route as the only
  commands, who places a mob, where causes are named, that hooks
  registers the engine, that the mover's refusals live only in
  `actions.PlayerMoveBlock`, that no charmed or companion loop outside this
  package moves a follower (`charmedLoopAllowed` names the one that remains,
  `PushCompanionsToRoom`; a built command passes
  only when it starts with a verb on `charmedLoopVerbs`), that `dispatchStep` is
  called only from `stepFollower` and `tryCatchUp`, that `RelocateMobTo`
  names no cause, and that in this package `actions.RelocateMobTo` is called
  only from `carryCompanions`, `actions.RunOffTo` only from `rejoinCompanion`
  and `tracks[...]` is written only in `startTrack` (and deleted only in
  `endTrack`)). For Followers: `FollowersOff` is touched only by
  `characters/followers.go` and `usercommands/set.go`; `keepCatchUp`,
  `tryCatchUp`, `stepAfter`, `FollowUser` and `FollowMob` ask
  `followersOff`, which asks `FollowersAreOff`, and no function in `track.go`
  asks either; every function outside `internal/parties` that calls
  `.AcceptInvite(` calls `PartyJoined`, and one that calls `.Leave(` or
  assigns `.LeaderUserId` calls `PartyLeaderChanged` (`partyEngineAllowed`
  names the guild's `TransferLeader`).
- Package tests use `follow.ResetForTest()` and
  `events.SwapListenersForTest()`, then `follow.RegisterListeners()`.
- The end-to-end test pump is `pump` in
  `internal/usercommands/follow_engine_test.go`: it drains queued `RoomChange`
  events through the listeners and queued commands through the command layer
  until nothing is left.
- Help text: `_datafiles/world/dogmud/templates/help/follow.template`, checked
  by `internal/templates/help_party_follow_test.go`; the Followers setting is
  also in `help set` and `help party`.
