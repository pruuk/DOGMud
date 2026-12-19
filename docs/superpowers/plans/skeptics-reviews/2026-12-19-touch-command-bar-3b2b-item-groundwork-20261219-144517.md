# Skeptics' Council Review Report

## Run Metadata
- **Mode:** `car`
- **Target:** `C:\Users\Calabe Davis\workspace\worktrees\DOGMud-touch-items-base\docs\superpowers\plans\2026-12-19-touch-command-bar-3b2b-item-groundwork.md`
- **Provider:** `claude`
- **Charters:** ruleset-compliance, intent-requirements, architecture-anti-sprawl, hostile-generalist, test-integrity, product-ux-design
- **Rules:** `docs/superpowers/specs/2026-12-09-touch-3b-more-items-design.md`
- **Target Kind:** `spec`
- **Scope Tier:** `standard`
- **Panel Cap:** 6
- **Matched Signals:** aria, button, buttons, specs
- **Duration:** 6m 49s
- **Completed At:** `2026-12-19T21:45:17Z`
- **Summary:** 8 Findings (Actionable), 3 Concerns (Investigate), 1 Observations (Informational), 0 Dismissed

### Warnings
- stopped staging surrounding repo files: reached max_staged_files cap (500) before repo/internal/characters/reservation_notice_test.go
- staging caps dropped 728 prioritized file(s) (touched_tests=728): "internal/characters/reservation_notice_test.go", "internal/characters/reservation_refusal_test.go", "internal/characters/reservation_return_notice_test.go", "internal/characters/reservation_rider_test.go", "internal/characters/reservation_sources_test.go" (+723 more); narrow focus_paths or split the diff

## Panel Snapshot

- **ruleset-compliance** (`covered`): Checked the plan against spec sections 3.2 and 6a and found the stale change table, the #1030 note, the get claim and the Throw leak (F-006, F-007, F-019).
- **intent-requirements** (`covered`): Compared owner rulings, verified facts and player-facing claims with the source; found the false F10, spec drift, the get mismatch and the Throw leak (F-004, F-015, F-016, F-017).
- **architecture-anti-sprawl** (`covered`): Examined itemReach, holdsAnItem, the handle finders and task boundaries (F-001, F-010 to F-013). Callers in packages outside the staged set could not be checked.
- **hostile-generalist** (`partial`): Covered the Throw leak, handle parsing, the itemReach order and salvage of quest copies (F-002, F-003, F-014, F-023). Item duplication in take out was not fully examined, because Item.Equals is not staged.
- **test-integrity** (`partial`): Read the new tests closely and found the missing in-fight case, the weak take-out assertions, the task order and the identify gap (F-008, F-009, F-020 to F-022). The claimed 23 breaks and the full suite pass were not reproduced.
- **product-ux-design** (`partial`): Covered labels, aria text, patch notes and hands-on steps (F-005, F-018, F-024, F-025, S3-001). Client rendering and the panel's menu are not staged, so what the player sees is inferred from server data.

## Unanswered Task Questions

- Can `get <pile> from bandolier/bag` duplicate one copy and lose another? The removal relies on Item.Equals, which is not staged, and the test puts the wanted copy where the loop looks first.
- Does any inventory panel entry rely on a handle being refused by salvage or take out? The client is not staged.

## Triage Summary

