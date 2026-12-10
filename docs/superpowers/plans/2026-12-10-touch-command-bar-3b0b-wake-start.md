# Touch 3b-0b: Wake, Stand and The Void's start exit (implementation plan)

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development
> (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use
> checkbox (`- [ ]`) syntax for tracking.

**Goal:** while asleep, a Wake button sits where Other exits was; awake and still seated or
down, Stand is there (as built). A new character in The Void sees one exit, **start**, and
taking it (typed, `go start`, or the button) begins the game. The coverage table takes the
owner's 2026-12-09 rulings on the rows spec 1.4 names.

**Status:** approved by the owner 2026-12-10 ("the touch plan is approved"), after the skeptics
plan review. Build subagent-driven.

**Spec:** `docs/superpowers/specs/2026-12-09-touch-3b-more-items-design.md`, sections 1.2,
1.3, 1.4 and the 3b-0 lines of section 6, approved 2026-12-09. Plan 3b-0a (items) merged
2026-12-10 as PR #1033. Issue #779.

**Architecture:** the stand cell's one provider (`touch_stand.go`) reads one posture helper,
`forwardPosture`, which says Wake while asleep and Stand while seated or down; the stand
cell is shown asleep as well as free. The Void's exit is renamed in its room YAML, and `Go`
runs `Start` when the exit taken is room -1's `start`. Coverage rows change in
`coverage.yaml`, and the guard's typed-only ruling check learns a second ruling date.

**Tech stack:** Go (internal/usercommands, internal/buttons, internal/guards), room YAML,
plain JS (touchdeck.js, a comment and a jstest), Node jstest, Go tests.

**Worktree:** `C:\Users\Calabe Davis\workspace\worktrees\DOGMud-touch-3b0b`, branch
`feat/touch-3b0b-wake-start`, off master `85da0182b`.

## Facts verified against source (master `85da0182b`, 2026-12-10)

| # | Fact | Source |
|---|---|---|
| G1 | The stand cell's provider is `standProvider` (slot `buttons.CellStand`, kind `stand`). `Face` shows Stand while `standsUp` (sitting, prone or supine) and not fighting; `Line` returns `stand` | `internal/usercommands/touch_stand.go` |
| G2 | `cellShown` shows `CellOtherExits`, `CellActing` and `CellStand` in the free state only | `internal/buttons/layout.go:197` (`case CellOtherExits, CellActing, CellStand`) |
| G3 | `forwardButton` asks the stand cell first; while it shows a face, the acting cell is not read and the other-exits button yields its place | `internal/buttons/top.go:82` |
| G4 | `ShortcutKinds` lists `wake`; no provider has that kind. The closed list is pinned in a test | `internal/buttons/layout.go:86`; `internal/usercommands/button_home_guard_test.go:154` |
| G5 | `cellKinds` gives the stand cell the one kind `stand`; `checkProvider` refuses any other kind there | `layout.go:60-65`; `provider.go:339-358` |
| G6 | A shortcut's id is `ShortcutId(user, cell, face.Key)`; a new key issues a new id. `Press` re-reads the face and refuses an id whose key no longer matches (`currentFace`) | `internal/buttons/ids.go:157`; `level.go:72-85, 322-347` |
| G7 | `StateOf` says combat before asleep, so a sleeper in a fight is in the combat state | `internal/buttons/state.go:15-31` |
| G8 | The dispatcher wakes a sleeper before any command but `sit` and `rest` (`keepsSleep`); bare `wake` then does nothing more. A test drives it: `TryCommand("wake")` clears `conditions.Sleeping`, and a sleeper given only the condition is still standing | `internal/usercommands/usercommands.go:55-67`; `wake.go:28-32`; `sit_test.go:120-144` |
| G9 | The client blanks the other-exits cell in any state but free, then draws every `command` button the server sends at its cell over it | `_datafiles/html/public/static/js/touchdeck.js:1059-1081` |
| G10 | The Void (room -1) has one exit, `drift`, to room -1, and two idle messages that do not name it | `_datafiles/world/dogmud/rooms/shadow_realm/-1.yaml` |
| G11 | A typed word naming a known exit becomes `go <word>` before any command is looked up, and the original rest is dropped | `usercommands.go:414-418` |
| G12 | `Start` runs only in room -1. It opens the onboarding prompt (`StartPrompt("start", rest)`); each typed answer re-runs `start ` (`RoutePromptInput` returns `p.Command + " " + p.Rest`), and the answers live in the prompt, not in rest | `internal/usercommands/start.go:23-33`; `internal/users/userrecord.promptroute.go:64-67`; `confirm_menu_test.go:370-380` |
| G13 | `Go` resolves the exit with `actions.FindKnownExit` and returns false for an unknown non-compass word | `internal/usercommands/go.go:76-90` |
| G14 | Room -1 shows the alert "Type start to begin playing." | `internal/rooms/roomdetails.go:58, 110-111` |
| G15 | Coverage rows today: `knee`, `stomp` home "Attack > special moves (Kick)"; `tailsweep` "(Trip)"; `gearup`, `keyring`, `trash` panel `4b`; `ask` typed "free-text chat with your bonded companion"; `alias`, `macros` typed "alias and macros (spec 7.5)"; `quit` typed "spec 7.5"; `start` typed "account creation only"; `wake` home "More > Recover (posture row, P10)" plan `3b-0b`; `companion`, `companions`, `dismiss` home "More > People > Companions and Pets" plan `3b-1`; `pet`, `pets` same home, plan `3b-0b`; `stand` plan `3b-1` | `internal/buttons/coverage.yaml` |
| G16 | The guard knows plans `3a-2`, `3b-0a` to `3b-3`, `3c` to `3g`; `touchPlansBuilt` is `3a-2, 3f, 3c, 3e, 3b-0a`; `ownerTypedProblems` checks a fixed verb list cites "owner 2026-11-28" | `internal/guards/touch_coverage_guard_test.go:36, 202, 230-275` |
| G18 | The Void's `drift` is named only in its room YAML: no help template, keyword, playtest goal or profile names it (every other `drift` in the data is the mutation or grapple sense) | `grep -rniw drift` over `_datafiles/world/dogmud/templates`, `rooms/shadow_realm`, `keywords.yaml`, `tools/playtest/goals`, `tools/playtest/profiles`, `engine-profile.yaml`, `internal/playtestprofiles` |
| G19 | The Map tab's grid (`mapCells`) draws 2b's T and exits from Room.Info and overlays only the server's Flee; it shows no Stand while seated today, and no other server shortcut | `touchdeck.js:1020-1049` |
| G20 | `Start` and `Go` up to the exit lookup read no input flags; the only flag handling in `go.go` is the delayed-step requeue, after the exit is resolved | `grep CmdButton\|CmdTyped` over `start.go`, `go.go` (only `go.go:240-247`) |
| G17 | Test helpers: `interactCtx` (state from `StateOf`, the upright deck), `otherExitsPlace`, `sitDown`, `forgetDeck`, `rooms.SeedRoomsForTest`, `conditions.SeedConditionsForTest` | `touch_interact_test.go:27`; `touch_stand_test.go:14`; `touch_cast_test.go:75`; `touch_combat_test.go:59`; `internal/rooms/test_helpers.go:29` |

## Decisions taken without asking

| Decision | Why | If wrong |
|---|---|---|
| Wake comes from the stand cell's existing provider, kind `stand`; `wake` leaves `ShortcutKinds` | The cell takes one kind (G5), and spec 1.2 asks for one posture helper so the two never disagree. A second provider in the same cell would need the cell's closed kind rule loosened. The `wake` kind has no provider today (G4) | Keep `wake` in the list unused, or give the cell two kinds |
| `forwardPosture` is the getting-up move only (Wake or Stand). 3b-1's posture list for Recover calls it for its getting-up entry and adds Rest and Sleep itself, so the cell and the row share one rule | Spec 1.2 says the cell shows the list's "first", but section 2 orders a standing player's list Rest first; the cell must never show Rest or Sleep. Review A-003. 3b-1 settles the list's order with the owner | Build all four now |
| The Map tab gets no Wake | The Map grid shows no Stand while seated either (G19): it is 2b's T and exits plus Flee. A move from it wakes and walks (D31), so a sleeper is not stuck there. Review A-001 | Overlay the stand cell's server button on the Map grid (Wake and Stand together) |
| The client keeps blanking the other-exits cell while asleep and draws the server's Wake over it (G9); only its comment changes | Spec 1.2's "stops blanking" is met by what the player sees; without a server button (a stale top) a blank is right, since Other exits is free-state only on the server too. Review A-004 | Drop `asleep` from the blanking test |
| In a fight, Stand on the Flee cell stays `fleeProvider`'s (`actions.FleePosition`), outside `forwardPosture` | That cell is Flee's and its Stand was ruled with it (plan 3c O15); asleep in a fight is the combat state (G7). Review A-010 | Route it through `forwardPosture` too |
| Spec 6a's item sanity check does not apply; a creation-flow playtest stands in for it (Task 5) | 3b-0b changes no item code. 6a lists The Void's exit as a 3b-0 change, so the onboarding walk is the check that does apply. Review A-005 | Run the full 6a goals file as well |
| Wake's face: label "Wake", aria "Wake up", line `wake`, no hazard edge | `wake` is the typed word the game already tells a sleeper to use (`actions.SitRefuseAsleep`) | Another word |
| `Go` calls `Start` for room -1's `start` exit only; no exit-to-command registry | Spec 1.3 and its own decision row: one case | A general hook |
| Typed `start <words>` loses its words (G11), as any exit word does | `start`'s questions are answered one per line; nothing types words after `start`. Checked: `Start("", ...)` is how every test and every answer re-run calls it (G12) | Pass the rest through the dispatcher's exit rewrite |
| `wake`'s row becomes built (no plan), its home the shortcut this plan ships; 3b-1 adds Recover to the same row when it builds it | The guard allows one row per verb, so built and pending cannot be split; marking the row pending 3b-1 would call a shipped button unbuilt. Review A-007 | Keep it pending 3b-1 naming both places, as `stand`'s row does |
| The owner's 2026-12-09 typed-only verbs (`gearup`, `keyring`, `trash`, `ask`, `quit`, `pet`, `pets`) get a guard list like the 2026-11-28 one | Global rule: a ruling is recorded where it is enforced | Comments only |

## File map

- Modify `internal/usercommands/touch_stand.go`: `posture`, `forwardPosture`, Face and Line
  through it.
- Modify `internal/buttons/layout.go`: `cellShown` (stand cell asleep), `ShortcutKinds`
  (drop `wake`), comments at `CellStand` and `cellShown`; `top.go` `forwardButton` comment.
- Modify `internal/usercommands/button_home_guard_test.go:154` (the pinned kinds).
- Create `internal/usercommands/touch_wake_test.go`.
- Modify `_datafiles/world/dogmud/rooms/shadow_realm/-1.yaml`; `internal/usercommands/go.go`.
- Create `internal/usercommands/void_start_test.go`.
- Modify `_datafiles/html/public/static/js/touchdeck.js` (comment at the blanking line);
  `tools/jstest/touchdeck-buttons.test.js` (one check).
- Modify `internal/buttons/coverage.yaml`; `internal/guards/touch_coverage_guard_test.go`.
- Docs: `internal/buttons/context.md`, `internal/usercommands/context.md`,
  `docs/PATCH_NOTES.md`, `docs/README.md`.

### Task 1: Wake in the stand cell, through one posture helper

**Files:** `touch_stand.go`, `layout.go`, `top.go` (comment), `button_home_guard_test.go`,
create `touch_wake_test.go`.

- [ ] **Step 1: failing tests** in `touch_wake_test.go`. Seed a sleep condition as
  `sit_test.go:120-127` does (id 15, flags `Sleeping`, `CancelOnAction`, `CancelOnDamage`).
  Use `getTestUserAndRoom`, `forgetDeck`, `interactCtx`, `otherExitsPlace`.
  - `TestWake_AsleepWakeTakesTheOtherExitsCell`: asleep, out of a fight. `StateOf` is
    `asleep`; the other-exits place holds one button: label `Wake`, aria `Wake up`, home
    `buttons.HomeShortcut`, id `buttons.ShortcutId(user.UserId, buttons.CellStand, "wake")`,
    no `Warn`. `buttons.Press` on it gives line `wake`, OK. Then
    `TryCommand("wake", "", user.UserId, events.CmdSkipScripts)` clears `Sleeping`.
  - `TestWake_StaleAfterWaking`: take the Wake button's id; wake the player (remove the
    condition); `Press` on the old id is not OK, whatever the cell now shows (G6).
  - `TestWake_AsleepAndSeatedShowsWakeNotStand`: `sitDown`, then asleep: the place is Wake.
    Wake the player while still seated: the place is Stand, and its id is the `stand` key's.
    `Press` on the old Wake id is then not OK and gives no line: a late Wake press never
    stands the player (G6; review A-008).
  - `TestWake_TableOfPostures`: one table over standing, sitting, prone, supine and asleep,
    each out of a fight, asserting the face label in the stand cell's place (`Other exits`,
    `Stand`, `Stand`, `Stand`, `Wake`); prone and supine set as `TestStand_Prone...` does.
  - `TestWake_AsleepInAFightIsTheCombatState`: asleep and in combat, `StateOf` is
    `combat` and `standProvider{}.Face` is not ok (fighting), so no Wake is offered there (G7).
