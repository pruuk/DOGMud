# Follow unification: one engine for everyone who moves with someone

**Goal.** Every way one character moves because another did (`follow`, party walking,
companions, charmed creatures, shadowing, mob packs, NPC parties) runs through one
package with one step rule, one stop rule and one catch-up. The Followers setting is
built on top of it.

**What started it** (owner, 2026-12-14, verbatim): "Also, we should consolidate all this
different follow code. The party should just auto-engaging the follow command using the
same code. For companions, we should have them use the follow command + add the fallback
that keeps the companions from getting left behind (and/or fix it so follow is more
reliable and use the same code for all following, basically track to leader if possible
when you fall behind instead of teleporting like conmpanions do now). Regardless, please
audit the codebase and move the follow stuff all to one unified place and document the
helper as appropriate"

**One rule for `follow` and party** (owner, 2026-12-15, verbatim): "the follow command
should be using the same code as the partyy command and they need to be in the same
helper. THAT WAS THE MAIN REQUIREMENT OF THIS SLICE." And: "A party follower or a follow
command follower getting left behind due to fight/exhaustion etc is acceptable, but
don't turn off the follow mechanism unless the leader chooses it." So a `follow` link
and a party membership are one kind of link, stepped by one function, paused by one
setting, and never ended by the engine. Being left behind (a fight, exhaustion, a
refused step, lost sight, the leader fleeing or being teleported) ends neither: the
follower stays where they are, keeps the link, and walks again from the next walk the
leader makes out of the follower's room. A link ends only by someone's choice: the
follower's `follow stop` or `party leave`, the leader's `follow lose`, kick or disband,
or one side leaving the game. This supersedes the 2026-10-17 lost-sight ending (V5)
and the follow half of answer 6's option text; the spec below is amended to match.

**Status:** approved by the owner 2026-12-14 ("spec is approved"); amended 2026-12-15 for
the one-rule ruling above. Revised after one skeptics BAR round (2026-12-14, report in
`skeptics-reviews/2026-12-14-follow-unification-design-20261214-151402.md`), then after
the owner answered Questions 1 to 10 (2026-12-14, section "Owner answers"), then after
a second BAR round (report `...-20261214-170135.md`), then after owner answers 11 to 13
(2026-12-14), then after a third BAR round (report `...-20261214-174434.md`). No
question is open.

**Touch arc context.** People on the deck (plans 3b-1c-2 and 3b-1c-3) waits for this
work. This spec came out of the plan 3b-1c-1 brainstorm, where the owner asked for the
unification above, so the setting from spec 3b section 2's second amendment
(`2026-12-09-touch-3b-more-items-design.md:260-264`: "off makes everyone following the
player stop and refuses anyone who tries to follow until it is on again ... `set
followers on|off` ... People shows "Followers: on/off"") now lands here, in plan F3.
The deck plans only show it. Under the one-rule ruling (2026-12-15), "stop" means stop
walking with the player: existing follows pause, as party membership does, and new
`follow` attempts are refused.

## Facts verified against source (2026-12-14, master `51a8f069f`)

Read today in the worktree `DOGMud-follow-spec`. "Derived" marks a conclusion from reading
code order, not from a test or a run.

| # | Fact | Source |
|---|---|---|
| V1 | `modules/follow` keeps three in-memory maps (followed, followers, followLimits); nothing saves or loads them | `modules/follow/follow.go:45-50, 87-89` |
| V2 | The module registers `follow` for users and mobs and seven listeners: RoomChange, PlayerDespawn, MobDeath, PlayerDeath, MobIdle (first), PartyUpdated, NewRound | `follow.go:61-70` |
| V3 | `roomChangeHandler` picks the exit with `actions.FollowExitTo`; no exit (a teleport) queues `follow lose` on a player mover; a mob mover's followers are left mapped | `follow.go:363-372` |
| V4 | A mob follower in the old room asks `actions.NPCMayFollowThrough`, else stops; otherwise `mob.Command(exit, .25)` and `WanderCount++`. No sight check | `follow.go:377-395` |
| V5 | A player follower is skipped when `movingWithParty`; in the old room, `DepartureSight == SightNone` ends the follow with `FollowLostLine`; else `BreakOffMenuToFollow`, `LearnSecretExitFollowing`, `user.Command(exit, .25)` | `follow.go:401-427, 231-241, 246-260` |
| V6 | Bug: a follower not in the old room gets a queued `follow stop` and then `stopFollowing` at once, so when the queued command runs the map is empty and the follower reads "You aren't following anyone."; the followed player is told nothing (derived) | `follow.go:397-399, 429-431, 570-602`; `users/userrecord.go:451-458` (Command queues) |
| V7 | Bug: `onPartyChange` ends the `follow` of every user id in any PartyUpdated event | `follow.go:324-333` |
| V8 | PartyUpdated carries members and invitees and is sent for created, invited, joined, declined, behavior (autoattack, loot), left, disbanded, promotion | `usercommands/party.go:120-125, 168, 253, 283, 297, 491, 503, 544, 554, 596, 626, 658, 735` |
| V9 | Module context says follow works inside a party; it also says mobs follow on their idle tick, which the code does not do (it steps them from the RoomChange listener and cancels their idle) | `modules/follow/context.md:79, 128-129`; `follow.go:336-344, 390` |
| V10 | `alreadyFollows` treats a non-leader member of the party the target leads as already following | `follow.go:101-115` |
| V11 | `DefaultFollowPeriod` ships empty (no expiry); a typed period still sets one; nothing outside the module reads it, and the local overrides do not set it | `follow.go:501-507`; `modules/follow/files/data-overlays/config.yaml:14-19`; grep over repo |
| V12 | `unfollow` and `lose` are aliases from the module's keyword overlay, which also files help follow under party | `modules/follow/files/data-overlays/keywords.yaml:1-7` |
| V13 | Party walking lives inside `usercommands.Go` after `MoveToRoom`: members of the leader's party in the old room, `DepartureSight` gate with `PartyFollowLostLine`, `BreakOffMenuToFollow`, "You follow the party leader.", `LearnSecretExitFollowing`, `CommandFlagged(rest, CmdFollowStep)` | `usercommands/go.go:62-64, 317, 422-456` |
| V14 | The party loop is in Go only; flee moves the player with `MoveToRoom` and has no party loop | `go.go:422`; `hooks/NewRound_DoCombat_helpers.go:1039-1047` |
| V15 | Go refuses a player in combat, under a quest lock, with NoMovement, or exhausted; the party line prints before the member's own Go runs, so a fighting member reads it and then the refusal (derived) | `go.go:108-126, 137-140, 273-276, 442, 450` |
| V16 | `CmdFollowStep` only skips the light notice | `usercommands/usercommands.go:353-355`; `events/const.go:27-31` |
| V17 | The charmed loop in Go moves mobs in the old room charmed to the walker with `mob.Command(rest)`; the flee loop does the same with `mob.Command(out.ExitName)` | `go.go:458-476`; `NewRound_DoCombat_helpers.go:1041-1047` |
| V18 | `rooms.MoveToRoom` queues the RoomChange, then calls the registered `companionTransport` on every player move that changes room | `rooms/roommanager.go:528-540`; wired at `main.go:303` |
| V19 | `TransportCompanions` moves every live companion from any room into the owner's new room (RemoveMob, AddMob), skips one `companionai.HoldPosition` holds, prints "X follows Y." to the old room and "Your X rejoins you." to the owner, ends aggro on a foe left behind. No sight, combat or secret-exit rule | `hooks/companion_follow.go:46-119, 124-149` |
| V20 | Every player companion is charmed to its owner | `hooks/companion_summon.go:106`; `charm_spell.go:107`; `chrysifier_homunculus.go:161`; `manifester_companions.go:99`; `companion_bonded.go:122`; `modules/aicompanion/commands.go:236` |
| V21 | A mob can own companions (a summoning mob); nothing moves them with it | `behaviortree/actions_mob.go:122-134`; V18 is player only |
| V22 | Two things charm a mob to a player without making it a companion: a hired alt (`character` hire) and the mob command `befriend`, which nothing in shipped Go code or world data issues. `Charmed` and `CharmedMobs` are not saved | `usercommands/character.go:459-460`; `mobcommands/befriend.go:51`; `mobcommands/mobcommands.go:30`; grep `befriend` over `internal`, `modules`, `_datafiles/world/dogmud`; `characters/character.go:140-142` |
| V23 | Companions are saved on the character, all but the instance id | `characters/companions.go:61-63`; `character.go:346` |
| V24 | `PushCompanionsToRoom` (the boss sweep) moves companions to a holding room; the next owner move undoes it today (derived from V19) | `hooks/companion_follow.go:164-225`; `behaviortree/actions.go:15-21, 84` |
| V25 | The bonded companion module is off by default. Its `holdFollow` holds the bonded companion while the owner sneaks, or holds it for `followOnFoot`, which queues `companion-follow` 0.15 to 0.45 s later; `headBack` routes home and, after `RescueRounds` (default 90), calls `companionai.Rejoin`, which is `TransportCompanions` | `_datafiles/config.yaml:2955`; `modules/aicompanion/autonomy.go:614-638, 691-721`; `travel.go:280-318`; `config.go:185, 217`; `hooks/companion_bonded.go:139-146`; `hooks/hooks.go:21` |
| V26 | A bonded companion held for `followOnFoot` still stands in the old room, charmed, so Go's charmed loop also queues it a step at once (derived) | `go.go:458-474`; `companion_bonded.go:122` |
| V27 | Shadow following is one RoomChange listener: candidates are everyone in the old room whose shadow names the mover; stale shadows clear; a shadower not hidden is skipped (shadow not ended); NPCs ask `NPCMayFollowThrough`; players learn the exit; one `Command(exitName)`, no delay, no sight check, no menu break-off | `hooks/RoomChange_ShadowFollow.go:81-136`; registered `hooks/hooks.go:49` |
| V28 | The arrival pass ends a shadow that is no longer hidden ("You've been spotted. Your shadow ends.") or rolls `ShadowSenseRoll` | `RoomChange_ShadowFollow.go:20, 138-187` |
| V29 | `ShadowSenseRoll` returns whether the target sensed the shadower and tells a player target "You sense someone following close behind you."; the arrival pass discards the result, and `ShadowResult.Detected` is read by no production code | `actions/shadow.go:32, 186-202`; `RoomChange_ShadowFollow.go:186`; grep `.Detected` |
| V30 | `actions.Shadow` refuses a shadower that is not hidden, in combat, or on cooldown, then stores the target | `actions/shadow.go:57-94` |
| V31 | The shadow target keys live only in `actions/shadow.go`; the guard pins one follow site (`RoomChange_ShadowFollow.go`, one `ShadowTargetOf(` and one `.Command(`) and a list of target readers | `internal/guards/shadow_follow_guard_test.go:77, 119-150, 157-176` |
| V32 | NPC party pull: after `RelocateMob`, every idle NPC party member in the old room gets the leader's exit; fighters stay. `RelocateMob` is a mob's walk and a mob's successful flee | `actions/relocate_mob.go:78-81, 143, 148-186`; callers `mobcommands/go.go:180`, `hooks/NewRound_DoCombat_helpers.go:1124` |
| V33 | NPC party polling: `party_follow_leader` sends `pathto <leaderRoom>` (every exit, not found-only) unless the mob runs a patrol | `behaviortree/actions_party.go:268-288, 380-387` |
| V34 | Pack followers move at the alpha's wander, from the pre-move room list, through `mobs.MovePackFollowers` with a cost check and secret-exit learning; MaxWander 0 and an exhausted budget leave the pack | `mobcommands/wander.go:71-83, 135-157`; `mobs/pack_roaming.go:262-306` |
| V35 | The route finder hunters use is `pathto` over `mapper.GetPathKnown`; a planner's pathto becomes found-only (only secret exits the mob found) in `unscriptedRoute`; the path is walked by `advanceMobPath` in `IdleMobs`, before MobIdle fires, and re-paths if the mob was moved | `mobcommands/pathto.go:62-126`; `mapper/mapper.path.go:312`; `planners/hunt_bounty_target.go:20-28`; `behaviortree/actions_goal.go:130-141`; `hooks/NewRound_IdleMobs.go:169-173, 195-216` |
| V36 | Mob `go <roomId>`: a mob with NoMovement does nothing; if any exit of its room leads to that room, it becomes an ordinary walk; only otherwise is the mob relocated, with "X runs off suddenly." and "X enters from nearby." and aggro on it cleared | `mobcommands/go.go:65-80, 82-121` |
| V37 | Mob `go` has no combat refusal | `mobcommands/go.go:53-140` |
| V38 | `FollowExitTo`, `NPCMayFollowThrough`, `LearnSecretExitFollowing`, `BreakOffMenuToFollow` are the shared helpers today. `NPCMayFollowThrough` with a mob leader (`leaderUserId` 0) always lets the NPC through and teaches it the exit | `actions/follow_secret.go:19-26, 92-101, 112-126`; `actions/menu_follow.go:15-49` |
| V39 | `DepartureSight` is optics only (blindness, light, eyes), with the mover's carried light counted; sleep is not part of sight | `rooms/lighting.go:313-323`; `messaging/predicates.go:139-143` |
| V40 | Every command but `sit` and `rest` wakes a sleeper first, so a sleeping follower who passes the sight gate is woken by the step and walks (derived) | `usercommands/usercommands.go:55-67` |
| V41 | Nobody arrives seated: `MoveToRoom` and `AddMob` stand the mover silently | `roommanager.go:519`; `rooms/rooms.go:1455` |
| V42 | A RoomChange runs after the command that queued it returns, so the leader's own lines and Look print before any follower steps | `RoomChange_ShadowFollow.go:38-44`; `go.go:673-676` |
| V43 | Admin teleport of a party leader moves members in the old room with `MoveToRoom` and their charmed mobs with RemoveMob/AddMob | `usercommands/admin.teleport.go:123-160` |
| V44 | Ferry boarding is a paid `MoveToRoom` to the deck; the gangplank exit is on the deck only, toward the dock | `ferry/board.go:82-98`; `ferry/controller.go:63-87` |
| V45 | `set` toggles go through `cmdSetToggle` (toggle only, no on/off word) on `ConfigOptions`; `set screenreader` takes on/off or toggles; the status screen rows use one ON/OFF helper; `arrest` is a Character field | `usercommands/set.go:34-71, 110-173, 196-217, 224-237, 531-551`; `characters/character.go:198` |
| V46 | `Character.Pet` is never assigned in production code; Go still prints pet lines when one exists | `go.go:357-399`; grep `\.Pet\s*=` |
| V47 | No internal package imports a module; `actions` imports none of `usercommands`, `hooks`, `behaviortree`, `mobcommands`; those four and `modules/aicompanion` import `actions` | grep; `go list -f '{{.Imports}}'` |
| V48 | Guards and help tests that name `modules/follow` | `internal/guards/system_recipient_guard_test.go:123`; `lookup_viewer_guard_test.go:90-91`; `internal/templates/u8_help_test.go:310`; `internal/templates/help_party_follow_test.go:11-12`; `modules/all-modules.go:14` |
| V49 | The narration registry keys two follow lines by `follow/follow.go` | `internal/guards/messaging_surface_guard_test.go:1268-1269` |
| V50 | Help today: party says every member in the room follows a leader they see go; follow says the same and how `follow` ends in the dark; companion-stay says companions "come back on their own if you get separated" | `_datafiles/world/dogmud/templates/help/party.template:23-25`; `modules/follow/files/datafiles/templates/help/follow.template:14-29`; `modules/aicompanion/files/datafiles/templates/help/companion-stay.template:16-17` |
| V51 | A round is 4 seconds | `_datafiles/config.yaml:191` |
| V52 | `RoomChange` carries only user, mob, from, to and Unseen: no cause. Production code calls `rooms.MoveToRoom` from 17 sites | `events/eventtypes.go:338-344`; grep `rooms.MoveToRoom(` without tests |
| V53 | At logout a player's companions are saved and despawned and charmed non-companions' charms expire; at login every saved companion is spawned in the player's room, and charmed companions (the charm spell's) are dropped | `hooks/PlayerDespawn_HandleLeave.go:138-147`; `hooks/PlayerSpawn_HandleJoin.go:27, 61-68, 91, 116` |
| V54 | Charmed mobs (so every companion) are vetoed from presence despawn | `mobs/mobs.go:1338-1352` |
| V55 | No production code resets a zone or unloads rooms or mobs; the only unload is a test helper | grep `Unload`, `ZoneReset`, `zone reset` over `internal`; `rooms/test_helpers.go:63` |
| V56 | A route crosses zones: `GetPath` finds a waypoint in another zone's map | `mapper/mapper.path.go:278-281` |
| V57 | A spawned mob's home slot stays taken while its instance lives, wherever it is | `rooms/rooms.go:1407-1420` |
| V58 | A typed word that names a known exit becomes `go <word>`, so a named exit is walked by Go as a cardinal one is; `ExitsTo` lists named, secret and temporary exits (a temporary exit by its title); Thornwall room 468 has a named exit `portal` | `usercommands/usercommands.go:412-416`; `rooms/known_exits.go:244-259`; `_datafiles/world/dogmud/rooms/thornwall_city/468.yaml:32-34` |
| V59 | A player's flee names its exit ("You flee to the X exit!"), learns a secret exit for watchers, moves the player with `MoveToRoom`, then steps every charmed mob in the old room (companions too) through `out.ExitName`; `MoveToRoom` then raises the transport, so companions elsewhere are carried too | `hooks/NewRound_DoCombat_helpers.go:1031-1047`; `rooms/roommanager.go:538-540` |
| V60 | Fold-recall moves only the caster, by `MoveToRoom`; bringing companions and party along is filed as #1047 (open, needs design) | `hooks/spell_foldrecall.go:128`; `gh issue view 1047 --repo pruuk/DOGMud` |
| V61 | Ferry boarding is a paid `board` that moves the payer with `MoveToRoom`; leaving the deck is the temporary `gangplank` exit, walked by Go | `ferry/board.go:65-82`; `ferry/controller.go:60-80` |
| V62 | Queue order. An event pass runs every millisecond and pops until the queue is empty, events queued during the pass included. A command the player's client sent waits for the next turn (50 ms) if one already ran this turn; an engine-queued player command waits only if that player already ran one in this pass; a mob's command with a delay blocks the mob's later commands until it runs. So a follower's step and its RoomChange normally finish before the leader's next typed move (derived). Exception: Go with an exit message re-runs itself one second later, so a follower crossing such an exit arrives a second late (derived) | `world.go:822, 920-922, 1364-1376`; `internal/events/events.go:367-411`; `world.go:106-123, 139-143, 162-164, 202, 210-216`; `_datafiles/config.yaml:187`; `usercommands/go.go:252-262` |
| V63 | The mob command path has no sleep check: `TryCommand` gates only on health, and mob `go` neither refuses nor wakes a sleeping mob; mob `stand` cancels Sleeping | `mobcommands/mobcommands.go:118-200`; `characters/conditions.go:16-18`; `mobcommands/stand.go:25-28` |
| V64 | `IdleMobs` walks a path for charmed mobs too (no charm skip before `advanceMobPath`); it skips mobs in a fight and mobs being swung at; schedule and patrol executors run before the walker, and a schedule segment change clears the path. The bonded module routes by its own `findPath`, not `mob.Path` | `hooks/NewRound_IdleMobs.go:55-173`; `hooks/NewRound_IdleMobs_schedule.go:200-204`; `modules/aicompanion/travel.go:68, 266` |
| V65 | Charm expiry removes the charm, the owner's charmed record and the companion record in one function; mob death removes the companion record | `hooks/NewRound_MobRoundTick.go:462, 539-545`; `hooks/MobDeath_CompanionCleanup.go:53` |
| V66 | Mob instance ids come from a counter that only grows, so an id is never reused within a run | `mobs/mobs.go:36, 482-483` |
| V67 | A party gains a member or a new leader at: `cmdPartyAccept`; `cmdPartyLeave`'s own promotion; `Party.Leave` (from `party leave`, kick and logout); `cmdPartyPromote` | `usercommands/party.go:258, 512-526, 547, 556, 628, 641-660`; `parties/parties.go:267-279`; `hooks/PlayerDespawn_HandleLeave.go:135` |
| V68 | `EndShadow` sets the shadow cooldown (`ShadowCooldown: 5` rounds); a `shadow` tried during it reads `refusal.Cooldown`. Being spotted and `shadow stop` end through it today | `actions/shadow.go:80-86, 243-258`; `_datafiles/config.yaml:1023`; `usercommands/skill.skullduggery.shadow.go:41, 86-87`; `hooks/RoomChange_ShadowFollow.go:183` |
| V69 | The cast rules on a moved mob are `actions.InterruptWorkOnMove` plus IdleMobs' stranded-fold sweep; the only companion-arrival helper in `hooks` is `clearAggroIfTargetAbsent`, used by `TransportCompanions` and `PushCompanionsToRoom`; `RelocateMob` already calls `InterruptWorkOnMove` and `ClearRoomAggroOnDeparture` | `hooks/companion_follow.go:71-77, 117, 121-149, 223`; `hooks/NewRound_IdleMobs.go:94-104`; `actions/relocate_mob.go:111-114` |
| V70 | Fourteen non-test files call both `RemoveMob` and `AddMob` (summon placement, caravans, ferries, foragers, fold-recall among them) | grep `.RemoveMob(` then `.AddMob(` over `internal`, `modules` |
| V71 | `rooms.MoveToRoom(userId, toRoomId, isSpawn ...bool)` raises the RoomChange itself; `AddMob` raises a mob's | `rooms/roommanager.go:402, 528-533`; `rooms/rooms.go:1432-1446` |
| V72 | The module's `onMobDeath` keys the dead mob by `MobId`, the template id, so it never drops a dead mob's followers; F1a keys by `InstanceId` (found 2026-12-15) | `modules/follow/follow.go:454-463`; `events/eventtypes.go:485-490` |