| ID | Tier | Severity | Confidence | Basis | Title | Location |
| --- | --- | --- | --- | --- | --- | --- |
| A-001 | Finding | medium | high | verified_source | In a fight, a lit Throw button reveals a hidden or unseen creature | repo/internal/usercommands/touch_attack.go:363-368 (throwCanLand); repo/internal/usercommands/throw.go:77-79 (throwHitsAnyone); plan lines 56-57 and 67; repo/internal/usercommands/touch_reach_test.go:260-273, 315-326 |
| A-002 | Finding | low | high | verified_source | Task 2 commits usercommands changes that no test has compiled or run | plan Task 1 Step 2 (line 426), Task 2 Step 4 (lines 689-694), Task 4 Step 3 (lines 1234-1239) |
| A-003 | Finding | low | high | verified_source | Fact F10 is wrong: not every aimed move is lit by countOf(foeKey) | plan lines 36 and 67; repo/internal/usercommands/touch_attack.go:349, 357-362, 374-379; repo/internal/usercommands/touch_targets.go:688 |
| A-004 | Finding | low | high | verified_source | The Look patch note promises plain words, but worn items now read 'worn - componentbag' | plan lines 5, 51 and 1291-1292; repo/internal/characters/inventory.go:588-630; repo/internal/usercommands/touch_reach_test.go:211-226 |
| A-005 | Finding | low | high | verified_source | `get ... from` reads only pile refs, though the plan and commit claim item handles | repo/internal/usercommands/get.go:356-371; repo/internal/items/handle.go:57-60; plan lines 59 and 694; repo/internal/usercommands/touch_reach_test.go:231-247 |
| A-006 | Finding | low | high | verified_source | The take-out test never checks what remains in the bandolier or bag | repo/internal/usercommands/touch_reach_test.go:231-247; repo/internal/usercommands/get.go:381-388 |
| A-007 | Finding | low | high | verified_source | itemReach's comment claims order and command coverage that its identify row lacks | repo/internal/usercommands/touch_targets.go:111-125; repo/internal/characters/inventory.go:576-637; repo/internal/usercommands/touch_reach_test.go:105-108, 133-139 |
| A-008 | Finding | low | high | verified_source | The spec's section 6a and section 3.2 stay out of date after Task 6 | docs/superpowers/specs/2026-12-09-touch-3b-more-items-design.md:322, 350, 448-466; plan lines 1296-1316 and 1405 |
| A-009 | Concern | low | high | verified_source | A stack split across places tells a screen reader that every copy is in the first place | repo/internal/usercommands/touch_items.go:39-47, 108-115; repo/internal/usercommands/touch_targets.go:120 |
| A-010 | Concern | low | medium | verified_source | Salvage by handle can now destroy a quest copy at once, undisclosed and untested | repo/internal/usercommands/salvage.go:66-104, 225-240; plan line 59 and patch notes lines 1288-1292; repo/internal/usercommands/touch_reach_test.go:185-205 |
| A-011 | Concern | low | medium | target_text_only | The Sell list now mixes places, but only the aria text names them | repo/internal/usercommands/touch_items.go:13-17, 98-115; plan lines 46 and 1415 |
| A-012 | Observation | low | high | verified_source | holdsAnItem states identify's reach a second time, outside itemReach | repo/internal/usercommands/touch_targets.go:1468-1482; plan line 29 (F3) |

## Findings (Actionable)

### A-001: In a fight, a lit Throw button reveals a hidden or unseen creature
- **Severity:** `medium` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `information-leak`
- **Location:** `repo/internal/usercommands/touch_attack.go:363-368 (throwCanLand); repo/internal/usercommands/throw.go:77-79 (throwHitsAnyone); plan lines 56-57 and 67; repo/internal/usercommands/touch_reach_test.go:260-273, 315-326`
- **Verification Hint:** In repo/internal/usercommands/touch_reach_test.go:315, replace the RemoveMob loop with hideForAmbushTest on creature 100 and read throwButton(...).Dim. By touch_attack.go:367 it is false.
- **Finding:** In a fight, throwCanLand stops asking who the player can make out. It returns throwHitsAnyone(s.room), which counts every harmable creature in the room whether or not the player perceives it. When no visible harmable creature already lights the button (typically a fight with another player only), lit against grey tells the player whether an unseen creature is present. The plan admits and rejects this leak only for the out-of-fight case. No test combines a player opponent with a hidden creature.
- **Evidence:** touch_attack.go:364-367: `if !s.combat { return s.countOf(foeKey) > 0 }; return throwHitsAnyone(s.room)`. throw.go:78 scans room.GetMobs(rooms.FindAll) testing only CheckPlayerHarm. TestAttack_ThrowIsDimWithNobodyToHit asserts throwHitsAnyone is true for a hidden creature. Plan line 57 says a fight with another player alone leaves Throw grey. Plan line 67 rejects the same rule out of a fight because it 'would give away an ambush'. TestAttack_ThrowAtAPlayerOnlyIsDim removes every mob, so the combination is untested.
- **Failure Scenario:** A player carrying a firebomb, with the special-move timer free, fights another player in a room that looks empty of creatures. With no creature there, Throw is grey. With a harmable creature hiding there, Throw is lit. The player learns of the ambusher without a search or perception contest and can hit it with the blast.
- **Impact:** Reachable in shipped code once the plan lands, but only in fights where no visible harmable creature already lights the button; frequency unknown. It reveals presence only, not who or where.
- **Recommendation:** In a fight, light Throw only for a harmable creature seen at full sight, or a creature that is the player's combat target or among their Attackers and passes throwHits. Do not use countOf(foeKey) > 0 in combat: it counts shapes, players included, so a half-dark fight with a lone player would light Throw. Whether an uninvolved shape should light it needs an owner decision. Add two tests: a player opponent plus a hidden creature, and a half-dark fight with only a player. If the leak is accepted, list it in the plan's decision table.
- **Source Findings:** `F-001 (architecture-anti-sprawl), F-003 (hostile-generalist), F-004 (intent-requirements), F-005 (product-ux-design), F-007 (ruleset-compliance), F-008 (test-integrity)`
- **Adjudication Rationale:** Six candidates report one root cause, and I confirmed it in the source. Every challenger accepted the defect. The disputes concerned the remedy, and tkFoe at touch_targets.go:765-786 confirms that the countOf(foeKey) fix would regress player-only fights in half dark. Medium holds because the case is narrow and reveals presence only.

