# Touch command bar, plan 3d: one target selector for every button (implementation plan)

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Every touch button that acts on something reads its default target and its legal targets from one file, `internal/usercommands/touch_targets.go`, through one rule table and one selection function. Players see no change, except that enchanting one of two rings, wrists, weapons or shields asks which one. The Target button is dropped.

**Architecture:** A `targetRule` per button verb (or a constructor per family: spells, moves, enchant recipes) names the kind of thing it takes, the sight a room object needs, the game's own legality check, and a default rule. `(*interactScan).selectFor(rule)` scans the candidates of that kind once per build (memoised), filters them by the rule's check, and picks the default. Three helpers (`tapItem`, `pickItems`, `pickLevel`) turn a selection into buttons with Conviction Spike's behaviour. Every provider (Interact, Attack and its moves, Cast and its spells, Rhetoric, the combat cells, Craft) is moved onto it one at a time, each move checked against a golden record of today's deck taken before any code moves. A source guard then keeps every target list in the one file.

**Tech Stack:** Go 1.25 (module `github.com/GoMudEngine/GoMud`), testify, guards in `internal/usercommands` and `internal/guards`; headless Edge (`tools/webshot/live-shot.js`) for the closing screenshots.

**Spec:** `docs/superpowers/specs/2026-12-06-touch-target-selector-design.md` (owner approved 2026-12-06; rulings G1 to G7). It amends spec 3 (`2026-11-27-touch-command-bar-design.md`, sections 7.4, D14, D15, D23, D32, P14). Plans 3a-1 (#969), 3a-2 (#975), 3f (#980), 3c (#981) and 3e (#1000, #1002) built everything this plan moves.

**Branch.** Worktree `C:/tmp/dogmud-touch-3d`, branch `feature/touch-command-bar-3d` from `master` once the spec and plan PR has merged:

```bash
git -C "C:/Users/Calabe Davis/workspace/DOGMud" worktree add -b feature/touch-command-bar-3d C:/tmp/dogmud-touch-3d master
```

Record the worktree path in the session handoff (it keeps `C:/tmp/dogmud-touch-3d` alive through the sweep). Every commit below builds and passes its tests.

**Rules every task follows (brief every subagent on these):**
- Edit files with the Edit and Write tools only. No `sed -i`, no Python read-modify-write, no `>` into tracked files (`guard.py` H3).
- `git add` named paths only; never `-A`, `.`, `--all`, never `git commit -a` (H1). Never stash (H6). Never `--no-verify` (H2).
- No em or en dashes in code comments, docs, commit messages or player text. Player text follows the `dogmud-player-copy` skill.
- **This is a refactor. Behaviour must not move.** The golden test of Task 1 is the referee: a task may change `testdata/touch_deck_golden.txt` only where its step says so, and the diff is read line by line before the update is committed.
- Every task that changes production Go runs `go test ./internal/usercommands/ ./internal/buttons/ ./modules/gmcp/ ./internal/guards/ -count=1` before its commit (the cost guard lives in `modules/gmcp`). If the desktop stalls, add `-p 2`.
- A new test is trusted only after it was seen red: each new test has a sabotage step. Restore the exact line afterwards and re-run.
- Before every commit: `gofmt -l internal/ modules/ *.go` prints nothing, and `bash tools/lint.sh` reports `0 issues.` (godoclint wants a doc comment on unexported names too).
- New usercommands tests register `t.Cleanup(seedAllRegistries())`, never `defer cleanup()`.
- Commit messages through a quoted heredoc, ending with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.
- Code in this plan was written against the source read on 2026-12-06 but never compiled. Where a step says "check first", read the named lines before pasting; where the compiler disagrees with a snippet, the compiler wins and the step's intent stands.

---

## Facts verified against source (2026-12-06, read on master at 118a654d7)

The spec's T1 to T15 stand. Added by the controller while planning:

| # | Fact | Source |
|---|---|---|
| U1 | `interactScan{ctx, user, room, combat, seen actions.Visible, labels}` is built by `newInteractScan(ctx)` with no memo; `attackScan` embeds `*interactScan` and is memoised under `"attack-scan"` by `attackScanOf` | `touch_interact.go:103-118`; `touch_attack.go:46-94` |
| U2 | Generic pick helpers today: `(s *interactScan) things(kind, need)`, `label(ref)`, `cellKey(th)`, `pick(things, need, verb, line)`, `oneOrPick(key, label, verb, things, need, line)`, `pickLevel(rest, things, need, verb, line)`, `lineFor(verb)` | `touch_interact.go:141-214` |
| U3 | Press-time builders: `carries(ref)` (backpack), `poolHolds(pool, ref)`, `carriedAnywhere(ref)` (backpack or bandolier), `findsItem(ref)` (identify), `inContainer(name, ref)`; `corpseOf(ref)` resolves a corpse ref through `Room.FindCorpseIndex` | `touch_interact_locks.go:184-200`; `touch_combat_context.go:305-310`; `touch_cast_targets.go:313-318`; `touch_interact_floor.go:42-50, 230` |
| U4 | The tokens that build a target list in non-test touch files today: `.Things` (`touch_attack.go:65`, `touch_interact.go:154, 264, 326`, `touch_cast_targets.go:241, 259`), `Character.Items` (`touch_interact_locks.go:160, 186`, `touch_interact_trade.go:229`), `PotionItems`/`ComponentItems`/`GetAllWornItems` (`touch_cast_targets.go:215, 222`, `touch_combat_context.go:308`), `CarriedThrowables(` (`touch_attack.go:385`), `.Corpses` (`touch_cast_targets.go:190-202`, `touch_interact_floor.go:47`) | grep of `touch_*.go` without `_test` |
| U5 | Moves: `moveItem` acts bare in a fight, names the combat target for an aimed-named move (`fire`) with `Need` full, opens the pick out of a fight when `aimTargets` lists anyone, else runs bare; Throw (`MoveAimItem`) always opens the throwables | `touch_attack.go:313-333, 345-381` |
| U6 | Attack's tap level in a fight lists `s.targets` with lines `target <ref>`; out of one, `attack <ref>` | `touch_attack.go:257-265` |
| U7 | Cast reads targets through `castScan.spellTap`, `targets`, `legalTarget`, `hasTargetLevel`, `raisableHere`, `holdsAnItem`, `helpTargets`, `raiseCorpses`, `identifyItems`, `targetLevel`; `touch_cast.go` calls them from `repeat` (321), `repeatOpens` (354-372), `Level` (471), `tapLevel` (491), `repeatLevel` (503), `spellItem` (626-636), and Rhetoric's Taunt reads `attackScanOf(...).oneHostile` and `.targets` (557-590). `raisableHere` and `holdsAnItem` are the cheap per-round counts the face uses (guard 9) | `touch_cast.go`, `touch_cast_targets.go` |
| U8 | `buttons.Walk(ctx, visit)` visits every top button and every level item to `MaxDepth`; `walkScene` (guard 1) uses it with `uprightDeck` (`button_roundtrip_test.go:131`) and `CellChars = 6`; a sideways report is `sidewaysTestDeck` (`touch_combat_test.go:40`) | `internal/buttons/walk.go:27-95`; `touch_interact_guard_test.go:312-368` |
| U9 | `touchScenes` holds 22 scenes (NPC room, two fights, empty room, forge, forge with a last craft, Walking Chrysalis, shop, bank, two corpses, player corpse, thief, key holder, enchanting circle, forage, storage, two swords, screen reader, caster, seated caster, screen reader's caster) | `touch_interact_guard_test.go:47-206` |
| U10 | Guard 1's `requireResolves` `craft` case reads `crafting.FindRecipeByName(rest)`, which fails on `Chrysalis-Bond ring#2` (the name plus a slot); typed `Craft` tries shorter prefixes | `touch_interact_guard_test.go:482-494`; `craft.go:95-104` |
| U11 | A golden-file pattern exists: an env var rewrites the fixture (`UPDATE_QUEST_FIXTURES=1`) | `modules/gmcp/gmcp.Quest_builder_test.go:67-80` |
| U12 | `uuid.UUID` is `[16]byte`, so comparable with `==`; `items.Item.UUID` | `internal/uuid/uuid.go:34`; `internal/items/items.go:44` |
| U13 | An enchant test builds a worn item inline: `items.Item{ItemId: 96021, Spec: &items.ItemSpec{ItemId: 96021, Name: "test blade", Type: items.Weapon, ...}}`; `items.Ring = "ring"`, `items.Wrist`, `items.Offhand`, `items.Weapon` | `last_action_record_test.go:195-197`; `internal/items/itemspec.go:123-131` |
| U14 | `classifyRecipe` does not read the slot: an enchant with nothing to enchant is `ready` or `missing` by materials only | `craft.go:445-461` |
| U15 | `context.md` sections for the touch deck: "The touch deck's combat state" (1247) and "The touch deck's Interact" (1348) | `internal/usercommands/context.md` |

### Corrections to the spec

| Spec | Now |
|---|---|
| 4.1's exported names (`TargetRule`, `Select`, `Selection`, `Target`) | Unexported (`targetRule`, `selectFor`, `selection`, `target`): nothing outside `usercommands` calls them (H1) |
| 4.1's kinds | Named for the lists they replace: `kindFoe` (Attack's list), `kindAlly` (helpful spells), `kindConsider`, `kindLookable` and `kindContainerContent` are added; `Figure`/`Player` alone are not needed |
| 4.1's defaults | Two more, both today's behaviour: `defaultCombatTargetNamed` (fire names the combat target, U5) and `defaultBareIfOnly` (one enchant slot sends the bare `craft <Name>`, spec 4.3) |

## Asked of the owner before building

| # | Question | Recommendation | Tasks |
|---|---|---|---|
| Q1 | The only thing a player can see change is the slot pick, and a fresh character cannot reach it (it needs an enchant recipe, its materials, an enchanting circle and two rings). Your hands-on gate (feedback 12-05) is for a player-visible slice. Which test do you want before merge? | **A regression pass by you or Malia on a fresh character** (`new`, ordinary play: Attack, a move, Cast and its long press, Interact's Look, Get, Talk, Loot), which proves the refactor moved nothing you use, **plus my headless screenshots** of the two-ring pick on a seeded test character (the test server only, never prod) | 11 |

## File structure

| File | Change | Responsibility |
|---|---|---|
| `internal/usercommands/touch_targets.go` | create | the rule types, candidate scans, `selectFor`, the item helpers, every press-time builder, every rule and rule constructor |
| `internal/usercommands/touch_targets_test.go` | create | one table test per default rule; enchant slot tests |
| `internal/usercommands/touch_deck_golden_test.go` | create | the golden record of every scene's deck |
| `internal/usercommands/testdata/touch_deck_golden.txt` | create | the record |
| `internal/usercommands/touch_targets_home_guard_test.go` | create | the one-home source guard |
| `internal/usercommands/touch_interact.go`, `touch_interact_floor.go`, `touch_interact_locks.go`, `touch_interact_trade.go` | modify | rows call `selectFor`; their list functions go |
| `internal/usercommands/touch_attack.go`, `touch_combat.go`, `touch_combat_context.go` | modify | Attack, moves, Throw, the combat cells' bindings |
| `internal/usercommands/touch_cast.go` | modify | spells and Taunt read `spellRule` selections; `spellTap` moves here |
| `internal/usercommands/touch_cast_targets.go` | delete | (H2) |
| `internal/usercommands/touch_interact_guard_test.go` | modify | an enchanting-circle scene with two rings; `requireResolves` reads a slot |
| `internal/usercommands/context.md`, `internal/buttons/context.md` | modify | "Targets: start here"; `RoleTarget` has no provider by design |
| `docs/PATCH_NOTES.md` | modify | the ring pick, in player words |

---

### Task 1: The golden record of today's deck

Taken on unchanged code. Every later task is checked against it.

**Files:** create `internal/usercommands/touch_deck_golden_test.go`, `internal/usercommands/testdata/touch_deck_golden.txt`.

- [ ] **Step 1: Write the test.**

```go
package usercommands

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/stretchr/testify/require"
)

// The golden record of the touch deck (#779 plan 3d, Task 1): every
// touchScenes scene, upright and sideways, walked to MaxDepth, every
// button written as one line. Plan 3d moves every target list into
// touch_targets.go and promises players see no change; this record,
// taken before any code moved, is the referee. Regenerate with
//
//	UPDATE_TOUCH_GOLDEN=1 go test ./internal/usercommands/ -run TestTouchDeck_Golden
//
// and read the diff line by line before committing it.

const touchGoldenPath = `testdata/touch_deck_golden.txt`

// goldenRefs matches every object id a line or key can carry: figures,
// corpses and item ids (refPattern's forms), whose numbers and uuids vary
// from run to run.
var goldenRefs = regexp.MustCompile(`[#@]\d+|corpse!\d+|![0-9]+:[0-9a-f-]+`)

// canon rewrites each distinct id in s to its order of first appearance in
// the scene (ids), so the record compares meaning, never a run's uuids.
func canon(s string, ids map[string]string) string {
	return goldenRefs.ReplaceAllStringFunc(s, func(id string) string {
		if c, ok := ids[id]; ok {
			return c
		}
		c := fmt.Sprintf(`<%d>`, len(ids)+1)
		ids[id] = c
		return c
	})
}

// goldenDeck writes sc's deck at deck as lines.
func goldenDeck(t *testing.T, sc touchScene, deckName string, deck connections.DeckReport) string {
	t.Helper()
	var b strings.Builder
	t.Run(sc.name+`/`+deckName, func(t *testing.T) {
		t.Cleanup(seedAllRegistries())
		user, room := getTestUserAndRoom(t)
		t.Cleanup(func() { buttons.Forget(user.UserId) })
		if sc.setup != nil {
			sc.setup(t, user, room)
		}
		deck.CellChars = 6
		ctx := &buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: deck, ScreenReader: sc.sr}
		ids := map[string]string{}
		fmt.Fprintf(&b, "== %s (%s)\n", sc.name, deckName)
		buttons.Walk(ctx, func(v buttons.Visit) {
			bt := v.Button
			line := ``
			if v.Item != nil {
				line = v.Item.Line
			} else if !bt.Opens {
				if res := v.Press(false); res.OK {
					line = res.Line
				}
			}
			fmt.Fprintf(&b, "%s d%d %s cell=%d label=%q aria=%q icon=%q kind=%s home=%s dim=%t long=%t opens=%t longOpens=%t line=%q\n",
				v.Root, v.Depth, strings.Join(v.Path, `/`), bt.Cell,
				canon(bt.Label, ids), canon(bt.Aria, ids), bt.Icon, bt.Kind, bt.Home,
				bt.Dim, bt.Long, bt.Opens, bt.LongOpens, canon(line, ids))
		})
	})
	return b.String()
}

// TestTouchDeck_Golden holds every scene's deck to the record.
func TestTouchDeck_Golden(t *testing.T) {
	var b strings.Builder
	for _, sc := range touchScenes {
		b.WriteString(goldenDeck(t, sc, `upright`, uprightDeck))
		b.WriteString(goldenDeck(t, sc, `sideways`, sidewaysTestDeck))
	}
	got := b.String()
	if os.Getenv(`UPDATE_TOUCH_GOLDEN`) == `1` {
		require.NoError(t, os.MkdirAll(filepath.Dir(touchGoldenPath), 0o755))
		require.NoError(t, os.WriteFile(touchGoldenPath, []byte(got), 0o644))
	}
	want, err := os.ReadFile(touchGoldenPath)
	require.NoError(t, err, "run once with UPDATE_TOUCH_GOLDEN=1")
	require.Equal(t, string(want), got, "the touch deck changed; plan 3d is a refactor (spec section 5)")
}
```

Check first: `Visit.Path` holds the steps (walk.go:22); a button's `Id` is left out on purpose (ids are random per run). If a scene's labels carry a run-dependent number other than the four id forms (a corpse serial printed in a label, say), widen `goldenRefs` rather than dropping the field.

- [ ] **Step 2: Generate and look.** `UPDATE_TOUCH_GOLDEN=1 go test ./internal/usercommands/ -run TestTouchDeck_Golden -count=1`, then run it twice more without the variable: both pass (the record is stable). Read the file: every scene appears twice, Interact, Attack and Cast levels are present, the caster scenes show Spike's target list.
- [ ] **Step 3: Sabotage.** Change `Talk to` to `Talk with` in `talkLevel` (`touch_interact.go:312`); the test fails naming the line. Restore the exact line; green.
- [ ] **Step 4: Commit** `test(touch): golden record of every scene's deck before the target refactor (#779 3d)`.

### Task 2: The selector

**Files:** create `internal/usercommands/touch_targets.go`, `internal/usercommands/touch_targets_test.go`; modify `touch_interact.go` (the scan gains its selection memo).

- [ ] **Step 1: Write the default-rule tests first** (`touch_targets_test.go`). One test per default, each building a room through the existing helpers (`getTestUserAndRoom`, `addSkeleton`, `talkative`, `fight`, `engageFoe`; check their signatures in `touch_interact_guard_test.go` and `touch_combat_test.go`) and a throwaway rule:

| Test | Setup | Expect |
|---|---|---|
| `TestTargets_OnlyOne` | one floor item; then two | one: `def` is it, `tapItem` acts (Line `get <ref>`, no `LongSub`); two: no `def`, `tapItem` opens |
| `TestTargets_OneHostile` | one hostile Skeleton plus one peaceful creature; then two hostile | one hostile: `def` is the hostile one, `LongSub` set (the list holds the peaceful one); two: no default |
| `TestTargets_FoeElseOneHostile` | in a fight with Skeleton 100, a second creature here | `bare`, `tapItem`'s Line is the bare line, `LongSub` set; with only the foe here, no `LongSub` |
| `TestTargets_Self` | an ally rule, alone | `bare`, the list is "You" only, no `LongSub`; with a player here, `LongSub` |
| `TestTargets_CombatTargetNamed` | in a fight | `def.ref` is `#100`, Need full |
| `TestTargets_None` | two creatures, a steal rule | no default, `tapItem` opens; with none, `ok` false |
| `TestTargets_Memoised` | call `selectFor` twice for one rule on one scan | the second call returns the same list without a scan (count calls through a test hook, or assert `len(s.sels) == 1`) |

Run: all fail to compile (no `selectFor`).

- [ ] **Step 2: Write `touch_targets.go`.**

```go
package usercommands

// Targets on the touch deck: the one home (#779 plan 3d; spec
// docs/superpowers/specs/2026-12-06-touch-target-selector-design.md).
//
// Every touch button that acts on something reads its target here. A
// targetRule says what kind of thing the button takes (targetKind), the
// sight a room object must be seen at, which candidates the game would
// accept (legal: the command's own check, never a copy of it), and the
// default target (defaultRule). selectFor returns the selection: the
// default, if any, and every legal target. A button turns it into items
// with tapItem, pickItems and pickLevel, so every button behaves as
// Conviction Spike does (owner, 2026-12-06):
//
//   - a tap acts on the default;
//   - with no default, a tap opens the list;
//   - a long press opens the list when it holds a choice the tap does not make;
//   - with nothing legal the caller greys or hides the button, as it did before.
//
// To add a button that acts on something: declare its rule below (or a
// constructor for a family, as spellRule, moveRule and enchantRule are),
// call selectFor, and build its items with the helpers. Never range over
// Visible().Things, a character's item pools, the room's corpses or the
// worn slots in another touch file: TestTouchTargets_OneHome fails.
//
// Typed commands keep their own defaults for now (owner, 2026-12-06:
// "Buttons only for now"); #1004 extends this to them.

// targetKind is what a rule's candidates are.
type targetKind int

const (
	// kindFoe is Attack's list (B40): every figure made out only as a
	// shape, whatever it is; at full sight each creature mobs.CheckPlayerHarm
	// allows, the hostile ones (actions.HostileTo) first; never a player at
	// full sight (PvP stays typed).
	kindFoe targetKind = iota
	// kindAlly is a helpful spell's list (M12): the player first, then every
	// shape, every player seen, and each creature actions.HelpSingleMobAllowed
	// puts on the player's side.
	kindAlly
	// kindCreature is the creatures seen at the rule's need.
	kindCreature
	// kindPerson is the creatures, then the players, seen clearly (give).
	kindPerson
	// kindConsider is consider's list (B40): creatures at any sight, players
	// only as shapes.
	kindConsider
	// kindLookable is Look's long list: figures by name, corpses at a shape,
	// floor items and containers.
	kindLookable
	// kindCorpse is the corpses made out at least as shapes.
	kindCorpse
	// kindFloorItem is the floor items seen clearly.
	kindFloorItem
	// kindContainer is the containers seen clearly.
	kindContainer
	// kindContainerContent is the items in the container rule.param names.
	kindContainerContent
	// kindLock is every lock the player can see: a container's or a known
	// exit's.
	kindLock
	// kindCarried is the backpack (give, plant, sell, appraise, offer,
	// disenchant look there).
	kindCarried
	// kindThrowable is what throw can throw (actions.CarriedThrowables).
	kindThrowable
	// kindIdentifiable is identify's pools (identifyPools).
	kindIdentifiable
	// kindWornSlot is the worn items an enchant of type rule.param could
	// take, in buildSlotCandidates' order, each named "<slot>#N".
	kindWornSlot
)

// defaultRule is how a rule picks its default target.
type defaultRule int

const (
	// defaultNone never acts from one tap (Steal, Give, Plant, Identify,
	// the shop's item lists).
	defaultNone defaultRule = iota
	// defaultOnlyOne acts on the only candidate (Talk, Consider, Get,
	// Loot, a raise).
	defaultOnlyOne
	// defaultOneHostile acts on the one hostile creature (Attack out of a
	// fight, D20).
	defaultOneHostile
	// defaultFoeElseOneHostile sends the bare line in a fight (the game
	// aims at the combat target) and acts on the one hostile creature out
	// of one (harmful spells, Taunt; plan 3e E6).
	defaultFoeElseOneHostile
	// defaultGameAims sends the bare line in a fight and has no default out
	// of one (a melee move).
	defaultGameAims
	// defaultCombatTargetNamed names the combat target in a fight (fire, an
	// aimed shot) and has no default out of one.
	defaultCombatTargetNamed
	// defaultSelf sends the bare line, which lands on the player (a helpful
	// spell).
	defaultSelf
	// defaultBareIfOnly sends the bare line when there is exactly one
	// candidate, which the command picks itself (an enchant with one ring,
	// resolveEnchantSlot), and has no default with several.
	defaultBareIfOnly
)

// targetRule is how one button verb finds what it acts on.
type targetRule struct {
	name  string // the memo key: unique per rule (a constructor adds its id)
	verb  string // the aria's start: "Talk to", "Conviction Spike at"
	kind  targetKind
	param string                  // kindContainerContent: the container; kindWornSlot: the target type
	need  messaging.SightDecision // the sight a room object must be seen at
	legal func(s *interactScan, t target) bool
	deflt defaultRule
	line  func(ref string) string // the typed line; ref "" is the bare line
}

// target is one thing a rule may act on.
type target struct {
	ref     string                      // what the line names: "#12", "@3", "corpse!7", "!12:uuid", "ring#2", a container's name
	label   string                      // how the deck names it
	ariaName string                     // the name the aria uses when it differs from label: a container's or lock's plain name beside its capitalised label (today's openLevel, containerLevel)
	key     string                      // the cell key (cellKey's rule for figures)
	room    bool                        // a room object: bound by ref and need; else by holds
	need    messaging.SightDecision     // room objects only
	holds   func(*buttons.Context) bool // everything else (B31)
	hostile bool                        // kindFoe: a creature hostile to the player
	self    bool                        // kindAlly's "You"
	thing   actions.VisibleThing        // the visible thing behind a room object
	lock    lockTarget                  // kindLock only
}

// selection is a rule's targets now.
type selection struct {
	rule *targetRule
	list []target
	def  *target // nil: no default
	bare bool    // the tap sends the bare line
	// bareRef is the ref the bare line reaches (the combat target, "" for
	// the player), so a list entry the tap already covers is not "another
	// choice".
	bareRef string
}
```

Then, in the same file, with doc comments on each:

1. `func (s *interactScan) selectFor(r *targetRule) selection`: memo in a new `sels map[string]selection` field of `interactScan` (add the field in `touch_interact.go`); `candidates(r)`; filter by `r.legal`; then the default switch:
   - `defaultOnlyOne`: `len(list) == 1`.
   - `defaultOneHostile`: exactly one `t.hostile`; that one (today's `oneHostile`, `touch_attack.go:100-108`).
   - `defaultFoeElseOneHostile`: in a fight `bare`, `bareRef` from `combatTargetRef(s.user.Character.CurrentCombatTarget())`; else as `defaultOneHostile`.
   - `defaultGameAims`: in a fight `bare` with the same `bareRef`.
   - `defaultCombatTargetNamed`: in a fight, when `combatTargetRef` names one, `def` is `target{ref, label: s.label(ref), room: true, need: messaging.SightFull}`.
   - `defaultSelf`: `bare`, `bareRef ""`.
   - `defaultBareIfOnly`: `len(list) == 1` gives `bare`.
2. `func (s *interactScan) candidates(r *targetRule) []target`: one `case` per kind. Move each body from today's function, unchanged in logic: `kindFoe` from `newAttackScan` (`touch_attack.go:62-84`), `kindAlly` from `helpTargets` (`touch_cast_targets.go:238-253`) with the "You" entry first (`self: true`, `key: "self"`, `label: "You"`), `kindCreature` from `things(VisibleCreature, r.need)`, `kindPerson` from `recipients`, `kindConsider` from `considerThings`, `kindLookable` from `lookThings` (each entry keeps its own need), `kindCorpse` from `corpseThings`, `kindFloorItem` from `floorThings`, `kindContainer` from the container half of `openContainers` (the unlocked test becomes that rule's `legal`), `kindContainerContent` from `containerContents`' item loop (holds `inContainer`), `kindLock` from `lockTargets`, `kindCarried` from `carried` (holds `carries`), `kindThrowable` from `throwables` (holds `carriedAnywhere`), `kindIdentifiable` from `identifyItems` (holds `findsItem`), `kindWornSlot` (Task 8; until then the case returns nil). A room object's target is built by one helper, `s.roomTarget(th, need)`, from `label` and `cellKey`.
3. The moved helpers, verbatim: `things`, `label`, `cellKey`, `mobOf`, `awake`, `corpseOf`, `carriedItem`, `carried`, `carriedNamed`, `carries`, `poolHolds`, `carriedAnywhere`, `findsItem`, `inContainer`, `identifyPools`, `holdsAnItem`, `raisableHere` (as `func countRaisable(ctx *buttons.Context, sp *spells.SpellData, ref string) (n int, named bool)`, the face's cheap count, U7), `lockTarget`, `lockTargets`, `holdsKey`. Delete them from their old files in the task that moves their last caller; until then the moved copy is the one and the old file calls it (no second copy survives any commit).
4. The item helpers:

```go
// pickItems is one item per target of sel: its label, an aria of aria and
// the label, its line, bound to it (a room object by ref and need, anything
// else by holds).
func (s *interactScan) pickItems(sel selection, aria string) []buttons.Item {
	out := make([]buttons.Item, 0, len(sel.list))
	for _, t := range sel.list {
		out = append(out, targetItem(sel.rule, t, aria))
	}
	return out
}

// targetItem is t as an item of r.
func targetItem(r *targetRule, t target, aria string) buttons.Item {
	name := t.label
	if t.ariaName != `` {
		name = t.ariaName
	}
	it := buttons.Item{Key: t.key, Label: t.label, Aria: aria + ` ` + name}
	if r.line != nil {
		it.Line = r.line(t.ref)
	}
	if t.self {
		it.Line = r.line(``)
	}
	if t.room {
		it.Ref, it.Need = t.ref, t.need
	} else {
		it.Holds = t.holds
	}
	return it
}

// offersMore reports whether sel's list holds a choice the tap does not
// make: the long press then opens it.
func (sel selection) offersMore() bool {
	for _, t := range sel.list {
		switch {
		case sel.def != nil && t.ref == sel.def.ref:
		case sel.bare && (t.self || t.ref == sel.bareRef):
		default:
			return true
		}
	}
	return false
}

// tapItem is a row that acts on sel's default, opening the list (Sub key)
// with none; ok false when nothing is legal. With a default and another
// choice it carries the long press (LongSub key).
func (s *interactScan) tapItem(sel selection, key, label, aria string) (buttons.Item, bool) {
	switch {
	case len(sel.list) == 0 && !sel.bare:
		return buttons.Item{}, false
	case sel.def != nil:
		it := targetItem(sel.rule, *sel.def, aria)
		it.Key, it.Label = key, label
		if sel.offersMore() {
			it.LongSub = key
		}
		return it, true
	case sel.bare:
		it := buttons.Item{Key: key, Label: label, Aria: aria, Line: sel.rule.line(``)}
		if sel.offersMore() {
			it.LongSub = key
		}
		return it, true
	}
	return buttons.Item{Key: key, Label: label, Opens: true, Sub: key}, true
}

// pickLevel is sel's list as a level (rest must be empty).
func (s *interactScan) pickLevel(rest []string, sel selection, aria string) (buttons.LevelFace, bool) {
	if len(rest) != 0 || len(sel.list) == 0 {
		return buttons.LevelFace{}, false
	}
	return buttons.LevelFace{Items: s.pickItems(sel, aria)}, true
}
```

Check first: today's `oneOrPick` sets `it.Key, it.Label = key, label` and leaves the aria `verb + " " + label` of the one thing; `targetItem` keeps that. The old `pick`/`pickLevel`/`oneOrPick` stay until Task 3 moves their last caller, then go.

- [ ] **Step 3:** Run Step 1's tests: green. Run the golden test: green (nothing calls the selector yet).
- [ ] **Step 4: Sabotage** each default once (for example, `len(list) == 2` in `defaultOnlyOne`); its test fails. Restore.
- [ ] **Step 5: Commit** `feat(touch): one target selector, rules and item helpers (#779 3d)`.

### Task 3: Interact rows onto rules

**Files:** modify `touch_interact.go`, `touch_interact_floor.go`, `touch_interact_locks.go`, `touch_interact_trade.go`, `touch_targets.go`.

- [ ] **Step 1: Declare the rules** in `touch_targets.go`, one `var` each, in spec 4.2's order:

```go
var (
	ruleTalk     = &targetRule{name: `talk`, verb: `Talk to`, kind: kindCreature, need: messaging.SightFull, legal: talkable, deflt: defaultOnlyOne, line: lineFor(`talk`)}
	ruleConsider = &targetRule{name: `consider`, verb: `Consider`, kind: kindConsider, need: messaging.SightShapes, deflt: defaultOnlyOne, line: lineFor(`consider`)}
	ruleLook     = &targetRule{name: `look`, verb: `Look at`, kind: kindLookable, deflt: defaultSelf, line: func(ref string) string { return strings.TrimSpace(`look ` + ref) }}
	ruleGet      = &targetRule{name: `get`, verb: `Take`, kind: kindFloorItem, need: messaging.SightFull, deflt: defaultOnlyOne, line: lineFor(`get`)}
	ruleLoot     = &targetRule{name: `loot`, verb: `Loot`, kind: kindCorpse, need: messaging.SightShapes, legal: lootableTarget, deflt: defaultOnlyOne, line: lineFor(`loot`)}
	ruleCorpse   = &targetRule{name: `corpse`, verb: `The`, kind: kindCorpse, need: messaging.SightShapes, deflt: defaultOnlyOne}
	ruleContainer = &targetRule{name: `container`, verb: `The`, kind: kindContainer, need: messaging.SightFull, legal: unlockedContainer, deflt: defaultOnlyOne}
	ruleLock     = &targetRule{name: `lock`, verb: `The`, kind: kindLock, need: messaging.SightFull, legal: actionableLock, deflt: defaultNone}
	ruleGiveItem = &targetRule{name: `give-item`, verb: `Give`, kind: kindCarried, deflt: defaultNone}
	ruleRecipient = &targetRule{name: `give-to`, kind: kindPerson, need: messaging.SightFull, deflt: defaultNone}
	ruleMark     = &targetRule{name: `mark`, verb: `Steal from`, kind: kindCreature, need: messaging.SightFull, deflt: defaultNone, line: lineFor(`steal`)}
	ruleShopItem = &targetRule{name: `shop-item`, kind: kindCarried, deflt: defaultNone}
	ruleDisenchant = &targetRule{name: `disenchant`, verb: `Strip the enchantment from`, kind: kindCarried, legal: enchantedTarget, deflt: defaultNone, line: lineFor(`disenchant`)}
)
```

`talkable` (awake and `conversation.TopicsFor`, from `talkThings`), `lootableTarget` (`lootable(corpseOf(ref))`), `unlockedContainer`, `actionableLock` (`len(s.lockActions(t.lock)) > 0`) and `enchantedTarget` (`HasChrysalisEnchantment` on the backpack item, from `enchanted`) are one-line wrappers of today's checks, defined beside the rules. Rules whose line depends on a second pick (Give's person, Plant's item, the shop's verbs) leave `line` nil and the caller builds the line, as today (H3).

- [ ] **Step 2: Rewrite each row.** Each keeps its shape; only where its list comes from changes. For example:

```go
// talkItem: one NPC talks at once, several pick (7.1).
func talkItem(s *interactScan) (buttons.Item, bool) {
	return s.tapItem(s.selectFor(ruleTalk), `talk`, `Talk`, ruleTalk.verb)
}

// talkLevel picks whom to talk to.
func talkLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	return s.pickLevel(rest, s.selectFor(ruleTalk), ruleTalk.verb)
}
```

Do the same for Consider (keep its "Cons" label and the aria fix), Get (`getLevel` keeps `Stay` and All), Loot, Look's long list, Corpse and Containers (`len(sel.list)` replaces `len(things)`; the pick items keep `Opens`/`Sub`), Open (`actionableLocks` becomes `s.selectFor(ruleLock).list`, each `t.lock`), Give (items from `ruleGiveItem`, then people from `ruleRecipient`), Steal, Plant (marks from `ruleMark`, then items from `ruleGiveItem`), the shop's Sell/Appraise/Offer item lists (`ruleShopItem`), and Disenchant. Delete `talkThings`, `considerThings`, `lookThings` (and `lookThing`), `floorThings`, `corpseThings`, `lootThings`, `openContainers`, `actionableLocks`, `recipients`, `marks`, `enchanted`, the old `oneOrPick`, `pick` and `pickLevel`, and the moved helpers' old copies.

Check first: `craftItem` reads `len(s.enchanted())` (`touch_interact_trade.go:261`); it becomes `len(s.selectFor(ruleDisenchant).list)`.

- [ ] **Step 3:** `go build ./...`, then the golden test: **unchanged**. Then the full package set (rules above).
- [ ] **Step 4: Commit** `refactor(touch): Interact's rows read their targets from the selector (#779 3d)`.

### Task 4: Attack, the moves and Throw

**Files:** modify `touch_attack.go`, `touch_combat.go`, `touch_targets.go`.

- [ ] **Step 1: Rules.** `ruleAttack = &targetRule{name: "attack", verb: "Attack", kind: kindFoe, need: messaging.SightShapes, deflt: defaultOneHostile, line: lineFor("attack")}` and `ruleSwitch` (the same list, `deflt: defaultNone`, `line: lineFor("target")`, aria "Target"). `moveRule(m actions.PlayerMove) *targetRule`: name `"move:" + m.Verb`, kind `kindFoe` with `need: aimNeed(m)` (filtering the list by `t.thing.Sight <= need`, today's `aimTargets`), default `defaultCombatTargetNamed` for `MoveAimNamed`, `defaultGameAims` otherwise; Throw is `kindThrowable`, `defaultNone`, line `m.Verb + " " + ref`.
- [ ] **Step 2: `attackScan`.** Keep the struct for `foes`, `hasMoves` and the screen-reader logic, but fill `targets` and `hostile` from `s.selectFor(ruleAttack)` (`hostile` counts `t.hostile`); `oneHostile` reads the selection's `def`. `tapLevel` uses `pickItems` with `ruleAttack` or `ruleSwitch`. `moveItem` and `moveLevel` read `moveRule(m)`'s selection: the in-fight fire line comes from `def`, the out-of-fight `Opens` from `len(list) > 0`, the throwables level from `pickItems`. `aimTargets` and `throwables` go.
- [ ] **Step 3:** Golden: **unchanged**. Cost guard (`modules/gmcp`): green. If it is not, the extra cost is a second scan: check every face reads the memoised selection.
- [ ] **Step 4: Commit** `refactor(touch): Attack, moves and Throw read the selector (#779 3d)`.

### Task 5: Cast and Rhetoric

**Files:** modify `touch_cast.go`, `touch_targets.go`; delete `touch_cast_targets.go`.

- [ ] **Step 1:** Move `spellAim`, `spellAimOf` and `castCasterOnly` into `touch_targets.go` beside a new constructor:

```go
// spellRule is sp's target rule, nil for a spell that takes no target
// (aimsNone, aimsArea: it casts bare). Each kind asks the gate the cast
// itself runs (plan 3e M12): Attack's list for a harmful spell,
// HelpSingleMobAllowed for a helpful one, FindRaiseCorpse for a raise,
// FindItemOrBagRef's pools for identify.
func spellRule(sp *spells.SpellData) *targetRule {
	line := func(ref string) string { return castLine(sp, ref) }
	switch spellAimOf(sp) {
	case aimsFoe:
		return &targetRule{name: `spell:` + sp.SpellId, verb: sp.Name + ` at`, kind: kindFoe, need: messaging.SightShapes, deflt: defaultFoeElseOneHostile, line: line}
	case aimsAlly:
		return &targetRule{name: `spell:` + sp.SpellId, verb: sp.Name + ` on`, kind: kindAlly, need: messaging.SightShapes, deflt: defaultSelf, line: line}
	case aimsCorpse:
		return &targetRule{name: `spell:` + sp.SpellId, verb: sp.Name + ` on`, kind: kindCorpse, need: messaging.SightShapes, deflt: defaultOnlyOne, line: line,
			legal: func(s *interactScan, t target) bool {
				idx, _, _ := actions.FindRaiseCorpse(s.room, s.user.Character, sp, t.ref)
				return idx >= 0
			}}
	case aimsItem:
		return &targetRule{name: `spell:` + sp.SpellId, verb: sp.Name, kind: kindIdentifiable, deflt: defaultNone, line: line}
	}
	return nil
}
```

Check first: `castScan` has a `ctx`, not an `interactScan`; give it one through a new memo, `interactScanOf(ctx)` (`ctx.Memo("interact-scan", ...)`), which `attackScanOf` then embeds too, so Attack, Cast and Interact share one scan and one selection memo per build.

- [ ] **Step 2:** Move `spellTap` into `touch_cast.go`, reading `spellRule(sp)`'s selection: the harmful-out-of-a-fight branch reads `def` (the one hostile) and `len(list)`, the raise branch `def`/`len(list)`, identify `holdsAnItem`, the area branch is unchanged. `targets`, `legalTarget` (a ref in the selection's list), `hasTargetLevel` (`offersMore`, keeping identify's "never" and the in-fight foe case, which `bareRef` now covers) and `targetLevel` (`pickItems`) read the selection. The face's cheap counts stay cheap: `repeatOpens` calls `countRaisable` and `holdsAnItem` from `touch_targets.go`. Rhetoric's Taunt uses a `ruleTaunt` (`kindFoe`, `defaultFoeElseOneHostile`, line `lineFor(verbTaunt)`).
- [ ] **Step 3:** Delete `touch_cast_targets.go`. `go build ./...`; golden **unchanged**; `go test ./internal/usercommands/ -run 'Cast|Rhetoric' -count=1`; the cost guard green.
- [ ] **Step 4: Commit** `refactor(touch): Cast, spells and Taunt read the selector (#779 3d)`.

### Task 6: The combat cells' bindings

**Files:** modify `touch_combat_context.go`.

- [ ] **Step 1:** `potionCandidate`'s press check uses `carriedAnywhere` from `touch_targets.go` (already moved in Task 2; delete the old copy here if it still exists). `tauntApplies` and `assistMember` stay (H5: they decide whether a cell shows). Golden **unchanged**.
- [ ] **Step 2: Commit** `refactor(touch): the combat cells bind through the selector's checks (#779 3d)`.

### Task 7: The one-home guard

**Files:** create `internal/usercommands/touch_targets_home_guard_test.go`.

- [ ] **Step 1: Write it.**

```go
package usercommands

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// targetListTokens are the reads that build a target list (plan 3d U4).
var targetListTokens = regexp.MustCompile(`\.Things\b|Character\.Items\b|\bPotionItems\b|\bComponentItems\b|GetAllWornItems\(|GetComponentBagContents\(|CarriedThrowables\(|buildSlotCandidates\(|\.Corpses\b|KnownExitsAt\(`)

// TestTouchTargets_OneHome: every touch button's target list is built in
// touch_targets.go (owner, 2026-12-06: "all in one place in the code"). A
// touch file that ranges over what is here, what the player carries or
// wears, builds a second list: add a rule to touch_targets.go instead.
func TestTouchTargets_OneHome(t *testing.T) {
	require.Empty(t, oneHomeViolations(t, `.`))
}

// oneHomeViolations lists file:line for each token in dir's non-test
// touch_*.go files other than touch_targets.go.
func oneHomeViolations(t *testing.T, dir string) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(dir, `touch_*.go`))
	require.NoError(t, err)
	require.NotEmpty(t, files, "premise: the glob finds the touch files")
	var out []string
	for _, f := range files {
		base := filepath.Base(f)
		if strings.HasSuffix(base, `_test.go`) || base == `touch_targets.go` {
			continue
		}
		src, err := os.ReadFile(f)
		require.NoError(t, err)
		for i, line := range strings.Split(string(src), "\n") {
			if trimmed := strings.TrimSpace(line); strings.HasPrefix(trimmed, `//`) {
				continue
			}
			if targetListTokens.MatchString(line) {
				out = append(out, base+`:`+strconv.Itoa(i+1)+`: `+strings.TrimSpace(line))
			}
		}
	}
	return out
}

// TestTouchTargets_TheOneHomeGuardCanFail: a touch file ranging over the
// room's things is caught.
func TestTouchTargets_TheOneHomeGuardCanFail(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, `touch_x.go`), []byte("package x\nfunc f() { for _, th := range s.seen.Things { _ = th } }\n"), 0o644))
	require.Len(t, oneHomeViolations(t, dir), 1)
}
```

(Add `strconv` to the imports.)

- [ ] **Step 2:** Run: green. **Sabotage:** add `_ = s.seen.Things` to a function in `touch_interact.go`; the guard fails naming that line. Restore.
- [ ] **Step 3: Commit** `test(touch): every target list lives in touch_targets.go (#779 3d)`.

### Task 8: The enchant slot pick

The one change a player sees. TDD.

**Files:** modify `touch_targets.go`, `touch_interact_trade.go`, `touch_interact_guard_test.go`; extend `touch_targets_test.go`; update the golden record.

- [ ] **Step 1: A two-ring scene.** In `touchScenes` add after "an enchanting circle":

```go
	// Plan 3d: an enchant with two rings asks which ring (spec 4.3); the
	// press names the slot craft reads ("ring#2", T8, T9).
	{name: "an enchanter with two rings", setup: twoRingScene, offers: []string{"craft Test Bond ring#1", "craft Test Bond ring#2"}},
```

with `twoRingScene` registering a recipe `t-bond` (`Name: "Test Bond"`, `Station: enchantingCircle`, `EnchantType: "fire"`, `TargetType: "ring"`, one ingredient the player carries), setting `r.Station = enchantingCircle`, and wearing two rings inline (U13): `Equipment.Ring` "copper ring" and `Equipment.Ring2` "silver ring", each `Type: items.Ring` with a minted UUID (`items.NewItemUUID()`, check its signature at `items.go:75`). Cleanups restore all four.

- [ ] **Step 2: Failing tests** in `touch_targets_test.go`:
  - `TestEnchant_OneRingCraftsAtOnce`: wearing one ring, the recipe item's Line is `craft Test Bond`, no `Opens`.
  - `TestEnchant_TwoRingsAskWhichRing`: the recipe item `Opens`; its level lists "copper ring" then "silver ring" with Lines `craft Test Bond ring#1` and `craft Test Bond ring#2`; pressing the second through `buttons.Press` and running the line through `Craft` starts an enchant on `Ring2` (assert the crafting state names that item, or the refusal is absent: check what `craftEnchanting` records, `craft.go:340-400`).
  - `TestEnchant_ASwappedRingIsStale`: open the level, swap `Ring2` for another ring (new UUID), press the old item: `PressResult.OK` false (stale).
  - `TestEnchant_AShieldListsShieldSlots`: a `TargetType: "offhand"` recipe with a shield in `Offhand` and one in `ExtraArm1` lists `shield#1`, `shield#2`.
  - `TestEnchant_NoRingKeepsTodaysButton`: no ring worn: the item is as today (Line `craft Test Bond`, no `Opens`).

  Run: they fail.

- [ ] **Step 3: Implement.** In `touch_targets.go`:

```go
// enchantRule is an enchant recipe's slot rule (spec 4.3): the worn items
// of its target type, in buildSlotCandidates' order, each named as
// resolveEnchantSlot reads it ("ring#2"). One candidate sends the bare
// craft line, which resolveEnchantSlot auto-picks; several open the list.
func enchantRule(r *crafting.RecipeSpec) *targetRule {
	return &targetRule{name: `enchant:` + r.RecipeId, verb: r.Name + ` on your`, kind: kindWornSlot, param: r.TargetType,
		deflt: defaultBareIfOnly,
		line: func(ref string) string { return strings.TrimSpace(`craft ` + r.Name + ` ` + ref) }}
}
```

and the `kindWornSlot` case of `candidates`:

```go
	case kindWornSlot:
		spec := slotSpecName(r.param)
		for i, c := range buildSlotCandidates(&s.user.Character.Equipment, r.param) {
			ref := spec + `#` + strconv.Itoa(i+1)
			out = append(out, target{ref: ref, key: ref, label: c.Item.DisplayNameFor(s.user.UserId),
				holds: wornHolds(r.param, i, c.Item.UUID)})
		}
```

```go
// wornHolds is a slot item's press-time check: the idx-th candidate of
// targetType is still the item with id, so a ring swapped after the list
// opened is stale.
func wornHolds(targetType string, idx int, id uuid.UUID) func(*buttons.Context) bool {
	return func(ctx *buttons.Context) bool {
		cs := buildSlotCandidates(&ctx.User.Character.Equipment, targetType)
		return idx < len(cs) && cs[idx].Item.UUID == id
	}
}
```

In `recipeItems` (`touch_interact_trade.go:180-214`), for an enchanting recipe (`crafting.IsEnchantingRecipe`), read `sel := s.selectFor(enchantRule(r))`; when `len(sel.list) > 1` the item gets `Opens: true, Sub: r.RecipeId` and no `Line`; otherwise it is unchanged. In `craftLevel`, `len(rest) == 1` and `rest[0]` an enchanting recipe id known here gives `s.pickLevel(nil, sel, ...)`, each item also bound by `recipeHolds`. Check first: the level's `Holds` is one function; combine the slot check and `recipeHolds(id)` in one closure.

- [ ] **Step 4:** Extend `requireResolves`' `craft` case (U10): when `FindRecipeByName(rest)` is nil, find the recipe by `l.path`'s recipe id step and check the line's remainder resolves through `resolveEnchantSlot(&user.Character.Equipment, r.TargetType, specifier)` to the item the button showed (no `errMsg`).
- [ ] **Step 5:** Step 2's tests green; guard 1 green (the new scene's `offers` hold). **Sabotage:** make `wornHolds` return true always; `TestEnchant_ASwappedRingIsStale` fails. Restore.
- [ ] **Step 6: The golden diff.** `UPDATE_TOUCH_GOLDEN=1 go test ./internal/usercommands/ -run TestTouchDeck_Golden -count=1`, then `git diff internal/usercommands/testdata/touch_deck_golden.txt`. **The only changes allowed are the new scene's lines** (both decks). Any other changed line is a regression: fix the code, never the record.
- [ ] **Step 7: Commit** `feat(touch): enchanting one of two rings, wrists, weapons or shields asks which (#779 3d)`.

### Task 9: Documentation

**Files:** modify `internal/usercommands/context.md`, `internal/buttons/context.md`, `docs/PATCH_NOTES.md`.

- [ ] `internal/usercommands/context.md`: a new section before "The touch deck's combat state" (U15), **"Targets: start here (`touch_targets.go`, #779 plan 3d)"**: the model (tap acts on the default, no default opens the list, long press lists the rest), the rule fields, the kinds and defaults with one line each, how to add a button, the one-home guard and its tokens, the golden record and how to regenerate it, and #1004. In the Interact and combat sections, replace the names of deleted functions with pointers to their rules. Verify every symbol named exists (`Select-String -Path internal\usercommands\touch_targets.go -Pattern '^(func|type|const|var)\s'`) and run `python tools/context_md_audit.py`.
- [ ] `internal/buttons/context.md`: `RoleTarget` keeps its cell and has no provider by design (plan 3d; spec 2026-12-06 4.4).
- [ ] `docs/PATCH_NOTES.md`, under the merge day, in player words (`dogmud-player-copy`): "On a phone or tablet, enchanting a ring, bracer, weapon or shield when you wear two now asks which one."
- [ ] Commit `docs(touch): targets start here; patch note for the slot pick (#779 3d)`.

### Task 10: The full gate

- [ ] `go build ./...`; `go test ./... -count=1` (or `-p 2`); `gofmt -l internal/ modules/ *.go` empty; `bash tools/lint.sh` reports `0 issues.`; `go test -race ./internal/usercommands/ ./internal/buttons/ ./modules/gmcp/ -count=1`.
- [ ] Leftover check: `touch_cast_targets.go` is gone; `git grep -n "oneOrPick\|aimTargets\|helpTargets\|identifyItems\|talkThings" -- internal/` prints nothing.
- [ ] Boot the worktree on a private port (`dogmud-playtesting`), log in, and kill the server by its PID.

### Task 11: Screenshots, the hands-on test, then merge

- [ ] Per Q1's answer. As recommended: headless Edge shots (`tools/webshot/live-shot.js`) at the S21's upright size from the worktree's test server, on a test character given two rings, the Test Bond-style enchant and its materials by a scratch setup on that test server only: the recipe list, the "which ring" level, the line sent. Shots go in the repo root's screenshot place for the owner.
- [ ] Open a PR (`gh pr create --repo pruuk/DOGMud`), body listing the golden record's single allowed diff and the guard. Run the local test server for the owner or Malia: a regression pass on a fresh character (`new`, ordinary play), with a punchlist in the repo root that uses ordinary player steps only.
- [ ] **Merge only after that hands-on pass** (feedback 12-05), then remove the worktree after the branch is merged.

## Self-review

- Spec coverage: section 1 (Tasks 3 to 5, 8), 4.1 (Task 2), 4.2 (Tasks 3 to 6), 4.3 (Task 8), 4.4 (nothing to build; Task 9 documents it), 4.5 (Tasks 1, 2, 7, 8), 4.6 (Task 9), 5 (the golden test, every task), H1 to H7 (Tasks 2, 5, 3, none, 6, none, 1).
- The golden record is taken before the first code move (H7) and changes once, in Task 8, for the new scene only.
