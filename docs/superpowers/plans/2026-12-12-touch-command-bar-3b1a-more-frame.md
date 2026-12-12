# Touch 3b-1a: More opens, with Help and Stealth; Hint forward; Look around (implementation plan)

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development
> (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use
> checkbox (`- [ ]`) syntax for tracking.

**Goal:** More opens a level of groups. This plan builds two of them: Help (Hint, Help) and
Stealth (Sneak, Shadow with a pick of who, Hood or Unhood). The player command `tutorial` is
removed (owner 2026-12-12).
Asleep, More's level holds only the groups that read nothing of the room. A player with an
active quest, or a newcomer who has no quest yet, gets Hint brought forward: Interact's last
item upright, row 5's first cell sideways. Look's long press gains Look around, which opens
Scan and Track.

**Status:** approved by the owner 2026-12-12 ("Other than that, lgtm", with the start-question
line added as Task 2 Step 6a). Build subagent-driven. History: drafted 2026-12-12, revised after the skeptics plan review (same
day, report in `skeptics-reviews/`), then for the owner's answer on `tutorial` (2026-12-12,
asked "Tutorial in a fight: keep or hide?" and "refuse it in The Void?"): "I'd just remove the
command entirely. we don't need it" and "Same".

**Spec:** `docs/superpowers/specs/2026-12-09-touch-3b-more-items-design.md`, section 2 and the
3b-1 lines of section 6, approved 2026-12-09. The owner split plan 3b-1 in two on 2026-12-12
("two slice sgtm"): this plan (3b-1a) is the More frame and the groups that read only the
player; 3b-1b is Companions, Recover and People. Spec 3
(`2026-11-27-touch-command-bar-design.md`) D7, D8, D24, P8, P24, P25, R10, R16, R22. Issue #779.

**Architecture:** `buttons` learns More's group keys and the asleep rule (`moreGroupShown`),
applied in `levelNow` for the More role the way `cellShown` hides Interact (R22): the layout
decides, not each provider. A new provider `touch_more.go` fills the More role from a table of
groups; whether a fight offers an item is read from the command registry
(`AllowedInCombat`), never copied. Two existing rules become one helper each, called by both
the command and the deck: "an active quest" (`Character.HasActiveQuest`, from `Hint`) and "the
worn lantern's hood" (`lanternHood`, from `Hood`/`Unhood`). The `tutorial` command, its help
page and its mentions are deleted, as plan 3c deleted `suicide` (O23). Hint's shortcut is one placement function
(`hintPlace`) that Interact's last item and a row 5 provider both read. Look's long level gains
a first item that opens Scan and Track.

**Tech stack:** Go (internal/buttons, internal/characters, internal/usercommands,
internal/guards), YAML (coverage), Go tests, the touch golden record.

**Worktree:** `C:\Users\Calabe Davis\workspace\worktrees\DOGMud-touch-3b1a`, branch
`feat/touch-3b1a-more`, off master `8f5d62ce3`.

## Facts verified against source (master `8f5d62ce3`, 2026-12-12)

| # | Fact | Source |
|---|---|---|
| H1 | No provider fills the More role; `RoleMore` is used only in `layout.go` and in buttons tests that register a `FuncProvider` with `RegisterForTest` | `grep -rn RoleMore internal` |
| H2 | `Provider` is `Slot`, `Kind`, `Face`, `Line`, `Level`; `Register` panics on a second provider for a slot; every label passes `plainLabels` | `internal/buttons/provider.go:139-160, 236-247` |
| H3 | `Item` fields: `Key`, `Label`, `Aria`, `Icon`, `Item`, `Dim`, `Warn`, `Home`, `Kind`, `Ref`, `Need`, `Line`, `Opens`, `Sub`, `LongSub`, `Holds`. A `HomeShortcut` item needs a `Kind` from `ShortcutKinds`; any other item takes none (`checkItem`) | `provider.go:46-86, 293-317` |
| H4 | `ShortcutKinds` already holds `hint`; `shortcut-1` and `shortcut-2` take any kind from it; no provider fills either today | `internal/buttons/layout.go:84-95`; `grep -rn CellShortcut1 internal` (layout only) |
| H5 | `cellShown`: More shows free, asleep and in a fight; Interact free and in a fight (R22); `shortcut-1` free and asleep; `shortcut-2` free, asleep and in a fight | `layout.go:186-216` |
| H6 | Only the sideways grid places `shortcut-1` (row 5, column 1) and `shortcut-2`; upright and wide decks (`uprightPlaces`) have no row 5 | `layout.go:133-158` |
| H7 | `GridOf(d)` returns `GridUpright` (2x6), `GridWide` (2 rows, more than 6), `GridSideways` (5x3) or `GridNone` | `layout.go:112-127` |
| H8 | `levelNow` finds the slot's provider, checks a shortcut's content, folds a screen reader's tap, calls `p.Level(ctx, cleanPath(d))`, then panics on an item failing `checkItem`. `buildLevel` then drops unseen items. `itemNow` re-runs `levelNow` after a state change | `internal/buttons/level.go:116-257` |
| H9 | A `Descriptor`'s `Path` is the steps, each the `Sub` of the item that opened the level | `provider.go:96-110`; `walk.go:17-20` |
| H10 | `Hint` drops secret quests, answers `hintNoQuestText` when none are left, and for bare `hint` reads `GetFocusQuestId`, answering `hintNoQuestText` when that quest is not in progress or is at `end` | `internal/usercommands/hint.go:21-55` |
| H11 | `GetFocusQuestId` never returns a secret quest and returns 0 exactly when no non-secret quest has progress; it prefers `LastQuestId` when in progress and not `end`, then the lowest such id, then the lowest id at all. Tests stub secrecy with `stubSecretQuests` | `internal/characters/quests.go:545-590`; `questfocus_test.go:56-66` |
| H12 | `Tutorial` refuses when the character has progress in any quest but 30 and 31 (`onboardingAllowedQuests`), else moves them to the start room. It has no room check: typed `tutorial` in The Void (room -1) moves an unstarted character into the game past `Start` | `internal/usercommands/tutorial.go:10-35`; no room -1 gate in `usercommands.go` |
| H12b | The `tutorial` command is named in: `usercommands.go:251` (registry), `tutorial.go`, `tutorial_test.go`, `help/tutorial.template`, `keywords.yaml:158` (help `general` list), `actions/divergences.go:130`, `start.go:278` (the veteran welcome "New to Gaius after all? Type tutorial ..."), `coverage.yaml` (`tutorial` row). Every other `tutorial` in Go is Dewey's tutorial, `TutorialRooms` or `TutorialHomeKey`, which stay. Plan 3c removed `suicide` the same way (O23: command, help template, keyword, coverage row, `TestSuicide_PlayersCannotTypeIt`, a PATCH_NOTES line) | `grep -rniw tutorial` over `internal`, `modules`, `_datafiles`; `plans/completed/2026-12-02-touch-command-bar-3c-attack-combat.md:371` |
| H12a | `Start` gives a total newcomer no quest, only The Awakening's newcomer flag (`grantNewcomerMarker`); a veteran start gets token `30-end` (`autoAwaken`) | `internal/usercommands/start.go:280-310` |
| H13 | `hoodedLight` reads the worn light's adjustable light-source conditions and sends a refusal itself when there is no light or no hood; `Hood` and `Unhood` call it and read `recs[0].Hooded`. `hoodFixture` seeds a lantern without wearing it; `TestHoodAndUnhood` wears it with `Character.Wear(items.New(hoodTestLanternItem))` | `internal/usercommands/hood.go:16-40, 44-50, 85-93`; `hood_test.go:27-71` |
| H14 | Registry flags (`AllowedInCombat`): `help`, `hint`, `tutorial`, `hood`, `unhood`, `scan`, `track` true; `sneak`, `shadow` false | `internal/usercommands/usercommands.go:138-256` |
| H15 | `Sneak` acts as an unknown command below Skullduggery 1; `Shadow` likewise below 1 and refuses below 3; `Shadow` aims with `AimBySight`, which admits an id form at shapes | `skill.skullduggery.sneak.go:23-30`; `skill.skullduggery.shadow.go:24-75`; `internal/actions/sight_aim.go:50-64` |
| H16 | `Scan` and `Track` need no skill; a blind or dark scan answers with look's own dark line (`actions/scan.go:63-66`); track scales by `SightMult` (`actions/track.go:142`); bare `track` reads the ground; `track stop` is typed only (P25) | `scan.go:13`; `skill.track.go:15-40`; `coverage.yaml:370-371` |
| H17 | Interact's actions are the table `interactActions` (key, combat flag, item, level); the comment says Hint arrives with plan 3b. `interactScanOf(ctx)` memoises one scan per context; `s.ctx`, `s.user`, `s.room`, `s.combat` are its fields; `s.thief()` is Skullduggery 1 | `touch_interact.go:59-102, 120-134`; `touch_targets.go:474-476`; `touch_interact_locks.go:152-154` |
| H18 | `lookItem` sets `LongSub: "look"` only when `ruleLook`'s selection lists something; `lookLevel` is `selPickLevel(rest, selectFor(ruleLook), ruleLook.verb)`, which refuses a non-empty `rest` or an empty list and otherwise is `selPickItems`. `TestInteract_LookHasNoLongPressWhenNothingIsListed` pins the no-mark case | `touch_interact.go:143-160`; `touch_targets.go:1132-1137`; `touch_interact_test.go:117-131` |
| H19 | Target rules are `targetRule` values (`name`, `verb`, `kind`, `need`, `legal`, `deflt`, `line`); `tkCreature` is creatures seen at the rule's need; `ruleMark` is the thief's pick (`SightFull`, `dfNone`); a pick item carries the creature's `Ref` | `touch_targets.go:60-70, 240-300, 1050-1100` |
| H20 | Coverage rows for this plan, all `plan: "3b-1"`: `help`, `hint` (More > Help), `tutorial`, `hood`, `unhood`, `sneak`, `shadow` (More > Stealth), `scan`, `track` (Interact > Look (long) > Look around). 18 more rows carry `3b-1` for Companions, Recover and People | `internal/buttons/coverage.yaml` (27 rows `plan: "3b-1"`) |
| H21 | The coverage guard's `touchPlans` lists `3b-1` (not `3b-1a`/`3b-1b`); `touchPlansBuilt` is `3a-2, 3f, 3c, 3e, 3b-0a, 3b-0b`; `touchPlanCompleted` matches `touch-command-bar-<id without dashes>` then `-` or `.` | `internal/guards/touch_coverage_guard_test.go:36, 88-100, 202` |
| H22 | Guard 6 (`homeRoots`) skips shortcut cells and shortcut items with a listed kind; `TestButtons_ShortcutKindsAreTheClosedList` pins the kinds | `internal/usercommands/button_home_guard_test.go:36-98, 152` |
| H23 | The touch golden is `testdata/touch_deck_golden.txt`, re-recorded with `UPDATE_TOUCH_GOLDEN=1`; the top-build cost pins are `topBuildScans`, `topBuildScansExcept` and `topBuildCosts`, measured over one `BuildTop`, which asks every registered provider's `Face` | `touch_deck_golden_test.go:395-417`; `touch_targets_guard_test.go:560-700`; `internal/buttons/top.go:48` |
| H24 | Test helpers: `interactCtx` (upright), `interactItems`, `keysOf`, `uprightDeck`, `sidewaysTestDeck`, `getTestUserAndRoom` (room with the Skeleton and Bobrick, lit), `seedAllRegistries`, `seedSleep`/`fallAsleep`, `forgetDeck`, `blindForSpeechTest`, `hoodFixture`; in `buttons`: `deckFixture`, `ctxFor`, `putToSleep`, `upright`, `sideways` | `touch_interact_test.go:27-40, 100, 123`; `button_roundtrip_test.go:131`; `touch_combat_test.go:40, 59`; `touch_wake_test.go:19-35`; `speech_sight_wrapper_test.go:50`; `hood_test.go:27`; `internal/buttons/fixture_test.go:29-95` |
| H25 | `keysOf` pins Interact's exact key list for the default test user (no quest progress) at `touch_interact_test.go:100` and `:182` | `touch_interact_test.go` |
| H26 | The approved mockup orders More's level Character, Companions, Recover, People, Stealth, Help, and shows sideways row 5 as "Hint, blank, Menu" with an active quest | `.superpowers/brainstorm/677905-1796854453/content/more-items-mockups.html` |