### A-002: Task 2 commits usercommands changes that no test has compiled or run
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `verification-ordering`
- **Location:** `plan Task 1 Step 2 (line 426), Task 2 Step 4 (lines 689-694), Task 4 Step 3 (lines 1234-1239)`
- **Verification Hint:** Compare plan lines 426, 689 and 692 with the `git add` on line 1239, and see reachPlaces at touch_reach_test.go:28-40.
- **Finding:** Task 2 commits salvage.go and get.go in internal/usercommands, but its test step runs only characters, items and parser. The tests for those changes sit in touch_reach_test.go, which cannot compile until Tasks 3 and 4 add itemReach, inPack and throwHitsAnyone.
- **Evidence:** Line 426 expects 'a build failure naming `itemReach`, `inPack` and `throwHitsAnyone`, which Tasks 3 and 4 add'. Line 689 runs `go test ./internal/characters ./internal/items ./internal/parser`. Line 692 adds internal/usercommands/salvage.go and get.go. Line 1239 commits touch_reach_test.go only with Task 4.
- **Failure Scenario:** An agent following the plan makes a mistake in the get or salvage edit. Task 2's check passes because it never builds that package, and the commit titled as the #1030 fix is made. The fault appears only after the later refactor is layered on top.
- **Impact:** Affects process and commit history only, since Task 4 and Task 7 run the package before shipping. The #1030 commit carries no salvage, look or get command test.
- **Recommendation:** Put the salvage, look and get tests in their own file, committed with Task 2, with a small scene helper keyed by plain place names. The current reachPlaces and reachScene depend on Task 3's itemPlace values. Run `go test ./internal/usercommands` before that commit. Alternatively, merge the tasks into one commit.
- **Source Findings:** `F-010 (architecture-anti-sprawl), F-020 (test-integrity)`
- **Adjudication Rationale:** Both report the same sequencing defect, proven by the plan text. Challengers agreed it is low, and added that the shared scene helper must move too.