## 1. The design

### 1.1 One package: `internal/follow`

The engine, the `follow` command's body and every follow line live in a new package,
`internal/follow`, with its own `context.md`. `modules/follow` is deleted.

Why there:

- `usercommands.Go`, the hooks, `behaviortree`, `mobcommands` and `modules/aicompanion`
  all have to call it. No internal package imports a module (V47), so the engine cannot
  stay in `modules/follow`.
- It needs `actions` (V38), `parties`, `rooms`, `users`, `mobs`, `messaging`,
  `companionai`. None of those import the five callers above (V47), so no cycle.
- It cannot live in `actions`: it holds follow state and listeners, and `actions` is the
  shared-body package below it. The one `actions` caller, the NPC party pull (V32), moves
  onto the engine's listener (1.7).

The command follows the shadow precedent: the body in the shared package, thin shells in
`usercommands/follow.go` and `mobcommands/follow.go`, registered like `shadow`. The lines
stay in `internal/follow/follow.go`, so the narration keys under `follow/follow.go` (V49)
still match; the plan checks that. Help follow moves to
`_datafiles/world/dogmud/templates/help/follow.template` and the two aliases and the help
filing move to `_datafiles/world/dogmud/keywords.yaml` (V12).

**The module's seven listeners** (V2). All are registered from `hooks.RegisterListeners`;
the package registers nothing in `init`. Each stop path gets a test that goes through
registration, not a direct handler call.

| Listener | Fate |
|---|---|
| RoomChange | `follow.OnRoomChange`, registered beside `RoomChangeShadowFollow` (`hooks/hooks.go:49`) in F1 and F2; in F3 it takes that slot and the shadow hook is deleted (1.7). Until F3 the hook keeps stepping hidden shadowers, so F1's `FollowersOf` leaves out anyone whose `actions.ShadowTargetOf` names the mover while that shadow is live and the shadower is hidden (the hook steps exactly those, V27); a revealed one falls through to its other kinds, as Go's party loop steps it today. F1 adds `internal/follow` to the shadow guard's reader list (V31) |
| PlayerDespawn | kept: drops the leaver's followers (today) and, new, the leaver's own `follow` edge, which today waits for the leader's next move (`follow.go:403, 431`); ends catch-up records of the leaver's companions |
| MobDeath | kept: drops the dead mob's followers and its own `follow` edge; ends its catch-up record; from F3, calls `actions` to forget the dead mob as a sensed shadower (section 2) |
| PlayerDeath | deleted: a player's death ends nothing (1.4, owner 2026-12-15; corrected 2026-12-15 by plan F1a, this row still said "kept") |
| MobIdle (first) | kept: a mob with a `follow` edge does not idle |
| PartyUpdated | deleted (bug 1, 1.4). Its payload cannot say whose leadership changed (V8), so the party lines of section 2 come from direct calls instead (section 2, "Joins and new leaders") |
| NewRound | kept: follow expiry; also drives the catch-up (1.5) |

### 1.2 Data model

```go
type Who struct{ UserId, MobInstanceId int }   // today's followId, exported

type Kind int
const (
    KindShadow    // a hidden character whose live shadow names the leader
    KindParty     // a member of the party the leader leads (player parties)
    KindCompanion // isCompanionOf(leader, mob): a player leader; in Character.Companions AND charmed to that player
    KindCharmed   // a mob charmed to the player leader that is not a companion (V22)
    KindFollow    // `follow <name>`, player or mob follower
    KindNPCParty  // a mob member of the NPC party the mob leader leads
    KindPack      // a mob whose PackAlphaId is the leader
)

type Follower struct { Who Who; Kind Kind }

func FollowersOf(leader Who, room *rooms.Room) []Follower // everyone who would step
func LeaderOf(follower Who) (Who, Kind, bool)             // for the deck and `party`
```

Only `KindFollow` edges are stored as relationships (the three maps move in from the
module, V1). Every other kind is read at step time from the owner of that relationship:
the party from `parties`, companions from `Character.Companions`, charm from
`Character.Charmed`, the shadow from `actions.ShadowTargetOf`, the pack from
`PackAlphaId`. One predicate, `isCompanionOf(owner, mob)`, is the only test for "is a
companion" anywhere in the engine: listing, the flee filter (1.6), the catch-up's end
conditions (1.5) and the carry. It requires a player owner (`UserId != 0`): a summoning
mob's companions are charmed to user 0 and sit in the mob's `Companions`
(`behaviortree/actions_mob.go:122-133`), so without that rule a mob leader would match
its own summons, against 1.7's "mob-owned companions unchanged". `KindCharmed` likewise
needs a player leader. Charm expiry and death already remove both halves together
(V65), so the two halves agree today; the predicate keeps them from drifting.

