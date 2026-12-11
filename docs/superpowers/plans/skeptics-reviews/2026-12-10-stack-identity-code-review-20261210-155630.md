# Skeptics' Council Review Report

## Run Metadata
- **Mode:** `car`
- **Target:** `diff:1f61950ec..HEAD`
- **Provider:** `claude`
- **Charters:** ruleset-compliance, intent-requirements, architecture-anti-sprawl, hostile-generalist, test-integrity, state-data-integrity
- **Rules:** `docs/superpowers/plans/2026-12-10-stack-identity.md`, `docs/superpowers/specs/2026-12-10-stack-identity-design.md`, `internal/items/items.go`, `internal/acquire/acquire.go`, `internal/usercommands/inventory.go`, `internal/usercommands/craft.go`
- **Target Kind:** `code`
- **Scope Tier:** `large`
- **Panel Cap:** 6
- **Matched Signals:** docs/, idempotent, migration, override, persistence, rollback
- **Duration:** 7m 31s
- **Summary:** 4 Findings (Actionable), 3 Concerns (Investigate), 0 Observations (Informational), 0 Dismissed

### Warnings
- stopped staging surrounding repo files: reached max_staged_files cap (500) before repo/internal/characters/rename_chains_test.go

## Unanswered Task Questions

- The task asked about 'behaviour changes the spec did not choose' in the touched callers (buy.go, combat_reload.go, characters/inventory.go). No reviewer reported on those files beyond the floor-listing deviation.

## Triage Summary

| ID | Tier | Severity | Confidence | Basis | Title | Location |
| --- | --- | --- | --- | --- | --- | --- |
| A-001 | Finding | medium | high | verified_source | Regular auction path loses a paid item when the online winner's pack refuses it | modules/auctions/auctions.go:574-579 (newRoundHandler non-seized branch); payout at :605-614 |
| A-002 | Finding | low | high | verified_source | Floor listing passes nil spoiled func, so the spec's 'turned' mark can never appear on floor lines | internal/usercommands/look.go floor stacking (diff/changes.patch:1037-1040) |
| A-003 | Finding | low | high | verified_source | TakeOne undo test only exercises the tail slot, so append-vs-insert order bugs pass | internal/users/storage_test.go TestStorage_TakeOneUndo; internal/users/storage.go TakeOne (~:133-138) |
| A-004 | Finding | low | high | verified_source | Offline seized-lot test cannot detect missing SplitCopy; README overstates it verifies own ids/slices | modules/auctions/seized_lot_copies_test.go:109-138; docs/README.md row (diff/changes.patch:25) |
| A-005 | Concern | low | medium | target_text_only | Spec-required tests missing: craft-pull distinct UUIDs, food rounds split slots, ingot rounds share a slot | internal/usercommands/craft.go ensureComponentsFromStorage (internal/usercommands/craft.go:265-273); internal/users/storage_test.go; internal/usercommands/storage_take_test.go |
| A-006 | Concern | low | low | target_text_only | SplitCopy shares mutable *ItemSpec; Rename/AddWornCondition mutate in place across twins | internal/items/stack_identity.go:153-169 (SplitCopy); internal/items/items.go:349-382; internal/items/stacking.go:128-135 (specKey) |
| A-007 | Concern | low | low | target_text_only | Craft storage pull may draw another maker's component for require_own_components recipes | internal/usercommands/craft.go:265-279; crafting.PlanStoragePull (not staged) |

## Findings (Actionable)