### A-003: Fact F10 is wrong: not every aimed move is lit by countOf(foeKey)
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `wrong-fact`
- **Location:** `plan lines 36 and 67; repo/internal/usercommands/touch_attack.go:349, 357-362, 374-379; repo/internal/usercommands/touch_targets.go:688`
- **Verification Hint:** Compare touch_attack.go:349 and 374-379 with foeKey at touch_targets.go:688.
- **Finding:** F10 says every other aimed move out of a fight is lit by countOf(foeKey). Each move is in fact lit by its own rule's key, at the sight that move needs. Fire needs full sight, so it is grey when only shapes are visible, while Throw lights. The throwCanLand comment repeats the false statement, and the decision row cites it.
- **Evidence:** touch_attack.go:349 is `case s.countOf(r.key()) > 0`. aimNeed returns messaging.SightFull for MoveAimNamed and SightShapes otherwise. foeKey is `candKey{kind: tkFoe, need: messaging.SightShapes}`. The throwCanLand comment says 'it is the rule every other move is lit by'.
- **Failure Scenario:** In half dark with one figure visible, Fire is grey and Throw is lit. The owner approves the decision believing Throw matches every other move, or plan 3b-2c reuses the statement and lights a full-sight move on a shape.
- **Impact:** The behaviour matches the melee moves and is sound. The harm is a wrong verified fact behind an approval and a wrong comment in shipped source.
- **Recommendation:** Reword F10, the decision row and the throwCanLand comment to say Throw follows the melee moves' rule, a figure at shapes or better, and that fire needs full sight.
- **Source Findings:** `F-016 (intent-requirements)`
- **Adjudication Rationale:** Confirmed in source, and two challengers verified it independently. The task asks explicitly for wrong facts, so it belongs in Tier 1 at low severity.

### A-004: The Look patch note promises plain words, but worn items now read 'worn - componentbag'
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `undisclosed-wording-change`
- **Location:** `plan lines 5, 51 and 1291-1292; repo/internal/characters/inventory.go:588-630; repo/internal/usercommands/touch_reach_test.go:211-226`
- **Verification Hint:** Read inventory.go:588-630 and touch_reach_test.go:211-226, then run `look @<uuid>` on a worn component bag.
- **Finding:** The goal line and patch note say Look from the inventory panel now gives an item's place in plain words, without limiting this to carried items. Look by handle on a worn item now prints the raw slot label. The 'What the player sees' table shows only the backpack case.
- **Evidence:** inventory.go:616 labels the worn bag 'worn - componentbag', and the handle branch at line 628 returns held.source. The test expects 'Trail Ration worn - light:' for the handle, pile and name forms. The patch note reads 'Looking at an item from the inventory panel now says where it is in plain words.'
- **Failure Scenario:** After reading the patch note, a player looks at their equipped component pouch from the inventory panel and reads that it is 'worn - componentbag'.
- **Impact:** Wording only. The labels match what a typed name already prints, so the two forms are now consistent. The promise is simply broader than the change.
- **Recommendation:** Narrow the patch note and goal line to carried items, and add a worn row to the 'What the player sees' table. Do not reword the labels in FindItem within this plan, because that would change typed look.
- **Source Findings:** `F-025 (product-ux-design)`
- **Adjudication Rationale:** Confirmed in source. Challengers showed the label rewrite would alter typed look, which the plan says it leaves alone, so only the text correction is recommended.

### A-005: `get ... from` reads only pile refs, though the plan and commit claim item handles
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `incorrect-claim`
- **Location:** `repo/internal/usercommands/get.go:356-371; repo/internal/items/handle.go:57-60; plan lines 59 and 694; repo/internal/usercommands/touch_reach_test.go:231-247`
- **Verification Hint:** Compare get.go:357 with items/handle.go:57-60, then add ref `items.ItemHandleSigil + bought.UUID.String()` to TestGet_TakesAPileOutOfTheBandolierAndTheBag.
- **Finding:** The plan and the Task 2 commit message say take out now accepts the item handles that buttons and panels send. The code branches only on ParsePileRef, so an exact `@<uuid>` handle still goes to name matching and is refused. The get test covers only the pile form, while the salvage and look tests cover both.
- **Evidence:** get.go:357 reads `if _, pile := items.ParsePileRef(rest); pile`, and handle.go:59 returns `ok && h.Pile`. Other forms reach items.FindMatchIn at get.go:366, which plan F6 says 'reads no handle and no pile ref'. Plan line 59 says '`salvage` and `get ... from` accept the item handles buttons and panels send'. Plan line 7 states the narrower truth: '`get` reads a pile ref'.
- **Failure Scenario:** A player, or a later panel action built on the closed #1030, sends `get @<uuid> from bandolier` for an item that is there. The command answers that they aren't carrying it.
- **Impact:** The present harm is a wrong statement of what #1030 fixed and a harmless refusal of a hand-typed handle, with no item lost. The form was refused before this plan too. No staged caller sends it, and the web client is not staged.
- **Recommendation:** In get.go, branch on items.ParseHandle and match both forms over *sourceItems with Handle.Matches and the character's SpoiledNow(). That removes the bag/bandolier split and the need for ParsePileRef. Do not widen FindInComponents: it ignores `@<uuid>` on purpose so sell and storage add cannot reach the bag that way. Add the `@<uuid>` case to the get test. Otherwise, correct line 59 and the commit message to say pile refs only.
- **Source Findings:** `F-002 (hostile-generalist), F-006 (ruleset-compliance), F-011 (architecture-anti-sprawl), F-017 (intent-requirements), F-018 (product-ux-design), F-021 (test-integrity)`
- **Adjudication Rationale:** All six describe the same mismatch, which I confirmed. F-002 and F-006 rated it medium, but the challenges are right that it is low: no staged sender, no state change and no regression. The limit on widening the bag finder comes from inventory_let_go.go:49-55.