- [ ] **Step 2:** run `go test ./internal/usercommands/ -run 'TestWake_' -count=1`: FAIL
  (no Wake face; the stand cell not shown asleep).
- [ ] **Step 3: implement** in `touch_stand.go`:

```go
// posture is a getting-up button the stand cell can show: its face key
// (its shortcut id's content key), label, spoken label and line.
type posture struct {
	key, label, aria, line string
}

var (
	postureWake  = posture{key: `wake`, label: `Wake`, aria: `Wake up`, line: `wake`}
	postureStand = posture{key: kindStand, label: `Stand`, aria: `Stand up`, line: `stand`}
)

// forwardPosture is the one getting-up rule (spec 3b section 1.2): the move
// that gets c up now, ok false when none does. Asleep, Wake (the dispatcher
// wakes a sleeper on any command but sit and rest, so `wake` is the line the
// game itself tells a sleeper to type); awake and seated or down, Stand. The
// stand cell shows it; More > Recover's posture row (plan 3b-1) calls it for
// its getting-up entry and adds Rest and Sleep itself, which never come
// forward into the cell. In a fight the Flee cell's Stand is fleeProvider's
// (plan 3c O15), not this.
func forwardPosture(c *characters.Character) (posture, bool) {
	switch {
	case c == nil:
		return posture{}, false
	case c.HasConditionFlag(conditions.Sleeping):
		return postureWake, true
	case standsUp(c):
		return postureStand, true
	}
	return posture{}, false
}
```

  `Face`: not fighting and `forwardPosture` ok; `Label`, `Aria`, `Key` from it; `Warn:
  warnIfAtRisk(c)` only for Stand. `Line`: `forwardPosture(c).line`. Update the file's top
  comment (Wake now shares the cell; the kind stays `stand`).
  In `layout.go` `cellShown`, split `CellStand` out:
  `case CellStand: return state == StateFree || state == StateAsleep`. Drop `wake` from
  `ShortcutKinds` and its comment; fix the comments at `CellStand` (`layout.go:45-49`),
  `cellShown`'s doc, and `top.go:76-81`. Update the pinned map in
  `button_home_guard_test.go:154`.