### A-001: Regular auction path loses a paid item when the online winner's pack refuses it
- **Severity:** `medium` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `item loss / partial-failure path`
- **Location:** `modules/auctions/auctions.go:574-579 (newRoundHandler non-seized branch); payout at :605-614`
- **Verification Hint:** Read modules/auctions/auctions.go:570-620 and compare it with resolveSeizedLot around :957-980. Then write a test modeled on seized_lot_copies_test.go with an over-capacity winner on a non-seized auction: the winner ends up with no item in Items and none in Inbox, and the seller is paid.
- **Finding:** In newRoundHandler's non-seized branch, an online winner receives the item only through acquire.AcquireItem. If that call returns false because StoreItem refused the item over carry capacity, nothing else happens: there is no mail fallback, no drop, and no refund. The seller payout then runs anyway. The seized-lot path next to it mails refused units ('never silently lose a unit'), so the two auction paths now handle a refusal differently.
- **Evidence:** I read auctions.go:574-579 directly. It is `if acquire.AcquireItem(user, auctionNow.ItemData, acquire.AcquireAuction) { msg...; user.SendText(...) }` with no else branch. The `else` at :580 belongs to `user != nil`, i.e. the winner is offline. :605-614 unconditionally adds `sellerUser.Character.Bank += payout`. internal/acquire/acquire.go:73 returns false when `!char.StoreItem(itm)`. resolveSeizedLot (~:959-977) mails units it cannot deliver.
- **Failure Scenario:** An online winner is carrying close to 2x capacity when an auction for a heavy item ends. StoreItem refuses the item and AcquireItem returns false, so the item is neither delivered nor mailed. The winner's escrowed bid still settles to the seller, and the item disappears.
- **Impact:** This is in shipped code and any player can reach it: the winner loses both the gold and the item. The bug predates this diff (the lines were not changed), but it is exactly the 'remaining path that can lose one' the task asked about.
- **Recommendation:** Write one delivery helper used by both auction paths: try AcquireItem, and if it returns false, add a users.Message{Item:&copy} to the winner's Inbox and tell them it was mailed. Add a regression test with an over-capacity winner on a non-seized lot.
- **Source Findings:** `F-001 (hostile-generalist)`
- **Adjudication Rationale:** All six Stage 3 reviewers supported this finding, and I confirmed it directly in the staged source. It is a reachable item loss, so it belongs in Tier 1. Severity stays medium because the bug predates this diff, though the change made the two auction paths inconsistent.

### A-002: Floor listing passes nil spoiled func, so the spec's 'turned' mark can never appear on floor lines
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `spec deviation`
- **Location:** `internal/usercommands/look.go floor stacking (diff/changes.patch:1037-1040)`
- **Verification Hint:** Compare diff/changes.patch:1037 with repo/internal/items/stacking.go:40,68-77 and internal/usercommands/inventory.go:259.
- **Finding:** Spec §3 says floor lines keep the row's marks, both 'turned' and quest gear, the same way inventory does. look.go calls items.Stacks(floor, nil). With a nil spoiled function, Stack.Spoiled is always false, so Marks() can never include SpoiledListTag. The plan narrowed the spec here without saying so.
- **Evidence:** diff/changes.patch:1037 reads `items.Stacks(floor, nil)`. repo/internal/items/stacking.go:40 is `isSpoiled := spoiled != nil && spoiled(it)`, and :70-72 adds the spoiled tag only when s.Spoiled is true. internal/usercommands/inventory.go:259 passes user.Character.SpoiledNow().
- **Failure Scenario:** A potion has turned and lies on the floor. A viewer whose pack shows the matching potion as '(turned)' sees it on the floor without the mark.
- **Impact:** Display only, and reachable in play. Stacking and item integrity are not affected.
- **Recommendation:** Decide what the spec should say first. If a viewer-relative turned mark is wanted, pass user.Character.SpoiledNow(). If not, change spec §3 to say floor lines show only the quest-gear mark. The spec change is the simpler option.
- **Source Findings:** `F-002 (intent-requirements)`
- **Adjudication Rationale:** Four reviewers supported this and the deviation is proven in the staged code. Stage 3 noted that viewer-relative spoilage needs a decision, which is reflected in the recommendation.