### A-006: The take-out test never checks what remains in the bandolier or bag
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `weak-assertion`
- **Location:** `repo/internal/usercommands/touch_reach_test.go:231-247; repo/internal/usercommands/get.go:381-388`
- **Verification Hint:** Temporarily replace get.go:382-387 with `*sourceItems = nil` and run `go test ./internal/usercommands -run TestGet_TakesAPileOutOfTheBandolierAndTheBag`.
- **Finding:** TestGet_TakesAPileOutOfTheBandolierAndTheBag reads only the pack and the refusal text. Its message says 'the quest's copy stays', but nothing checks PotionItems or ComponentItems. A removal that emptied the source, or removed the wrong twin, could pass. The bought copy is also placed last, where the backward removal loop looks first, so the fixture favours the right result.
- **Evidence:** Lines 240-245 assert len(c.Items), c.Items[0].UUID and the text 'You aren't carrying'. The removal loop at get.go:382-387 scans from the end of *sourceItems for Equals(foundItem), removes one entry and breaks. The fixture is hold(tc.place, quest, bought), so bought is the last element. No break in Task 5's list covers removal from the source.
- **Failure Scenario:** A later edit replaces the removal loop with code that clears the source list. The first get still leaves one correct item in the pack and the second still refuses, so the test passes while the quest copy and any other stored items are lost.
- **Impact:** This is a regression-guard gap on a path plan 3b-2c's Take out will use. The current loop removes one entry and stops, so no loss in shipped behaviour was shown.
- **Recommendation:** Hold two bought copies with the quest copy last. After one get, assert by UUID that the source holds exactly the other bought copy and the quest copy. Add 'take out removes more than one copy' and 'take out removes the wrong copy' to Task 5's breaks.
- **Source Findings:** `F-009 (test-integrity)`
- **Adjudication Rationale:** Confirmed by reading the test and the loop. I lowered it from medium because the failure needs a future faulty edit, as two challengers argued. I kept it in Tier 1 because the task asks specifically about item loss and the assertion message claims a check that is absent.

### A-007: itemReach's comment claims order and command coverage that its identify row lacks
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `incorrect-claim`
- **Location:** `repo/internal/usercommands/touch_targets.go:111-125; repo/internal/characters/inventory.go:576-637; repo/internal/usercommands/touch_reach_test.go:105-108, 133-139`
- **Verification Hint:** Compare touch_targets.go:121 with the pool at inventory.go:576-637, and read touch_reach_test.go:105-108 and 133-139.
- **Finding:** The itemReach comment says each row follows the order its commands read and that the test runs every list's real commands. Neither is true for identify. Its row is pack, worn, bandolier, bag, while FindItem reads pack, bandolier, worn, bag. The test skips identify's command and checks only membership through FindItemOrBagRef.
- **Evidence:** touch_targets.go:121 is `tkIdentifiable: {inPack, onBody, inBandolier, inBag}`. FindItem builds its pool from c.Items, c.PotionItems and the worn slots, then reads c.ComponentItems. The plan's own context.md edit gives that order (line 1324). The test does `if kind == tkIdentifiable { continue }` and later calls FindItemOrBagRef directly.
- **Failure Scenario:** Plan 3b-2c trusts the comment and stacks identify's row into piles. A pile both worn and in the bandolier is then labelled as worn while FindItem resolves the pile ref to the bandolier copy, and the reach test still passes.
- **Impact:** No wrong item is picked today, because identify's buttons name single items by their own ref. The harm is a false statement on the table that plan 3b-2c is told to extend.
- **Recommendation:** Narrow the comment: order matters only for rows stacked into piles, and identify is checked by its finder, not its cast command. Reordering the row would also change the order of identify's buttons for players. Optionally, build the tkIdentifiable list in the test as well.
- **Source Findings:** `F-012 (architecture-anti-sprawl), F-014 (hostile-generalist), F-022 (test-integrity)`
- **Adjudication Rationale:** The three overlap on the same false comment and the same gap in its test, all confirmed. Challengers showed that eachCandidate yields in row order (touch_targets.go:984), so narrowing the comment is the safer fix.