- [ ] **Step 4:** `go test ./internal/buttons/ ./internal/usercommands/ -count=1` PASS
  (the Stand tests in `touch_stand_test.go` unchanged).
- [ ] **Step 5:** commit `feat(touch): Wake takes the stand cell while asleep`.

### Task 2: The client shows the cell while asleep

**Files:** `touchdeck.js`, `tools/jstest/touchdeck-buttons.test.js`.

- [ ] **Step 1: test:** in `touchdeck-buttons.test.js`, a top with `state: 'asleep'` and one
  `command` button at the other-exits cell's index (label `Wake`) drawn by `TD.deckCells`:
  that cell is the server's button, not empty. Run it. G9 says it may pass already: if it
  does, keep it as the lock and change no code.
- [ ] **Step 2:** fix the comment at the blanking line (`touchdeck.js:1073`): asleep the server
  sends Wake there and it is drawn over the blank.
- [ ] **Step 3:** every `tools/jstest/*.test.js` and `node --check` on `touchdeck.js` PASS.
  Commit `test(touchdeck): Wake is drawn in the other-exits cell while asleep`.

### Task 3: The Void's exit is `start`

**Files:** `-1.yaml`, `go.go`, create `void_start_test.go`.

- [ ] **Step 1: failing tests** in `void_start_test.go`, with room -1 seeded by
  `rooms.SeedRoomsForTest` as the shipped room is (one exit `start` to -1), a test user in
  room -1 and `confirmUsers` as `confirm_menu_test.go` uses it:
  - `TestVoidStart_EachWayInRunsStartOnce`: one table over the three ways in (review
    A-002): typed `TryCommand("start", "", ...)`; `TryCommand("go", "start", ...)`; and the
    deck's line (below), run with a real press's flags
    `events.CmdTyped|events.CmdFromClient|events.CmdButton` (review A-009; G20). Each opens
    the onboarding prompt with its first question sent exactly once (count it in
    `drainSentText`, as `TestStart_VeteranDeclineAnnouncesOnce` counts), and leaves the
    player in room -1, not moved by the exit.
  - `TestVoidStart_OnboardingFinishesThroughTheExit`: after typed `start`, answer every
    question through `u.RoutePromptInput(line, true)` then `TryCommand` of the returned line,
    as `world.processInput` does, choosing the route as
    `TestStart_VeteranDeclineAnnouncesOnce` does. At the end the prompt is closed
    (`u.GetPrompt()` nil after `ClearFinishedPrompt`) and the player is no longer in room
    -1. Each re-run goes through the exit rewrite (G11), so this is the case it could break.
    The implementer reads `start.go` for the questions and the room `Start` puts a player
    in, and asserts that room.
  - `TestVoidStart_StartExitElsewhereOnlyMoves`: a room 9071 with an exit named `start` to
    room 2: `go start` moves the player to room 2 and opens no prompt.
  - `TestVoidStart_TheShippedVoidHasOneStartExit`: read the shipped `-1.yaml`: exactly one
    exit, named `start`, to room -1.
  - The deck: in room -1, `TestVoidStart_TheDeckOffersStart`: the other-exits level lists
    one item, `start`, and resolving it (`buttons.Resolve`, movement ids) gives the line the
    first test runs as the deck's way in.