### A-003: TakeOne undo test only exercises the tail slot, so append-vs-insert order bugs pass
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `weak assertion / test that cannot fail`
- **Location:** `internal/users/storage_test.go TestStorage_TakeOneUndo; internal/users/storage.go TakeOne (~:133-138)`
- **Verification Hint:** Change the TakeOne last-unit undo in internal/users/storage.go to append and run `go test ./internal/users -run TakeOneUndo ./internal/usercommands -run StorageRemoveQuiet`. Both stay green.
- **Finding:** TestStorage_TakeOneUndo takes the last unit of the final slot. At that position, slices.Insert(idx) and append give the same result, so an undo that appended the slot instead of inserting it would still pass. The usercommands refusal test covers only the Count>1 undo.
- **Evidence:** The setup is AddItem(a), AddItem(a), AddItem(b), and then TakeOne(b) removes the tail slot. The undo is `slices.Insert(s.Slots, idx, slot)`. storage_take_test.go's refusal case uses one slot holding 3 frames.
- **Failure Scenario:** A refactor changes the last-unit undo to append. A refused take-out of a front or middle single-unit slot then reorders the bank, so `storage remove <n>` indices shift, and both tests stay green.
- **Impact:** Slot order is the only thing affected; no item is duplicated or lost. It weakens the spec's guarantee that a refused take-out 'leaves storage as it was'.
- **Recommendation:** Take a single-unit slot that is not at the tail (add b first, then a twice), undo, and assert that the slots equal the before state.
- **Source Findings:** `F-003 (test-integrity)`
- **Adjudication Rationale:** Two Stage 3 reviewers verified this. It is exactly the 'tests that cannot fail' concern the task raised, and it is proven from the staged test and source.

### A-004: Offline seized-lot test cannot detect missing SplitCopy; README overstates it verifies own ids/slices
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `test that cannot fail / overstated coverage claim`
- **Location:** `modules/auctions/seized_lot_copies_test.go:109-138; docs/README.md row (diff/changes.patch:25)`
- **Verification Hint:** Delete the SplitCopy branch in resolveSeizedLot's offline loop (modules/auctions/auctions.go) and run `go test ./modules/auctions -run OfflineWinner`.
- **Finding:** TestResolveSeizedLot_OfflineWinnerMailedThreeOwnCopies checks only that 3 inbox items arrive after a save. Its own comment admits the saved file cannot show a shared id or a shared array. The docs/README row nevertheless says that each copy has its own id and slices 'or the winner is offline'.
- **Evidence:** The test comment at seized_lot_copies_test.go:135-136 says the saved file 'cannot show a shared id or a shared array'. assertOwnCopies is called only at :88 and :106. internal/items/items.go:44 shows UUID tagged yaml:"-".
- **Failure Scenario:** Someone removes the SplitCopy call from the offline loop in resolveSeizedLot. The mailed units then share a UUID and Adjectives backing array in memory, and the test stays green.
- **Impact:** Once saved, the effect is mostly theoretical, because UUIDs are not persisted and slices are decoded fresh on reload. The real problem is that the documentation claims a verification that does not exist.
- **Recommendation:** Remove the README's offline id/slice claim. That is the simpler fix. Alternatively, capture the inbox before SaveUser and run assertOwnCopies on it.
- **Source Findings:** `F-004 (test-integrity)`
- **Adjudication Rationale:** Stage 3 test-integrity verified this, and the test's own comment proves the claim.

## Concerns (Investigate)