## Decisions taken without asking

| Decision | Why | If wrong |
|---|---|---|
| Plan ids `3b-1a` and `3b-1b`; the 27 `3b-1` rows split 8 and 18, and `tutorial`'s row goes with the command | The owner's split (2026-12-12); the guard keys plans by id and file name (H21) | Rename; the rows move with it |
| The asleep rule lives in `buttons` (`moreGroupShown`, applied in `levelNow`), not in the More provider | Spec 2: "Like R22, the layout decides it from the asleep state, not each provider"; 3b-3's wide-deck groups read the same table | Put it in the provider |
| `tutorial` goes for players only; nothing else changes: TutorialRooms, Dewey's tutorial and the tutorial home stay, and the veteran welcome loses its last line | The owner's ruling names the command; the rest is the tutorial itself | Keep the welcome line with other words |
| D7's "in the tutorial" is read as "no quest yet" (`GetFocusQuestId() == 0`): a total newcomer has no quest until they take one (H12a). Hint is forward with an active quest or no quest yet, never in The Void | The spec's decisions row gives the reason, "a newcomer before their first quest still needs Hint". Tutorial's own rule (only 30 and 31) would keep Hint forward for good after a veteran start (`30-end`), where it only ever says "no current quests" (review A-002) | Tutorial's rule, or a room test (TutorialRooms) |
| More's items follow the registry's fight flag (H14), read at build from the line's verb | One source; a copied flag drifts (review A-001) | An explicit D24-style list |
| Hint's row 5 cell is `shortcut-1`; the forward Hint is hidden asleep on every grid, so holding the phone another way never changes what a sleeper sees (Hint stays in More > Help) | Upright, Interact is hidden asleep (R22), so its Hint goes; `shortcut-1` shows asleep (H5), so sideways needs the same rule said once (`hintPlace`) (review A-007) | Show it asleep sideways only |
| On a wide deck Hint stays Interact's last item until 3b-3 | Wide decks use the upright places (H6); 3b-3 gives Hint its top-level cell | Build the wide cell now |
| Look around is always in Look's long level, first, so Look always carries the corner mark (blind, the level is Look around alone, and Scan answers with look's dark line as typed play does, H16) | The old rule existed so the mark never promised an empty level, and the level is never empty now | Hide Look around without sight |
| Shadow's pick is a new target rule `ruleShadow` (creatures at shapes, no default) | Shadow aims by sight and admits an id at shapes (H15), as Attack's rule does | Clear sight (`SightFull`) |
| Hood keeps one key, `hood`, and shows Hood or Unhood by the lantern's state; a press whose state changed is refused as stale (`Holds`) | One cell that does not move; a stale tap must not run the opposite | Two keys |
| Spec 2's "Hood or Unhood (Skullduggery 1 or a hooded lantern)" is read through P25: Hood shows only with a worn hooded lantern; Skullduggery 1 gates Sneak | `hood` reads only the worn light (H13); a Hood button without a lantern would only refuse (review A-020) | A Hood button that refuses |
| The hands-on test does not check the asleep rule; the asleep guard test and the playtest do | A character made through `new` has no Skullduggery or lantern, so its More is Help alone awake or asleep, and owner tests use ordinary play only (review A-010) | An owner test with a skilled character |

## File map

- Modify `internal/buttons/coverage.yaml`: 8 rows to `3b-1a`, 18 to `3b-1b`, the `tutorial` row deleted.
- Modify `internal/guards/touch_coverage_guard_test.go`: plan ids; `touchPlansBuilt` gains `3b-1a`.
- Modify `internal/characters/quests.go`, test `internal/characters/questfocus_test.go`: `HasActiveQuest`, `StubSecretQuestsForTest`.
- Modify `internal/usercommands/hint.go`, `hood.go`.
- Delete `internal/usercommands/tutorial.go`, `tutorial_test.go`, `_datafiles/world/dogmud/templates/help/tutorial.template`; modify `usercommands.go`, `start.go`, `internal/actions/divergences.go`, `_datafiles/world/dogmud/keywords.yaml`, `docs/PATCH_NOTES.md`; create `internal/usercommands/tutorial_removed_test.go`.
- Modify `internal/buttons/layout.go`, `internal/buttons/level.go`; create `internal/buttons/more_test.go`.
- Create `internal/usercommands/touch_more.go`, `touch_more_test.go`; modify `touch_targets.go` (`ruleShadow`).
- Create `internal/usercommands/touch_hint.go`, `touch_hint_test.go`; modify `touch_interact.go`, `touch_interact_test.go`.
- Modify `internal/usercommands/button_home_guard_test.go`; re-record `internal/usercommands/testdata/touch_deck_golden.txt`.
- Docs: `internal/buttons/context.md`, `internal/usercommands/context.md`, the 3b spec (split note), `docs/README.md` (this plan, added with the draft).

---

### Task 1: Plan ids and the coverage rows

**Files:** `internal/buttons/coverage.yaml`, `internal/guards/touch_coverage_guard_test.go`.

- [ ] **Step 1:** In `touch_coverage_guard_test.go:36`, add `` `3b-1a`: true, `3b-1b`: true ``
  after `` `3b-1`: true `` (Step 3 says when `3b-1` goes).
- [ ] **Step 2:** In `coverage.yaml`, set `plan: "3b-1a"` on exactly these eight rows: `help`,
  `hint`, `hood`, `unhood`, `sneak`, `shadow`, `scan`, `track`. Set `plan: "3b-1b"` on every
  other row that reads `plan: "3b-1"` except `tutorial`, which keeps `3b-1` until Task 2
  deletes it with the command (the guard fails on a row naming no registered verb).
- [ ] **Step 3:** Check, each command on its own (`grep -c` exits 1 on zero):

```bash
grep -c 'plan: "3b-1"$' internal/buttons/coverage.yaml   # expect 1 (tutorial)
grep -c 'plan: "3b-1a"' internal/buttons/coverage.yaml   # expect 8
grep -c 'plan: "3b-1b"' internal/buttons/coverage.yaml   # expect 18
```

  Leave `` `3b-1` `` in `touchPlans` beside the two new ids until Task 2 removes the row, then
  drop it there.

- [ ] **Step 4:** `go test ./internal/guards/ -run TouchCoverage -count=1`. Expected: PASS.
- [ ] **Step 5:** Commit `coverage.yaml` and the guard: "touch: split plan 3b-1 into 3b-1a and 3b-1b".

### Task 2: Two rules, one helper each; `tutorial` removed

**Files:** `internal/characters/quests.go`, `internal/characters/questfocus_test.go`,
`internal/usercommands/hint.go`, `hood.go`; the `tutorial` files of H12b; create
`internal/usercommands/tutorial_removed_test.go`.

- [ ] **Step 1: failing test for `HasActiveQuest`** (append to `questfocus_test.go`; add
  `"github.com/stretchr/testify/require"` to its imports if missing):