- [ ] **Step 2:** run them: FAIL (the exit is `drift`; `go start` moves).
- [ ] **Step 3: implement.** `-1.yaml`: rename `drift:` to `start:` (still `roomid: -1`).
  Nothing else names The Void's `drift` (G18); re-run that grep after the change and expect
  only the mutation and grapple senses.
  `go.go`, right after `FindKnownExit` resolves an exit:

```go
	// The Void's one exit is `start` (spec 3b section 1.3, owner
	// 2026-12-09): taking it, typed, by `go start` or by its button,
	// begins the game rather than moving. Typed `start` reaches here too,
	// since a word that names an exit becomes `go <exit>` first.
	if room.RoomId == -1 && exitName == voidStartExit {
		return Start(``, user, room, flags)
	}
```

  with `const voidStartExit = "start"` beside it, documented.
- [ ] **Step 4:** `go test ./internal/usercommands/ -count=1` PASS, including the existing
  `confirm_menu_test.go` start tests and `go_screens_test.go`.
- [ ] **Step 5:** commit `feat(void): The Void's exit is start, and taking it begins the game`.

### Task 4: Coverage rows and the guard

**Files:** `coverage.yaml`, `touch_coverage_guard_test.go`.

- [ ] **Step 1: guard first.** `ownerTypedProblems(rows, verbs, ruling string)`: the
  ruling's cite is a parameter. `TestTouchCoverage_OwnerTypedOnlyRowsHold` checks both lists:
  `touchOwnerTypedOnly` with `owner 2026-11-28`, and a new `touchOwnerTypedOnly1209`
  (`gearup`, `keyring`, `trash`, `ask`, `quit`, `pet`, `pets`) with `owner 2026-12-09`. The
  can-fail test gains one case for the new cite. Run: FAIL (the rows are not typed yet).