### A-008: The spec's section 6a and section 3.2 stay out of date after Task 6
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `spec-drift`
- **Location:** `docs/superpowers/specs/2026-12-09-touch-3b-more-items-design.md:322, 350, 448-466; plan lines 1296-1316 and 1405`
- **Verification Hint:** Search the spec for `#1030`, `identifyPools`, `Dim with no creature here` and `no other`, and compare with plan lines 1296-1316.
- **Finding:** Task 6 edits two paragraphs of the spec and leaves other statements of the same facts wrong. The section 6a table lists what changes for people not on the touch deck, and it has no row for salvage by handle, the panel Look's wording or take out by pile ref. Its Throw row gives the old rule. Section 3.2 still records #1030 as current and names the deleted identifyPools.
- **Evidence:** Spec line 322: 'by `@` handle every item is refused'. Line 350 names `identifyPools`. Line 455: 'Dim with no creature here (owner ruling)'. Lines 465-466: 'no other command's own behaviour changes'. The plan's two spec hunks touch none of these. Plan line 1405 runs the sanity check from section 6a.
- **Failure Scenario:** The author of plan 3b-2c reads section 3.2, concludes that salvage refuses every handle, and builds a name-based workaround or leaves Salvage off. A reviewer using the 6a table is not prompted to check salvage or panel Look.
- **Impact:** Documentation only. It matters because section 6a records the owner's condition for approving changes to item behaviour.
- **Recommendation:** In Task 6, add 3b-2b rows to section 6a for salvage, look and take out. Correct the Throw row to the rule as built, update the #1030 note on line 322, and replace identifyPools with itemReach on line 350.
- **Source Findings:** `F-015 (intent-requirements), F-019 (ruleset-compliance)`
- **Adjudication Rationale:** Both report the same omission, and I confirmed each cited line in the staged spec, which already carries this plan's edits. Five challengers treated them as one defect. Low fits a documentation gap.

## Concerns (Investigate)

### A-009: A stack split across places tells a screen reader that every copy is in the first place
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `accessibility`
- **Location:** `repo/internal/usercommands/touch_items.go:39-47, 108-115; repo/internal/usercommands/touch_targets.go:120`
- **Verification Hint:** Print it.Aria on the first pass of TestInteract_SellTakesFromThePlaceItNames (touch_reach_test.go:144). By touch_items.go:112 it gives the full count with the pack.
- **Finding:** For a pile with copies in more than one place, the aria joins the total count to the first copy's place. Widening Sell and Appraise to three places makes this mismatch possible on a button that sells.
- **Evidence:** pileItem builds the aria from p.st.Count, ' of them, ' and p.place(), and place() returns p.first.place. The tkDealable row is {inPack, inBandolier, inBag}. TestInteract_SellTakesFromThePlaceItNames checks only that the aria ends with the place name.
- **Failure Scenario:** A screen reader user with one firebomb in the pack and two in the bandolier hears '3 of them, in your pack'. They sell all three as spares, and the last two come out of the bandolier they meant to keep stocked.
- **Impact:** Reachable at a merchant whenever identical items sit in more than one place; frequency unknown. The place is corrected only when the button is read again after the first sale.
- **Recommendation:** When a pile spans places, word it as 'the first in your pack', which needs no per-place counts. Add an aria assertion for a split stack.
- **Source Findings:** `S3-001 (product-ux-design)`
- **Adjudication Rationale:** I confirmed the aria construction in source. It stays in Tier 2 because it had no peer challenge and because naming a pile by its first place is a design the plan states on line 46, which makes the wording a judgement for the owner.