```go
// HasActiveQuest is exactly when a bare hint answers a quest (spec 3b
// section 2): the focus quest is in progress and not at end; secret quests
// never count.
func TestHasActiveQuest(t *testing.T) {
	stubSecretQuests(t, 21)
	for name, tc := range map[string]struct {
		prog map[int]string
		last int
		want bool
	}{
		"none":                  {prog: map[int]string{}, want: false},
		"one in progress":       {prog: map[int]string{31: "start"}, want: true},
		"only finished":         {prog: map[int]string{31: "end"}, want: false},
		"only secret":           {prog: map[int]string{21: "start"}, want: false},
		"finished focus, other": {prog: map[int]string{31: "end", 44: "start"}, last: 31, want: true},
	} {
		c := &Character{LastQuestId: tc.last, QuestProgress: tc.prog}
		require.Equal(t, tc.want, c.HasActiveQuest(), name)
	}
}
```

- [ ] **Step 2:** `go test ./internal/characters/ -run TestHasActiveQuest -count=1`. Expected:
  FAIL, `HasActiveQuest` undefined.
- [ ] **Step 3: implement** (in `quests.go`, after `GetFocusQuestId`):

```go
// HasActiveQuest reports whether the character has a quest a bare hint
// answers: the focus quest (GetFocusQuestId, never secret) is in progress
// and not at "end". Hint and the touch deck's Hint shortcut both read it
// (spec 3b section 2), so the two never disagree.
func (c *Character) HasActiveQuest() bool {
	id := c.GetFocusQuestId()
	if id == 0 {
		return false
	}
	step, ok := c.QuestProgress[id]
	return ok && step != "end"
}
```

- [ ] **Step 4:** In `hint.go`, the bare branch becomes:

```go
	if rest == "" {
		// Default: the focused quest (GetFocusQuestId, shared with the web
		// Quests panel and the minimap marker). HasActiveQuest is the one
		// test of "a quest to hint at", which the deck's Hint shortcut reads
		// too; with none, say how to find one (R23).
		if !user.Character.HasActiveQuest() {
			user.SendText(messaging.CategoryTip, hintNoQuestText)
			return true, nil
		}
		targetQuestId = user.Character.GetFocusQuestId()
	} else if numId, err := strconv.Atoi(rest); err == nil {
```

- [ ] **Step 5: remove `tutorial`** (owner 2026-12-12, "I'd just remove the command entirely").
  Each place of H12b:
  - `usercommands.go`: delete the `` `tutorial`: {Tutorial, true, true, false}, `` registry line.
  - Delete `internal/usercommands/tutorial.go` and `tutorial_test.go` (`git rm`).
  - Delete `_datafiles/world/dogmud/templates/help/tutorial.template` (`git rm`).
  - `keywords.yaml`: delete `- tutorial` from the help `general` list (line 158).
  - `internal/actions/divergences.go`: delete the `"tutorial": "ui",` line.
  - `start.go` `startVeteranInThornwall`: delete the last `user.SendText` ("New to Gaius after
    all? Type tutorial ..."), and the doc comment's "and prints the back-door hint".
  - `coverage.yaml`: delete the `tutorial` row; `touch_coverage_guard_test.go:36`: drop
    `` `3b-1`: true `` now that no row names it.
  - Then `grep -rniw '`tutorial`\|"tutorial"\|command">tutorial' internal modules _datafiles`
    and read each hit: only `TutorialHomeKey`'s value (`respawn_home.go:37`) and the bauble
    test's place name (`baubles/find_test.go:166`) may remain. Prove the grep can match by
    running it before the deletions first and seeing the registry line.

- [ ] **Step 6:** In `hood.go`, split the read from the refusal:

```go
// lanternHood returns the adjustable light records of the item in c's light
// slot (the hooded lantern's, lighting plan 5a), or the refusal that says
// why there are none: an empty slot and a worn light with no hood are told
// apart. It sends nothing, so the touch deck reads it too.
func lanternHood(c *characters.Character) (recs []*conditions.Condition, refusal string) {
	lightItem := &c.Equipment.Light
	if lightItem.ItemId < 1 {
		return nil, `You have no lantern with a hood.`
	}
	for _, id := range lightItem.GetSpec().WornConditionIds {
		spec := conditions.GetConditionSpec(id)
		if spec == nil || !spec.IsLightSource() || !slices.Contains(spec.Flags, conditions.Adjustable) {
			continue
		}
		recs = append(recs, c.Conditions.GetConditions(id)...)
	}
	if len(recs) == 0 {
		return nil, fmt.Sprintf(`Your <ansi fg="item">%s</ansi> has no hood.`, lightItem.DisplayName())
	}
	return recs, ``
}

// hoodedLight is lanternHood for a command: it sends the refusal itself and
// reports ok false when there is no hood.
func hoodedLight(user *users.UserRecord) (recs []*conditions.Condition, ok bool) {
	recs, refusal := lanternHood(user.Character)
	if refusal != `` {
		user.SendText(messaging.CategoryRefusal, refusal)
		return nil, false
	}
	return recs, true
}
```

Add `"github.com/GoMudEngine/GoMud/internal/characters"` to `hood.go`'s imports.

- [ ] **Step 6a: say so at the start** (owner 2026-12-12: "We should state plainly in the 1/2/3
  choice at the beginning that there is no way back to 1 if you choose 2 or 3. If you choose 3,
  you can still find the portal or the manual walking path into the Coulee, but there isn't a
  way back to #1."). In `start.go`, the route question's `menu.Menu` gains a `Body` (the
  paragraph `menu.Render` wraps between the heading and the entries, `internal/menu/menu.go:54-57`):

```go
		Body: []string{"You can't come back to choice 1 later: choices 2 and 3 skip its lessons for good. If you choose 3, you can still reach the Pothole Coulee on foot or through its portal."},
```

  Then read every test that pins this menu's rendered text (`grep -rn "How much of Gaius"
  internal`: `confirm_menu_test.go`, `void_start_test.go`) and update an exact-text expectation
  to include the line; name each in the commit message.

- [ ] **Step 7: the removal's test** (create `tutorial_removed_test.go`, modelled on
  `suicide_gone_test.go`):

```go
package usercommands

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/stretchr/testify/require"
)

// Owner 2026-12-12: the player command tutorial is gone. Typed, from the
// client or not, it takes the unknown-command path, in The Void and out of
// it, and nobody moves.
func TestTutorial_PlayersCannotTypeIt(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	for _, where := range []int{room.RoomId, -1} {
		if where == -1 {
			user, _ = voidScene(t, user.UserId)
		}
		for _, flags := range []events.EventFlag{0, events.CmdTyped | events.CmdFromClient} {
			handled, err := TryCommand("tutorial", "", user.UserId, flags)
			require.NoError(t, err)
			require.False(t, handled, "room %d, flags %d: tutorial is no player command", where, flags)
			require.Equal(t, where, user.Character.RoomId, "room %d, flags %d: nobody moved", where, flags)
		}
	}
}

// Owner 2026-12-12: the start question says plainly that choice 1 cannot be
// had later.
func TestStart_TheRouteQuestionSaysThereIsNoWayBack(t *testing.T) {
	user, void := voidScene(t, 1)
	_, err := Start("", user, void, events.CmdNone)
	require.NoError(t, err)
	require.Contains(t, startTestOutput(t, user), "You can't come back to choice 1 later")
}
```

`startTestOutput` stands for how `void_start_test.go` reads what Start sent; use its helper by
its real name.

`voidScene` is plan 3b-0b's fixture (`void_start_test.go:32`): it seeds what it needs and puts
the user in room -1; read it first for its cleanup and its user id argument.

- [ ] **Step 8:** `go test ./internal/characters/ ./internal/usercommands/ ./internal/actions/ ./internal/guards/ -run 'HasActiveQuest|Tutorial|Hint|Hood|Help|Divergence|TouchCoverage|Keyword' -count=1`.
  Expected: PASS (the existing `hint_test.go`, `hood_test.go` and `hood_quest_test.go` prove
  the commands otherwise unchanged; the help completeness tests prove no help page names a
  missing command). Then `go test ./... -count=1` once, since a deleted command can break a test
  anywhere: each failure that names `tutorial` the command is fixed here, and listed in the
  commit message.
- [ ] **Step 9:** Commit: "usercommands: the player command tutorial is removed (owner 2026-12-12); one helper each for an active quest and the lantern hood".

### Task 3: More's groups and the asleep rule in `buttons`

**Files:** `internal/buttons/layout.go`, `internal/buttons/level.go`, create
`internal/buttons/more_test.go`.

- [ ] **Step 1: failing test** (`more_test.go`):

```go
package buttons

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// groupKeys are More's groups in the mockup's order.
var groupKeys = []string{GroupCharacter, GroupCompanions, GroupRecover, GroupPeople, GroupStealth, GroupHelp}

// groupProbe fills slot with one item per group key and, under each, one
// item, so the asleep rule can be seen at both depths.
func groupProbe(t *testing.T, slot string) {
	t.Helper()
	t.Cleanup(RegisterForTest(FuncProvider{
		SlotName: slot,
		FaceFunc: func(*Context) (Face, bool) { return Face{Label: slot, Opens: true}, true },
		LevelFunc: func(_ *Context, d Descriptor) (LevelFace, bool) {
			if len(d.Path) == 0 {
				lf := LevelFace{}
				for _, g := range groupKeys {
					lf.Items = append(lf.Items, Item{Key: g, Label: g, Opens: true, Sub: g})
				}
				return lf, true
			}
			return LevelFace{Items: []Item{{Key: "x", Label: "x", Line: "help"}}}, true
		},
	}))
}

