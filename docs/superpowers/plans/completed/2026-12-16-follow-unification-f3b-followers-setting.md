# Follow unification F3b: the Followers setting

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** `set followers on|off` (a bare `set followers` toggles). With Followers off, your party, your `follow` followers and your charmed helpers stay where they are when you walk, and a new `follow <you>` is refused; no link ends. Your companions are never held: they walk, flee, are carried and catch up as they do today (owner, 2026-12-16, plan review: "B", reversing brainstorm Q5). Turning it on lets the held walk with you again. The approved lines (answer 9) go to you, your followers and your party; the same party lines go to a member whose walking changes through a join or a new leader.

**Architecture:** One field on the character, `FollowersOff bool` (`yaml:"followers_off,omitempty"`), and one predicate, `(*characters.Character).FollowersAreOff()`, the only reader of the field (the `set` command is its only writer). Inside `internal/follow`, one gate, `followersOff(leader Who)`, asks it and every engine consumer asks the gate: the walk step (for every kind but companion and shadow), the one-room catch-ups (`keepCatchUp`, `tryCatchUp`) and the `follow` refusals. No companion function asks it, and a guard keeps it that way: the carry, the companions' catch-up (`startTrack`, `sweepTracks`, `trackAwayCompanions`, `SweptAway`) and `RejoinCompanions` are untouched. Exported engine functions do the work at the moment of change: `follow.FollowersSet(u)` (called by `set followers` after the flip: the lines and the one-room catch-ups), and `follow.PartyJoined(p, uid)` and `follow.PartyLeaderChanged(p, oldLeaderId)` (called at every party join and leader change, V67). The `set` screen gains a `followers` row. The on/off word parsing moves into one helper that `set screenreader` and `set followers` share.

**Tech Stack:** Go, the GoMud event queue, testify.

**Spec:** `docs/superpowers/specs/2026-12-14-follow-unification-design.md`: 1.3 step 4, 1.5a (Followers off drops one-room catch-ups), section 2 (the whole table except the two shadower rows), 4.2 F3 (every cell except the shadower rows; `set followers` on, off and bare; the status row; the party-line sites), 4.3, 5 "F3". **The companions row is amended by this plan's PR** (owner, 2026-12-16, plan review: "B, but the AI companion doesn't count as a companion"): Followers off never holds a companion, so the companion consumers in 1.3 step 4 and 1.5, answer 11's Followers-off case, answer 7's Followers-off case, the "Your companions stay where they are" line and the matching 4.2 tests go. The AI companion module is never enabled in DOGMud and is not a companion for this rule. F3 is split in three (owner, 2026-12-16, "Three plans"): F3a shipped shadowing on the engine (#1064); this is F3b; F3c is the sensed record and the two shadower rows of section 2 (the shake-off at off, the refused `shadow`), the unsensed shadower's one-room catch-up and the forced sense seam. Nothing of F3c is here: under Followers off every hidden shadower keeps stepping, as section 2 says an unsensed one does, until F3c tells sensed from unsensed.

**Worktree:** `C:\Users\Calabe Davis\workspace\worktrees\DOGMud-follow-f3b`, branch `feature/follow-f3b`, from `origin/master` at Task 1. Remove it once the PR merges.

**Owner hands-on test:** yes, for the party and `follow` rows (see the end): two new characters both start at The Awakening Pool (room 5200), which has four exits. That companions are not held is tested headless only (owner, 2026-12-16: the owner never tests companions in DOGMud).

---

## Facts verified against source (2026-12-16, master `fbd73fbf9`)