### A-010: Salvage by handle can now destroy a quest copy at once, undisclosed and untested
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `verified_source` | **Category:** `undisclosed-behaviour-change`
- **Location:** `repo/internal/usercommands/salvage.go:66-104, 225-240; plan line 59 and patch notes lines 1288-1292; repo/internal/usercommands/touch_reach_test.go:185-205`
- **Verification Hint:** Read salvage.go:66-104 with inventory_let_go.go:100-120, and search the unstaged webclient-pure.html for a salvage menu entry.
- **Finding:** Handles that salvage used to refuse now reach the branch that destroys a quest-given copy immediately. A handle or pile ref also keeps the quest copy rather than swapping in a bought one. The plan says salvage now accepts handles but does not mention this result, and no test covers it.
- **Evidence:** salvage.go:99-104 removes a quest copy and returns, citing the owner ruling of 2026-11-22. preferLettable (inventory_let_go.go:108-110) returns the quest copy unchanged for a handle. Plan F4 says every handle was refused before. TestSalvage_ByHandleAndByPile uses only an ordinary item, and the patch notes do not mention salvage.
- **Failure Scenario:** A player holds a quest copy and a bought copy of a salvageable item and salvages the quest copy by handle or pile ref. Before this plan the command refused. Now the quest copy is removed at once with no rounds, no yield and no question.
- **Impact:** Reachable by a typed handle. Whether the inventory panel offers Salvage on quest gear is unverified because the client is not staged. The destruction follows an existing ruling for typed salvage.
- **Recommendation:** State the effect in the plan and patch notes. Add tests that a handle to the quest copy destroys exactly that copy, and that a pile ref to the bought pile leaves it alone. Check whether the panel menu offers Salvage on quest gear, and leave it off if so, as the spec does for the deck.
- **Source Findings:** `F-023 (hostile-generalist)`
- **Adjudication Rationale:** The mechanism is verified. Challengers rightly noted that it follows an owner ruling and the documented handle contract, and that plan line 59 does disclose handle support. What remains is a disclosure and test gap whose player impact depends on unstaged client code, so it is Tier 2 at low.

### A-011: The Sell list now mixes places, but only the aria text names them
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `discoverability`
- **Location:** `repo/internal/usercommands/touch_items.go:13-17, 98-115; plan lines 46 and 1415`
- **Verification Hint:** Read touch_items.go:108-115, then check how webclient-pure.html (not staged) renders a deck item's Aria and Label.
- **Finding:** Sell now lists pack, bandolier and bag items together, and the server puts the place only in the button's aria text. The label and item face carry no place. Hands-on step 2 asks a phone tester to see 'in your component bag', which the server does not put in the visible label.
- **Evidence:** pileItem sets Label to pileLabel (name and marks) and appends p.place() only to aria. itemFace has name, type, subtype, count and mark. Plan line 1415 reads: 'The thread is listed, "in your component bag"'. The automated test checks only it.Aria.
- **Failure Scenario:** A player clearing pack loot taps Sell on a potion or grenade that sits in the bandolier, with no visible sign of where it is, and it sells at once. Separately, a tester on a phone cannot find the text that step 2 quotes.
- **Impact:** The bandolier and bag were not exposed to a Sell tap before. How often players would mis-tap is unknown. Whether the client ever shows aria text is unverified because it is not staged.
- **Recommendation:** Reword line 46 and hands-on step 2 to say the place is spoken by a screen reader. Put a visible place tag to the owner as a separate choice, since the spec approved the widening without one and the plan makes no client change.
- **Source Findings:** `F-024 (product-ux-design)`
- **Adjudication Rationale:** The server side is verified, but what a sighted player sees depends on unstaged client code. Challengers agreed the hands-on step needs fixing and that a visible tag is new scope.

## Observations (Informational)