// levelLabels is the labels of the level ctx opens on the role's button.
func levelLabels(ctx *Context, role string, seq int) []string {
	labels := []string{}
	for _, b := range Open(ctx, RoleId(ctx.User.UserId, role), seq, false).Level.Items {
		labels = append(labels, b.Label)
	}
	return labels
}

// Spec 3b section 2 (R22 on More): asleep, More's level holds only
// Character, Recover and Help, and a group it hides does not open.
func TestMore_AsleepHoldsOnlyWhatReadsNoRoom(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	groupProbe(t, RoleMore)
	require.Equal(t, groupKeys, levelLabels(ctxFor(viewer, room, upright), RoleMore, 1), "awake: every group")

	putToSleep(t, viewer)
	ctx := ctxFor(viewer, room, upright)
	require.Equal(t, StateAsleep, ctx.State, "premise: asleep")
	require.Equal(t, []string{GroupCharacter, GroupRecover, GroupHelp}, levelLabels(ctx, RoleMore, 2))

	_, ok := levelNow(ctx, Descriptor{Slot: RoleMore, Path: []string{GroupStealth}, Titles: []string{"More", "Stealth"}})
	require.False(t, ok, "a hidden group does not open asleep")
	_, ok = levelNow(ctx, Descriptor{Slot: RoleMore, Path: []string{GroupHelp}, Titles: []string{"More", "Help"}})
	require.True(t, ok, "Help opens asleep")
}

// The rule is More's only: Cast's items keyed like groups all stay asleep.
func TestMore_AsleepRuleTouchesOnlyMore(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	groupProbe(t, RoleCast)
	putToSleep(t, viewer)
	ctx := ctxFor(viewer, room, upright)
	require.Equal(t, groupKeys, levelLabels(ctx, RoleCast, 1))
	_, ok := levelNow(ctx, Descriptor{Slot: RoleCast, Path: []string{GroupPeople}, Titles: []string{"Cast", "People"}})
	require.True(t, ok)
}
```

- [ ] **Step 2:** `go test ./internal/buttons/ -run TestMore_ -count=1`. Expected: FAIL,
  `GroupCharacter` undefined.
- [ ] **Step 3: implement** (in `layout.go`, after `Roles`):

```go
// More's groups (spec 3 section 7.5, spec 3b section 2), each the Key and
// Sub of its item on More's level, in the approved mockup's order. Plan
// 3b-1a builds Stealth and Help; 3b-1b Companions, Recover and People; 3b-2
// Character.
const (
	GroupCharacter  = `character`
	GroupCompanions = `companions`
	GroupRecover    = `recover`
	GroupPeople     = `people`
	GroupStealth    = `stealth`
	GroupHelp       = `help`
)

// moreGroupShown reports whether state shows More's group (spec 3b section
// 2, R22 applied to More): asleep only Character, Recover and Help, which
// are built from the player alone; in every other state, every group. The
// layout decides it, as cellShown hides Interact, so no provider can let a
// sleeper read who is here.
func moreGroupShown(state, group string) bool {
	if state != StateAsleep {
		return true
	}
	return group == GroupCharacter || group == GroupRecover || group == GroupHelp
}
```

In `level.go`'s `levelNow`, right after `p := providerFor(d.Slot)` and its nil check, add:

```go
	if d.Slot == RoleMore {
		if cp := cleanPath(d); len(cp.Path) > 0 && !moreGroupShown(ctx.State, cp.Path[0]) {
			return LevelFace{}, false
		}
	}
```

and after the `checkItem` loop, before `if tap != nil`:

```go
	if d.Slot == RoleMore && len(cleanPath(d).Path) == 0 {
		lf.Items = slices.DeleteFunc(slices.Clone(lf.Items), func(it Item) bool { return !moreGroupShown(ctx.State, itemKey(it)) })
	}
```

- [ ] **Step 4:** `go test ./internal/buttons/ -count=1`. Expected: PASS.
- [ ] **Step 5:** Commit: "buttons: More's groups and the asleep rule (R22 on More)".

### Task 4: The More provider, with Help and Stealth

**Files:** create `internal/usercommands/touch_more.go`, `touch_more_test.go`; modify
`touch_targets.go` (`ruleShadow`).

- [ ] **Step 1:** In `touch_targets.go`, beside `ruleMark`, add:

```go
	// ruleShadow is whom a skulker may shadow (plan 3b-1a): any creature
	// seen, at a shape too, since Shadow aims by sight and admits an id
	// there (AimBySight); never a default, a shadow is chosen.
	ruleShadow = &targetRule{name: `shadow`, verb: `Shadow`, kind: tkCreature, need: messaging.SightShapes, deflt: dfNone, line: lineFor(`shadow`)}
```

- [ ] **Step 2: failing tests** (`touch_more_test.go`):

```go
package usercommands

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/skills"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// moreLevel is More's level at path on ctx, in order; nil when it does not
// apply.
func moreLevel(t *testing.T, ctx *buttons.Context, path ...string) []buttons.Item {
	t.Helper()
	lf, ok := moreProvider{}.Level(ctx, buttons.Descriptor{Slot: buttons.RoleMore, Path: path})
	if !ok {
		return nil
	}
	return lf.Items
}

// moreKeys is moreLevel's item keys, on the upright deck.
func moreKeys(t *testing.T, user *users.UserRecord, room *rooms.Room, path ...string) []string {
	t.Helper()
	keys := []string{}
	for _, it := range moreLevel(t, interactCtx(user, room), path...) {
		keys = append(keys, it.Key)
	}
	return keys
}

// Spec 3b section 2: More's level is its groups with something in them;
// with no skill and no lantern only Help; Help holds Hint and Help, always.
// Every item speaks.
func TestMore_HelpAlwaysStealthWhenItApplies(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	user.Character.QuestProgress = map[int]string{44: "start"}
	require.Equal(t, []string{buttons.GroupHelp}, moreKeys(t, user, room))
	require.Equal(t, []string{"hint", "help"}, moreKeys(t, user, room, buttons.GroupHelp))
	user.Character.QuestProgress = map[int]string{44: "end"}
	require.Equal(t, []string{"hint", "help"}, moreKeys(t, user, room, buttons.GroupHelp), "Hint's fixed home stays with no quest")

	user.Character.SetSkill(string(skills.Skullduggery), 1)
	require.Equal(t, []string{buttons.GroupStealth, buttons.GroupHelp}, moreKeys(t, user, room))
	require.Equal(t, []string{"sneak"}, moreKeys(t, user, room, buttons.GroupStealth), "rank 1: no Shadow")

	user.Character.SetSkill(string(skills.Skullduggery), 3)
	require.Equal(t, []string{"sneak", "shadow"}, moreKeys(t, user, room, buttons.GroupStealth), "rank 3, the Skeleton and Bobrick seen")
	require.NotEmpty(t, moreKeys(t, user, room, buttons.GroupStealth, "shadow"), "Shadow opens the pick")

	ctx := interactCtx(user, room)
	for _, path := range [][]string{nil, {buttons.GroupHelp}, {buttons.GroupStealth}} {
		for _, it := range moreLevel(t, ctx, path...) {
			require.NotEmpty(t, it.Aria, "%v %s speaks", path, it.Key)
		}
	}
}

// In a fight, More offers what the registry allows there (H14): Help whole,
// Stealth without Sneak and Shadow, so with no lantern no Stealth at all.
func TestMore_AFightOffersWhatTheRegistryAllows(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	user.Character.SetSkill(string(skills.Skullduggery), 3)
	fight := &buttons.Context{User: user, Room: room, State: buttons.StateCombat, Deck: uprightDeck}
	keys := func(path ...string) []string {
		out := []string{}
		for _, it := range moreLevel(t, fight, path...) {
			out = append(out, it.Key)
		}
		return out
	}
	require.Equal(t, []string{buttons.GroupHelp}, keys())
	require.Equal(t, []string{"hint", "help"}, keys(buttons.GroupHelp))
	require.Nil(t, moreLevel(t, fight, buttons.GroupStealth, "shadow"), "Shadow's pick does not open in a fight")
}

// Every verb More runs is a registered command, so fightAllows reads a real
// flag.
func TestMore_EveryVerbIsACommand(t *testing.T) {
	for _, g := range moreGroups {
		for _, e := range g.entries {
			for _, verb := range e.verbs {
				_, ok := userCommands[verb]
				require.True(t, ok, "%s is a command", verb)
			}
		}
	}
}

// Hood shows with a worn hooded lantern, as Hood or Unhood by its state; a
// press after the state changed is refused (Holds); a light with no hood
// shows none.
func TestMore_HoodFollowsTheLantern(t *testing.T) {
	user, room := hoodFixture(t)
	_, worn, why := user.Character.Wear(items.New(hoodTestLanternItem))
	require.True(t, worn, why)
	hoodNow := func() buttons.Item {
		for _, it := range moreLevel(t, interactCtx(user, room), buttons.GroupStealth) {
			if it.Key == "hood" {
				return it
			}
		}
		return buttons.Item{}
	}
	ctx := interactCtx(user, room)
	hood := hoodNow()
	require.Equal(t, "Hood", hood.Label)
	require.Equal(t, "hood", hood.Line)
	require.True(t, hood.Holds(ctx.Fresh()))
	_, err := Hood("", user, room, 0)
	require.NoError(t, err)
	require.False(t, hood.Holds(ctx.Fresh()), "hooded now: the old Hood is stale")
	unhood := hoodNow()
	require.Equal(t, "Unhood", unhood.Label)
	require.Equal(t, "unhood", unhood.Line)

	_, worn, why = user.Character.Wear(items.New(hoodTestTorchItem))
	require.True(t, worn, why)
	require.Empty(t, hoodNow().Key, "a light with no hood: no Hood")
}