| # | Fact | Source |
|---|---|---|
| B1 | `Character` struct; bool fields use `yaml:"...,omitempty"` (`BloomHadCommunion` :125); the policy fields `SubmissionPolicy`, `ArrestPolicy` sit at :196-198 | `internal/characters/character.go:111, 125, 196-198` |
| B2 | No `FollowersOff`, `FollowersAreOff` or `followers_off` exists anywhere (the same grep finds `ArrestPolicy`, so it can match) | grep over `--include=*.go` |
| B3 | A `Character` method in its own small file is the precedent (`IsCharmed`, `ParseArrestPolicy`) | `characters/charminfo.go:60`, `characters/arrest_policy.go:6,14` |
| B4 | `set` with no args calls `displaySetStatus(user)`; `case \`screenreader\`: return cmdSetScreenReader(user, args)`; `case \`arrest\`` | `internal/usercommands/set.go:26-28, 45-46, 59-60` |
| B5 | `cmdSetToggle` toggles a ConfigOption only, no word; its lines are ``displayName+` toggled <ansi fg="red">ON</ansi>.` `` and `...OFF</ansi>.` | `set.go:196-217` (lines :203, :206) |
| B6 | The only on/off parsing is inline in `cmdSetScreenReader`: no word toggles, `on`/`off` set, any other word is refused with ``Type <ansi fg="command">set screenreader on</ansi> or <ansi fg="command">set screenreader off</ansi>.``; the same state prints ``ScreenReader mode is already <ansi fg="red">`+state+`</ansi>.`` | `set.go:224-245` |
| B7 | `displaySetStatus` builds rows with local closures `row(label, value)` and `onOff(on bool)` (green ON, red OFF); `ScreenReader` is at :139; `boolSetting` rows `auction`, `shortadjectives`, `tinymap`, `tips` at :146-149; `submission` at :169; `arrest` has no row | `set.go:110-174` |
| B8 | A changed setting queues `events.UserSettingChanged{UserId, Name}` | `set.go:211-214` |
| B9 | `TestSetScreens_LaidOutRowsWithNoStops` (:69) checks the set screen's rows with an unordered Contains (e.g. `"ScreenReader: OFF"` at :117); it reads the screen through `setScreenEscRE` / `renderedSetLines` | `internal/usercommands/set_blank_lines_test.go:69, 117` |
| B10 | The People deck is not built: `GroupPeople` is the only reference (`internal/buttons/layout.go:100`). The only status row F3b can add is on the `set` screen | grep `GroupPeople` |
| B11 | `steppedKinds` includes `KindShadow` (F3a) | `internal/follow/step.go:15` |
| B12 | `stepAfter`: a player mover's move with no walk carries the companions (`carryCompanions(mover, evt.ToRoomId)`, :51); a walk with no exit carries (:84), a flee with no exit starts catch-ups (`trackAwayCompanions(mover, evt.ToRoomId, 0)`, :86) | `step.go:43-88` |
| B13 | The walk branch: `case events.CauseWalk: for _, f := range FollowersOf(mover, fromRoom) {` with the `steppedKinds` check and the companion `HoldPosition` check; the flee branch: `followers = fleeFollowers(mover, fromRoom) // spec 1.6, answers 10 and 11; no hold` | `step.go:96-111` |
| B14 | After the steps, a player mover's walk or flee calls `trackAwayCompanions(mover, evt.ToRoomId, evt.FromRoomId)` | `step.go:129-131` |
| B15 | One-room catch-ups: `catchUps map[Who]step`; `mayCatchUp` :18; `keepCatchUp(w, s)` :57 (a companion's step that did not land goes to `startTrack`); `tryCatchUp(w)` :71 (drops a record whose rooms no longer hold); `sweepCatchUps` :118; `dropCatchUps(mover)` :126 deletes the mover's own record AND every record it leads | `internal/follow/catchup.go` |
| B16 | `startTrack(owner Who, m *mobs.Mob, now uint64)` is the one companion catch-up start and the only writer of `tracks` | `internal/follow/track.go:50-69` |
| B17 | `endTrack(w)` :73, `endTracksOf(owner)` :84; `SweptAway(ownerUserId, m)` :102 drops the pending step, ends the record and calls `startTrack` | `track.go` |
| B18 | `sweepTracks(now)` runs each NewRound: a `switch` of end conditions, each ending the record; `default` rejoins after `FollowRejoinRounds` or re-aims | `track.go:117-141` |
| B19 | `trackAwayCompanions(owner, toRoomId, fromRoomId)` ends the record of a companion in `toRoomId` and starts one (through `startTrack`) for each in neither room; `fromRoomId` 0 names no room | `track.go:222-248` |
| B20 | `carryCompanions(owner, toRoomId)` is the one carry; lines `%s follows %s.` (room) and `"Your %s rejoins you."` (owner) | `track.go:257-312` |
| B21 | `RejoinCompanions(userId) bool` is the bonded module's last resort; false only when the owner is offline | `track.go:318` |
| B22 | `getFollowers(leader Who) []Who` lists who `follow`s leader | `internal/follow/who.go:81` |
| B23 | `Who.User()`, `Who.Mob()`, `Who.Character()` | `who.go:18, 26, 34` |
| B24 | `readerSight(u)` is the follow package's sight decision for name hiding; lines use `messaging.CapitalizeStart(messaging.HideNames(text, names, sight))` | `internal/follow/follow.go:44`; `messaging/hidenames.go:67`; `messaging/normalize.go:190` |
| B25 | `FollowUser`: the "already following" check at :308 runs before the player-target block at :325 (`if followCommandTarget.UserId > 0 {`, with `startFollow(...)` at :327); refusals use `messaging.CategoryRefusal` with `HideNames(..., followerSight)` (:318-319) | `follow.go:300-330` |
| B26 | `FollowMob`: `mob.Path.Clear()` at :451 runs before the player-target start at :453-455 | `follow.go:448-456` |
| B27 | Party join and leader-change sites (V67): `cmdPartyAccept` (`AcceptInvite(user.UserId)`, :270); the leader's `party leave` promotes (`LeaderUserId = uid`, :526) then `Leave(user.UserId)` (:547); a member's leave (:556, no leader change); kick (`Leave(kickUserId)`, :628; `findPartyMemberByName` searches `GetMembers()`, which includes the leader, so a self-kick promotes through `Party.Leave`); promote (`LeaderUserId = promoteUserId`, :660) | `internal/usercommands/party.go`; `parties/parties.go:267-279, 354-355` |
| B28 | Logout: `HandleLeave` calls `currentParty.Leave(evt.UserId)` at :135 while the user is still loaded; registered `events.Last` (hooks.go:127), after `follow.RegisterListeners()` (hooks.go:53) | `internal/hooks/PlayerDespawn_HandleLeave.go:131-136` |
| B29 | No other player-party join or leader-change site exists (`NewByActor`/`AddActor` take mob actors) | grep `.Leave(`, `AcceptInvite(`, `LeaderUserId =` |
| B30 | Login companion spawn is a plain `room.AddMob` (no RoomChange step), so Followers off needs no code there (answer 7); recall, arrest and quest moves are `MoveToRoom` (cause other) and reach `carryCompanions` | `hooks/PlayerSpawn_HandleJoin.go:27, 116`; `hooks/spell_foldrecall.go:128`; `justice/arrest.go:83`; `hooks/Quest_HandleQuestUpdate.go:336` |
| B31 | Fork guard tests: `DeletedNamesStayDeleted` :24, `OneDispatchFunction` :93, `OneCarryAndOneCatchUpStart` :523, `HooksRegistersTheEngine` :657; the walk helper `shadowGuardWalk` and `shadowGuardCode` (comment-free source) | `internal/guards/follow_fork_guard_test.go`; `shadow_follow_guard_test.go:30-45` |
| B32 | `help set` lists `set screenreader <on|off>` at :60-63 | `_datafiles/world/dogmud/templates/help/set.template` |
| B33 | `help follow` and `help party`; `help_party_follow_test.go` pins follow.template phrases, 80 columns, no dashes | `templates/help/follow.template`, `party.template`; `internal/templates/help_party_follow_test.go:23-34` |
| B34 | Test helpers: usercommands `followEngineScene` (Alice 1, Bob 2, Cadwyn 3, rooms 1-n-2-n-3, lit), `pump` (returns what each player was told), `walk`, `joinParty(t, leader, members...)`, `startFollowing(t, follower, name)`, `hireHelper`, `companionOf`; hooks `companionTrackScene(t, extra...)` (Owner 1 and Wolf 200 in room 1, rooms 1-e-2-e-3), `pumpCompanions`, `companionRound`, `rejoinWait`, `placeWolf`, `ownerWalks`, `requireWolfOnlyIn`, `drainPlain`, `countContaining`, `resolveFoldRecall` | `usercommands/follow_engine_test.go:30-150`; `hooks/companion_follow_test.go:478-600, 1156, 1224, 1983` |
| B35 | `FollowRejoinRounds: 8` shipped; Go default 8 | `_datafiles/config.yaml:798`; `configs/config.balance.mobs.go:222-223` |
| B37 | The path walker: `IdleMobs` calls `advanceMobPath(mob)` (:169) for every idle mob with a route; it issues the route's next exit (`mob.Command(nextStep.ExitName())`) or re-paths | `internal/hooks/NewRound_IdleMobs.go:169, 195-240` |
| B38 | A queued `pathto` or queued exit cannot be cancelled; `companionWalkedOff` (after a step lands) re-aims through `startTrack` and returns early when the companion lands in its owner's room | `internal/follow/track.go:187-214` |
| B39 | `seedAllRegistries` builds users 1 (`Aliceia`) and 2 (`Bobrick`) fresh with `users.NewTestUser` for each scene, so a setting a test changes does not leak into the next | `internal/usercommands/usercommands_test.go:115, 193-198` |
| B40 | A follow line to another player uses `messaging.CategoryEmote` (`follow.go:126, 237, 277, 338`); party lines to members use `CategoryGroup` (`party.go` accept). Rule N1: `CategorySystem` from a command goes only to the acting player (`guards/system_recipient_guard_test.go:13-20`; its roots include `FollowUser`, :140) | as cited |
| B41 | The shared live-companion loop (`mobs.GetInstance(ci.InstanceId)` then `isCompanionOf(owner, m)`) is written out in `trackAwayCompanions`, `carryCompanions` and `RejoinCompanions` | `track.go:227-231, 266-270, 324-327` |
| B36 | New characters start in room 5200, The Awakening Pool, exits west 5201, east 5202, south 5203, north 5211 | `_datafiles/config.yaml:2770`; `_datafiles/world/dogmud/rooms/pothole_coulee/5200.yaml` |

## Decisions taken without asking

| Decision | Why | If wrong |
|---|---|---|
| `set followers off` when it is already off prints "Followers are already OFF." (and ON), as `set screenreader` does, and changes nothing | **Owner, 2026-12-16, plan review: "A is fine"** | none |
| Followers off never holds a companion (walk, flee, carry, catch-up, sweep, rejoin all as today); a charmed helper that is not a companion is still held | **Owner, 2026-12-16, plan review: "B, but the AI companion doesn't count as a companion"** | none |
| A `follow` follower who is also in the leader's party reads only the party line at off and on | One reader, one line; both lines say the same thing | Send both |
| The at-off and at-on lines go to player followers only; a mob follower reads nothing | Mobs read nothing anywhere in the engine | none |
| A step already dispatched when off is set lands. A refused one keeps no catch-up record (`keepCatchUp` is gated for every kind but companion) | Queued input cannot be cancelled (B38) | Add an input-queue cancel, which no code has today |
| Plan CAR A-001 (a stale companion route under off) and its `RouteHeld` fix are dropped | Companions are no longer held, so a companion walking to its owner is correct | none |
| `PartyWalkChanged` is two functions, `PartyJoined(p, uid)` and `PartyLeaderChanged(p, oldLeaderId)` (Plan CAR A-015) | No zero sentinel to swap | none |
| At a leader change the old leader is treated as a joiner: they read the off line when the new leader has Followers off (Plan CAR A-010) | The spec's sentence "whose party gets a new leader, when that changes whether they walk": the old leader walked by themselves and now stays put; a joiner in the same place reads the line | Give the old leader no line |
| Plan CAR A-013 (one `liveCompanionsOf` helper) is dropped | It served the companions line, which the ruling removed; F3b touches no companion loop | none |
| The `tryCatchUp` gate is commented as defence in depth (no record can exist under off through the command path) and stays | A loaded save or a direct field write can still meet a record | Delete it |
| At off every one-room catch-up the player leads ends (a new `dropCatchUpsLedBy`, which `dropCatchUps` now calls) | 1.5a lists Followers off as a drop; companion records are not one-room records and are untouched | none |
| The `follow` refusal comes after the "already following" check | A follower who already follows a leader who turned off is still following (paused); "You're already following X." is true | Refuse first |
| A mob's `follow <you>` is refused before `mob.Path.Clear()` | A silent refusal must not change the mob | none |
| `PartyJoined` sends the off line to the joiner only when the leader has Followers off; `PartyLeaderChanged` compares old and new leader and, when they differ, sends the new leader's line to every member but the two leaders; the old leader is treated as a joiner (row above) | Spec section 2: "only to those whose walking changed" | none |
| A self-kick (the leader kicks themselves) is one more leader-change site, handled like the others | B27: it promotes through `Party.Leave`; V67 did not name it | none |
| The status row reads `followers: ON` / `OFF`, after `tips` | The rows use the setting's name (`auction`, `tinymap`); spec line 44's "Followers: on/off" was written for the People deck, which is not built (B10) | Rename the label |
| Lines go in `follow.go` as constants, as F3a's did | Every follow line lives there (`follow.go:20-21`) | none |

## Owner answers at plan review (2026-12-16)

1. **`set followers off` when it is already off:** "A is fine": "Followers are already OFF."
2. **Does Followers off hold companions?** "B, but the AI companion doesn't count as a companion, it really should be called hireling or something else to disambiguate it from companions": companions are never held. The renaming of the AI companion is filed as #1066.
3. **At the code review (skeptics CAR A-006): should a new party leader with Followers off be told?** "B": they read "Your followers are OFF: your party stays put when you leave." (CategoryGroup), whatever the old leader's setting.
4. **At the hands-on test (smoke passed):** "we should still warn both people about followers being off when the party is formed at step 10. Ann should get the warning when they do the invite command, Bea should get when they accept." A leader with Followers off reads the new-leader line at every successful `party invite`; the joiner reads the off party line at accept even if they already follow the leader (reverses the CAR A-004 skip).

## File structure

| File | Change |
|---|---|
| `internal/characters/character.go` | `FollowersOff bool` field |
| `internal/characters/followers.go` (new) | `FollowersAreOff()`, the one reader |
| `internal/usercommands/set.go` | `case \`followers\``; `parseOnOff` shared with screenreader; `cmdSetFollowers`; the status row |
| `internal/follow/setting.go` (new) | `followersOff(leader)`, `FollowersSet(u)`, `PartyJoined(p, uid)`, `PartyLeaderChanged(p, oldLeaderId)` |
| `internal/follow/follow.go` | the lines; the `follow` refusals |
| `internal/follow/step.go`, `catchup.go` | the gate at each consumer; `dropCatchUpsLedBy` (`track.go` is not touched: no companion code changes) |
| `internal/usercommands/party.go`, `internal/hooks/PlayerDespawn_HandleLeave.go` | `follow.PartyJoined` or `follow.PartyLeaderChanged` at each site |
| `internal/guards/follow_fork_guard_test.go` | the field-read guard; the gate guard |
| tests: `internal/usercommands/follow_setting_test.go` (new), `internal/hooks/companion_followers_off_test.go` (new) | behaviour |
| help: `set.template`, `follow.template`, `party.template`; docs; `PATCH_NOTES.md` | text |

---

## Task 1: The field, the predicate and `set followers`

**Files:** Modify `internal/characters/character.go`, `internal/usercommands/set.go`, `internal/usercommands/set_blank_lines_test.go`. Create `internal/characters/followers.go`, `internal/follow/setting.go`, `internal/usercommands/follow_setting_test.go`. Modify `internal/follow/follow.go` (lines).

- [ ] **Step 1: The failing tests** in `internal/usercommands/follow_setting_test.go`:

```go
package usercommands

import (
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/stretchr/testify/require"
)

func setFollowers(t *testing.T, uid int, word string) map[int]string {
	t.Helper()
	_, err := TryCommand("set", strings.TrimSpace("followers "+word), uid, events.CmdTyped)
	require.NoError(t, err)
	return pump(t)
}

func TestFollowersSetting_OffOnAndBare(t *testing.T) {
	alice, _, _ := followEngineScene(t)
	require.False(t, alice.Character.FollowersAreOff(), "the zero value is on")

	told := setFollowers(t, 1, "off")
	require.True(t, alice.Character.FollowersAreOff())
	require.Contains(t, told[1], "Followers toggled")
	require.Contains(t, told[1], "OFF")

	told = setFollowers(t, 1, "off")
	require.True(t, alice.Character.FollowersAreOff())
	require.Contains(t, told[1], "Followers are already") // question 1, answer A

	told = setFollowers(t, 1, "")
	require.False(t, alice.Character.FollowersAreOff(), "bare toggles")
	require.Contains(t, told[1], "ON")

	told = setFollowers(t, 1, "maybe")
	require.False(t, alice.Character.FollowersAreOff(), "an unknown word changes nothing")
	require.Contains(t, told[1], "set followers on")
}

func TestFollowersSetting_TheSetScreenShowsTheRow(t *testing.T) {
	alice, _, _ := followEngineScene(t)
	_, err := TryCommand("set", "", 1, events.CmdTyped)
	require.NoError(t, err)
	require.Contains(t, setScreenEscRE.ReplaceAllString(pump(t)[1], ""), "followers: ON")
	alice.Character.FollowersOff = true
	_, err = TryCommand("set", "", 1, events.CmdTyped)
	require.NoError(t, err)
	require.Contains(t, setScreenEscRE.ReplaceAllString(pump(t)[1], ""), "followers: OFF")
}
```

`setScreenEscRE` is the pattern `set_blank_lines_test.go` reads the set screen with (B9); read it first and, if the screen arrives through `renderedSetLines` there rather than the raw message, read it the same way. A test file may set `FollowersOff` directly; the guard in Task 5 reads production code only. Users are rebuilt for each scene (B39), so no cleanup of the setting is needed.

- [ ] **Step 2: Run and see it fail to compile** (`FollowersAreOff` undefined): `go test ./internal/usercommands/ -run TestFollowersSetting -count=1`.

- [ ] **Step 3: The field and predicate.** In `character.go`, after `ArrestPolicy` (B1):

```go
	FollowersOff     bool             `yaml:"followers_off,omitempty"` // set followers off (follow spec section 2); read only through FollowersAreOff
```

Create `internal/characters/followers.go`:

```go
package characters

// FollowersAreOff is the player's Followers setting (follow spec 1.3 step 4,
// section 2): true while `set followers off` holds everyone who walks with
// them. The one reader of FollowersOff (the fork guard pins it); every
// consumer asks this. The zero value is on, so old saves need no migration.
func (c *Character) FollowersAreOff() bool {
	return c != nil && c.FollowersOff
}
```

- [ ] **Step 4: The lines** in `internal/follow/follow.go`, beside `ShadowLostSightLine` (approved, answer 9):

```go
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
```

- [ ] **Step 5: The engine side** in a new `internal/follow/setting.go`:

```go
package follow

// setting.go: the Followers setting on the engine (spec 1.3 step 4, section
// 2). followersOff is the one gate every consumer asks; FollowersSet runs at
// the moment a player turns it off or on; PartyJoined and PartyLeaderChanged run at every
// party join and leader change (V67).

import (
	"fmt"

	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/parties"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// followersOff: leader is a player whose Followers setting is off. A mob
// leader never is.
func followersOff(leader Who) bool {
	u := leader.User()
	return u != nil && u.Character.FollowersAreOff()
}

// FollowersSet runs after `set followers` changed u's setting (spec section
// 2, "At off" and "At on"): the lines to u's party members and `follow`
// followers (players; a party member reads only the party line), and at off
// the one-room catch-ups u leads end. Companions are never held (owner,
// 2026-12-16), so nothing here touches them. No link ends either way.
func FollowersSet(u *users.UserRecord) {
	if u == nil {
		return
	}
	leader := Who{UserId: u.UserId}
	off := u.Character.FollowersAreOff()
	if off {
		dropCatchUpsLedBy(leader)
	}
	told := map[int]bool{}
	if p := parties.Get(u.UserId); p != nil && p.LeaderUserId == u.UserId {
		for _, uid := range p.GetMembers() {
			if uid == u.UserId {
				continue
			}
			if m := users.GetByUserId(uid); m != nil {
				m.SendText(messaging.CategoryGroup, partyLine(off))
				told[uid] = true
			}
		}
	}
	format := followersOnFollowLine
	if off {
		format = followersOffFollowLine
	}
	for _, w := range getFollowers(leader) {
		f := w.User()
		if f == nil || told[w.UserId] {
			continue
		}
		name := u.Character.Name
		// CategoryEmote, as every follow line to another player (B40, rule N1).
		f.SendText(messaging.CategoryEmote, messaging.CapitalizeStart(messaging.HideNames(
			fmt.Sprintf(format, `<ansi fg="username">`+name+`</ansi>`), []string{name}, readerSight(f))))
	}
}

func partyLine(off bool) string {
	if off {
		return FollowersOffPartyLine
	}
	return FollowersOnPartyLine
}

```

The party functions come in Task 4.

- [ ] **Step 6: `dropCatchUpsLedBy`** in `catchup.go`, and `dropCatchUps` calls it:

```go
// dropCatchUps removes the record of a mover who moved and every record whose
// leader moved (spec 1.5a "Dropped").
func dropCatchUps(mover Who) {
	delete(catchUps, mover)
	dropCatchUpsLedBy(mover)
}

// dropCatchUpsLedBy removes every record whose leader is leader (a move, or
// Followers off: spec 1.5a "Dropped").
func dropCatchUpsLedBy(leader Who) {
	for w, s := range catchUps {
		if s.leader == leader {
			delete(catchUps, w)
		}
	}
}
```

- [ ] **Step 7: `set followers`** in `set.go`. Add `case \`followers\`: return cmdSetFollowers(user, args)` after `screenreader`. Add the shared parser and move `cmdSetScreenReader` onto it:

```go
// parseOnOff reads a setting's on/off word (V45): none toggles current, `on`
// and `off` set it. ok is false for any other word; the caller refuses it.
func parseOnOff(args []string, current bool) (want bool, ok bool) {
	if len(args) == 0 {
		return !current, true
	}
	switch args[0] {
	case `on`:
		return true, true
	case `off`:
		return false, true
	}
	return current, false
}

// cmdSetFollowers sets the character's Followers setting (follow spec
// section 2): `on` or `off`, or no word to toggle. The one writer of
// FollowersOff. The engine sends the lines to followers and party and
// settles the catch-ups (follow.FollowersSet).
func cmdSetFollowers(user *users.UserRecord, args []string) (bool, error) {
	on := !user.Character.FollowersAreOff()
	want, ok := parseOnOff(args, on)
	if !ok {
		user.SendText(messaging.CategoryRefusal, `Type <ansi fg="command">set followers on</ansi> or <ansi fg="command">set followers off</ansi>.`)
		return true, nil
	}
	state := `OFF`
	if want {
		state = `ON`
	}
	if want == on {
		user.SendText(messaging.CategorySystem, `Followers are already <ansi fg="red">`+state+`</ansi>.`)
		return true, nil
	}
	user.Character.FollowersOff = !want
	user.SendText(messaging.CategorySystem, `Followers toggled <ansi fg="red">`+state+`</ansi>.`)
	follow.FollowersSet(user)
	events.AddToQueue(events.UserSettingChanged{UserId: user.UserId, Name: `followers`})
	return true, nil
}
```

In `cmdSetScreenReader`, replace the inline `want := ...` / `switch` (B6) with `want, ok := parseOnOff(args, user.ScreenReader)` and `if !ok { <the existing refusal>; return true, nil }`; nothing else in it changes. `set.go` imports `internal/follow` if it does not already (check for an import cycle with `go build`; `usercommands/follow.go` already imports it).

- [ ] **Step 8: The status row.** In `displaySetStatus`, after `boolSetting(\`tips\`)`: `row(\`followers\`, onOff(!user.Character.FollowersAreOff()))`. Add `"followers: ON"` to the rows `TestSetScreens_LaidOutRowsWithNoStops` expects, in the order the screen prints them (read the test first).

- [ ] **Step 9: Run** `go test ./internal/usercommands/ -run 'TestFollowersSetting|TestSetScreen' -count=1` (pass), then `go build ./...`.

- [ ] **Step 10: Mutation proofs.** (a) make `parseOnOff` return `!current, true` for every word: `_OffOnAndBare` fails; (b) drop the status row: `_TheSetScreenShowsTheRow` fails; (c) make `FollowersAreOff` return false: `_OffOnAndBare` fails. Undo each by its exact line.

- [ ] **Step 11: Commit** (named paths): `feat(follow): set followers, the setting and its one predicate`.

## Task 2: The gate at every engine consumer, and the lines at off and on

**Files:** Modify `internal/follow/step.go`, `catchup.go`. Tests in `internal/usercommands/follow_setting_test.go` and new `internal/hooks/companion_followers_off_test.go`.

- [ ] **Step 1: The failing tests (party and `follow`)** in `follow_setting_test.go`. Alice 1 leads; each test turns Alice's setting with `setFollowers` (so the lines are real):

```go
func TestFollowersOff_APartyMemberAndAFollowerStayAndKeepTheLink(t *testing.T) {
	alice, bob, cad := followEngineScene(t)
	joinParty(t, 1, 2)
	startFollowing(t, cad, "aliceia")
	told := setFollowers(t, 1, "off")
	require.Contains(t, told[2], follow.FollowersOffPartyLine)
	require.Contains(t, told[3], "has turned followers off. You stay put when they leave.")

	walk(t, alice, "north")
	require.Equal(t, 2, alice.Character.RoomId)
	require.Equal(t, 1, bob.Character.RoomId, "the party member stays")
	require.Equal(t, 1, cad.Character.RoomId, "the follower stays")
	_, k, ok := follow.LeaderOf(follow.Who{UserId: 2})
	require.True(t, ok)
	require.Equal(t, follow.KindParty, k, "membership never ended")
	_, k, ok = follow.LeaderOf(follow.Who{UserId: 3})
	require.True(t, ok)
	require.Equal(t, follow.KindFollow, k, "the follow never ended")

	walk(t, alice, "south") // back to room 1, where both wait
	told = setFollowers(t, 1, "on")
	require.Contains(t, told[2], follow.FollowersOnPartyLine)
	require.Contains(t, told[3], "has turned followers on. You walk with them again.")
	walk(t, alice, "north")
	require.Equal(t, 2, bob.Character.RoomId)
	require.Equal(t, 2, cad.Character.RoomId)
}

func TestFollowersOff_AFollowerInTheLeadersPartyReadsOneLine(t *testing.T) {
	followEngineScene(t)
	// Follow first, then join: `follow` refuses a party member who already
	// walks with the leader (alreadyFollows), so the follow link must exist
	// before the party does.
	follow.StartFollowForTest(follow.Who{UserId: 1}, follow.Who{UserId: 2})
	joinParty(t, 1, 2)
	_, k, ok := follow.LeaderOf(follow.Who{UserId: 2})
	require.True(t, ok)
	require.NotZero(t, k, "fixture: Bob is linked")
	told := setFollowers(t, 1, "off")
	require.Equal(t, 1, strings.Count(told[2], "You stay put when they leave."), "%q", told[2])
	require.Contains(t, told[2], follow.FollowersOffPartyLine, "the party line is the one he reads")
}

// Section 2 row 1 covers mob `follow` followers too.
func TestFollowersOff_AMobFollowerStaysAndKeepsTheLink(t *testing.T) {
	alice, _, _ := followEngineScene(t)
	m := mobs.GetInstance(100) // placed as follow_engine_test.go:450-453 does
	require.NotNil(t, m)
	m.Character.RoomId = 1
	rooms.LoadRoom(1).AddMob(100)
	mw := follow.Who{MobInstanceId: 100}
	follow.StartFollowForTest(follow.Who{UserId: 1}, mw)
	setFollowers(t, 1, "off")
	walk(t, alice, "north")
	require.Equal(t, 1, m.Character.RoomId, "the mob follower stays")
	leader, k, ok := follow.LeaderOf(mw)
	require.True(t, ok)
	require.Equal(t, follow.Who{UserId: 1}, leader)
	require.Equal(t, follow.KindFollow, k, "the follow never ended")
}

// A step dispatched while on and refused after off keeps no catch-up record
// (keepCatchUp is gated), so the follower does not go after the leader when
// the refusal lifts.
func TestFollowersOff_AStepRefusedAfterOffKeepsNoCatchUp(t *testing.T) {
	for _, viaParty := range []bool{false, true} {
		alice, bob, _ := followEngineScene(t)
		linkBob(t, bob, viaParty)
		fight(t, bob) // refused with "You can't move while fighting." (follow_engine_test.go:650)
		_, err := TryCommand("north", "", alice.UserId, events.CmdTyped)
		require.NoError(t, err)
		for _, e := range events.DrainQueuedByTypeForTest(events.RoomChange{}.Type()) {
			events.DoListeners(e)
		}
		require.True(t, follow.HasPendingStepForTest(follow.Who{UserId: 2}), "fixture: party=%v: Bob's step is queued", viaParty)
		_, err = TryCommand("set", "followers off", alice.UserId, events.CmdTyped)
		require.NoError(t, err)
		pump(t) // Bob's queued step runs and is refused
		require.False(t, follow.HasCatchUpForTest(follow.Who{UserId: 2}), "party=%v", viaParty)
		fightOver(t, bob)
		pump(t)
		require.Equal(t, 1, bob.Character.RoomId, "party=%v: he stays", viaParty)
	}
}

func TestFollowersOff_ACharmedHelperStays(t *testing.T) {
	alice, _, _ := followEngineScene(t)
	helper := hireHelper(t, alice)
	setFollowers(t, 1, "off")
	walk(t, alice, "north")
	require.Equal(t, 1, helper.Character.RoomId)
	setFollowers(t, 1, "on")
	walk(t, alice, "south")
	walk(t, alice, "north")
	require.Equal(t, 2, helper.Character.RoomId, "it walks again from the same room")
}

func TestFollowersOff_DropsAOneRoomCatchUpTheLeaderLeads(t *testing.T) {
	// A one-room catch-up record Alice leads (spec 1.5a) is dropped at off.
	alice, bob, _ := followEngineScene(t)
	joinParty(t, 1, 2)
	_ = alice
	follow.SetCatchUpForTest(follow.Who{UserId: 2}, follow.Who{UserId: 1}, follow.KindParty, 1, 2)
	setFollowers(t, 1, "off")
	require.False(t, follow.HasCatchUpForTest(follow.Who{UserId: 2}))
	_ = bob
}
```

If `SetCatchUpForTest` does not exist (`who.go:154-211` lists the seams, B: `HasCatchUpForTest` exists), add it to `who.go` beside `SetPendingForTest`: it writes `catchUps[w] = step{leader: leader, kind: k, fromRoom: from, toRoom: to}`. Read how the existing catch-up tests build a record first (`catchup_test.go:65` `helperScene`); if they reach one through real play, build it that way instead and skip the seam.

- [ ] **Step 2: The companion tests (they must pass as is)** in `internal/hooks/companion_followers_off_test.go` (package `hooks`). Turn the Owner's setting with the real command: `usercommands.TryCommand("set", "followers off", owner.UserId, events.CmdTyped)` then `pumpCompanions(t)`.

```go
func ownerSetsFollowers(t *testing.T, owner *users.UserRecord, word string) {
	t.Helper()
	_, err := usercommands.TryCommand("set", "followers "+word, owner.UserId, events.CmdTyped)
	require.NoError(t, err)
	pumpCompanions(t)
}

// Followers off never holds a companion (owner, 2026-12-16, plan review:
// "B"). Each test turns the Owner's setting off first and checks the
// companion does exactly what it does today.

// A walk steps the companion.
func TestFollowersOff_ACompanionStillWalksWithItsOwner(t *testing.T) {
	owner, wolf := companionTrackScene(t)
	ownerSetsFollowers(t, owner, "off")
	ownerWalks(t, owner, "east")
	requireWolfOnlyIn(t, wolf, 2)
}

// A recall carries it with today's lines.
func TestFollowersOff_ARecallStillCarriesTheCompanion(t *testing.T) {
	watcher := users.NewTestUser(3, "watch", "Watcher", 9003)
	owner, wolf := companionTrackScene(t, watcher)
	ownerSetsFollowers(t, owner, "off")
	owner.Character.SetMiscData("fold-anchor-room", 3)
	drainPlain(owner.UserId)
	drainPlain(watcher.UserId)
	require.True(t, resolveFoldRecall(actions.NewUserActorInRoom(owner, rooms.LoadRoom(1))))
	pumpCompanions(t)
	requireCarriedWithTodaysLines(t, owner, watcher, wolf, 3)
}

// A companion elsewhere still catches up after a walk, and rejoins.
func TestFollowersOff_AnAwayCompanionStillCatchesUp(t *testing.T) {
	owner, wolf := companionTrackScene(t)
	placeWolf(t, wolf, 3)
	ownerSetsFollowers(t, owner, "off")
	ownerWalks(t, owner, "east")
	require.True(t, follow.HasTrackForTest(wolfWho), "the catch-up starts")
	for range rejoinWait() + 1 {
		companionRound(t)
	}
	requireWolfOnlyIn(t, wolf, 2)
}

// Turning it off or on says nothing about companions and leaves a running
// catch-up alone.
func TestFollowersOff_TheSwitchLeavesACompanionsCatchUpAlone(t *testing.T) {
	owner, wolf := companionTrackScene(t)
	placeWolf(t, wolf, 3)
	follow.StartTrackForTest(follow.Who{UserId: owner.UserId}, wolf)
	drainPlain(owner.UserId)
	ownerSetsFollowers(t, owner, "off")
	require.True(t, follow.HasTrackForTest(wolfWho))
	got := drainPlain(owner.UserId)
	require.Equal(t, 0, countContaining(got, "companions"), "%v", got)
}
```

Check each helper's real signature before use (`StartTrackForTest(owner Who, m *mobs.Mob)`, `who.go:193`; `wolfWho` is a package var in `companion_follow_test.go`; verify). These four pass before and after the change; they are the regression net for the ruling, and Task 5's guard keeps the gate out of the companion code. Prove each can fail with the mutations in Step 6.

- [ ] **Step 3: Run; the party, `follow` and helper tests fail** (the setting holds no one yet, though Task 1's `FollowersSet` already sends the lines and drops one-room records, so those assertions may pass); the four companion tests pass: `go test ./internal/usercommands/ ./internal/hooks/ -run 'TestFollowersO' -count=1`. Record which fail.

- [ ] **Step 4: The gate at each consumer.**

`step.go`, the walk branch (B13): before the loop `off := followersOff(mover)`; in the loop after the `steppedKinds` check:

```go
			// Followers off holds party members, `follow` followers and
			// charmed helpers (spec section 2). Never a companion (owner,
			// 2026-12-16: "B"), and not a hidden shadower until F3c tells
			// a sensed one from an unsensed one.
			if off && f.Kind != KindCompanion && f.Kind != KindShadow {
				continue
			}
```

The flee branch steps companions only and is not touched.

`catchup.go`:
- `keepCatchUp`: after the companion branch (which goes to `startTrack` and returns, untouched), `if followersOff(s.leader) { return }` (no one-room record under off).
- `tryCatchUp`: after the rooms check, `if followersOff(s.leader) { delete(catchUps, w); return } // defence in depth: FollowersSet dropped these records`.

`track.go` is not touched.

- [ ] **Step 5: Run** the Task 2 tests and the whole `internal/follow`, `internal/hooks`, `internal/usercommands` packages: all pass.

- [ ] **Step 6: Mutation proofs**, each failing a named test, each undone by its exact line: remove the walk-branch gate (`_APartyMemberAndAFollowerStay...`, `_ACharmedHelperStays`, `_AMobFollowerStaysAndKeepsTheLink`); drop `f.Kind != KindCompanion` from it (`_ACompanionStillWalksWithItsOwner`); narrow it to `f.Who.UserId > 0` (`_AMobFollowerStaysAndKeepsTheLink`); put `if followersOff(owner) { return }` at the top of `carryCompanions` (`_ARecallStillCarriesTheCompanion`), of `startTrack` (`_AnAwayCompanionStillCatchesUp`), and `endTracksOf(leader)` in `FollowersSet` (`_TheSwitchLeavesACompanionsCatchUpAlone`); move the `keepCatchUp` gate above the companion branch and check the companion tests still pass while `_AStepRefusedAfterOffKeepsNoCatchUp` does too, then remove the gate (`_AStepRefusedAfterOffKeepsNoCatchUp` fails); remove `dropCatchUpsLedBy` from `FollowersSet` (`_DropsAOneRoomCatchUp...`); remove the `told` check (`_AFollowerInTheLeadersPartyReadsOneLine`).

- [ ] **Step 7: Commit:** `feat(follow): Followers off holds party, followers and helpers; never companions`.

## Task 3: A new `follow` is refused

**Files:** Modify `internal/follow/follow.go`. Tests in `follow_setting_test.go`.

- [ ] **Step 1: The failing tests:**

```go
func TestFollowersOff_ANewFollowIsRefused(t *testing.T) {
	alice, bob, _ := followEngineScene(t)
	setFollowers(t, 1, "off")
	_, err := TryCommand("follow", "aliceia", bob.UserId, events.CmdTyped)
	require.NoError(t, err)
	told := pump(t)
	require.Contains(t, told[2], "isn't taking followers right now.")
	_, _, ok := follow.LeaderOf(follow.Who{UserId: 2})
	require.False(t, ok, "no follow started")
	_ = alice
}

func TestFollowersOff_AnExistingFollowerIsToldItIsAlreadyFollowing(t *testing.T) {
	_, bob, _ := followEngineScene(t)
	startFollowing(t, bob, "aliceia")
	setFollowers(t, 1, "off")
	_, err := TryCommand("follow", "aliceia", bob.UserId, events.CmdTyped)
	require.NoError(t, err)
	require.Contains(t, pump(t)[2], "You're already following")
}

func TestFollowersOff_AMobFollowIsRefusedSilently(t *testing.T) {
	alice, _, _ := followEngineScene(t)
	setFollowers(t, 1, "off")
	m := mobs.GetInstance(100) // seeded by seedAllRegistries, placed as follow_engine_test.go:450-453 does
	require.NotNil(t, m)
	m.Character.RoomId = 1
	rooms.LoadRoom(1).AddMob(100)
	_, err := mobcommands.TryCommand("follow", "aliceia", m.InstanceId)
	require.NoError(t, err)
	told := pump(t)
	_, _, ok := follow.LeaderOf(follow.Who{MobInstanceId: m.InstanceId})
	require.False(t, ok)
	require.NotContains(t, told[1], "is following you")
	_ = alice
}
```

Mob 100 is the same mob the rooted-mob test at `follow_engine_test.go:450` follows with.

- [ ] **Step 2: Run; they fail.**

- [ ] **Step 3: The refusals.** In `FollowUser`, after the "already following" block (B25) and before `// Default behavior is follow`:

```go
	// Followers off refuses a new follow (spec section 2); the target's
	// name hidden at the follower's sight.
	if followersOff(followCommandTarget) {
		if targetUser := followCommandTarget.User(); targetUser != nil {
			name := targetUser.Character.Name
			user.SendText(messaging.CategoryRefusal, messaging.CapitalizeStart(messaging.HideNames(
				fmt.Sprintf(followersRefusedLine, `<ansi fg="username">`+name+`</ansi>`), []string{name}, followerSight)))
		}
		return true, nil
	}
```

In `FollowMob`, before `mob.Path.Clear()` (B26): `if followersOff(followCommandTarget) { return true, nil } // refused silently (section 2)`.

- [ ] **Step 4: Run; pass.** Mutation proofs: remove each refusal; its test fails. Move the player refusal before the "already following" block: `_AnExistingFollowerIsToldItIsAlreadyFollowing` fails.

- [ ] **Step 5: Commit:** `feat(follow): Followers off refuses a new follow`.

## Task 4: Party lines at a join or a new leader

**Files:** Modify `internal/follow/setting.go`, `internal/usercommands/party.go`, `internal/hooks/PlayerDespawn_HandleLeave.go`. Tests in `follow_setting_test.go` (the logout site in `internal/hooks`).

- [ ] **Step 1: `PartyJoined` and `PartyLeaderChanged`** in `setting.go` (spec section 2, "Joins and new leaders"; V67). `parties` cannot call up into `internal/follow`, so each site calls one of these itself.

```go
// PartyJoined runs after uid joined p: the joiner reads the off line when the
// leader has Followers off (their walking changed: they now stay put).
func PartyJoined(p *parties.Party, uid int) {
	if p == nil || p.LeaderUserId == 0 || uid == p.LeaderUserId {
		return
	}
	if followersOff(Who{UserId: p.LeaderUserId}) {
		if u := users.GetByUserId(uid); u != nil {
			u.SendText(messaging.CategoryGroup, FollowersOffPartyLine)
		}
	}
}

// PartyLeaderChanged runs after p's leader changed from oldLeaderId (a
// promotion, the leader leaving or kicked, the leader's logout). When the
// old and new leader's settings differ, every member but the two leaders
// reads the new leader's line. The old leader, if still a member, is treated
// as a joiner: they read the off line when the new leader has Followers off.
// An old leader no longer loaded counts as on.
func PartyLeaderChanged(p *parties.Party, oldLeaderId int) {
	if p == nil || p.LeaderUserId == 0 || p.LeaderUserId == oldLeaderId {
		return
	}
	newOff := followersOff(Who{UserId: p.LeaderUserId})
	if newOff != followersOff(Who{UserId: oldLeaderId}) {
		for _, uid := range p.GetMembers() {
			if uid == p.LeaderUserId || uid == oldLeaderId {
				continue
			}
			if u := users.GetByUserId(uid); u != nil {
				u.SendText(messaging.CategoryGroup, partyLine(newOff))
			}
		}
	}
	if p.IsMember(oldLeaderId) {
		PartyJoined(p, oldLeaderId)
	}
}
```

Read `parties.Party` for the real membership method (`IsMember` is used by `LeaderOf`, kinds.go; confirm its signature).

- [ ] **Step 2: The failing tests**, one per site, each with the deciding leader's setting off and on, and a no-line case. Drive the real commands (`party invite`, `party accept`, `party promote`, `party leave`, `party kick`); read `party.go` first for each subcommand's exact words, its argument (a name) and the invite flow, and adjust the `partyCmd` arguments below to match. Names in the scene: Alice `Aliceia` (user 1), Bob `Bobrick` (user 2), Cad `Cadwyn` (user 3).

```go
func partyCmd(t *testing.T, uid int, rest string) map[int]string {
	t.Helper()
	_, err := TryCommand("party", rest, uid, events.CmdTyped)
	require.NoError(t, err)
	return pump(t)
}

// noFollowersLine: no player read either party line.
func noFollowersLine(t *testing.T, told map[int]string) {
	t.Helper()
	for id, s := range told {
		require.NotContains(t, s, follow.FollowersOffPartyLine, "player %d", id)
		require.NotContains(t, s, follow.FollowersOnPartyLine, "player %d", id)
	}
}

func TestFollowersOff_AJoinUnderAnOffLeaderReadsTheOffLine(t *testing.T) {
	followEngineScene(t)
	joinParty(t, 1, 2)
	setFollowers(t, 1, "off")
	partyCmd(t, 1, "invite cadwyn")
	told := partyCmd(t, 3, "accept")
	require.Contains(t, told[3], follow.FollowersOffPartyLine)
	require.NotContains(t, told[2], follow.FollowersOffPartyLine, "Bob's walking did not change")
}

func TestFollowersOff_AJoinUnderAnOnLeaderReadsNoLine(t *testing.T) {
	followEngineScene(t)
	joinParty(t, 1, 2)
	partyCmd(t, 1, "invite cadwyn")
	noFollowersLine(t, partyCmd(t, 3, "accept"))
}

// Every leader-change site (V67) x old leader's setting x new leader's
// setting (spec 4.2 F3: "each with the leader's setting on and off and no
// line when walking does not change"). Alice (1) leads Bob (2) and Cadwyn
// (3); Bob becomes leader at every site. Cadwyn is the member who reads
// the new leader's line; Alice, when she stays in the party (promote), is
// the old leader and is treated as a joiner.
func TestFollowersOff_PartyLinesAtALeaderChange(t *testing.T) {
	sites := []struct {
		name       string
		act        func(t *testing.T) map[int]string
		aliceStays bool
	}{
		{"promote", func(t *testing.T) map[int]string { return partyCmd(t, 1, "promote bobrick") }, true},
		{"leader leave", func(t *testing.T) map[int]string { return partyCmd(t, 1, "leave") }, false},
		{"self kick", func(t *testing.T) map[int]string { return partyCmd(t, 1, "kick aliceia") }, false},
	}
	for _, site := range sites {
		for _, aliceOff := range []bool{false, true} {
			for _, bobOff := range []bool{false, true} {
				name := fmt.Sprintf("%s alice off=%v bob off=%v", site.name, aliceOff, bobOff)
				followEngineScene(t)
				joinParty(t, 1, 2, 3)
				if aliceOff {
					setFollowers(t, 1, "off")
				}
				if bobOff {
					setFollowers(t, 2, "off")
				}
				told := site.act(t)
				require.Equal(t, 2, parties.Get(3).LeaderUserId, "fixture: %s: Bob leads", name)
				switch {
				case aliceOff == bobOff:
					require.NotContains(t, told[3], follow.FollowersOffPartyLine, name)
					require.NotContains(t, told[3], follow.FollowersOnPartyLine, name)
				case bobOff:
					require.Contains(t, told[3], follow.FollowersOffPartyLine, name)
				default:
					require.Contains(t, told[3], follow.FollowersOnPartyLine, name)
				}
				require.NotContains(t, told[2], follow.FollowersOffPartyLine, "%s: the new leader reads none", name)
				require.NotContains(t, told[2], follow.FollowersOnPartyLine, "%s: the new leader reads none", name)
				if site.aliceStays && bobOff {
					require.Equal(t, 1, strings.Count(told[1], follow.FollowersOffPartyLine), "%s: the old leader, now a member, stays put: one line", name)
				} else {
					require.NotContains(t, told[1], follow.FollowersOffPartyLine, name)
					require.NotContains(t, told[1], follow.FollowersOnPartyLine, name)
				}
			}
		}
	}
}

func TestFollowersOff_KickingAMemberReadsNoLine(t *testing.T) {
	followEngineScene(t)
	joinParty(t, 1, 2, 3)
	setFollowers(t, 1, "off")
	noFollowersLine(t, partyCmd(t, 1, "kick cadwyn"))
}
```

`followEngineScene` disbands parties 1-3 and rebuilds users per call (B39), so one test may build the scene once per case. Which member becomes leader at each site: `party leave` promotes before `Leave` (party.go:499-547, the first online member) and `Party.Leave` promotes "the first other id" (parties.go:267-279); with `joinParty(t, 1, 2, 3)` both should pick Bob. Confirm by reading both; the fixture assertion fails loudly if not. In `internal/hooks`, add `TestFollowersOff_ALeaderLogoutSendsThePartyLine`, the same matrix (Alice off and on, Bob off and on) for the logout site: queue `events.PlayerDespawn{UserId: 1}` and run it through the registered listeners as the existing PlayerDespawn tests do (grep `PlayerDespawn{` in `internal/hooks/*_test.go`, e.g. `companion_follow_test.go:877`, and copy that setup).

- [ ] **Step 3: Run; they fail.**

- [ ] **Step 4: The sites** (B27, B28):
- `cmdPartyAccept`: after `dispatchPartyEvent(currentParty, \`joined\`)`: `follow.PartyJoined(currentParty, user.UserId)`.
- The leader's `party leave`: after `currentParty.Leave(user.UserId)` at :547: `follow.PartyLeaderChanged(currentParty, user.UserId)`.
- Kick: `oldLeader := currentParty.LeaderUserId` before `currentParty.Leave(kickUserId)`; after it, `follow.PartyLeaderChanged(currentParty, oldLeader)` (a member's kick changes no leader and returns at once).
- Promote: after `currentParty.LeaderUserId = promoteUserId` and its lines: `follow.PartyLeaderChanged(currentParty, user.UserId)`.
- `HandleLeave`: `oldLeader := currentParty.LeaderUserId` before `Leave(evt.UserId)`; after: `follow.PartyLeaderChanged(currentParty, oldLeader)`.

A party disbanded by the leave is handled by the nil and zero-leader checks: read `Party.Leave` (parties.go:267-279) and confirm what `LeaderUserId` is after the last member leaves.

- [ ] **Step 5: Run; pass.** Mutation proofs: drop each site's call (its cases fail); make the member loop run when the settings agree (the `aliceOff == bobOff` cases fail); drop the old-leader `PartyJoined` call (the promote `bobOff` cases fail); drop the `uid == oldLeaderId` skip (the promote `alice on, bob off` case reads the line twice and its count assertion fails).

- [ ] **Step 6: Commit:** `feat(follow): party lines when a join or a new leader changes who walks`.

## Task 5: Guards

**Files:** Modify `internal/guards/follow_fork_guard_test.go`.

- [ ] **Step 1: The field has one reader and one writer.**

```go
// Followers off (spec 1.3 step 4, 4.3): FollowersOff is read only by
// characters.FollowersAreOff and written only by `set followers`. Every
// consumer asks the predicate.
func TestFollowFork_FollowersOffHasOneReaderAndOneWriter(t *testing.T) {
	field := regexp.MustCompile(`\.FollowersOff\b`)
	for _, probe := range []string{"c.FollowersOff", "user.Character.FollowersOff = !want"} {
		if !field.MatchString(probe) {
			t.Fatalf("probe: the field pattern cannot match %q", probe)
		}
	}
	allowed := map[string]bool{
		"internal/characters/followers.go": true,
		"internal/usercommands/set.go":     true,
	}
	seen := map[string]bool{}
	shadowGuardWalk(t, func(rel, code string) {
		if !field.MatchString(code) {
			return
		}
		if allowed[rel] {
			seen[rel] = true
			return
		}
		t.Errorf("%s touches FollowersOff; ask FollowersAreOff (the set command alone writes it)", rel)
	})
	for rel := range allowed {
		if !seen[rel] {
			t.Errorf("%s no longer touches FollowersOff: the pin is stale", rel)
		}
	}
}
```

Confirm `shadowGuardWalk` covers `internal/characters` (it walks `internal/` and `modules/`, B31) and that the struct field declaration in `character.go` (`FollowersOff bool`) does not match `\.FollowersOff\b` (it has no dot); if the walk yields `rel` with backslashes on Windows, use what the other tests compare against.

- [ ] **Step 2: Every consumer asks the gate, and no companion code does.** An AST check in the style of `OneCarryAndOneCatchUpStart` (:523), over `internal/follow`:
  - the bodies of `keepCatchUp`, `tryCatchUp`, `stepAfter`, `FollowUser` and `FollowMob` each contain a call `followersOff(...)`, and the body of `followersOff` contains a call `.FollowersAreOff()`;
  - no function in `track.go` (`startTrack`, `carryCompanions`, `RejoinCompanions`, `sweepTracks`, `trackAwayCompanions`, `SweptAway` and the rest) contains a call `followersOff(...)` or `.FollowersAreOff()`: Followers off never holds a companion (owner, 2026-12-16, plan review: "B").

  A fault names the function. Probes: a source string `func startTrack() {}` checked as a consumer must fault, and `func carryCompanions() { followersOff(w) }` checked as companion code must fault.

- [ ] **Step 2b: Every party join and leader change calls the engine** (Plan CAR A-011). In production Go under `internal/` and `modules/` outside `internal/parties`, a function whose body calls `.AcceptInvite(` must call `follow.PartyJoined(`, and one whose body calls a party's `.Leave(` or assigns `.LeaderUserId =` must call `follow.PartyLeaderChanged(`. Today's sites are `cmdPartyAccept`, the `party leave` and `kick` handlers, `cmdPartyPromote` and `HandleLeave`; read `party.go` for the handler names and confirm a `.Leave(` match there is a party's (the guild registry's `.Leave` at `guilds/registry.go:259` is not: scope the check to receivers of type `*parties.Party`, or list the guild site as allowed with its reason). Probe: a source string with `p.LeaderUserId = 2` and no call must fault.

- [ ] **Step 3: Run** `go test ./internal/guards/ -run TestFollowFork -count=1`; pass. Prove each can fail: add `_ = c.FollowersOff` to `internal/follow/setting.go` (the first fails); remove the gate from `keepCatchUp`, then separately add `if followersOff(owner) { return }` to `carryCompanions` (the second fails each time); remove the `PartyLeaderChanged` call from the promote handler (the third fails). Undo each by its exact lines.

- [ ] **Step 4: Commit:** `test(guards): Followers off has one predicate and every consumer asks it`.

## Task 6: Help, docs, gates, review, PR

- [ ] **Step 1: Help** (80 columns, no dashes; `help_party_follow_test.go` must still pass).

`set.template`, after the screenreader entry (B32), aligned as it is:

```
  <ansi fg="command">set followers <on|off></ansi>  Off: your party and your followers stay
                            where they are when you walk, and no one new
                            can follow you. Your companions still come
                            with you. On: they walk with you again.
```

`follow.template`: one line: "If they have turned followers off, you stay put when they walk, and a new follow is refused." `party.template`: "If your leader turns followers off, you stay where you are when they walk until they turn it back on." Place each beside the text about walking with the leader.

- [ ] **Step 2: Docs.** `internal/follow/context.md` (a Followers section: `setting.go`, the gate and its consumers, companions never held and the guard that keeps it so, `FollowersSet`, `PartyJoined`, `PartyLeaderChanged`, `dropCatchUpsLedBy`); `internal/characters/context.md` (`FollowersOff`, `FollowersAreOff`); `internal/usercommands/context.md` (`set followers`, `parseOnOff`); `docs/README.md` rows for `internal/characters/followers.go`, `internal/follow/setting.go`, the two new test files, and this plan (already added with the plan). `docs/PATCH_NOTES.md`, a 2026-12-16 follow entry (or today's date at build), player-facing, no numbers:
  - "New setting: set followers off. Your party and your followers stay where they are when you walk, and no one new can follow you. Your companions still come with you. Set followers on and the others walk with you again."

- [ ] **Step 3: Gates.** `gofmt -l internal/ modules/` (empty), `go build ./...`, `go vet ./...`, `bash tools/lint.sh` (0 issues), `go test ./... -count=1` (no failures), the boot check on private ports (exit 124, 0 panics, 1 Server Ready).

- [ ] **Step 4: Commit, CAR, PR.** Commit the docs. Skeptics CAR on `origin/master..HEAD` with this plan and the spec as rules; verify each finding; fix; log the run in field-feedback; keep the report beside this plan. PR "feat(follow): F3b, the Followers setting" with "Part of #779". Before merge: the owner's hands-on test below.

---

## Hands-on test (owner, before merge)

Two new characters (`new`, easy names, for example Ann and Bea), two browser tabs. Both start at The Awakening Pool (room 5200). Rooms nearby can be dim: if a line says you can't see where someone went, test by day.

1. Ann: `party invite bea`. Bea: `party accept`. Ann: `east`. Bea arrives with Ann. Ann: `west` (both back at the Pool).
2. Ann: `set followers off`. Ann reads "Followers toggled OFF.". Bea reads "Your party leader has turned followers off. You stay put when they leave."
3. Ann: `set`. The list shows `followers: OFF`.
4. Ann: `east`. Bea stays at the Pool. Ann: `west`.
5. Ann: `set followers on`. Bea reads "Your party leader has turned followers on. You walk with them again." Ann: `east`; Bea arrives with Ann. Ann: `west`.
6. Bea: `party leave`. Ann: `set followers off`. Bea: `follow ann`. Bea reads "Ann isn't taking followers right now."
7. Ann: `set followers`. Ann reads "Followers toggled ON.". Bea: `follow ann`; Ann: `east`; Bea follows.
8. Ann: `set followers off`. Bea reads "Ann has turned followers off. You stay put when they leave." Ann: `west`; Bea stays.
9. Ann: `set followers off` again: answer 1's line.
10. Ann: `party invite bea` (as run 2026-12-16, before answer 4: Bea read no "stay put" line at accept). Since answer 4: Ann reads "Your followers are OFF: your party stays put when you leave." at the invite, and Bea reads "Your party leader has turned followers off. You stay put when they leave." at `party accept`. Bea: `set followers off`. Ann: `party promote bea`. Bea reads "Your followers are OFF: your party stays put when you leave." Bea: `east`; Ann stays at the Pool.

That companions still come along is tested headless only (owner, 2026-12-16).