### A-005: Spec-required tests missing: craft-pull distinct UUIDs, food rounds split slots, ingot rounds share a slot
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `spec-mandated test coverage`
- **Location:** `internal/usercommands/craft.go ensureComponentsFromStorage (internal/usercommands/craft.go:265-273); internal/users/storage_test.go; internal/usercommands/storage_take_test.go`
- **Verification Hint:** Grep the full repo's internal/usercommands/*_test.go and internal/crafting/*_test.go for ensureComponentsFromStorage/PlanStoragePull with UUID assertions. The staged workspace is truncated (cap reached before repo/internal/characters/rename_chains_test.go).
- **Finding:** The spec's Tests section requires three checks. (1) Every copy pulled from one slot by the craft pull gets its own UUID. (2) Food crafted in different rounds does not share a storage slot. (3) Ingots from the same maker and skill but different rounds stack in one slot. The diff adds none of these. The food and ingot cases are tested only at the SameStack level, and no staged test drives ensureComponentsFromStorage.
- **Evidence:** The spec's Tests bullets are in rules/02. The only craft.go hunk in the patch (diff/changes.patch:977-993) changes a comment. Stage 3 grepped repo/**/*_test.go for ensureComponentsFromStorage|PlanStoragePull and found nothing, but staging was truncated at 500 files and internal/crafting was not staged.
- **Failure Scenario:** A later change makes the craft pull hand out GetItems() entries directly, or changes how AddItem merges food. Copies with a shared id, or food merged across rounds, come back and the suite stays green.
- **Impact:** Nothing defective ships today, because the craft pull goes through storageRemoveQuiet → TakeOne, which the new tests cover. The risk is a future regression that no test would catch.
- **Recommendation:** Add one Storage.AddItem test (food from 2 rounds gives 2 slots; ingots from 2 rounds give 1 slot with Count 2) and one ensureComponentsFromStorage test that asserts 3 distinct UUIDs and an empty slot.
- **Source Findings:** `F-005 (intent-requirements), F-006 (ruleset-compliance)`
- **Adjudication Rationale:** Every Stage 3 charter called F-005 and F-006 a shared root cause, so I merged them. That the diff adds none of these tests is verified, but the claim that no such test exists anywhere is an absence claim over a truncated workspace, so it goes in Tier 2.

### A-006: SplitCopy shares mutable *ItemSpec; Rename/AddWornCondition mutate in place across twins
- **Severity:** `low` | **Confidence:** `low` | **Evidence Basis:** `target_text_only` | **Category:** `shared mutable state`
- **Location:** `internal/items/stack_identity.go:153-169 (SplitCopy); internal/items/items.go:349-382; internal/items/stacking.go:128-135 (specKey)`
- **Verification Hint:** Run grep -rn '\.Rename(\|\.AddWornCondition(\|\.Redescribe(' over the full repo, including scripting bindings. The staged workspace is truncated.
- **Finding:** SplitCopy deliberately shares the Spec pointer, while Rename, Redescribe and AddWornCondition mutate *i.Spec in place whenever it is non-nil. Mutating one copy that was handed out changes every twin that shares the pointer. Because specKey compares by pointer, the mutated copy also still stacks with its twins.
- **Evidence:** SplitCopy comment: Spec is shared 'on purpose'. Rename, Redescribe and AddWornCondition allocate a new spec only when i.Spec == nil. specKey hashes reflect.ValueOf(spec).Pointer().
- **Failure Scenario:** A player takes one unit with a spec override out of a 3-unit slot. A script renames that carried copy, and the 2 units still in storage and any sibling copies mailed elsewhere show the new name and are saved with it.
- **Impact:** Whether this can happen depends on runtime callers of the mutators, which are not staged. The pointer sharing predates the patch, but SplitCopy now makes it a documented contract.
- **Recommendation:** Make Rename, Redescribe and AddWornCondition copy-on-write: always clone *i.Spec before mutating. The mutated copy then correctly stops stacking with its twins. Add a test for this.
- **Source Findings:** `F-008 (state-data-integrity)`
- **Adjudication Rationale:** Stage 3 extended the mechanism and found no rebuttal, but whether it is reachable depends on unstaged callers, so it goes in Tier 2.