// B31: a Shadow pick whose creature left is refused at the press.
func TestMore_StaleShadowPressIsRefused(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	user.Character.SetSkill(string(skills.Skullduggery), 3)
	ctx := interactCtx(user, room)
	var shadowId, shadowRef string
	buttons.Walk(ctx, func(v buttons.Visit) {
		if v.Root != buttons.RoleMore || v.Item == nil {
			return
		}
		if shadowId == `` && v.Item.Ref != `` && len(v.Path) > 0 && v.Path[len(v.Path)-1] == `shadow` {
			shadowId, shadowRef = v.Button.Id, v.Item.Ref
		}
	})
	require.NotEmpty(t, shadowId, "premise: a creature to shadow")
	removeFromRoomForTest(t, room, shadowRef)
	require.False(t, buttons.Press(ctx.Fresh(), shadowId, false).OK, "the creature left")
}
```

`removeFromRoomForTest` stands for however the existing stale-press tests take a creature out
of the room: read `touch_targets_test.go` and `touch_interact_guard_test.go` for their B31
tests, and use their helper or their two lines here. Do not write a new mechanism.

- [ ] **Step 3:** `go test ./internal/usercommands/ -run TestMore_ -count=1`. Expected: FAIL,
  `moreProvider` undefined.
- [ ] **Step 4: implement** (`touch_more.go`):

```go
package usercommands

import (
	"strings"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/skills"
)

// The touch deck's More button (#779, spec 3 section 7.5, spec 3b section
// 2): a level of groups, each shown only when it holds something. Plan
// 3b-1a builds Stealth and Help; 3b-1b adds Companions, Recover and People;
// 3b-2 Character. Asleep, buttons hides the groups built from the room
// (moreGroupShown), so this provider never asks.

func init() { buttons.Register(moreProvider{}) }

// moreProvider fills the More role.
type moreProvider struct{}

// Slot is the More role.
func (moreProvider) Slot() string { return buttons.RoleMore }

// Kind is empty: More is a role.
func (moreProvider) Kind() string { return `` }

// Face opens the group level in every state; it reads nothing (guard 9).
func (moreProvider) Face(*buttons.Context) (buttons.Face, bool) {
	return buttons.Face{Label: `More`, Opens: true}, true
}

// Line runs nothing: More only opens.
func (moreProvider) Line(*buttons.Context, bool) (string, bool) { return ``, false }

// moreEntry is one item of a group: its key (its cell, and the step of the
// level it opens), the commands it may run (verbs; TestMore_EveryVerbIsACommand),
// its button now, and the level it opens (nil for none).
type moreEntry struct {
	key   string
	verbs []string
	item  func(s *interactScan) (buttons.Item, bool)
	level func(s *interactScan, rest []string) (buttons.LevelFace, bool)
}

// moreGroup is one group of More's level.
type moreGroup struct {
	key, label, aria string
	entries          []moreEntry
}

// moreGroups in the approved mockup's order (H26).
var moreGroups = []moreGroup{
	{key: buttons.GroupStealth, label: `Stealth`, aria: `Stealth: sneak, shadow, hood`, entries: []moreEntry{
		{key: `sneak`, verbs: []string{`sneak`}, item: sneakItem},
		{key: `shadow`, verbs: []string{`shadow`}, item: shadowItem, level: shadowLevel},
		{key: `hood`, verbs: []string{`hood`, `unhood`}, item: hoodItem},
	}},
	{key: buttons.GroupHelp, label: `Help`, aria: `Help: hint and help topics`, entries: []moreEntry{
		{key: `hint`, verbs: []string{`hint`}, item: hintHelpItem},
		{key: `help`, verbs: []string{`help`}, item: helpItem},
	}},
}

// fightAllows reports whether a fight offers the command verb: the
// registry's own flag (H14), the one source typed play reads too.
func fightAllows(verb string) bool {
	acc, ok := userCommands[verb]
	return ok && acc.AllowedInCombat
}

// entryItem is e's item now; in a fight only when the command it runs (its
// line's verb, or for an item that opens, the entry's verb) is allowed there.
func (e moreEntry) entryItem(s *interactScan) (buttons.Item, bool) {
	it, ok := e.item(s)
	if !ok {
		return buttons.Item{}, false
	}
	verb := e.verbs[0]
	if it.Line != `` {
		verb, _, _ = strings.Cut(it.Line, ` `)
	}
	if s.combat && !fightAllows(verb) {
		return buttons.Item{}, false
	}
	it.Key = e.key
	return it, true
}

// items is g's items now.
func (g moreGroup) items(s *interactScan) []buttons.Item {
	out := []buttons.Item{}
	for _, e := range g.entries {
		if it, ok := e.entryItem(s); ok {
			out = append(out, it)
		}
	}
	return out
}

// Level is the group level (empty path), a group's items, or an entry's own
// level (Shadow's pick).
func (moreProvider) Level(ctx *buttons.Context, d buttons.Descriptor) (buttons.LevelFace, bool) {
	if d.Long || ctx == nil || ctx.User == nil || ctx.Room == nil {
		return buttons.LevelFace{}, false
	}
	s := interactScanOf(ctx)
	if len(d.Path) == 0 {
		items := []buttons.Item{}
		for _, g := range moreGroups {
			if len(g.items(s)) > 0 {
				items = append(items, buttons.Item{Key: g.key, Label: g.label, Aria: g.aria, Opens: true, Sub: g.key})
			}
		}
		return buttons.LevelFace{Items: items}, true
	}
	for _, g := range moreGroups {
		if g.key != d.Path[0] {
			continue
		}
		if len(d.Path) == 1 {
			items := g.items(s)
			return buttons.LevelFace{Items: items}, len(items) > 0
		}
		for _, e := range g.entries {
			if e.key != d.Path[1] || e.level == nil {
				continue
			}
			if _, ok := e.entryItem(s); !ok {
				return buttons.LevelFace{}, false
			}
			return e.level(s, d.Path[2:])
		}
	}
	return buttons.LevelFace{}, false
}

// sneakItem: Skullduggery 1 (Sneak's own gate, H15).
func sneakItem(s *interactScan) (buttons.Item, bool) {
	if !s.thief() {
		return buttons.Item{}, false
	}
	return buttons.Item{Label: `Sneak`, Aria: `Sneak into hiding`, Line: `sneak`}, true
}

// shadowItem: Skullduggery 3 and someone seen to shadow; it opens the pick.
func shadowItem(s *interactScan) (buttons.Item, bool) {
	if s.user.Character.GetSkillLevel(skills.Skullduggery) < 3 || len(s.selectFor(ruleShadow).list) == 0 {
		return buttons.Item{}, false
	}
	return buttons.Item{Label: `Shadow`, Aria: `Shadow someone`, Opens: true, Sub: `shadow`}, true
}

// shadowLevel picks whom to shadow.
func shadowLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	return s.selPickLevel(rest, s.selectFor(ruleShadow), ruleShadow.verb)
}

// hoodItem: a worn hooded lantern (P25), Hood or Unhood by its state. Holds
// refuses a press once the state changed, so a stale Hood never unhoods.
func hoodItem(s *interactScan) (buttons.Item, bool) {
	recs, refusal := lanternHood(s.user.Character)
	if refusal != `` {
		return buttons.Item{}, false
	}
	hooded := recs[0].Hooded
	it := buttons.Item{Label: `Hood`, Aria: `Hood your lantern`, Line: `hood`}
	if hooded {
		it = buttons.Item{Label: `Unhood`, Aria: `Unhood your lantern`, Line: `unhood`}
	}
	it.Holds = func(c *buttons.Context) bool {
		now, refusal := lanternHood(c.User.Character)
		return refusal == `` && now[0].Hooded == hooded
	}
	return it, true
}

// hintHelpItem: Hint's fixed home, always (D7).
func hintHelpItem(*interactScan) (buttons.Item, bool) {
	return hintButton(), true
}

// helpItem: the help index.
func helpItem(*interactScan) (buttons.Item, bool) {
	return buttons.Item{Label: `Help`, Aria: `Help topics`, Line: `help`}, true
}
```

`hintButton` is defined in Task 5; until then, give Task 4 a one-line local
`func hintButton() buttons.Item { return buttons.Item{Label: `Hint`, Aria: `Hint`, Line: `hint`} }`
in `touch_hint.go` and let Task 5 replace it.

- [ ] **Step 5:** `go test ./internal/usercommands/ -run 'TestMore_' -count=1`. Expected: PASS.
- [ ] **Step 6:** Commit: "touch: More opens, with Help and Stealth (plan 3b-1a)".

### Task 5: Hint brought forward

**Files:** `internal/usercommands/touch_hint.go`, create `touch_hint_test.go`; modify
`touch_interact.go`, `touch_interact_test.go`.

- [ ] **Step 1: failing test** (`touch_hint_test.go`):

```go
package usercommands

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/stretchr/testify/require"
)