### A-012: holdsAnItem states identify's reach a second time, outside itemReach
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `duplicated-logic-drift`
- **Location:** `repo/internal/usercommands/touch_targets.go:1468-1482; plan line 29 (F3)`
- **Verification Hint:** Compare holdsAnItem at touch_targets.go:1471 with itemReach[tkIdentifiable] at line 121.
- **Finding:** itemReach is called the one statement of where each item list looks, but holdsAnItem still hard-codes identify's places. Plan F3 does not count it, and the new test does not tie the two together.
- **Evidence:** holdsAnItem loops over c.Items, c.PotionItems and c.ComponentItems, then Equipment.WalkItems. Its comment says it avoids building a list because the face asks it each round. The identify loop at touch_reach_test.go:133-139 calls only FindItemOrBagRef.
- **Impact:** Maintenance risk only. The two statements name the same places today.
- **Recommendation:** Keep the loop for its cost reason, name it as an exception in the itemReach comment, and assert in the existing identify test loop that holdsAnItem agrees with the table for each place.
- **Source Findings:** `F-013 (architecture-anti-sprawl)`
- **Adjudication Rationale:** The duplication is verified and both challengers agreed it exists. The places match today and any failure needs a future edit to one side only, so it is informational.

## Coverage & Blind-Spot Audit

**Overall Assessment:** The plan's main mechanics match the dry-run source I read: one set of place names in FindItem, the Sell and Appraise order shared by FindToSell and itemReach, and pile refs in take out. One medium defect remains: the in-fight Throw state reveals unseen creatures. The other findings are low: an overstated claim about get handles, a weak take-out test, task ordering, stale spec text and wrong or too-broad statements. All 26 candidates were upheld in some form and reduced to 12 items. Nothing was run; the verdict rests on reading staged source.

### Charter Coverage

| Charter | Status | Notes |
| --- | --- | --- |
| ruleset-compliance | covered | Checked the plan against spec sections 3.2 and 6a and found the stale change table, the #1030 note, the get claim and the Throw leak (F-006, F-007, F-019). |
| intent-requirements | covered | Compared owner rulings, verified facts and player-facing claims with the source; found the false F10, spec drift, the get mismatch and the Throw leak (F-004, F-015, F-016, F-017). |
| architecture-anti-sprawl | covered | Examined itemReach, holdsAnItem, the handle finders and task boundaries (F-001, F-010 to F-013). Callers in packages outside the staged set could not be checked. |
| hostile-generalist | partial | Covered the Throw leak, handle parsing, the itemReach order and salvage of quest copies (F-002, F-003, F-014, F-023). Item duplication in take out was not fully examined, because Item.Equals is not staged. |
| test-integrity | partial | Read the new tests closely and found the missing in-fight case, the weak take-out assertions, the task order and the identify gap (F-008, F-009, F-020 to F-022). The claimed 23 breaks and the full suite pass were not reproduced. |
| product-ux-design | partial | Covered labels, aria text, patch notes and hands-on steps (F-005, F-018, F-024, F-025, S3-001). Client rendering and the panel's menu are not staged, so what the player sees is inferred from server data. |

### Blind Spots

- Staging stopped at 500 files and dropped 728 more, so claims about missing callers or tests are limited to what was staged.
- The web client (webclient-pure.html) is not staged. It is unverified which panel menu entries send handles, whether Salvage is offered on quest gear, and whether aria text is ever shown.
- A search of the staged internal tree found no definition of items.Item.Equals. The take-out and throw paths rely on it to pick the right copy among twins.
- No reviewer or adjudicator ran Go tests, so the plan's reports of a passing suite, clean lint and 23 failing breaks are unconfirmed.
- No Stage 2 or Stage 3 timeouts were reported.

### Recommended Follow-ups

- Run the player-fight-plus-hidden-creature test and the half-dark player-only test against whichever Throw rule is chosen.
- Read items.Item.Equals and confirm it compares UUIDs, then repeat the take-out test with the quest copy held last.
- Search webclient-pure.html for the inventory panel's salvage, take out and look lines, and confirm which ref form each sends.
- Re-run the break list in Task 5 after adding the in-fight hidden-creature and source-list breaks.

## Dismissed Candidates

_None._