**Vanished mobs.** A mob despawned by presence or `despawn` is destroyed with no event
(`mobcommands/despawn.go:9-27`; `mobs/mobs.go:889-893`), so no listener can see it go.
`FollowersOf`, `LeaderOf` and the sensed-shadower check drop any stored edge or entry
whose mob instance no longer exists when they read it. Today such a `follow` edge lingers
until `follow stop` or a reboot (pre-existing).

**One listing.** `FollowersOf` lists each follower once, under the first kind it matches
in the order above. Shadow comes first, so a hidden party member who is shadowing the
leader keeps the shadow rules: no menu break-off, and under Followers off it carries on
unless sensed. A revealed one, or one whose shadow is no longer live, is not
`KindShadow` and falls through to its next kind, so a revealed party member still walks
with the party. Companion and charmed come before follow, so a companion that also holds
a `follow` edge on its owner keeps every companion rule. A party member who also typed
`follow <leader>` steps once, as a party member. This replaces `movingWithParty` (V5).

**Which kinds each plan steps.** The engine steps a kind only from the plan that deletes
that kind's old mover, so nothing is moved twice in between: F1 steps follow and party;
F2 adds companion and charmed (the transport and the charmed loops go in F2); F3 adds
shadow (the hook goes); F4 adds npc-party and pack (the pull and the pack loop go).
`FollowersOf` still lists every kind from F1 for the deck and for one-listing; the gate
is on stepping. Each plan has a handoff test: every kind it adds ends exactly one room on
after one leader walk, with one leave and one arrive line.

**One pending step per follower.** A follower can be reached from two movers in one
chain: leader L walks, party members X and P are both queued, and P also follows X, so
X's own RoomChange would queue P again before P's first step runs (today
`movingWithParty` stops this, V5). One rule covers it, and the same record is the
companion's owed step (1.5):

- **Set** when the engine queues a follower's step.
- **While set**, nobody queues that follower again, and it is never treated as left
  behind. A RoomChange from a follower with a pending step is that step; it pulls only
  its own followers that have no pending step, so a plain follower of a party member
  walks behind them as today (plan F1a decision, 2026-12-15; this said "pulls no one",
  which would leave that follower behind).
- **Cleared at the step's final outcome**: the follower's arrival RoomChange, or the end
  of the Go call that ran the step without moving it (any refusal). Player Go and mob Go
  report a refusal with one call, `follow.StepRefused(who)`, from a deferred check on
  every return path that neither moved nor re-queued. Player Go's exit-message pass is
  not an outcome: it re-queues the same flagged command a second later (V62), so the
  record stays set. Mob Go has no such deferral (`mobcommands/go.go:53-199`).
- **Backstop**: a record still set at the second NewRound after it was set (at least
  4 seconds, always longer than the one-second deferral, V51, V62) is cleared, for a
  step whose command never ran (a logout, a despawn).

So a leader's `n;n` does not queue a second step for a follower whose first is still
pending: that follower ends one room behind, as a party member does today when Go's
party loop runs from the leader's new room (V13), and its `follow` is not ended at that
move. NewRound can fall inside the one-second deferral (rounds are queued by the turn
timer, `world.go:928-945`, whatever commands are pending), which is why the backstop
waits two rounds. This also covers the known edge in `modules/follow/context.md:85-87`.

Stepping followers inside the leader's own Go, as Go's party loop does today, was
considered and does not remove the need: X's step is itself a Go that would step P
again, and a deferred step still needs a record, so the pending step stays.

**Other state, in memory only.** A catch-up record per companion (1.5), holding two
things: the round the catch-up began (set once, when the record is created, and never
reset by a re-aim, except by a sweep, answer 13) and whether a route is queued. It is not
a copy of the relationship: every use asks `isCompanionOf` again. And the pending steps
above.

### 1.3 The step rule

When anyone moves, `follow.OnRoomChange`:

1. **The cause.** `RoomChange` gains a `Cause` field (V52): walk, flee or other. Go sets
   walk, the player's flee sets flee, `RelocateMob` sets walk or flee from its caller
   (V32), and every other `MoveToRoom` or `AddMob` is other. **Followers step only on
   cause walk** (owner, answer 1: "walks only, but this should include non-standard
   exits"). A walk is any exit Go takes: a cardinal one, a named one such as Thornwall's
   `portal` (typed as its name, Go walks it, V58), a temporary one such as a ferry's
   gangplank (V61), and a secret one, with today's secret-exit learning kept (step 7). A
   flee is not a walk: it pulls no follower but companions (today's flee steps every
   charmed mob and carries companions, V59). A fleeing owner's companions flee with them
   through the same exit (owner, answer 10: "C is good"), by this same step rule with
   cause flee and companions only (1.6). The cause, not adjacency, decides: an
   arrest into the cell next door is other and pulls no one.

   **How the cause is set.** `CauseOther` is the zero value, so any site that sets
   nothing is other. `rooms.MoveToRoom` (V71) keeps its signature and sends other; a
   new `rooms.MoveToRoomBy(userId, toRoomId, cause)` is called by exactly two sites,
   Go (walk) and the player's flee (flee). A mob's RoomChange comes from `AddMob`
   (V71); `RelocateMob` passes its caller's cause to a new `AddMobBy`, and plain
   `AddMob` sends other. The fork guard (4.3) allows `CauseWalk` and `CauseFlee` only
   in `usercommands/go.go`, the player and mob flee in
   `hooks/NewRound_DoCombat_helpers.go`, `actions/relocate_mob.go` and mob `go`
   (`mobcommands/go.go`), each pattern with a probe, and never inside
   `actions.RelocateMobTo`.
2. **The exit.** `actions.FollowExitTo(fromRoom, mover, toRoomId)` (V38). A move with
   any other cause goes to 1.6, and so does a walk or flee for which it finds no exit:
   it is handled as cause other. `actions.RelocateMobTo` takes no cause and always sends
   other (plain `AddMob`), so mob `go <roomId>` to a room no exit reaches moves nobody;
   to a room an exit reaches it is an ordinary walk today (V36) and stays one.
3. **Who.** `FollowersOf(mover)` standing in the old room, of the kinds this plan steps,
   minus followers with a pending step (1.2). A mover with a pending step pulls only
   followers with none (1.2).
   A companion not in the old room starts a catch-up (1.5).
4. **Followers off** (from F3 only). One predicate, a method on the owner of the field,
   `(*characters.Character).FollowersAreOff()`, is asked by every consumer: this step
   (except for companions, and for a hidden shadower, who is shaken off if sensed and carries on if not), the one-room catch-up
   (1.5a), the `follow` refusal and the shadow start check in `actions.Shadow`.
   **Amended 2026-12-16 (owner, plan F3b review: "B, but the AI companion doesn't count
   as a companion"):** Followers off never holds a companion. No companion code asks
   the predicate (the carry, the companions' catch-up start, advance and rejoin, the
   sweep), and a guard pins that. It lives on
   `Character` because `actions` sits below `internal/follow` and could not call a
   predicate there. The fork guard forbids reading the `FollowersOff` field anywhere but
   that method and the `set` command that writes it. F1 and F2 contain no Followers-off
   code. Section 2 says what each kind does.
5. **Sight.** A player follower steps only when `fromRoom.DepartureSight(follower,
   mover) != SightNone` (V39), the ruling of 2026-10-17. On SightNone the follower
   stays where they are and keeps the link, whether `follow` or party (owner,
   2026-12-15): one line function reads today's `PartyFollowLostLine` to a party member
   and "You can't see where X went, so you stay here." (X hidden at the follower's
   sight) to a `follow` follower. `FollowLostLine`'s ending is deleted. Mob followers are not sight-gated, as today (V4). The
   gate asks whether the follower is a player, never its kind, so a charmed helper on
   the party step function (a mob) is not gated either, as Go's charmed loop does not
   gate it today (V17).
   A player shadower is gated the same way (owner, answer 3: "Loses the shadow"): on
   SightNone the shadow ends through `EndShadow` (the shadow cooldown, then the reason
   line, `actions/shadow.go:243-258`; owner, answer 12: "Keep the cooldown
   (Recommended)", so a `shadow` retried within 5 rounds reads the cooldown refusal,
   V68) and the shadower reads "You lose sight
   of your quarry. Your shadow ends." (approved, answer 9); the quarry reads nothing. A
   mob shadower stays ungated, as mob followers are.
6. **Posture, sleep, combat, busy.** One rule per kind, each as today:
   - Seated: the step stands them silently (V41). A sleeping player follower: the step
     wakes them (V40). A sleeping mob follower walks still asleep, as Go's charmed loop
     and the transport move one today: the mob command path neither refuses nor wakes
     a sleeper (V63), so its step lands and no catch-up starts.
   - A player follower in a fight, under a quest lock, rooted or exhausted: the step is
     queued and Go refuses it with its own line (V15).
   - **The party line has its own flag.** The engine sends a party member's step with
     `CmdFollowStep` and a new party-only flag, `CmdPartyStep`. Go prints "You follow
     the party leader." only for `CmdPartyStep`, once its checks pass, just before "You
     head ...". A member who cannot move reads only the refusal. `CmdFollowStep` keeps
     its one meaning, skip the light notice (V16), so a `follow` follower or a shadower
     never reads the party line.
   - Companions step even in a fight (V37), as today's transport pulls them out of one
     (V19); on arrival, aggro on a foe left behind ends with the same helper,
     `clearAggroIfTargetAbsent` (V19). It moves from `hooks/companion_follow.go` into
     `actions` (F2), since `internal/follow` cannot import `hooks`; `PushCompanionsToRoom`
     calls it there too. The cast rules need no move: they are
     `actions.InterruptWorkOnMove` and IdleMobs' stranded-fold sweep (V69), which a
     walked step, the carry and the rejoin all reach.
   - A charmed helper that is not a companion and is in a fight stays, as a fighting
     party member does (answer 5). Today Go's charmed loop steps it anyway (V17, V37).
   - NPC party members and packmates in a fight stay (V32).
   - `companionai.HoldPosition` holds a bonded companion: no step on a walk and no
     catch-up record (V25, 1.5). The hold does not apply to a flee: answer 11 says a flee
     always takes companions out with you, and today's flee steps every charmed mob in
     the room, held ones too (V59).
   - A player follower with a menu or prompt open: `BreakOffMenuToFollow` (V38), for
     kinds party and follow. Not for a shadower: its three lines would name a hidden
     shadower to its quarry and the room.
7. **Secret exits.** A player follower learns the exit (`LearnSecretExitFollowing`);
   an NPC follower asks `NPCMayFollowThrough` and stays where it is when it refuses (a
   `follow` link is kept, as for any follower left behind; a shadow drops quietly, V27). Behind a mob leader it always passes and
   learns (V38), so packs and NPC parties keep today's result. Every player companion is
   charmed to its owner (V20), so companions learn exactly as today.
8. **The step.** One dispatch function issues every step. Players:
   `user.CommandFlagged(exit, CmdFollowStep)` (plus `CmdPartyStep` for kind party); every
   player kind skips the light notice, which today only the party does. Mobs:
   `go <exit>`, built by `mobs.GoCommand` (amended 2026-12-18: a mob command with the
   exit's name, as Thornwall's `portal`, would win over a bare one); a `follow` mob
   follower and a packmate count `WanderCount++` (V4). No
   delay for anyone (today follow waits 0.25 s, party and shadow none).
9. **Line order.** The leader's own lines and Look first (V42), then followers in kind
   order, each with its own Go's leave and arrive lines. A companion now reads as any
   walker does: "Wolf leaves north." in the old room, "Wolf enters from the south." in
   the new one.

**Packs are the one kind not stepped from RoomChange.** Today packmates move only when
the alpha wanders (V34); stepping them on every alpha RoomChange would make a pack chase
its alpha through hunts and flights. So the RoomChange step skips `KindPack`, and
`wander.go` keeps the trigger and calls the
engine's pack step with the pre-move room list. Which packmates may step (pack
membership, MaxWander 0, the wander budget, the cost quote) stays in `mobs` as one
predicate the engine calls; only the movement loop leaves `mobs.MovePackFollowers`.

### 1.4 Stop rules

| Kind | Ends when | Lines |
|---|---|---|
| follow | a choice only (owner, 2026-12-15): the follower's `follow stop` (or a typed follow period running out, which the follower chose, V11); the leader's `follow lose`; either side leaving the game (a player's despawn, a mob's death). Nothing in the engine ends it: not being left behind, a refused step, lost sight, a flee, a teleport, a player's death, a party event or Followers off (which pauses it, section 2) | today's `follow stop`, `follow lose` and expiry lines (`follow.go:283-310, 554-596`); no engine line |
| party | a choice only: `party leave`, kick, disband, or leaving the game (V67); nothing in the engine ends it | none from the engine |

`follow` and party are one link type with one step function (1.3) and the same stop
rule; they differ only in the commands that make and end the link. Today's left-behind
ending (`follow.go:429-431`, V6), lost-sight ending (V5), teleport `follow lose` (V3) and
player-death ending (`onPlayerDeath`) are deleted, so V6's wrong line (bug 2) has no code
left to print it.
| companion, charmed | dismissal, charm expiry, death; never by the engine | none |
| shadow | as today (V28, `shadow stop`, quarry logoff or mob death, condition expiry), plus lost sight for a player shadower (answer 3, F3) and Followers off for a sensed shadower (F3) | today's, plus "You lose sight of your quarry. Your shadow ends." and the one in section 2 |
| npc-party, pack | as today (V32, V34) | none |

**No party event ends a follow** (bug 1, V7): `onPartyChange` is deleted. A party invite,
`party loot ffa` or a promotion leaves every `follow` alone. Following your own leader is
harmless because `FollowersOf` lists you once.

### 1.5a One-room catch-up (owner, 2026-12-15)

The owner, verbatim: "The one room catch-up is good for any player to player
leader/follower movement (assuming the follower can see); it could also be applied to
shadow assuming the shadower hasn't been discovered by the shadowee. Multi-room tracking
and then fallback to teleport only happens for companions?" (yes); charmed helpers that
are not companions: "yes, same code as party"; the trigger: queue the move and check it
on events, with the round as backstop ("yeah, that sounds fine"). On a flee, asked
2026-12-15 while planning F1b, the owner chose "Walks only, no flee catch-up
(Recommended)": a catch-up starts only when the leader WALKS out; a leader's flee starts
none, so a flee still drags nobody, at once or later.

- **Who.** A player following a player leader, as a party member or by `follow`; a
  charmed helper that is not a companion (same code as party, answer 5); a shadower its
  quarry has not sensed (F3). Not a mob `follow` follower, not a sensed shadower, not
  NPC parties or packs. Companions keep their own catch-up (1.5).
- **The record.** When the leader walks out of a room the follower is in, the follower
  saw them go (1.3 step 5), and the follower's step did not land (refused, or cleared by
  the backstop, 1.2), the engine stores one record: follower, the leader's exit, the
  leader's new room. One record per follower; a newer one replaces it. Memory only.