// Spec 3b section 2 (D7 amended) and section 6: one rule decides Hint, and
// the hint command and the shortcut agree on it. Forward with an active
// quest or no quest yet; upright as Interact's last item, sideways on row
// 5, never both; never asleep, in a fight or in The Void.
func TestHint_ForwardAndTheCommandAgree(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	seedSleep(t)
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	characters.StubSecretQuestsForTest(t, 21)

	for name, tc := range map[string]struct {
		prog    map[int]string
		forward bool
		answers bool // a bare hint names a quest (not hintNoQuestText)
	}{
		"an active quest":            {prog: map[int]string{44: "start"}, forward: true, answers: true},
		"only finished":              {prog: map[int]string{44: "end"}},
		"a veteran start (30-end)":   {prog: map[int]string{30: "end"}},
		"only a secret quest":        {prog: map[int]string{21: "start"}, forward: true},
		"no quest yet (a newcomer)":  {prog: map[int]string{}, forward: true},
	} {
		user.Character.QuestProgress, user.Character.LastQuestId = tc.prog, 0
		up := interactCtx(user, room)
		side := &buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: sidewaysTestDeck}

		it, inInteract := interactItemsOn(t, up)["hint"]
		require.Equal(t, tc.forward, inInteract, "%s: upright, Interact's last item", name)
		if inInteract {
			require.Equal(t, buttons.HomeShortcut, it.Home)
			require.Equal(t, `hint`, it.Kind)
			require.Equal(t, `hint`, it.Line)
		}
		_, onRow5 := hintProvider{}.Face(side)
		require.Equal(t, tc.forward, onRow5, "%s: sideways, row 5", name)
		_, upRow5 := hintProvider{}.Face(up)
		require.False(t, upRow5, "%s: upright has no row 5", name)
		_, sideInteract := interactItemsOn(t, side)["hint"]
		require.False(t, sideInteract, "%s: sideways, not in Interact", name)

		require.Equal(t, tc.answers, user.Character.HasActiveQuest(), "%s: the command's test", name)
	}

	user.Character.QuestProgress = map[int]string{44: "start"}
	fallAsleep(t, user)
	asleep := &buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: sidewaysTestDeck}
	_, onRow5 := hintProvider{}.Face(asleep)
	require.False(t, onRow5, "asleep: not on row 5 either")
}

// In a fight neither place shows Hint: Interact hides it (its combat flag
// is false, D24) and shortcut-1 is not drawn in a fight.
func TestHint_NotForwardInAFight(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	user.Character.QuestProgress = map[int]string{44: "start"}
	fight := &buttons.Context{User: user, Room: room, State: buttons.StateCombat, Deck: uprightDeck}
	_, inInteract := interactItemsOn(t, fight)["hint"]
	require.False(t, inInteract)
	side := &buttons.Context{User: user, Room: room, State: buttons.StateCombat, Deck: sidewaysTestDeck}
	_, onRow5 := hintProvider{}.Face(side)
	require.False(t, onRow5)
}
```

The bare `hint` command reads `HasActiveQuest` after Task 2, so the last assertion in the loop
ties the command to the same table; `hint_test.go` drives the command's text for each case.
`characters.StubSecretQuestsForTest` is a new exported twin of `stubSecretQuests`: add it to
`internal/characters/quests.go` as

```go
// StubSecretQuestsForTest makes the listed quest ids secret for one test,
// for tests outside the package. FOR TEST USE ONLY.
func StubSecretQuestsForTest(t interface{ Cleanup(func()) }, ids ...int) {
	prev := questIsSecret
	secret := map[int]bool{}
	for _, id := range ids {
		secret[id] = true
	}
	questIsSecret = func(questId int) bool { return secret[questId] }
	t.Cleanup(func() { questIsSecret = prev })
}
```

and make `stubSecretQuests` call it, so there is one copy.

Add to `touch_interact_test.go` beside `interactItems`:

```go
// interactItemsOn is Interact's action level on ctx, by item key.
func interactItemsOn(t *testing.T, ctx *buttons.Context) map[string]buttons.Item {
	t.Helper()
	lf, ok := interactProvider{}.Level(ctx, buttons.Descriptor{Slot: buttons.RoleInteract})
	require.True(t, ok)
	out := map[string]buttons.Item{}
	for _, it := range lf.Items {
		out[it.Key] = it
	}
	return out
}
```

- [ ] **Step 2:** `go test ./internal/usercommands/ -run TestHint_ -count=1`. Expected: FAIL,
  `hintProvider` undefined.
- [ ] **Step 3: implement** (`touch_hint.go`, replacing Task 4's stand-in):

```go
package usercommands

import (
	"github.com/GoMudEngine/GoMud/internal/buttons"
)

// Hint brought forward (spec 3 D7, amended by spec 3b section 2): while the
// player has a quest a bare hint answers, or has no quest yet, Hint is a
// shortcut. hintPlace is the one rule of where: Interact's last item on an
// upright phone and (until plan 3b-3) a wide deck, row 5's first cell on a
// sideways phone, nowhere asleep, in a fight or in The Void. Its fixed home
// is More > Help (hintHelpItem).

func init() { buttons.Register(hintProvider{}) }

// Where the forward Hint goes.
const (
	hintNowhere = iota
	hintInInteract
	hintOnRow5
)

// hintPlace is where ctx's deck shows the forward Hint (D7, P8).
func hintPlace(ctx *buttons.Context) int {
	c := ctx.User.Character
	switch {
	case ctx.State != buttons.StateFree, ctx.Room.RoomId == -1:
		return hintNowhere
	case !c.HasActiveQuest() && c.GetFocusQuestId() != 0:
		// Past a first quest with none active: Hint would only say "no
		// current quests", so it stays in More > Help.
		return hintNowhere
	case buttons.GridOf(ctx.Deck) == buttons.GridSideways:
		return hintOnRow5
	}
	return hintInInteract
}

// hintButton is Hint's one button, in More > Help and brought forward.
func hintButton() buttons.Item {
	return buttons.Item{Label: `Hint`, Aria: `Hint: what to do next`, Line: `hint`}
}

// hintItem is Interact's last item when hintPlace says so, a shortcut of
// kind hint (P11).
func hintItem(s *interactScan) (buttons.Item, bool) {
	if hintPlace(s.ctx) != hintInInteract {
		return buttons.Item{}, false
	}
	it := hintButton()
	it.Home, it.Kind = buttons.HomeShortcut, `hint`
	return it, true
}

// hintProvider fills row 5's first cell when hintPlace says so.
type hintProvider struct{}

// Slot is row 5's first cell.
func (hintProvider) Slot() string { return buttons.CellShortcut1 }

// Kind is hint.
func (hintProvider) Kind() string { return `hint` }

// Face shows Hint on row 5.
func (hintProvider) Face(ctx *buttons.Context) (buttons.Face, bool) {
	if hintPlace(ctx) != hintOnRow5 {
		return buttons.Face{}, false
	}
	it := hintButton()
	return buttons.Face{Label: it.Label, Aria: it.Aria, Key: `hint`}, true
}

// Line runs hint while it is still on row 5.
func (hintProvider) Line(ctx *buttons.Context, long bool) (string, bool) {
	if long || hintPlace(ctx) != hintOnRow5 {
		return ``, false
	}
	return `hint`, true
}

// Level opens nothing.
func (hintProvider) Level(*buttons.Context, buttons.Descriptor) (buttons.LevelFace, bool) {
	return buttons.LevelFace{}, false
}
```

The aria "Hint: what to do next" fits both answers a bare hint gives (a quest's step, or how to
find one). In `touch_interact.go`, append to `interactActions` after `plant`:

```go
	{key: `hint`, item: hintItem},
```

and change the comment above the table from "(Hint arrives with plan 3b)" to "(Hint, last, is
D7's shortcut item: touch_hint.go)".

- [ ] **Step 4: the pins Hint moves.** The default test user has no quest (H25), so Interact now
  ends with `hint` for it. Update the two `keysOf` expectations at `touch_interact_test.go:100`
  and `:182` to end with `"hint"`, and any other `keysOf` or exact Interact key list the run
  names. List each updated test in the commit message.
- [ ] **Step 5:** `go test ./internal/usercommands/ -run 'TestHint_|TestInteract_|TestMore_' -count=1`.
  Expected: PASS.
- [ ] **Step 6:** Commit: "touch: Hint comes forward with an active quest or none yet (D7 amended)".

### Task 6: Look around

**Files:** `internal/usercommands/touch_interact.go`, `touch_interact_test.go`.

- [ ] **Step 1: failing test** (replace `TestInteract_LookHasNoLongPressWhenNothingIsListed`):

```go
// Spec 3b section 2 (D8): Look's long level starts with Look around, which
// opens Scan and Track; what is here follows. The level is never empty, so
// Look always has its long press. Blinded, the level is Look around alone.
func TestInteract_LookAroundOpensScanAndTrack(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	ctx := interactCtx(user, room)
	lf, ok := interactProvider{}.Level(ctx, buttons.Descriptor{Slot: buttons.RoleInteract, Path: []string{"look"}})
	require.True(t, ok)
	require.Equal(t, lookAroundStep, lf.Items[0].Key, "Look around first")
	require.Greater(t, len(lf.Items), 1, "then the Skeleton and Bobrick")
	around, ok := interactProvider{}.Level(ctx, buttons.Descriptor{Slot: buttons.RoleInteract, Path: []string{"look", lookAroundStep}})
	require.True(t, ok)
	require.Len(t, around.Items, 2)
	require.Equal(t, "scan", around.Items[0].Line)
	require.Equal(t, "track", around.Items[1].Line)
	for _, it := range append(around.Items, lf.Items[0]) {
		require.NotEmpty(t, it.Aria)
	}

	blindForSpeechTest(t, user)
	blind, ok := interactProvider{}.Level(interactCtx(user, room), buttons.Descriptor{Slot: buttons.RoleInteract, Path: []string{"look"}})
	require.True(t, ok)
	require.Len(t, blind.Items, 1)
	require.Equal(t, lookAroundStep, blind.Items[0].Key)
}
```

- [ ] **Step 2:** `go test ./internal/usercommands/ -run TestInteract_LookAround -count=1`.
  Expected: FAIL, `lookAroundStep` undefined.
- [ ] **Step 3: implement** in `touch_interact.go`, replacing `lookItem` and `lookLevel`:

```go
// lookAroundStep is Look around's key and step (D8): a hyphenated word no
// ref or room noun takes.
const lookAroundStep = `look-around`