### A-007: Craft storage pull may draw another maker's component for require_own_components recipes
- **Severity:** `low` | **Confidence:** `low` | **Evidence Basis:** `target_text_only` | **Category:** `cross-component UX`
- **Location:** `internal/usercommands/craft.go:265-279; crafting.PlanStoragePull (not staged)`
- **Verification Hint:** Open internal/crafting PlanStoragePull (not staged) and check its selection order and whether it reads MakerName.
- **Finding:** ensureComponentsFromStorage plans the pull with crafting.PlanStoragePull over GetItems() without passing the crafter's identity, and checks own-components only after the pull. If PlanStoragePull takes the first match, a bank holding a stranger's copy ahead of the player's own could pull the wrong unit, and the craft would then be refused.
- **Evidence:** internal/usercommands/craft.go:265 is `crafting.PlanStoragePull(recipe, ..., user.ItemStorage.GetItems())`, and no maker filter is passed. PlanStoragePull's body is not staged.
- **Failure Scenario:** A bank holds a stranger's frame in slot 1 and the player's own frame in slot 2. Crafting a require_own_components recipe pulls the stranger's frame into the pack, and the craft is refused.
- **Impact:** No item is lost or duplicated; the player sees a confusing refusal and an unwanted move out of the bank. As Stage 3 noted, the old code had either this same refusal or a silent bypass of the own-components rule, so the diff makes this more honest rather than worse.
- **Recommendation:** Check PlanStoragePull. If it ignores makers, filter GetItems by MakerName when recipe.RequireOwnComponents is set, and add a test with a mixed-maker bank.
- **Source Findings:** `F-007 (hostile-generalist)`
- **Adjudication Rationale:** Stage 3 challenged the framing that this is a regression, and I accept that challenge: it is a pre-existing UX gap. It stays in Tier 2 because it depends on unstaged code.

## Observations (Informational)

_None._

## Coverage & Blind-Spot Audit

**Overall Assessment:** The fix is largely sound for storage, auction and floor stacking. One reachable item-loss path remains, on the regular (non-seized) auction route, and it predates this diff. The remaining issues are a floor display deviation from the spec, two weak tests or overstated documentation claims, and test gaps and shared-state risks that depend on unstaged code.

### Charter Coverage

| Charter | Status | Notes |
| --- | --- | --- |
| ruleset-compliance | covered | Checked the spec Tests section against the diff (F-006) and confirmed the auction refusal violates the AcquireOrDrop 'no route may ignore a refusal' rule (F-001). |
| intent-requirements | covered | Found the floor turned-mark deviation (F-002) and the missing craft-pull test (F-005); checked the task's question about item loss. |
| architecture-anti-sprawl | partial | Raised no Stage 2 findings of its own. In Stage 3 it identified the duplicated auction delivery rule (F-001) and the intentional SplitCopy Spec sharing (F-008). |
| hostile-generalist | covered | Found the regular auction item loss (F-001) and the craft-pull maker ordering issue (F-007). |
| test-integrity | covered | Found the TakeOne undo test that cannot catch an order bug (F-003) and the offline seized-lot test that cannot detect a missing SplitCopy (F-004). |
| state-data-integrity | partial | Covered SplitCopy's shared Spec (F-008). Duplication paths in buy/sell/steal/salvage were not explicitly reported, and internal/crafting and other files were not staged. |

### Blind Spots

- Staging truncated at 500 files (before repo/internal/characters/rename_chains_test.go); internal/crafting (PlanStoragePull) and the acquire_result_guard_test were not staged.
- No reviewer reported on whether the patch-touched callers buy.go, combat_reload.go, characters/inventory.go and storage.go can still duplicate items or hand out two copies with the same id.

### Recommended Follow-ups

- Add a mail fallback to the regular auction delivery path, shared with resolveSeizedLot, plus an over-capacity winner test.
- Inspect crafting.PlanStoragePull for maker-aware selection.
- Grep the full repo for Spec mutator callers reachable from stacked items.

## Dismissed Candidates

_None._