- **The trigger: queued, checked on events, swept each round.** The engine tries the
  record at once on the follower's `CombatStateChanged` and `ConditionsTriggered` (the
  usual case: the fight ends after the leader fled one room), and sweeps the list of
  records on `NewRound` (4 seconds, `Timing.RoundSeconds`) as the backstop for states
  that raise no event (standing, waking, stamina, a quest lock, crafting). The sweep
  reads only the records, never every player. No per-turn work. `CombatStateChanged`
  carries only a player's `UserId` (`events/eventtypes.go:103-106`, raised from
  `characters/busy_observers.go:54`); `ConditionsTriggered` carries `UserId` or
  `MobInstanceId` (`eventtypes.go:66-70`). So a charmed helper's fight ending is caught
  by the round sweep, at most one round later.
- **The try.** It fires only when the leader is still in that room and the follower can
  walk. "Can walk" is one silent predicate holding Go's mover-state refusals (fighting,
  quest-sequence lock, the no-move condition, dead, exhausted: `go.go:108-161, 274`),
  extracted from Go, which calls it to print its refusals as today; the try asks it and
  prints nothing, so no refusal repeats every round. When it can walk, the one dispatch
  function steps the follower through the stored exit: a player reads
  "You go after X." (X hidden at the follower's sight) before Go's own lines; a shadower
  steps silently, as shadow steps do; a charmed helper walks with a mob's leave and
  arrive lines. If Go still refuses (an exit-side reason), the follower reads that
  refusal once and the record is dropped.
- **Dropped** when the leader leaves that room, the follower changes room any way, the
  link ends, the leader turns Followers off (paused followers do not catch up;
  except an unsensed shadower's record, since they carry on, section 2), or the
  shadower is sensed. A dropped record never ends the link.
- **Plans.** Party and `follow` in F1; charmed helpers in F2; shadow in F3.

### 1.5 Catch-up: track, then rejoin

For companions only (owner, brainstorm Q4: "a companion that can't walk after you walks a route to
you, as a bounty hunter does; if no route reaches you within a while, it rejoins you with
a line saying it found you").

- **Charmed helpers that are not companions get no tracking**, only the one-room
  catch-up of 1.5a (owner, answer 5: "They should
  act like party members do, use the same code"). They are stepped by the party step
  itself: one function steps a party member and a charmed helper, from the old room
  only, with the same exit, the same Followers-off check and the same "stays where it
  is" result when it cannot go. Only the command differs (a mob's `go`, not the player's
  flagged step), and that is the dispatch function's job (1.3 step 8). Past the one room
  of 1.5a they never track and never reappear beside you, on a walk or on a teleport. The fork guard pins that
  kinds party and charmed share the step function (4.3).
- **Players get no tracking** (owner, answer 6: "No (Recommended)"), only the one-room
  catch-up of 1.5a (owner, 2026-12-15). A party member left behind stays in the party; a
  `follow` follower left behind keeps following (owner, 2026-12-15). Past one room, both
  walk again from the leader's next walk out of their room.

- **When it starts.** A record is created, with its start round, in three cases: at the
  owner's walk or flee, for each companion not in the old room and not already with the
  owner; at a boss sweep, below; and when a companion's step ends without landing, below. A
  companion `HoldPosition` holds gets no record, and neither does a bonded companion its
  module drives (`companionai.IsBondedCompanion` and `DrivesBonded`,
  `companionai/companionai.go:70, 96`): the engine still walks it with its owner, but
  its return is the module's alone (below).
- **A step that does not land.** A companion's step is a pending step (1.2). When it
  ends without landing (Go refused it, or the backstop cleared it), a record starts at
  that round with its route queued, so a refused step and a stationary owner still reach
  the rejoin. The record is not started while the step is pending, so a step still in a
  delay never gets a route on top of it.
- **Order inside each NewRound**, per record: first the end conditions; then the rejoin
  check; then, if the companion is away with no route queued (a schedule change can
  clear one, V64), the route is queued again.
- **The record ends**, with any route it queued cleared (`mob.Path.Clear()`, as the mob
  `follow` does at `follow.go:755`), when: the owner is offline or dead; the mob is gone;
  `isCompanionOf` fails; `HoldPosition` holds it; the companion is with its owner; or
  (F3) the owner's Followers is off. Each end condition has a test.
- **A swept companion tracks back at once** (owner, answer 13: "C is fine. They track
  back to you"). The Hull Sweeper's sweep (`PushCompanionsToRoom`, V24; the airlock,
  room 6442, `behaviors/crash_site_interior/9587-hull_sweeper.yaml:27`) calls the
  engine's one catch-up start for each companion it moves: a record is created, or an
  existing one has its start round reset to the sweep round and its route re-aimed, so
  it is a fresh catch-up from the airlock. It does not wait for the owner's next move.
  The companion walks back toward its owner by the route, and if it has not arrived
  after `FollowRejoinRounds` it is rejoined, as any companion left behind. The rejoin
  waits only while the companion itself is in a fight; it does not ask whether the owner
  is fighting. So if the owner is still fighting the boss when the wait ends, the
  companion rejoins them in the boss room, back in that fight, about 32 seconds after
  the sweep (section 3). Walking back earlier, it also re-enters the fight. Today it
  came back only at the owner's next move (V24).
- **Track.** The engine queues `mobs.PathtoCommand(true, ownerRoom)` on it: the hunters'
  own route finder, found-only as a planner's errand is (V35). `advanceMobPath` walks it
  for charmed mobs too and re-paths if the companion is moved (V64). It does not walk
  while the companion is in a fight or being swung at (V64), so a tracking companion
  attacked on the way fights first. Each owner move during a catch-up re-aims the route
  and never resets the start round, so an owner who keeps walking still sees the rejoin
  at the end of the wait. Arriving in the owner's room ends the catch-up with no extra
  line; the room already reads it walk in.
- **Rejoin.** If the companion is not with its owner `FollowRejoinRounds` rounds after the
  catch-up began, it is relocated to the owner's room with "X runs off suddenly." and "X
  enters from nearby.", and the owner reads "Your wolf finds its way back to you."
  (approved, answer 9). The rejoin waits while the companion is
  in a fight. Mob `go <roomId>` cannot do this itself: it does nothing to a rooted mob and
  turns into a walk when an exit leads to the room (V36). So its relocation branch
  (`mobcommands/go.go:82-121`) is extracted, not copied, into one shared `actions`
  function, `actions.RelocateMobTo(mob, toRoom, lines)`, that `go <roomId>`, the rejoin,
  the 1.6 carry and `PushCompanionsToRoom` all call, each with its own lines. It does
  the interrupt, the move and both aggro clears (V69), so every no-walk move of a mob
  has one set of side effects.
- **The wait** (owner, answer 4: "30 seconds"). A round is 4 seconds (V51), so 30 seconds
  is 7.5 rounds; the wait is 8 rounds (32 seconds), rounded up so a companion always gets
  the full 30 seconds to walk. It is a new balance knob, `FollowRejoinRounds ConfigInt`
  in `internal/configs/config.balance.go` beside the other `...Rounds` knobs, shipped as
  `FollowRejoinRounds: 8` in `_datafiles/config.yaml` with a comment naming the 30-second
  ruling; the Go default is the same 8, and the live value comes from `config.yaml`
  (`dogmud-balance-config`). Counted in rounds, the wait stretches if `RoundSeconds`
  changes, as every other round knob does.
- **Hunters stay as they are** (owner, brainstorm Q3, "Moving-with only"): scouts on a trail, bounty
  hunters, revenge mobs and call-for-help responders keep their own code; the catch-up
  only reuses their route finder.
- **The bonded companion** (module off by default, V25): `followOnFoot` and the
  `companion-follow` command go, since the engine now walks every companion.
  `holdFollow` stays as the hold for sneaking, and the module answers it while it drives
  an errand, so the engine creates no record and never re-aims the module's route. The
  module's own `headBack` and `RescueRounds` govern the bonded companion's return, and
  its last resort calls the engine's rejoin instead of `TransportCompanions`.
  `FollowRejoinRounds` does not apply to it: the engine makes no catch-up record for a
  bonded companion the module drives, held or not (1.5 "When it starts"), so the module
  is the only owner of its route. Its walked step with the owner is still the engine's.

### 1.6 Moves with no exit (teleports), and moves that do not count

Recall, fold-recall, death and respawn, arrest, quest and script moves, ferry boarding
(V44, V61) and admin teleport are cause other; this section is what happens to each kind
then. Fold-recall bringing companions and party along for a skilled caster is #1047
(V60), out of scope here. A flee is handled in its own paragraph below.

- Party members and `follow` followers stay where they are and keep the link, for a
  player or a mob leader (owner, 2026-12-15; today a player leader's teleport ends a
  `follow`, V3, and that ending is deleted); so do charmed helpers that are not
  companions (answer 5).
- Shadowers stay; the shadow is not ended, as today (V27).
- Companions come with you at once (owner, answer 2: "Come at once (Recommended)"). The
  engine's no-exit handling has one carry branch, the only one in the code: it moves
  every live companion `HoldPosition` does not hold, from any room, as today (V19), ends
  aggro on a foe left behind, prints today's "X follows Y." and "Your X rejoins you.",
  and (F3) does nothing while Followers is off. It moves each companion through
  `actions.RelocateMobTo` (1.5). The fork guard names that one function as the allowed
  carry site (section 4). A companion left behind any other way
  (fighting, tired, swept, lost) tracks you by 1.5; a swept one starts at the sweep.

**A flee** is neither a walk nor a carry. By answer 1 it pulls no follower but
companions. Party members, `follow` followers, charmed helpers, NPC party members and
shadowers stay, as on a teleport, and every link is kept (owner, 2026-12-15): when the
leader walks back into the room and walks on, they walk with them.

Companions flee with you (owner, answer 10: "C is good"), as today (V59). There is no
flee loop left in the flee code: the flee sets cause flee on its `RoomChange`, and
`follow.OnRoomChange` runs the step rule of 1.3 for the followers that pass
`isCompanionOf` (1.2), not for the listed kind, so a companion listed under an earlier
kind still flees with its owner. Each companion in the old room is stepped by the one dispatch function through
`out.ExitName`'s exit, with a mob's ordinary leave and arrive lines, even in a fight
(1.3 step 6), and aggro on a foe left behind ends as on any step. A companion not in the
old room, or one the step did not land, starts a catch-up (1.5), as after a walk; it is
not carried. The 1.6 carry branch never runs for a flee. Party members, `follow`
followers and charmed helpers stay. "A flee pulls no one else" ships in F1 for party and
`follow` (party never followed a flee, V14); the companion flee step and the end of
today's flee charmed loop ship in F2.

**A flee with Followers off** (owner, answer 11: "Companions flee anyway
(Recommended)"): a flee always takes your companions out with you, even with Followers
off. Superseded and widened 2026-12-16 (owner, plan F3b review: "B"): Followers off
never holds a companion, on a walk, a flee, a carry or a catch-up.

**Admin teleport of a party** (V43) stays a staff move: members in the room are carried
with `MoveToRoom` whatever their leader's Followers setting. Its own charmed-mob loop is
deleted: each carried member's companions come at once by the carry branch, as on any
teleport, and charmed helpers that are not companions stay, as party members do on any
move that is not a walk.

### 1.7 How each path maps onto the engine

| Path today | After |
|---|---|
| `modules/follow` (V1 to V5) | `internal/follow`, kind follow; module deleted (F1) |
| Party loop in Go (V13) | kind party, from the RoomChange listener; `PartyFollowLostLine` moves into the engine (F1) |
| `TransportCompanions` via `MoveToRoom` (V18, V19) | kind companion, walking; `SetCompanionTransport` and the callback deleted; catch-up 1.5; the one carry branch of 1.6 for moves without walking (F2) |
| Charmed loops in Go, flee and admin teleport (V17, V43, V59) | kind charmed, stepped by the party step function from the old room on a walk only; no catch-up, no carry (answer 5) (F2) |
| Bonded `followOnFoot` and `headBack` rejoin (V25) | engine walking and rejoin (F2) |
| Shadow follow pass and arrival pass (V27, V28) | kind shadow; both passes move into `internal/follow/shadow.go`, so the step, the spotted and sense checks and the Followers-off rule for a shadower sensed mid-shadow live in one file; `hooks/RoomChange_ShadowFollow.go` is deleted (F3) |
| NPC party pull and polling (V32, V33) | kind npc-party, stepped from RoomChange on a walk only (answer 1 is "for everyone"; today `RelocateMob` also pulls on a mob's flee, V32); `pullMobPartyThrough` deleted; `party_follow_leader` asks the engine's catch-up route (found-only) (F4) |
| Pack followers (V34) | kind pack, triggered from the alpha's wander as today; movement loop into the engine, eligibility predicate stays in `mobs` (F4) |
| Legacy pet (V46) | not a follower. The pet is data on the character, nothing assigns it, and Go's pet lines stay as they are. Removing the pet system is #387's business |
| Mob-owned companions (V21) | unchanged: they do not follow their mob today, and nothing here adds that |

### 1.8 Persistence

What survives a reboot is unchanged: `follow` edges and parties are memory only (V1,
`parties/parties.go:87-96`); companions are saved (V23) and spawn beside their owner at
login (V53); charm is not saved (V22); a shadow's target is in saved misc data
(`character.go:334`). New state: the Followers setting is saved on the character
(section 2); catch-up records and pending steps are memory only. A sensed shadower is
remembered for good (owner, answer 8: "Sense line, saved (Recommended)"): a player
shadower's user id is saved on the target in a new `MiscData` key owned by
`actions/shadow.go` (`MiscData` is saved, `characters/character.go:334`; the shadow
target keys already live there, `actions/shadow.go:27-28`); a mob shadower is held in
memory in the same file and forgotten at restart, since a mob's instance id does not
survive one. A companion left away at logout is despawned then and spawns beside its
owner at login (V53), with Followers off too (owner, answer 7: "Appear as usual
(Recommended)"); since 2026-12-16 Followers off never holds a companion, so it walks
with you as usual.

### 1.9 Zone changes and zone resets

- **Crossing a zone.** Exits cross zones and neither the step rule nor today's follow or
  party code has a zone test (`follow.go:346-440`; `go.go:422-456`), so followers walk
  across a zone boundary as today. `MoveToRoom` applies the new zone's mutators to each
  player as they arrive (`roommanager.go:492-508`); `AddMob` sets a mob's zone
  (`rooms.go:1448-1449`).
- **Catch-up across zones.** A route reaches another zone (V56), so a companion can track
  its owner across zones; where no route exists the rejoin covers it.
- **Zone resets.** None exist: no production code resets a zone or unloads rooms or mobs
  (V55). Companions are charmed and so never despawn through presence (V54). A mob moved
  away keeps its home spawn slot taken (V57); charmed helpers that are not companions
  never track (answer 5), so none is moved away from home by a catch-up.
- **Instanced rooms.** A party member refused entry to an instance not opened for them
  gets `MoveToRoom`'s own refusal (`go.go:317-325`) and stays; a companion that cannot
  route there rejoins, as `TransportCompanions` places it today.

## 2. The Followers setting

`set followers on|off`, beside the other `set` settings (V45). A bare `set followers`
toggles, as `set screenreader` does; the on/off word parsing moves into one helper both
use. It is stored on the character as `FollowersOff bool` (`yaml:"followers_off,omitempty"`),
so the zero value is on and old saves need no migration. Every check goes through the one
predicate of 1.3 step 4.

**Off stops everyone but your companions walking with you and refuses new `follow`s
until it is on; no link ends:**

| Who | At off | While off | At on |
|---|---|---|---|
| `follow` followers, players and mobs (owner, 2026-12-15: the same code as party) | the follow is kept and paused, as party membership is; each player reads "X has turned followers off. You stay put when they leave." (X hidden at the follower's sight) | they keep following and do not walk with you; a new `follow <you>` is refused: "X isn't taking followers right now." (name hidden at the follower's sight); a mob's `follow` is refused silently. A party join needs the leader's own invite, so only the one-sided `follow` is refused | each reads "X has turned followers on. You walk with them again."; walking resumes because the follow never ended |
| Party members (owner, brainstorm Q1: "B. There are scenarios where you want to turn this off and then later turn it back on (i.e leader needs to scout a dangerous place or kite a dangerous mob from where it is to a room the group wants the fight in)") | each member reads "Your party leader has turned followers off. You stay put when they leave." | they stay in the party and do not walk with you | each reads "Your party leader has turned followers on. You walk with them again."; walking resumes because membership never ended |
| Your companions (owner, 2026-12-16, plan F3b review: "B, but the AI companion doesn't count as a companion", reversing brainstorm Q5) | nothing changes and nothing is said; a running catch-up carries on | they walk, flee, are carried and catch up with you as if the setting were on | nothing changes |
| Charmed helpers that are not companions (owner, answer 5: "They should act like party members do, use the same code") | nothing to read; the shared party step stops stepping them | they stay where they are, as party members do | they walk with you again from the same room |
| A shadower you sensed (owner, brainstorm Q6: "with Followers off a sensed shadower loses you and can't start shadowing you again; one you never sensed carries on unnoticed") | its shadow ends (EndShadow, with its cooldown) and it reads "Your quarry shakes you off. Your shadow ends."; you read nothing | it cannot start shadowing you ("You can't get close enough to shadow them."); one sensed during the shadow loses you at that moment | nothing comes back |
| A shadower you never sensed | nothing | it carries on, unnoticed | nothing |

You read "Followers toggled OFF." or "Followers toggled ON." first, in the words of the
other toggles (V45). Every line in this section is approved as written (owner, answer 9:
"the lines look good").

**Joins and new leaders.** The party lines also go to a member who joins a party, or
whose party gets a new leader, when that changes whether they walk. No listener can see
that (the PartyUpdated payload has no old leader, V8, and its listener is deleted for
bug 1), so every site that adds a member or changes the leader (V67) calls one engine
function after the change: `follow.PartyJoined(party, joinedUserId)` or
`follow.PartyLeaderChanged(party, oldLeaderId)` (split by plan F3b).
It compares the old and new leader's `FollowersAreOff()` for each member (or, for a
join, the new member against the leader's) and sends the off or on line only to those
whose walking changed. A new leader whose own setting is off reads "Your followers are
OFF: your party stays put when you leave." (owner, 2026-12-16, F3b code review: "B"), since
the setting may date from long ago and the party now waits on it. As a party forms or
grows under a leader with Followers off, both are warned: the leader reads that same line
at each `party invite`, and the joiner reads the off line at `party accept`, even one who
already follows the leader (owner, 2026-12-16, F3b hands-on test). The sites are `cmdPartyAccept`, `cmdPartyLeave`'s own promotion,
the callers of `Party.Leave` (`party leave`, kick, and logout in
`PlayerDespawn_HandleLeave`), and `cmdPartyPromote`; `parties` itself cannot call up into
`internal/follow`. F3 tests every one of those sites, logout through the registered
PlayerDespawn listener, each with the leader's setting on and off, and asserts that
nothing is sent when walking does not change (4.2).

**Turning it on restores nothing automatically** except what never ended: party
membership and companions. A `follow` or a shadow that ended stays ended. Why: the
ruling's own use case (scouting, kiting) wants the group back, and that comes from
membership; a stranger's follow ended for a reason the player chose.

**"Sensed" (owner, brainstorm Q6: "Sensed = perceived").** `ShadowSenseRoll` already returns whether
the target sensed the shadower (V29). `actions/shadow.go`, which alone may touch shadow
state (V31), records each sensed shadower against its target and offers
`ShadowSensedBy(target, shadower)`. The start check sits in `actions.Shadow` before the
target is stored (V30); the mid-shadow check runs in the arrival pass, now in
`internal/follow/shadow.go` (1.7). Only the sense line counts: the moment the target
reads "You sense someone following close behind you." (V29); seeing a shadower revealed
does not (owner, answer 8: "Sense line, saved (Recommended)"). The record is kept for
good, as 1.8 says. Player shadowers are kept as a set of user ids, each once. A mob
shadower's entry is dropped when the mob dies (the MobDeath row of 1.1); mob ids are
never reused within a run (V66), so a dead mob's id could not wrongly refuse a new
mob, but dropping it keeps the memory from growing until restart.

**The `set` screen** gains a row `followers: ON` or `followers: OFF`, by the same helper
as the other rows (V45). `help set`, `help follow`, `help party`, `help shadow` and
companion-stay's line (V50) say what it does. The People deck (plans 3b-1c-2 and 3b-1c-3)
later shows "Followers: on/off" from the same field.

## 3. What a player will notice

1. **Companions walk.** They leave and arrive through the exit a moment after you, with
   the ordinary leave and arrive lines, instead of appearing beside you; "Your X rejoins
   you." no longer prints on every step (F2).
2. **A companion left behind finds you.** It walks a route to you; if it has not reached
   you after the wait, it finds you with a line (F2). Today it reappeared at your next
   move from anywhere.
3. **Followers walk after walks only, through any exit** (answer 1, F1 and F2). Party
   members as today; `follow` followers no longer go after a leader who flees or is
   carried into the room next door, but keep following and walk with the leader again
   once the leader walks out of their room; charmed helpers no longer go after a flee. A named, temporary or secret exit
   counts as a walk.
4. **A shadower that cannot see its quarry leave loses the shadow** (answer 3, F3), with
   "You lose sight of your quarry. Your shadow ends."
5. **Charmed helpers that are not companions behave as party members** (answer 5, F2):
   one that is fighting stays when you walk.
6. **When you flee, your companions in the room flee with you** through the same exit,
   as today, even with followers off (answers 10 and 11, F2 and F3); one elsewhere now
   tracks you instead of appearing beside you.
7. **A companion the Hull Sweeper sweeps to the airlock starts walking back to you at
   once** (answer 13, F2), instead of waiting for your next move. If it has not reached
   you in about 32 seconds it finds you. If you are still fighting the boss then, it
   rejoins you in the boss room and is back in that fight. A recall still brings it at
   once.
8. **No more "You follow the party leader." before a refusal** for a member who cannot
   move (F1).
9. **Bug 1 fixed:** a party invite, loot rule, autoattack change or promotion no longer
   ends your `follow` (V7, F1).
10. **A `follow` never ends behind your back** (owner, 2026-12-15, F1). Left behind by a
   fight, exhaustion, a refused step, darkness, a flee or a teleport, you keep following
   and walk with the leader again from their next walk out of your room, as a party
   member does. Only `follow stop`, the leader's `follow lose`, or someone leaving the
   game ends it. If the leader stopped one room away, you go after them as soon as you
   can walk ("You go after X."), for party and `follow` alike (1.5a). Bug 2 (V6, the wrong "You aren't following anyone." line) goes with the
   ending that printed it.
11. **`follow` steps a quarter second sooner**, as party steps do, and skips the light
   notice as party steps do (F1).
12. **The Followers setting** (F3), section 2.
13. **NPC parties** take only secret exits they found when they track their leader, and
   are no longer pulled along when a leader flees (F4); an idle caravan guard still walks
   back to its leader (`party_follow_leader`). Packs move as before: same trigger, same
   budget, same secret-exit result (V38), except that a packmate in a fight stays in it
   (1.3 step 6; owner, 2026-12-18: "A is good").

## 4. Tests

### 4.1 Tests and guards that pin today's behaviour

These change with the plan that changes the behaviour they pin.

| Test or guard | File | Plan |
|---|---|---|
| `TestOneShadowFollowSite`, `TestShadowTargetReadersArePinned`: the site becomes `internal/follow/shadow.go`, which keeps exactly one `ShadowTargetOf(` (the `FollowersOf` shadow reader) and issues no command of its own (it hands steps to the one dispatch function); the reader list swaps `RoomChange_ShadowFollow.go` for it. In F1 the reader list first gains `internal/follow`, for the interim skip of shadowers (1.1) | `internal/guards/shadow_follow_guard_test.go:119, 157` | F1, F3 |
| `TestSystemReachesOnlyTheActingPlayer` (its `modules/follow` dir) | `internal/guards/system_recipient_guard_test.go:117-128` | F1 |
| lookup viewer keys `FollowModule.followMobCommand`, `followUserCommand` | `internal/guards/lookup_viewer_guard_test.go:90-91` | F1 |
| narration keys under `follow/follow.go` (kept valid by the file name; checked) | `internal/guards/messaging_surface_guard_test.go:1268-1269` | F1 |
| `moduleProvidedHelpTopics["follow"]`; help party/follow link test | `internal/templates/u8_help_test.go:310`; `help_party_follow_test.go` | F1 |
| All module tests, moved to `internal/follow`; `TestFollowHelp_ResolvesThroughThePluginRegistry` rewritten for world help; `TestFollowLight_APartyWalkingTogetherKeepsTheFollow` rewritten for one-listing; `TestFollowLight_UnlitFollowerLosesAnUnlitLeaderInTrueDarkness` and the stray-NPC case of `follow_secret_test.go` (its `follow stop` and `isFollowing` false, lines 67-69) rewritten for the one-rule ruling: the follower stays and keeps the follow | `modules/follow/follow_help_test.go:21`, `follow_light_test.go:88-158`, `follow_secret_test.go`, `follow_sight_test.go` | F1 |
| `TestPartyFollow_*` (three, drive Go's loop) | `internal/usercommands/party_follow_light_test.go:65, 85, 111` | F1 |
| `TestTransportCompanions_*` (ten) and `TestCompanionFollow_DepartureIsJudgedByTheCompanionsOwnLight`; `TestPushCompanionsToRoom_*` stay | `internal/hooks/companion_follow_test.go:157-594` | F2 |
| calls `TransportCompanions` | `internal/hooks/mob_move_interrupts_craft_test.go:214`; message in `charm_expiry_test.go:187-202` | F2 |
| `TestHoldFollowHoldsOnlyTheBondedCompanion` (followOnFoot) | `modules/aicompanion/follow_test.go:14` | F2 |
| `TestRoomChangeShadowFollow_*` (six) and the two secret-exit tests (both passes move) | `internal/hooks/RoomChange_ShadowFollow_test.go:215-419`; `RoomChange_ShadowFollow_secret_test.go:32, 79` | F3 |
| `TestMovePackFollowers_*` (five), rewritten against the eligibility predicate that stays in `mobs` | `internal/mobs/pack_roaming_test.go:322-446` | F4 |
| `TestActPartyFollowLeader_*` (four) | `internal/behaviortree/actions_party_test.go:240-293` | F4 |

**What each rewritten test keeps.** No assertion is dropped in a rewrite:

| Today's test | Assertion it carries | Kept by |
|---|---|---|
| `TestTransportCompanions_NilOwner`, `_SameRoom`, `_AlreadyInDest`, `_StaleCompanionEntry` | no move for a missing owner, no room change, a companion already there, a reaped instance | engine step and catch-up tests with the same four setups |
| `_ACastSurvivesTheMove`, `_AHarmfulFoldAtAFoeLeftBehindFizzles`, `_AHelpFoldAtTheOwnerStepsOn` | the cast rules on a companion's move | the same three on a companion's walked step, on the carry branch and on the rejoin |
| `_MovesCompanionAndClearsAggro` | aggro on a foe left behind ends | walked-step arrival test, carry test and rejoin test |
| `_FollowLineHidesNamesFromAWatcherInTheDim`, `TestCompanionFollow_DepartureIsJudgedByTheCompanionsOwnLight` | sight of the departure line | the walk's own leave line (mob Go) under the same light setups; and the carry branch (answer 2) |
| `_HoldKeepsOnlyTheHeldCompanion`, `TestHoldFollowHoldsOnlyTheBondedCompanion` | only the held companion stays | engine test: a held companion gets no step and no catch-up record, its sibling walks |
| `TestMovePackFollowers_NilAlpha`, `_MaxWanderBreaksOff`, `_MaxWanderZeroNeverFollows`, `_WithBudgetStillFollows`, `_TiredFollowerStaysBehind` | pack eligibility and the cost quote | the same five on the `mobs` predicate, plus one engine test that the wander trigger steps exactly the eligible ones |
| `TestPartyFollow_UnlitMemberFollowsALitLeader`, `_StepAfterALitLeaderAnnouncesNoLostLight`, `_NobodyFollowsAnUnlitLeaderInTrueDarkness` | a member follows a lit leader; the step prints no light notice; nobody follows an unlit leader in true darkness | the same three setups driven through the engine's party step |
| `TestFollowLight_*`, `TestFollowSecret_*`, `TestFollowSight_*` (moved from the module) | every line and sight rule they pin today | moved unchanged, calling the engine; two change on purpose: `TestFollowLight_APartyWalkingTogetherKeepsTheFollow` keeps "the follow survives the party walking together" and gains "the member steps once" (one-listing); `TestFollowSecret_ACompanionLearnsAndAStrangerStops` keeps both assertions and gains one on the kind: its "companion" is charmed to the player but not in `Companions` (`modules/follow/follow_secret_test.go:42-46`), so it lists as `KindCharmed`; F1 keeps it as a follow-edge test, and F2 asserts the kind and where it ends up |
| `TestFollowHelp_*` | help follow resolves, covers party and light, wraps, is indexed | the same three against the world help file |
| `TestRoomChangeShadowFollow_FollowPass`, `_ArrivalSpottedEndsTheShadow`, `_ArrivalReadsHiddenLiveNotEventUnseen`, `_ArrivalHiddenRollsTheSense`, `_ArrivalNeedsTheQuarryAndALiveShadow`, `_IsRegistered` | candidates are shadowers in the old room; an unhidden shadower is skipped and its shadow not ended (V27); spotted ends the shadow with its line; hidden is read live; the sense roll; quarry and shadow must be live; the listener is registered | the same six against `internal/follow/shadow.go`, plus answer 3's sight test |
| `TestRoomChangeShadowFollow_SecretExit`, `_TakesTheQuarrysExit` | a shadower learns or stops at a secret exit; it takes the quarry's exit | the same two through the engine's step |
| `TestActPartyFollowLeader_NoPartyReturnsFailure`, `_LeaderRoomNilReturnsFailure`, `_NoOpsWhenCallerHasActivePatrol`, `_AlreadyWithLeaderReturnsSuccess` | failure with no party or no leader room; success and no move with a patrol or when already with the leader | the same four; none pins the route text, and a new test pins found-only (F4) |

The rows for the party, follow-module, shadow and NPC-party tests name each assertion
from the test's name and the fact it pins (the `TestActPartyFollowLeader_*` bodies and
`TestFollowLight_APartyWalkingTogetherKeepsTheFollow` were read); each plan reads every
test body before it moves one, and adds any assertion this table missed.

### 4.2 New tests each plan adds

Each runs through the registered listeners and drains the event and command queues, so a
step is asserted by where the character ends up, not by what was queued.

- **F1.** Bug 1 gets a test that fails on master first, and so does the one-rule ruling
  (2026-12-15): a `follow` follower left behind (fighting when the leader walks on, then
  the leader walks two rooms away and comes back) keeps the follow and walks east with
  the leader's next walk east; the same test for a party member passes on master and
  must keep passing. The same keep-the-link test for lost sight, a flee, a player
  leader's teleport and a player leader's death, each for `follow` and party through the
  one step function. One-room catch-up (1.5a), for `follow` and party: the leader walks
  one room while the follower fights, the fight ends, the follower steps after them at once (the
  `CombatStateChanged` try) with "You go after X."; an exhausted follower steps on the
  first round sweep after it can walk, and reads no refusal while waiting; a leader who
  moves on drops the record and keeps the link; a follower who could not see the leader
  go gets no record; an exit-side refusal prints once and drops it. Charmed helpers in
  F2 and an unsensed shadower in F3 get the same tests. One-listing: a party
  member who follows the leader ends one room on. Cross-mover: leader L walks, member P
  follows member X; P ends one room on (1.2). Party line: a `follow` follower never reads
  "You follow the party leader."; a fighting party member reads only the refusal. Every
  stop path of the follow row (1.4) through registration. Sight for each player kind.
  Answer 1, one test per cause: a walk through a cardinal, a named (`portal`-style), a
  temporary and a secret exit steps party and `follow` followers; a flee and an arrest
  into the room next door step no one, and keep every link, for a player and a mob
  leader. Pending steps, each with a
  test seam that runs the queues pass by pass rather than draining them: a refused step
  (a fighting member) clears at once, so when the fight ends and the leader walks, the
  member walks too; a NewRound run between the leader's RoomChange and a follower's
  deferred exit-message re-run, with P following X, leaves P exactly one room on; a
  leader's `n;n` across an exit with an exit message leaves a pending member one room
  behind with its `follow` not ended at the second move; a step whose command never runs
  is cleared by the backstop at the second NewRound. Interim shadow: a hidden party
  member shadowing the leader with a menu open ends exactly one room on with no
  break-off lines; a revealed one walks with the party (1.1). Handoff: follow and party
  each end exactly one room on; companions and NPC party members are not stepped by the
  engine in F1 (1.2).
- **F2.** Handoff: a summoned companion (also charmed, V20) and a hired alt each end
  exactly one room on after the owner's walk, with one leave line and one arrive line,
  all queues drained. A held bonded companion flees with its owner (answer 11, 1.3 step
  6); a bonded companion the module drives gets no engine record when its step is
  refused. A summoning mob's walk and flee move none of its own companions, and start
  no records. A rejoin and mob `go <roomId>` to a room no exit reaches step nobody. Catch-up:
  starts at the owner's move for an away companion and one round after a refused step
  with the owner standing still; not for a held one. Answer 13: a swept companion gets a
  catch-up record at the sweep round (one that already had a record has its start round
  reset to the sweep round), walks back from the airlock without any owner move, and,
  with the owner still fighting in the boss room and no route arriving, rejoins there at
  `FollowRejoinRounds` after the sweep. Arrival by walking: a companion two
  rooms away reaches the owner before `FollowRejoinRounds` with no "runs off suddenly."
  line. Rejoin timing driven through NewRound: none at `FollowRejoinRounds` minus one, a
  rejoin at `FollowRejoinRounds`, also with an owner who walks every round; none while in
  a fight; a rooted companion one room away is still relocated. A sleeping companion
  walks with its owner. Each end condition of 1.5 drops
  the record and clears the route. Answer 2: on recall, an arrest and a quest move, every
  live companion not held arrives at once with today's lines. Answer 4: the shipped
  `config.yaml` carries `FollowRejoinRounds: 8`. Answer 5: a charmed helper that is not a
  companion steps from the same room, stays when fighting, never gets a catch-up record,
  and is not carried by a teleport. Answer 10: a player's flee steps each companion in
  the old room through the flee exit, fighting or not, and steps no party member,
  `follow` follower or charmed helper; a companion elsewhere gets a catch-up record, not
  a carry.
- **F3.** One test per cell of the section 2 table. The sense roll is forced through a
  test seam, never left to chance (`dogmud-writing-tests`: prove a null probe can fail).
  A party member shadowing the leader with a menu open steps with no break-off lines
  (1.2). `set followers` on, off and bare; the status row. Answer 3: a player shadower
  whose quarry leaves unseen loses the shadow with its line and the cooldown; a mob
  shadower does not. Answer 8: a sensed player shadower is still refused after both
  characters log out and back in; a revealed but never sensed one is not; a sensed mob
  shadower's entry is gone after the mob dies, and after it is despawned without dying.
  Party lines, one test per site of V67, each with the leader's setting on and off and
  no line when walking does not change: a join (`party accept`), a promotion, `party
  leave` by the leader, a kick, and the leader's logout through the registered
  PlayerDespawn listener. Companions under Followers off (amended 2026-12-16): a walk
  steps the companion, a recall carries it with today's lines, an away companion still
  catches up, and the switch leaves a running catch-up alone. Answer 12: the lost-sight end sets the shadow cooldown. Handoff: a hidden
  shadower ends exactly one room on after its quarry's walk, stepped by the engine
  alone.
- **F4.** An NPC party leader's walk steps its idle members once and its flee steps none
  (answer 1). A pack alpha's walk outside `wander` (a `pathto` step, cause walk) leaves
  its packmates where they are; its flee does not step them either. A mob leader with an
  NPC party member and a mob `follow` follower runs `go <roomId>` to a room no exit
  reaches: nobody moves. Handoff: an NPC party member and an eligible packmate each end
  exactly one room on after one leader walk or wander, moved by the engine alone.

### 4.3 The fork guard

`follow_fork_guard_test.go` (F1, grown each plan) fails when:

- a deleted name comes back (`movingWithParty`, `onPartyChange`, `TransportCompanions`,
  `SetCompanionTransport`, `followOnFoot`, `pullMobPartyThrough`, `MovePackFollowers`'s
  loop);
- any file outside `internal/follow` passes `CmdFollowStep` or `CmdPartyStep`;
- any file outside `internal/follow` loops over `FindCharmed` mobs or a character's
  `Companions` and, in that loop, queues a command or calls `RemoveMob` and `AddMob`
  (repo-wide, so admin teleport's loop cannot survive under a new name). Fourteen files
  call both `RemoveMob` and `AddMob` today (V70); F2 greps them, and each that loops over
  companions or charmed mobs for a reason other than following (summon placement, for
  one) goes on a named allow-list with its reason;
- `internal/follow` has more than one step dispatch function;
- `internal/follow` has more than one carry function;
- `internal/follow` calls `RemoveMob`, `AddMob` or `AddMobBy` itself (every mob
  relocation there goes through `actions.RelocateMobTo`);
- `CauseWalk` or `CauseFlee` appears outside the files named in 1.3 step 1, or inside
  `actions.RelocateMobTo`;
- the `FollowersOff` field is read outside `FollowersAreOff()` and the `set` command;
- `internal/follow` has more than one catch-up start function, or that function or the
  carry function fails to call `FollowersAreOff()` (both are single named
  functions, so a grep decides it). Whether the exempt flee path leaks is left to the
  F3 behaviour tests, which a grep cannot replace;
- kinds party and charmed stop sharing one step function (answer 5: "use the same
  code").

Each pattern has a probe proving it can match, as the shadow guard does.

`context.md` updates: new `internal/follow/context.md`; `internal/hooks` (1391-1401),
`internal/rooms` (lines 529-541), `internal/actions` (450-463), `internal/mobs`
(350-359), `internal/usercommands` (193-194, 876-877), `internal/companionai` (85-94),
`modules/aicompanion` (577); `modules/follow/context.md` goes with the module.

## 5. The plan split

Each plan is its own PR. F1 to F3 change what a player sees, so each gets the owner's or
Malia's hands-on test before merge. The owner's answers (2026-12-14) leave every piece
in the plan it was in; all four plans can be planned now.

- **F1, split on 2026-12-15 (owner: "split it").** F1a
  (`plans/completed/2026-12-15-follow-unification-f1a-engine.md`) is everything in this bullet
  except the one-room catch-up (1.5a) and the silent can-walk predicate it needs, which
  are F1b (`plans/completed/2026-12-15-follow-unification-f1b-catch-up.md`; F1a merged as PR
  #1052).
- **F1: the engine, follow and party on one rule, bug 1.** `internal/follow` with the data
  model, the `Cause` field (other as the zero value; `MoveToRoomBy` and `AddMobBy` at
  the sites of 1.3 step 1), the step rule (walks only, answer 1) and the one stop rule
  for kinds follow and party (only a choice ends a link; the engine's left-behind,
  lost-sight, teleport and player-death endings deleted), the one-room catch-up (1.5a)
  with Go's silent can-walk predicate, the pending steps with
  `follow.StepRefused` called from player and mob Go, the kind gate (follow and party
  only), the listener table of 1.1 with the interim skip of hidden shadowers, the
  read-time drop of vanished mobs; the party step function, written so F2 can hand it kind
  charmed unchanged (answer 5); the command shells; the module deleted and its help and
  aliases moved; Go's party loop deleted; `CmdPartyStep`; bug 1; the fork guard.
  No Followers-off code. *A player sees:* party walking as before, `follow` no longer
  going after a flee or an arrest next door, no misleading party line, follows that
  survive party changes, and a `follow` that survives being left behind, as party
  membership does.
- **F2, split in three on 2026-12-15 (owner: "Three plans (Recommended)").** F2a
  (`plans/completed/2026-12-15-follow-unification-f2a-charmed.md`): kind charmed on the party step
  with its one-room catch-up, the companion flee step, Go's, flee's and admin teleport's
  charmed loops deleted, `actions.RelocateMobTo` and the aggro helper moved into
  `actions`. F2b: kind companion on walks, the transport deleted, the carry branch,
  tracking and rejoin with `FollowRejoinRounds`, the bonded module's last resort. F2c: the
  sweep as a catch-up start (answer 13) and `followOnFoot` deleted. F2a's decisions table
  records two changes to this bullet's `RelocateMobTo`: each caller keeps its own lines,
  and the interrupt stays with the callers, since the sweep must not interrupt work (#528).
- **F2: companions and charmed helpers, and the catch-up.** Kind companion; kind charmed
  on the party step function; the `MoveToRoom` transport, Go's and flee's charmed loops
  and admin teleport's charmed loop deleted; catch-up and rejoin with
  `FollowRejoinRounds` (8 rounds, answer 4), the catch-up start when a step does not
  land and the record's NewRound order, the kind gate widened to companion and charmed,
  the bonded companion's exemption from records, the sweep as a catch-up start (answer 13), `isCompanionOf`, and the extracted
  `actions.RelocateMobTo` with `clearAggroIfTargetAbsent` moved into `actions`; the one carry
  branch for moves without walking (answer 2); the companion flee step on the one step
  function (answer 10); the
  bonded module rewired. No Followers-off code. *A player sees:* companions walk in after
  them, come at once on a recall, and a lost companion walks back or finds them.
- **F3: shadow and the Followers setting.** Kind shadow (kind gate widened to it, interim
  skip removed) with both passes and the sight
  gate (answer 3); the saved sensed record (answer 8) with its MobDeath cleanup; the one
  Followers-off predicate, `FollowersAreOff()` on `Character`, wired into every consumer
  listed in 1.3 step 4; `follow.PartyJoined` and `follow.PartyLeaderChanged` at every
  join and leader change (V67); companions never held (amended 2026-12-16); `set followers`, its status row, its
  approved lines (answer 9) and help. The setting needs the shadow
  kind on the engine for its shadower rows, so the two stay in one plan. *A player sees:*
  `set followers off` leaves their party and followers waiting (companions still come
  along) and refuses new followers.
- **F4: mob packs and NPC parties.** Kinds pack and npc-party (kind gate widened to
  them); the pull and the pack
  movement loop deleted; `party_follow_leader` on the engine's route. *A player sees:*
  little new; NPC groups move as before, except that NPC parties track only by exits
  they found and no longer follow a leader who flees (answer 1).
- **Then 3b-1c-2 and 3b-1c-3,** People on the deck, which read `FollowersOf`,
  `LeaderOf` and the setting.

## Decisions taken without asking

| Decision | Why | If wrong |
|---|---|---|
| The engine is a new package, `internal/follow`; `modules/follow` is deleted, its command body moves in, shells go in `usercommands` and `mobcommands` | One place, as asked; internal code cannot import a module (V47); the shadow command is built this way | Keep the module as the command surface calling the engine (two packages) |
| All follow listeners register from `hooks.RegisterListeners`; a despawning follower's own `follow` edge is dropped at once | One registration list; today the stale edge lingers until the leader moves (1.1) | Keep module-style `init` registration |
| `DefaultFollowPeriod` is retired; a typed period still works | It ships empty and nothing else reads it (V11) | It becomes a balance knob in `config.balance.go` |
| Only `follow` edges are stored as relationships; every other kind is read from its owner at step time; catch-up records re-read ownership on every use | A second copy of party, companion or shadow state would drift | Store all edges, kept in step by listeners |
| One listing per follower: shadow (hidden and live only), party, companion, charmed, follow, npc-party, pack | Shadow first keeps a hidden party member's shadow rules (no break-off, Q6's unsensed rule); a revealed one falls through so it still walks with the party; companion and charmed before follow so a companion with a follow edge keeps companion rules | Another order |
| One pending step per follower, set when queued, cleared at the step's final outcome (arrival, or a refusal Go reports through `follow.StepRefused`), never on Go's exit-message deferral, with a backstop at the second NewRound | Replaces `movingWithParty` (1.2). NewRound can fall inside the one-second deferral (V62, `world.go:928-945`), so a round-based clear double-stepped; a refusal must clear at once so a member who was fighting walks on the next move | Move-numbered marks (round 2), which still expired inside the deferral; or stepping inside the leader's Go, which does not stop a chain re-queue |
| A leader's `n;n` leaves a follower with a pending first step one room behind, and does not end its `follow` at that move | Same result as Go's party loop today (V13); a second step queued from the wrong room is worse | Queue a second step from the follower's arrival |
| The engine steps a kind only from the plan that deletes its old mover (F1 follow and party, F2 companion and charmed, F3 shadow, F4 npc-party and pack) | Nothing is moved twice between plans | One gate for all kinds from F1 |
| `RoomChange` gains a `Cause` | Adjacency alone cannot tell a walk from an arrest into a room next door (V52); answer 1 ("walks only") is a rule about the cause | Infer from the exit as today |
| A temporary exit (a ferry's gangplank) counts as a walk, as named and secret exits do | Answer 1 asks for "non-standard exits"; Go walks a temporary exit as any other (V58, V61) | Temporary exits pull no one |
| A flee pulls no follower of any kind, NPC parties included | Answer 1 says walks only, and the question offered it "for everyone" | NPC parties keep following a fleeing leader, as `RelocateMob` does today (V32) |
| On a flee, a companion not in the old room starts a catch-up instead of being carried, as today's transport does (V59) | Answer 10 chose "through the same exit", which only a companion in the room can take; answer 2's carry covers moves without walking, and a flee is through an exit | Carry companions from other rooms on a flee, as today |
| The companion flee step is the step rule with cause flee and kind companion, not a kept flee loop | One step function (4.3); today's flee charmed loop is deleted | Keep a companion loop in the flee code |
| The rejoin wait is 8 rounds (32 seconds) | Answer 4 is 30 seconds, which is 7.5 four-second rounds (V51); rounded up so the companion gets at least the full 30 seconds | 7 rounds (28 seconds) |
| The knob counts rounds, `FollowRejoinRounds`, not seconds | 77 balance knobs end in `Rounds` and 4 in `Seconds` (grep of `config.balance.go`); the wait is checked each round | A `FollowRejoinSeconds` knob converted at read time |
| A charmed helper that is not a companion stays when it is fighting | Answer 5 says it acts like a party member, and a fighting party member stays | It steps even in a fight, as Go's charmed loop does today (V17) |
| Admin teleport no longer carries a carried member's charmed helpers; their companions still come | Answer 5 puts helpers on party rules, and answer 2 carries only companions; admin teleport is staff only | Keep carrying helpers on admin teleport |
| Followers off gives the owner no extra line about charmed helpers | Approved lines (answer 9) name companions and party only | Add a helper line, which would need the owner's approval |
| A mob shadower is not sight-gated | Mob followers are not sight-gated today (V4); answer 3 was asked about the shadower as a player reads it | Gate mob shadowers too |
| A sensed player shadower is saved in a `MiscData` key owned by `actions/shadow.go`; a sensed mob shadower is memory only | Shadow state may live only in that file (V31) and its target keys are already `MiscData` (`actions/shadow.go:27-28`); a mob's instance id does not outlive a restart, as the question said | A new `Character` field |
| Party steps use `FollowExitTo`, not the leader's typed word | One exit rule; it is the exit the leader could have used (V38) | Pass the typed exit through the RoomChange |
| No step delay for anyone | Party and shadow have none; the RoomChange already runs after the leader's Look (V42) | 0.25 s for everyone |
| Every player step carries `CmdFollowStep` (no light notice); the party line gets its own flag, `CmdPartyStep` | The light reason (#620) is the same for any follower; one flag, one meaning | Party only, as now |
| "You follow the party leader." prints from Go when the step succeeds | A refused member was told they followed (V15) | Keep it before the step |
| Player followers keep the sight gate; mob followers stay ungated | Today's rule for both (V4, V5) | Gate mobs too |
| A sleeping follower is woken by the step and walks | Today's behaviour (V40) | Sleepers stay behind |
| Companions step even in a fight | Today companions are pulled out of fights (V19); mob Go allows it (V37) | They stay and fight, then catch up |
| No menu break-off for a shadower | Its lines would name the hidden shadower (V38) | Break off with lines to the shadower only |
| Packs keep the wander trigger and their eligibility rules stay in `mobs` | A RoomChange trigger would make packs chase their alpha through flights and hunts, unruled (V34) | Step packs from RoomChange |
| Catch-up uses found-only `pathto` | It is exactly the bounty hunter's route (V35) | Every exit, as scripted routes |
| Catch-up starts at the owner's walk or flee, at Followers on, or one round after a step that did not land (the sweep start is answer 13's) | Catches failed steps without a per-round scan of every companion | A per-round check for every companion |
| The rejoin waits while the companion is in a fight | A rejoin must not pull a companion out of a fight it is in | Rejoin regardless |
| The rejoin uses `go <roomId>`'s relocation, extracted into one shared function, with its two existing lines | `go <roomId>` itself refuses a rooted mob and walks when adjacent (V36); one relocation path, no copy | A new pair of room lines |
| The bonded companion's return stays with its module (`RescueRounds`); the engine makes no record while `HoldPosition` holds | One owner per route (V25) | Retire `RescueRounds` for `FollowRejoinRounds` |
| NPC parties track their leader found-only (was every exit) | One catch-up rule for every NPC (V33, V35) | Keep every exit for NPC parties |
| Mob-owned companions stay off the engine | They do not follow their mob today (V21); adding it is new behaviour | Add them as kind companion of a mob leader |
| The setting is a saved Character field, not a `ConfigOptions` key | It is a gameplay rule like `arrest` (V45); per character, not per account | A `ConfigOptions` key like `auction` |
| `set followers` takes on/off or toggles; the word parsing is shared with `set screenreader` | Spec 3b names on and off; `cmdSetToggle` takes no word (V45) | Toggle only |
| A new `follow <you>` is refused while Followers is off, though a party join is not | A `follow` is one-sided; a party join needs the leader's own invite, so the leader already chose it. Spec 3b's amendment says off "refuses anyone who tries to follow" | Accept the new follow, paused like the rest |
| The sensed record lives in `actions/shadow.go` | Shadow state may live only there (V31) | Its own store in `internal/follow` |
| A shadower sensed while Followers is off loses you at that moment | Q6 says a sensed shadower loses you; waiting for the next toggle would let it stay | It loses you only at the next off |
| Admin teleport keeps carrying party members whatever their leader's setting | It is a staff move (V43) | It obeys the setting |
| The legacy pet is left alone | Nothing assigns it (V46); it is not a moving character | Remove it here |
| `follow` and party stay memory only across reboots | Unchanged today (1.8); not asked | Save follow edges |
| `CauseOther` is the zero value; only Go and the flees set walk or flee, through new `MoveToRoomBy` and `AddMobBy` | A site that forgets the cause then pulls no one, which answer 1 prefers to the reverse | Add a cause parameter to `MoveToRoom` at all 17 sites |
| The Followers-off predicate is a method on `Character` | `actions.Shadow` must ask it and sits below `internal/follow` | A predicate in `internal/follow` with a raw field read in `actions` |
| Party lines on joins and new leaders come from direct calls at each site (V67) | The PartyUpdated payload has no old leader (V8) and its listener caused bug 1 | A new PartyUpdated listener with a copy of party state |
| A companion's step that ends without landing starts a catch-up at once; nothing starts while the step is pending; re-aims never reset the start round | A refused step with a still owner, and an owner who keeps walking, must both reach the rejoin, and a step inside a delay must not get a route on top (1.5) | Start a record only at the owner's move |
| A held bonded companion flees with its owner | Answer 11 ("a flee always takes your companions out with you"); today's flee steps held ones too (V59) | The hold applies to the flee step |
| The engine makes no catch-up record for a bonded companion its module drives | One owner per route; the module's `headBack` and `RescueRounds` already return it (V25) | The engine's catch-up covers it when unheld |
| A walk or flee with no exit is handled as cause other; `RelocateMobTo` always sends other | A relocation is not a walk (answer 1); an exit-less step cannot be dispatched | Send the caller's cause |
| Stored edges and sensed entries for a mob that no longer exists are dropped when read | Presence and `despawn` destroy a mob with no event (`mobcommands/despawn.go:9-27`); pre-existing for `follow` edges | Add a despawn event |
| Saved sensed-shadower ids of deleted characters are not pruned | The set holds each id once, so it is bounded by the number of characters; answer 8 keeps records for good | Prune at load |
| A swept companion's rejoin does not wait for the owner's fight to end, only its own | Answer 13 ("They track back to you") names no wait; the rejoin's only fight rule is the companion's own (1.5) | Hold the rejoin while the owner is in a fight |
| A sleeping mob follower walks still asleep | Today's result for charmed and transported companions; the mob command path has no sleep rule (V63) | The dispatch wakes it first, as mob `stand` does |
| Charmed helpers are not sight-gated; the gate asks player or mob, not kind | Go's charmed loop has no sight gate today (V17) | Gate them as players are |
| One `isCompanionOf` predicate (a player owner, in `Companions`, charmed to that player) everywhere, the flee filter included | Charm expiry clears both together (V65); a summoning mob's companions are charmed to user 0 in the mob's `Companions` (`behaviortree/actions_mob.go:122-133`) and must not match | Filter by listed kind |
| All mob relocation without a walk goes through one `actions.RelocateMobTo`, and `clearAggroIfTargetAbsent` moves to `actions` | `internal/follow` cannot import `hooks`; one set of side effects for the carry, the rejoin, `go <roomId>` and the sweep (V69) | Keep the helper in `hooks` with a copy in the engine |
| Sensed player shadowers are a set of user ids; a dead mob's entry is dropped at MobDeath | No duplicates; mob ids are never reused (V66), so the drop only saves memory | Keep dead mobs until restart |
| Until F3, the engine skips anyone whose live shadow names the mover while hidden | The shadow hook steps exactly those until F3 deletes it (1.1, V27); a revealed one is stepped by its other kind, as Go's party loop does today | Move the shadow kind into F1 |

## Owner answers (2026-12-14)

The owner answered Questions 1 to 9 on 2026-12-14, and Question 10, raised by answers 1
and 2, later that day, and Questions 11 to 13, raised by the second review, after that.
Each question is kept below as it was
asked, for history, with the answer quoted verbatim under it (free text as typed, a
picked option by its label) and where the spec applies it. "Brainstorm Q1" to "Q6"
elsewhere in this spec are the earlier brainstorm rulings, a different list.

1. **Which of the leader's moves do followers walk after?** Today a party walks only when
   the leader walks (V14); someone using `follow` also goes after a leader who flees, and
   after any move between two rooms joined by an exit, such as being arrested into a cell
   next door (V3). Members who are fighting stay either way.
   - A: walks and flees, for everyone. Being carried (arrest, a spell, a quest or script
     move) never pulls followers, even into the room next door.
   - B: walks only, for everyone.
   - C: as today: party on walks, everyone else on any move through an exit.
   - Recommendation: A.
   - **Answer:** "walks only, but this should include non-standard exits. And in the
     future, a highly skilled caster should be able to bring their companions and party
     members with them when they use fold-recall (out of scope for this for now, needs
     design, file an issue please)". Filed as #1047. Applied in 1.3 step 1, 1.6 and 1.7.
2. **When you move without walking (recall, death, a quest or script move, arrest,
   boarding a ferry, an admin teleport), what do your companions do?** Today they appear
   beside you at once. You asked for companions to "track to leader if possible when you
   fall behind instead of teleporting like conmpanions do now".
   - A: they come with you at once, as now, reading "Your wolf rejoins you."; only a
     companion left behind some other way (fighting, tired, swept away, lost) tracks you
     and then finds you.
   - B: they track you and find you after the wait, like any companion left behind. A
     ferry has no way aboard but the fare (V44), so a companion would be left on the dock
     until the wait runs out and then appear on deck.
   - Recommendation: A, as the one exception to "track instead of teleport", because B
     makes boarding a ferry look broken.
   - **Answer:** "Come at once (Recommended)". Applied in 1.6; the flee, not named in
     this question, was asked as Question 10.
3. **Should a shadower who cannot see its quarry leave still follow?** Today it does: a
   shadow has no sight check, only its sense roll on arrival (V27, V28), while a player
   using `follow` stops when they cannot see the leader go.
   - A: keep it as now.
   - B: it loses the shadow, as a follower does, with a line to the shadower.
   - Recommendation: A. Shadowing already has its own test of keeping on the quarry.
   - **Answer:** "Loses the shadow". The line, approved with answer 9: "You lose sight of
     your quarry. Your shadow ends." Applied in 1.3 step 5.
4. **How long does a companion try to walk to you before it finds you?** A round is 4
   seconds (V51). The bonded companion waits 90 rounds, six minutes (V25).
   - A: 15 rounds, one minute.
   - B: 30 rounds, two minutes.
   - C: 90 rounds, as the bonded companion.
   - Recommendation: A, since a companion lost for long reads as broken.
   - **Answer:** "30 seconds" (free text). Shipped as `FollowRejoinRounds: 8`, 32 seconds
     at 4-second rounds; the rounding is in the Decisions table. Applied in 1.5.
5. **Helpers that are charmed to you but are not companions** (an alt you hire, or a
   creature that befriends you, V22): today they walk with you only from the same room and
   otherwise stay behind (V17).
   - A: as today: they walk with you from the same room, never track you or reappear
     beside you; with followers off they stay too.
   - B: like companions: they track you and find you after the wait.
   - Recommendation: A. A creature that befriends you belongs to a place, and moving it
     keeps its home spot empty (V57).
   - **Answer:** "They should act like party members do, use the same code". Kind
     charmed runs through the party step function. Applied in 1.3 step 6, 1.5, 1.6,
     section 2 and the fork guard (4.3).
6. **A player who falls behind** (fighting when the leader walks on, too tired, rooted):
   should the game walk them to the leader on its own, as companions will?
   - A: no. A party member stays in the party where they are; someone using `follow`
     stops following, with the lines from bug 2's fix. *(The follow half of this
     option is superseded by the owner, 2026-12-15: a `follow` follower left behind
     keeps the follow, exactly as a party member does; and both take the one-room
     catch-up of 1.5a. See the top of this spec.)*
   - B: yes, walk them by the route to the leader.
   - Recommendation: A. Walking a player's character without their input takes their
     choices away; companions are the case you named.
   - **Answer:** "No (Recommended)". Applied in 1.5.
7. **Followers off and logging in.** Today your companions spawn beside you when you log
   in, wherever you left them (V53).
   - A: the same with followers off: they appear beside you at login and stay with you
     there until you walk; when you walk, followers off keeps them where they are.
   - B: with followers off they do not appear at login until you turn followers on.
   - Recommendation: A. Remembering where a companion was left needs a new saved place,
     and B leaves a player wondering where their companions went.
   - **Answer:** "Appear as usual (Recommended)". Applied in 1.8 and section 2.
8. **Remembering a shadower you sensed.** With followers off, a shadower you sensed loses
   you and cannot shadow you again.
   - What counts? A: only the "You sense someone following close behind you." moment
     (V29). B: that, and seeing the shadower revealed in your room.
   - How long? C: until you log out. D: always, saved with your character (players only;
     creatures are forgotten when the server restarts).
   - Recommendation: A and D. The sense line is what you were told; "the game remembers"
     reads as lasting.
   - **Answer:** "Sense line, saved (Recommended)". Applied in 1.8 and section 2.
9. **Are these lines right?**
   - Your companion finds you: "Your wolf finds its way back to you."
   - Turning followers off, to you: "Followers toggled OFF.", then "Your companions stay
     where they are until you turn followers back on." if you have any.
   - To your party: "Your party leader has turned followers off. You stay put when they
     leave." and, when on, "Your party leader has turned followers on. You walk with them
     again." The same lines go to a member who joins a party, or whose party gets a new
     leader, when that changes whether they walk.
   - Someone who tries to follow you: "Kessa isn't taking followers right now."
   - A shadower you sensed: "Your quarry shakes you off. Your shadow ends."; trying again:
     "You can't get close enough to shadow them."
   - Recommendation: approve, or give the words you want.
   - **Answer:** "the lines look good", approving these lines as written plus the
     blind-shadow line "You lose sight of your quarry. Your shadow ends." Applied in 1.3
     step 5, 1.5 and section 2.
10. **When you flee, what do your companions do?** Today they leave with you: the flee
    steps every charmed mob in the room through your exit, and any companion elsewhere
    is carried to you (V59). Answer 1 says followers walk after walks only, and answer 2
    listed the moves where companions come at once (recall, death, a quest or script
    move, arrest, a ferry, an admin teleport) without the flee. Most flees happen in a
    fight, with your wolf fighting beside you.
    - A: they stay behind. Your wolf keeps fighting where you left it; once that fight
      ends it walks a route to you, and if it has not reached you after the 30-second
      wait it finds you with "Your wolf finds its way back to you." (This is how the spec
      reads answers 1 and 2 together.)
    - B: they come at once, as on a recall: "Your wolf rejoins you." and the fight is
      left behind.
    - C: they flee with you through the same exit, as today, with the ordinary leave and
      arrive lines. A flee then pulls companions only; party members, `follow` followers
      and charmed helpers still stay.
    - Recommendation: C. It keeps today's feel, a companion that never abandons you
      mid-fight, while a wolf left fighting alone (A) is likely to die there.
    - **Answer:** "C is good" (asked after Questions 1 to 9, same day). Applied in 1.3
      step 1 and 1.6: the flee's own loop goes, and the engine's one step function steps
      companions only, on cause flee.
11. **You flee with followers off: what do your companions do?** Followers off leaves
    your companions where they are (your earlier ruling: "Followers off leaves your
    companions where they are until you turn it back on."). Answer 10 has them flee with
    you. Both apply when you flee with followers off, for example while kiting a
    dangerous creature, which is the use you named for the setting.
    - A: they flee with you anyway; answer 10 wins for a flee.
    - B: they stay where they are; followers off wins, and a wolf left in the fight may
      die there.
    - Recommendation: A.
    - **Answer:** "Companions flee anyway (Recommended)": a flee always takes your
      companions out with you, even with followers off; followers off holds them only
      when you walk. Applied in 1.3 step 4, 1.6, section 2 and the fork guard.
12. **Shadow cooldown on lost sight.** Asked by the coordinator after the second review:
    should a shadow lost to sight (answer 3) set the shadow cooldown, as every other
    shadow end does (V68)?
    - **Answer:** "Keep the cooldown (Recommended)". Applied in 1.3 step 5.
13. **The Hull Sweeper's sweep** (companions hurled to the airlock, room 6442). Asked by
    the coordinator after the second review: when do swept companions come back?
    - **Answer:** "C is fine. They track back to you": they start tracking back at once
      from the sweep, not at the owner's next move. Applied in 1.5 and section 3; a
      companion still away after the wait rejoins its owner even mid-boss-fight.