// lookItem: a tap looks at the room; a long press opens what is here, first
// Look around (D8). The level is never empty, so the corner mark always
// shows; for a screen reader the tap still looks at the room, "Look at the
// room" first, and the long press opens the list (D30, owner 2026-12-07
// "accept it").
func lookItem(*interactScan) (buttons.Item, bool) {
	return buttons.Item{Label: `Look`, Aria: `Look at the room`, Line: `look`, LongSub: `look`}, true
}

// lookLevel is Look's long level: Look around, then what is here
// (ruleLook's pick, as selPickLevel builds it: each at the sight its look
// needs, then the room's nouns and found hidden nouns, 3n). Look around's
// own level is Scan and Track.
func lookLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	if len(rest) == 1 && rest[0] == lookAroundStep {
		return buttons.LevelFace{Items: []buttons.Item{
			{Key: `scan`, Label: `Scan`, Aria: `Scan the ways out`, Line: `scan`},
			{Key: `track`, Label: `Track`, Aria: `Read the tracks here`, Line: `track`},
		}}, true
	}
	if len(rest) != 0 {
		return buttons.LevelFace{}, false
	}
	items := []buttons.Item{{Key: lookAroundStep, Label: `Look around`, Aria: `Look around: scan or track`, Opens: true, Sub: lookAroundStep}}
	if here, ok := s.selPickLevel(nil, s.selectFor(ruleLook), ruleLook.verb); ok {
		items = append(items, here.Items...)
	}
	return buttons.LevelFace{Items: items}, true
}
```

- [ ] **Step 4:** `go test ./internal/usercommands/ -run 'TestInteract_|TestNouns' -count=1`.
  Expected: PASS. A test that pinned Look's long level as exactly the room's list fails on the
  new first item: update its expectation to start with `lookAroundStep`, and name each such
  test in the commit message.
- [ ] **Step 5:** Commit: "touch: Look around opens Scan and Track (D8)".

### Task 7: Guards, the golden record and the built list

**Files:** `internal/usercommands/touch_more_test.go`, `button_home_guard_test.go`,
`testdata/touch_deck_golden.txt`, `internal/guards/touch_coverage_guard_test.go`,
`internal/buttons/coverage.yaml`.

- [ ] **Step 1: the asleep sight guard** (spec 6, "Asleep (R22 on More)"). Append to
  `touch_more_test.go` (add `"github.com/GoMudEngine/GoMud/internal/connections"` to its
  imports):

```go
// Spec 3b section 6: asleep, More's level and every group it allows are
// rendered and list nothing built from the room, on a phone held both ways
// and a wide deck. The premise shows the walk finds a room list awake.
func TestMore_AsleepListsNothingFromTheRoom(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	seedSleep(t)
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	user.Character.SetSkill(string(skills.Skullduggery), 3)
	wide := connections.DeckReport{Reported: true, Rows: 2, Cols: 9, Reserved: []int{}, Touch: true}
	walkMore := func(ctx *buttons.Context) (roomLines, lines []string) {
		buttons.Walk(ctx, func(v buttons.Visit) {
			if v.Root != buttons.RoleMore || v.Item == nil {
				return
			}
			lines = append(lines, v.Item.Line)
			if v.Item.Ref != `` {
				roomLines = append(roomLines, v.Item.Line)
			}
		})
		return roomLines, lines
	}
	awake, _ := walkMore(interactCtx(user, room))
	require.NotEmpty(t, awake, "premise: awake, Shadow lists who is here")
	fallAsleep(t, user)
	for _, deck := range []connections.DeckReport{uprightDeck, sidewaysTestDeck, wide} {
		ctx := &buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: deck}
		require.Equal(t, buttons.StateAsleep, ctx.State)
		roomLines, lines := walkMore(ctx)
		require.Empty(t, roomLines, "asleep on %dx%d", deck.Rows, deck.Cols)
		require.Contains(t, lines, `hint`, "asleep on %dx%d: Help was rendered", deck.Rows, deck.Cols)
		require.Contains(t, lines, `help`)
		require.NotContains(t, lines, `sneak`, "Stealth hidden")
	}
}
```

- [ ] **Step 2: one home for all eight rows.** In `button_home_guard_test.go` add:

```go
// Guard 6 for plan 3b-1a's eight rows: each command runs from one fixed
// tree, walked with everything that brings its button out (a quest, rank 3,
// a hooded lantern both ways).
func TestButtons_ThreeB1aCommandsHaveOneHome(t *testing.T) {
	user, room := hoodFixture(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	_, worn, why := user.Character.Wear(items.New(hoodTestLanternItem))
	require.True(t, worn, why)
	user.Character.SetSkill(string(skills.Skullduggery), 3)
	user.Character.QuestProgress = map[int]string{31: "start"}
	spawnShadowTargetForTest(t, room)
	want := map[string]string{`help`: buttons.RoleMore, `hint`: buttons.RoleMore,
		`sneak`: buttons.RoleMore, `shadow`: buttons.RoleMore, `hood`: buttons.RoleMore, `unhood`: buttons.RoleMore,
		`scan`: buttons.RoleInteract, `track`: buttons.RoleInteract}
	seen := map[string]bool{}
	for _, hooded := range []bool{false, true} {
		if hooded {
			_, err := Hood("", user, room, 0)
			require.NoError(t, err)
		}
		roots := homeRoots(&buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: uprightDeck})
		require.Empty(t, oneHomeViolations(roots))
		for cmd, root := range want {
			if len(roots[cmd]) > 0 {
				require.Equal(t, map[string]bool{root: true}, roots[cmd], cmd)
				seen[cmd] = true
			}
		}
	}
	for cmd := range want {
		require.True(t, seen[cmd], "%s was walked", cmd)
	}
}
```

`hoodFixture`'s room 2 needs a creature for Shadow's pick. `spawnShadowTargetForTest` stands for
the way the existing guard tests put a mob in a room: read `touch_interact_guard_test.go` and
use its helper by its real name. Add `items` and `skills` to the imports.

- [ ] **Step 3:** `go test ./internal/usercommands/ -run 'TestButtons_|TestMore_' -count=1`.
  Expected: PASS.
- [ ] **Step 4: the golden record.** Run
  `UPDATE_TOUCH_GOLDEN=1 go test ./internal/usercommands/ -run TestTouchDeck_Golden -count=1`,
  then `git diff --stat internal/usercommands/testdata/touch_deck_golden.txt` and read the diff.
  Expected changes only: More's face and level in every scene; Help, and Stealth where the
  scene's player has the skill or lantern; Hint as Interact's last item (upright) or on row 5
  (sideways) for scenes whose player has no quest or an active one, never asleep or in a fight;
  Look's long level gaining Look around and its two items; Look's corner mark in scenes where
  nothing was listed. Anything else is a bug: stop and report it.
- [ ] **Step 5: the cost guard (guard 9).** `go test ./internal/usercommands/ -run 'TestTouchGuard_' -count=1`.
  Expected: PASS with no pin changed. The pins measure one whole `BuildTop`, which asks every
  registered provider's face (H23), so More's face and Hint's face are measured there; neither
  reads the room. More's level is built only when opened, as every level is. If a pin moves,
  stop and report: do not re-pin upward.
- [ ] **Step 6: the built list.** In `touch_coverage_guard_test.go:202` append `` `3b-1a` `` to
  `touchPlansBuilt`, and in `coverage.yaml` drop the `plan: "3b-1a"` line from the eight rows
  (each keeps its `home`).
- [ ] **Step 7:** `go test ./internal/guards/ ./internal/buttons/ ./internal/usercommands/ ./internal/characters/ -count=1`.
  Expected: PASS.
- [ ] **Step 8:** Commit the guards, the golden and `coverage.yaml`: "touch: 3b-1a guards, golden and coverage".

### Task 8: Docs, checks and the hands-on test

**Files:** `internal/buttons/context.md`, `internal/usercommands/context.md`,
`docs/superpowers/specs/2026-12-09-touch-3b-more-items-design.md`.

- [ ] **Step 1:** `internal/buttons/context.md`: More's group keys and `moreGroupShown` (where
  R22 is described); providers now fill More and `shortcut-1` (Hint). `internal/usercommands/context.md`:
  `touch_more.go` (`moreProvider`, `moreGroups`, `fightAllows`), `touch_hint.go` (`hintPlace`,
  `hintProvider`), `ruleShadow`, `lanternHood`, and the `tutorial` command's removal wherever
  the file names it; `internal/characters/context.md`: `HasActiveQuest`,
  `StubSecretQuestsForTest`. Check every symbol named: `python tools/context_md_audit.py`.
- [ ] **Step 2:** The spec: in section 2's heading line add "(built as plans 3b-1a and 3b-1b,
  owner 2026-12-12)"; in its Help row strike "Tutorial (while in it)" with "(the `tutorial`
  command was removed, owner 2026-12-12: "I'd just remove the command entirely")"; in its Hint
  bullet record D7's reading ("in the tutorial" is no quest yet, plan 3b-1a).
  `docs/PATCH_NOTES.md`: a new dated section at the top:

```markdown
## 2026-12-12: More on the buttons