- [ ] **Step 2: rows** (spec 1.4, the owner's words where the spec quotes them):
  - `knee`, `stomp`: home "Attack > special moves (Kick; owner 2026-12-09: \"knee and stomp
    are conditional kick actions ... We don't need separate buttons for those.\")";
    `tailsweep`: home "Attack > special moves (Trip with a tail; owner 2026-12-09: \"We
    don't need separate buttons for those.\")".
  - `gearup`, `keyring`, `trash`: typed "owner 2026-12-09: \"Thos can all stay out\"".
  - `ask`: typed "owner 2026-12-09: only for an AI companion we will never enable".
  - `alias`, `macros`: panel `4e`.
  - `quit`: typed "owner 2026-12-09: the Leave Game button at the top of the web client".
  - `start`: home "The Void's start exit (Other exits > start)", no plan.
  - `wake`: home "asleep, the other-exits cell (Wake)", no plan: built here. Plan 3b-1 adds
    "More > Recover (posture row, P10)" to it when it builds Recover.
  - `companion`, `companions`, `dismiss`: home "More > Companions", plan `3b-1`.
  - `pet`, `pets`: typed "owner 2026-12-09: no player can get a pet".
- [ ] **Step 3:** `touchPlansBuilt` gains `3b-0b`. `go test ./internal/guards/ -count=1` PASS.
- [ ] **Step 4:** commit `test(guards): coverage rows by the owner's 2026-12-09 rulings`.

### Task 5: Docs, checks and the hands-on test

- [ ] **Step 1:** `internal/buttons/context.md` (the stand cell shows asleep; `ShortcutKinds`),
  `internal/usercommands/context.md` (`forwardPosture`; The Void's start). Run
  `python tools/context_md_audit.py`.
- [ ] **Step 2:** `docs/PATCH_NOTES.md`: "On a phone or tablet, a Wake button takes the place
  of Other exits while you sleep. A new character's first room now has one exit, start;
  taking it begins the game, and typing start still works." `docs/README.md`: this plan and
  the two new test files.
- [ ] **Step 3:** pre-push gates (`dogmud-shipping`): gofmt, `go build ./...`,
  `go test ./...` (the root package holds guards too), every jstest and `node --check`,
  `bash tools/lint.sh`, boot check.
- [ ] **Step 4: creation-flow playtest** (spec 6a's check for this plan; the item goals do not
  apply, see the decisions): a goals file `tools/playtest/goals/2026-12-10-void-start.yaml`
  with `ephemeral: creation_flow: true`, goals: the first room lists one exit, `start`;
  typed `start` begins onboarding and every question is answered to arrival; a second
  character takes `go start` instead and arrives the same way; neither is ever moved back
  into The Void. Run `/playtest local --checkout <worktree> feature-tester` on it; check
  each claim against the raw `events.jsonl`; file what is found.
- [ ] **Step 5:** skeptics CAR on the branch diff; field-feedback entry; fix what holds up.
- [ ] **Step 6: hands-on (owner or Malia, on a phone or tablet), ordinary player steps
  only:** create a character with `new`. In the first room, see `Exits: start`; open Other
  exits and tap `start`: the first question appears; answer them and arrive. Later, type
  `sleep`: on the deck (not the Map tab, which keeps its arrows and exits), Wake shows where
  Other exits was; tap it and you are awake. Type `sit`: Stand shows there; tap it and you
  stand, and Other exits is back.

## Review record

Skeptics plan review 2026-12-10 (`docs/superpowers/plans/skeptics-reviews/2026-12-10-touch-command-bar-3b0b-wake-start-20261210-124232.md`):
10 items. Taken: A-002 and A-009 (each way into `start` exactly once, onboarding finished,
a real press's flags), A-003 (forwardPosture is the getting-up rule only), A-004, A-005,
A-006 (G18), A-007 (the wake row built), A-008 (an old Wake id pressed while Stand shows),
A-010 (recorded). Pushed back: A-001 (Wake on the Map tab): the Map grid shows no Stand
either (G19), so Wake follows the built Stand; recorded as a decision for the owner.

## Questions for the owner (before building)

None. The decisions above are listed for review.