- On a phone or tablet, More now opens. Help holds Hint and Help. Stealth holds Sneak, Shadow, and Hood or Unhood when you have them.
- While you have a quest, or before your first one, Hint sits at the end of Interact (on a phone held sideways, on the bottom row).
- Hold Look for Look around, which offers Scan and Track.
- The `tutorial` command is gone.
- A new character's first question now says plainly that choice 1's lessons can't be had later.
```
- [ ] **Step 3: the gate** (dogmud-shipping's pre-push order): `go build ./...`, `go vet ./...`,
  `go test ./... -count=1`, the jstest suite, and the detached-worktree boot check. Record each
  result in the PR body.
- [ ] **Step 4: item sanity check (spec 6a).** This plan changes no item command; run
  `go test ./internal/usercommands/ -run Inventory -count=1` to show `inventory`'s golden is
  untouched, and say so in the PR.
- [ ] **Step 5: playtest.** A goals file (ephemeral, `--checkout` the worktree) for a
  Skullduggery 3 character with a hooded lantern and an active quest: type `hint`, `help`,
  `sneak`, `shadow <mob>`, `hood`, `unhood`, `scan`, `track`, each answering as before; `sleep`,
  then confirm the deck's More level (the harness's `Char.Buttons` read) holds Help only.
- [ ] **Step 6: hands-on (before merge).** Start a test server on a private port from the
  worktree; owner or Malia on the S21, with a new character made through `new`:
  1. In The Void: More > Help shows Hint and Help; the forward Hint is not on the deck. Type
     `tutorial`: the game does not know the word, and you stay in The Void.
  2. Take `start`: the 1/2/3 question says you can't come back to choice 1 later, and that
     choice 3 can still reach the Coulee on foot or by its portal. Then before talking to anyone: Hint is Interact's last item upright; turn
     the phone sideways and it moves to the bottom row's first cell, and Interact no longer has
     it.
  3. Long-press Look: Look around is first; open it: Scan and Track each answer.
  4. Type `sleep`: the forward Hint goes on both grids; More still opens to Help.
  Kill the server by PID when the test is done.
- [ ] **Step 7:** PR with `--repo pruuk/DOGMud`; merge when green and the hands-on passes.

## Amendment 2026-12-12: after the first hands-on (owner rulings)

The owner's words, from the hands-on round on PR #1039:

- "hint maybe shouldn't be nested under interact anyways. It really isn't interaction with the
  world." Then: "we could just put hint in the quest panel", and for now "just nest it directly
  under more for now".
- "I don't really like the hint button going away when asleep. I would just have it replace the
  interact button." Asked when: same rule as awake (an active quest, or none taken yet). Asked
  about the sideways cell: keep it.
- "should help actually be a top level button of its own and have common help commands under
  it?" Asked what it opens: "All topics" then the categories typed `help` uses; "#1 is fine. We'll
  be breaking our nesting levels rule, but I think it is ok to have this exception".
- "We don't actually have a discord. That is a holdover from GoMud." Remove it in #1039.
- For plan 3b-3 (tablets): "any of the menus that only has 2 nested buttons under it should
  probably just get flattened out into the level above with 2 buttons instead of 1."
- Info menu considered and dropped: no other command is worth adding (owner).

What changes in this PR:

- **M1, Hint out of Interact.** Interact loses its `hint` action. Awake upright, no Hint outside
  More. Awake sideways, Hint keeps row 5's first cell (the shortcut). Asleep, in both grids, Hint
  takes Interact's cell (Interact is hidden asleep, R22), under the same rule as the shortcut:
  an active quest or none taken yet, never in The Void. Done the way the deck already gives a
  sleeper Wake in the other-exits cell: find that mechanism and use it, no second one.
- **M2, More's top level.** Character, Companions, Recover, People, Stealth, Hint, Help. Hint is
  one button that runs `hint` (always shown, in a fight and asleep too: it reads no room). The
  Help group is gone; Help is its own button.
- **M3, Help's level.** More's Help button works as Interact's Look does: a tap runs `help`
  (the index) and a long press opens the categories, so it carries the short-and-long-press
  mark (owner 2026-12-12, at the second hands-on: "The top level help button doesn't have the
  little indicator that it is both a short and long press button"). There is no separate "All
  topics" item. The long level is one button per category typed `help` lists
  (`keywords.GetAllHelpTopicInfo`, its `Category`, in the index's own order), then Skills for
  the skill topics. A topic runs `help <topic>`. Admin topics and topics with no help page
  (`templates.Exists`) are left out, as the typed index marks them. Shown in a fight and
  asleep. One level deeper than the nesting rule: the owner's exception. **A category with a
  page of its own** (owner 2026-12-12: "some of the help categories are themselves a helpfile.
  They need a long and shortpress functionality of their own. Example: Help --> Combat (this is
  a helpfile of its own w/ sub-helpfiles about combat things below it) --> Ambush. Others don't
  have their own helpfile like the 'General' category"): the same check the index uses for a
  topic (`helpPageExists`, `templates.Exists` of `help/` + `keywords.TryHelpAlias(name)`). Its
  button's tap runs `help <category>` and a long press (`LongSub`) opens its topics, minus its
  own name. A category with no page opens on a tap, as before. Skills follows the same rule
  (`skills` has a page). Shipped today: Character, Combat, Quests and Skills have pages.
- **M4, `discord` removed:** the command, its help page, its keyword, its coverage row, a
  `TestDiscord_PlayersCannotTypeIt` beside the tutorial one, and a patch-notes line.
- **M5, coverage:** `hint` is "More > Hint" (plan 4c moves it to the quest panel); `help` is
  "More > Help".
- **M6, spec:** section 4 (3b-3) gains the two-item folding rule in the owner's words; section 2
  records M1 to M3 and the nesting exception.
- **M7, Party, the nested mark, Scout (owner 2026-12-12):** "I would match the category name to
  the helpfile. I'd say the category and helpfile should be 'Party'. It also fits on a button
  better. The more button itself should have the indicator that it has stuff nested under it
  (we should do a sanity check and make sure all of these menus are correctly showing the little
  carrot in the corner if they have nested items. 'Look Around' under 'Look' doesn't have the
  carrot either. Also, can we pick a better/shorter word/phrase than 'look around'?" He picked
  "Scout". (1) The help category key `parties` becomes `party` in the dogmud and default
  `keywords.yaml` and the follow module's overlay, so More > Help > Party taps to `help party`
  and holds for its other topics by the M3 page rule. (2) One rule, the class `deck-nest`
  (`touchdeck.js` `classOf`): a server button that is `long`, `opens` or `longOpens`, and the
  other-exits cell when it has exits, wear the corner mark; a plain press does not. It replaces
  `.deck-long::after` in `dashboard.css`. Menu (folds the bars), More and the page cell
  (page turns) open no level and keep no mark. (3) "Look around" is labelled Scout everywhere
  in this plan, in the buttons and the patch notes; the step key `look-around` stays (wire
  only, never shown), and the coverage homes read "Interact > Look (long) > Scout > Scan".

Decisions taken without asking: Hint sits before Help in More (both are "about the game"; R8's
order otherwise unchanged); Skills is one category button, as the typed index has one Skills
heading; uncategorized command topics (`all`) get no category button, as the typed index lists
them under no heading (a tap on Help shows them).

Re-test (hands-on): steps 1, 2 and 4 again, plus: in More, Help shows the corner mark, a tap
shows the help index, and a long press, a category and a topic show that topic's page; asleep, Hint is in Interact's place on both grids; `discord` is not recognized.

## Interim (P24)

Until 3b-1b, More holds only Stealth and Help; Companions, Recover and People (and the posture
row) stay typed. Until 3b-2, no Character group and no Items cell. Until 3b-3, a wide deck
shows More as on a phone, and awake shows Hint only in More (amendment M1).

## Review record

- 2026-12-12 skeptics BAR, 6 reviewers, report
  `docs/superpowers/plans/skeptics-reviews/2026-12-12-touch-command-bar-3b1a-more-frame-20261212-081444.md`:
  13 findings, 5 concerns, 2 observations. Verified against source and taken: A-001 (fight flag
  read from the registry), A-002 (D7 read as "no quest yet"),
  A-003 (secret case, command tied to the table), A-004 (one-home test for every row),
  A-005 (fight tests), A-006 (stale Shadow press, aria), A-007 (one `hintPlace`;
  no forward Hint asleep), A-008 (the rule tested on another role), A-009 (Unhood and a hoodless
  light), A-010 (asleep check moved to tests and playtest), A-011 (file map; guard 9 already
  measures faces through `BuildTop`, H23), A-012 (ordered level), A-013 (Help asserted asleep),
  A-014 (confirmed: typed `tutorial` works in The Void; the owner removed the command), A-015 (confirmed: two
  `keysOf` pins, Task 5 Step 4), A-017 (`selPickLevel` reused), A-020 (decision row).
  Dismissed: A-016 (the fixture room has the Skeleton and Bobrick, H24). A-018 checked: scan
  answers a blind player with look's dark line (H16); decision kept. A-019 noted: More's level
  builds Shadow's selection asleep before buttons drops Stealth; cost only on opening More.

## Questions for the owner

Answered 2026-12-12. Asked: (1) `tutorial` is allowed in a fight and ends it for an onboarding
character; keep it on the deck as typed play has it, or hide it? (2) Typed `tutorial` works in
The Void, past `Start`; refuse it there? Owner: "1. I'd just remove the command entirely. we
don't need it 2. Same". Built as Task 2 Step 5. Then, approving the plan: "I think one small
addition. We should state plainly in the 1/2/3 choice at the beginning that there is no way
back to 1 if you choose 2 or 3 ... Other than that, lgtm". Built as Task 2 Step 6a. None open.

## Deploy notes

The player command `tutorial` is gone (help page and keyword too). The veteran welcome in
Thornwall no longer ends with "Type tutorial ...". The start question carries one new line
saying choice 1 cannot be had later. No save format change.
