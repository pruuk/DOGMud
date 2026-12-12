# Skeptics' Council Review Report

## Run Metadata
- **Mode:** `bar`
- **Target:** `C:\Users\Calabe Davis\workspace\DOGMud\docs\superpowers\plans\2026-12-12-touch-command-bar-3b1b-recover-companions.md`
- **Provider:** `claude`
- **Charters:** ruleset-compliance, intent-requirements, architecture-anti-sprawl, hostile-generalist, test-integrity
- **Rules:** `docs/superpowers/specs/2026-12-09-touch-3b-more-items-design.md`
- **Target Kind:** `spec`
- **Scope Tier:** `standard`
- **Panel Cap:** 6
- **Matched Signals:** fallback, layout, specs
- **Duration:** 7m 30s
- **Completed At:** `2026-12-12T20:47:51Z`
- **Summary:** 9 Findings (Actionable), 7 Concerns (Investigate), 0 Observations (Informational), 0 Dismissed

## Unanswered Task Questions

- Plan internal consistency (names, signatures used across tasks) was only partly examined: no reviewer checked eatLevel's `p.st.Item` / `p.ref()` against J20's carriedPile fields or other cross-task signatures.

## Triage Summary

| ID | Tier | Severity | Confidence | Basis | Title | Location |
| --- | --- | --- | --- | --- | --- | --- |
| A-001 | Finding | medium | high | verified_source | sleepAllows entryItem check changes nothing today and its asleep Eat/Quaff outcome is untested | Task 3 Step 4 (sleepAllows, entryItem asleep check); Task 3 Step 1 TestRecover_SleepAllowsWhatTypingRuns |
| A-002 | Finding | medium | high | verified_source | One-reach-per-verb drive test only checks pool length, so it cannot catch a wrong copy or a wrong place | Task 5 Step 1, TestRecover_EachButtonTakesWhatItNames |
| A-003 | Finding | medium | high | verified_source | Spec 6a sanity check is cut to eat/drink/quaff without asking the owner for a waiver | Task 8 Step 4 and Step 5 |
| A-004 | Finding | medium | medium | target_text_only | Companion press check cannot tell apart twin records that share name, MobId, kind and InstanceId 0 | Task 6 Step 7 (companionId, idOf, hasCompanion, assistIs); Task 6 Step 5 TestCompanions_TwinsAreNumbered |
| A-005 | Finding | medium | medium | verified_source | Companion level stays open after Dismiss and redraws the next twin's actions under the old path | Task 6 Step 7 companionsLevel case 1 / companionAt / companionActions (Stay: true); Decisions table row 'A companion's level stays open after a press ... after Dismiss it closes' |
| A-006 | Finding | low | medium | verified_source | Asleep Eat/Quaff and the stand-cell wording deviate from approved spec text without asking the owner | Decisions taken without asking (rows 2 and 5); Task 8 Step 2; Task 8 Step 6 item 2 |
| A-007 | Finding | low | medium | verified_source | Typed dismiss behaviour changes (RemoveCompanionRecord) outside spec 6a's change table, unasked | Decisions taken without asking, row '`dismiss` removes the record it resolved'; Task 6 Steps 1-3; Task 8 Step 5; Deploy notes |
| A-008 | Finding | low | medium | target_text_only | In-fight Recover assertion is vacuous: the fixture carries nothing, so Recover is hidden | Task 3 Step 1 TestRecover_PostureRowByPosition, the fight block |
| A-009 | Finding | low | medium | target_text_only | holdsPosture omits the fight check postureItem applies, so a stale Recover Stand can run in a fight | Task 3 Step 4 (postureItem, holdsPosture) |
| A-010 | Concern | medium | medium | target_text_only | Food/potion button names a place but its pile-ref line lets the finder choose a different place | Task 5 Step 3 (eachCandidate tkFood/tkPotion; eatsPile/quaffsPile) and Step 5 (eatLevel/quaffLevel Line) |
| A-011 | Concern | medium | medium | target_text_only | Stale-press tests may pass because the level path vanishes, not because Holds refuses | Task 6 Step 5 TestCompanions_AStalePressIsRefused; Task 5 Step 1 TestRecover_StaleAndSpoiled; Task 3 Step 1 TestRecover_StalePostureIsRefused |
| A-012 | Concern | low | medium | target_text_only | Eat/quaff reach and filter are stated twice (finders and eachCandidate/recoverTakes), against spec 3.2 | Task 5 Step 3 (eachCandidate, recoverTakes) vs Task 4 (FindFood, FindPotion) |
| A-013 | Concern | low | low | target_text_only | Eat or drink filters by Subtype Edible while the verb is chosen by Type Drink; real drinks may be misfiled | Task 5 Step 3 recoverTakes; Task 5 Step 5 eatLevel; Task 5 Step 1 tests |
| A-014 | Concern | low | low | target_text_only | RemoveCompanionRecord's pointer identity assumes no callee mutates Companions between lookup and removal | Task 6 Step 3 |
| A-015 | Concern | low | low | target_text_only | Look line `companion <ref>` can parse as rename or assist toggle for crafted nicknames | Task 6 Step 7 companionActions Look item; fact J24 |
| A-016 | Concern | low | low | target_text_only | `companions` coverage row is marked built but no deck button sends `companions` | Task 7 Step 9; Task 6 Step 7 moreTop entry verbs; Task 7 Step 2 command list |

## Findings (Actionable)

### A-001: sleepAllows entryItem check changes nothing today and its asleep Eat/Quaff outcome is untested
- **Severity:** `medium` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `dead check / untested wiring`
- **Location:** `Task 3 Step 4 (sleepAllows, entryItem asleep check); Task 3 Step 1 TestRecover_SleepAllowsWhatTypingRuns`
- **Verification Hint:** Compare Task 2's postureRow asleep case with fact J9, then with the asleep assertions in Task 3 Step 1 and Task 7 Step 1.
- **Finding:** Asleep, postureRow already returns only Wake, so postureItem hides Rest and Sleep before sleepAllows runs. keepsSleep names only sit and rest, and no other entry uses those verbs. The new entryItem asleep check therefore never changes what is shown. TestRecover_SleepAllowsWhatTypingRuns tests the one-line helper on its own, and every asleep fixture carries nothing, so the decision it encodes (asleep Recover shows Eat or drink and Quaff) is never checked. Spec section 2 also says the layout decides the asleep rule, not each provider, and this check is a per-entry rule.
- **Evidence:** postureRow: `case c.HasConditionFlag(conditions.Sleeping): return []posture{postureWake}`; `func sleepAllows(verb string) bool { return !keepsSleep[verb] }`; J9 keepsSleep = sit, rest. Spec 2: "Like R22, the layout decides it from the asleep state, not each provider".
- **Failure Scenario:** An implementer leaves out or breaks the entryItem block, or a later change hides Eat and Quaff while asleep. Every proposed test still passes, and the asleep Eat/Quaff behaviour is never checked.
- **Impact:** It adds a second rule source for the asleep state against the spec's single-mechanism rule, and leaves a product decision unverified.
- **Recommendation:** Delete sleepAllows and the entryItem check, and rely on postureRow and the layout's moreGroupShown. Once the owner has ruled on asleep Eat/Quaff (see the related finding), add one asleep test with food and a potion carried that pins the result.
- **Source Findings:** `F-004 (test-integrity)`
- **Adjudication Rationale:** The test-integrity challenge verified that the check is redundant, and the ruleset and architecture challenges extended it to the spec's 'layout decides' rule. The separate question of an unasked product decision is kept in F-019.

### A-002: One-reach-per-verb drive test only checks pool length, so it cannot catch a wrong copy or a wrong place
- **Severity:** `medium` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `test integrity / spec 3.2 guard`
- **Location:** `Task 5 Step 1, TestRecover_EachButtonTakesWhatItNames`
- **Verification Hint:** Task 5 Step 1 test body: the fixture lines and the one len() assertion; spec section 3.2 'One reach per verb'.
- **Finding:** TestRecover_EachButtonTakesWhatItNames, which the plan cites as spec 3.2/6's 'one reach per verb' guard for eat and quaff, asserts only that the pool the aria names shrank by one. The bandolier holds both Herbal Tea and a tonic, so a line that resolved to the wrong bandolier item would still pass. The fixture never runs drink from the pack, eat from a second pack food, or any stack present in both places, so spec 3.2's 'against an item in each place the statement names' is not met.
- **Evidence:** Single assertion `require.Equal(t, before-1, len(*pool), ...)`. Fixtures `Items = {bread, steady}`, `PotionItems = {herbal, tonic}`. Spec 3.2: "A guard test drives each verb's real command against an item in each place the statement names".
- **Failure Scenario:** A regression makes `drink @pile:<herbal>` take the bandolier tonic, or FindFood's 'then a potion, then anything' fallback takes another copy. The bandolier count still drops by one, and the test passes while the button takes something other than what it names.
- **Impact:** The guard the plan relies on to keep the lists and the commands in step cannot fail for its stated reason, so drift would reach players silently.
- **Recommendation:** Compare stack keys or UUIDs before and after, and assert that exactly one copy of the button's pile left the named pool. Extend the fixture so each verb runs against each place it reaches, including one stack seeded in both the pack and the bandolier.
- **Source Findings:** `F-002 (intent-requirements), F-012 (test-integrity)`
- **Adjudication Rationale:** The weak assertion is proven from the test text. Following the no-merge rule for proven and speculative items, the place-mismatch runtime claims (F-005/F-010), which depend on pilesOf behaviour not shown here, are kept as a separate concern.

### A-003: Spec 6a sanity check is cut to eat/drink/quaff without asking the owner for a waiver
- **Severity:** `medium` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `spec process compliance (6a)`
- **Location:** `Task 8 Step 4 and Step 5`
- **Verification Hint:** Compare spec section 6a 'Sanity check, run for each plan before merge' with the plan's Task 8 Step 4.
- **Finding:** Spec 6a makes the item sanity check a condition of the owner's approval: lines 1 to 3, run for each plan before merge, with a playtest goal file walking lines 2 and 3. The plan cuts this to Inventory/Quaff/Eat/Drink tests and three typed verbs, and its Questions do not ask for a waiver. The plan's reason ('changes no item command's behaviour') also conflicts with its own extraction of FindPotion and its change to typed dismiss.
- **Evidence:** Spec 6a: "Sanity check, run for each plan before merge" and "A playtest goal file walks lines 2 and 3 in game once per plan". Plan: `-run 'Inventory|Quaff|Eat|Drink'`, typing only quaff, eat and drink.
- **Failure Scenario:** A regression in shared bandolier or pile-ref handling caused by the lookup extraction shows up in `get X from bandolier`, `sell`, or the panel's menus, and nothing exercises it before merge.
- **Impact:** It breaks the stated terms of the owner's approval and leaves item paths next to the changed ones unchecked.
- **Recommendation:** Run the full 6a lines 1 to 3 in the playtest goal file, or add a question asking the owner to waive the lines this plan does not touch.
- **Source Findings:** `F-003 (ruleset-compliance)`
- **Adjudication Rationale:** Two Stage 3 charters supported it, none challenged it, and it is directly provable from the spec and plan text.

### A-004: Companion press check cannot tell apart twin records that share name, MobId, kind and InstanceId 0
- **Severity:** `medium` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `stale-press refusal (B31)`
- **Location:** `Task 6 Step 7 (companionId, idOf, hasCompanion, assistIs); Task 6 Step 5 TestCompanions_TwinsAreNumbered`
- **Verification Hint:** Compare Task 6 Step 7's companionId fields with fact J27 and with the fixtures in TestCompanions_TwinsAreNumbered and TestDismiss_TheSecondOfTwinsWithNoInstance.
- **Finding:** hasCompanion binds a companion button to companionId{name, mobId, kind, instId}. Fact J27 says fallen bonded companions keep InstanceId 0, so two such records of one template and name produce the same companionId. Once #1 is gone, a stale Look, Assist or Dismiss press on #1's button passes the check: the ref now resolves to #2 and the ids are equal, so the command runs on #2. No test builds this case. TestCompanions_TwinsAreNumbered uses distinct InstanceIds (801/802), and TestDismiss_TheSecondOfTwinsWithNoInstance uses different MobIds.
- **Evidence:** `type companionId struct { name string; mobId int; kind ...; instId int }` with `return ci != nil && idOf(ci) == want`. J27: "two such records share instance id 0". The twins fixture uses `InstanceId: 801` / `InstanceId: 802`.
- **Failure Scenario:** A player has two fallen bonded 'Mara' records with the same MobId and InstanceId 0. #1 is dismissed by typing or from another client. A late press on #1's old Dismiss (ref 'Mara') passes hasCompanion, because GetCompanion('Mara') now returns the former #2 with an identical id. The second companion is dismissed, and that cannot be undone.
- **Impact:** A stale press runs on a different companion, which B31 and the plan's own decision row ('never run on another') forbid. It needs two same-template fallen bonded records, which the plan does not show to be possible, so frequency is unknown. Dismiss of a bonded companion is also hidden while the AI module drives it.
- **Recommendation:** Bind each button to a per-record identity: the record's index plus its idOf, checked against companionAt's resolved index at press time. This shares a fix with the Stay-redraw finding (put the same identity in the level path). Add a stale-press test with two records that are identical except for position.
- **Source Findings:** `F-001 (test-integrity), F-007 (hostile-generalist), F-009 (intent-requirements), F-011 (ruleset-compliance), F-016 (architecture-anti-sprawl)`
- **Adjudication Rationale:** All five reviewers report the same defect, and every Stage 3 charter asked for a merge. The plan text itself proves the binding gap (the struct plus J27). Severity is set to medium, not F-001's high: four challenges note that reachability depends on unshown data (two same-template bonded records), and the Stay redraw is the more reachable route to the same harm.

### A-005: Companion level stays open after Dismiss and redraws the next twin's actions under the old path
- **Severity:** `medium` | **Confidence:** `medium` | **Evidence Basis:** `verified_source` | **Category:** `internal consistency / irreversible action`
- **Location:** `Task 6 Step 7 companionsLevel case 1 / companionAt / companionActions (Stay: true); Decisions table row 'A companion's level stays open after a press ... after Dismiss it closes'`
- **Verification Hint:** Task 6 Step 7 code for companionsLevel/companionAt/companionActions against the 'Decisions taken without asking' row on the level staying open.
- **Finding:** The plan's decision table says the companion level closes after Dismiss. The code sets `Stay: true` on the whole level, Dismiss included. Path resolution then makes this worse: companionsLevel case 1 resolves `rest[0]` with companionAt, which matches the current companionRef. After twin #1 ('Spirit Wolf') is dismissed, #2's ref becomes 'Spirit Wolf', so the redraw shows #2's Look, Assist and Dismiss with fresh, valid press checks in the same cells. This happens even when the twins have distinct InstanceIds, so fixing companionId alone does not close it.
- **Evidence:** Decision row: "after Dismiss it closes, its companion gone". Code: `lf := buttons.LevelFace{Stay: true, Items: ...}` with Dismiss appended to it, and `ci, ok := companionAt(c, rest[0]); return companionActions(ci, rest[0]), true`.
- **Failure Scenario:** A player with two Spirit Wolves opens Companions > Spirit Wolf #1 and double-taps Dismiss (the repo already tests tapTwiceInARow). The first tap dismisses #1. The level redraws for #2 under the same path, and the second tap hits #2's newly built Dismiss, which passes its check. Both companions are lost.
- **Impact:** Shipped, reachable loss of a second companion whenever two companions share a name, which is the case twin numbering exists for. The plan claims this cannot happen.
- **Recommendation:** Remove Stay from Dismiss so the level closes, as the decision says. Better still, key the path (Sub) by the same per-record identity used for the press binding, so companionAt refuses a path whose record changed. Add a test: twins, press #1's Dismiss, re-open the same path, and expect it to be refused or to offer nothing for #2.
- **Source Findings:** `F-006 (hostile-generalist), F-008 (intent-requirements)`
- **Adjudication Rationale:** F-006 and F-008 are duplicates. The architecture, hostile and test-integrity challenges show this is independent of the companionId collision (it also happens with distinct ids), so it stays a separate finding. The contradiction between the decision row and the code is proven in the plan text.

### A-006: Asleep Eat/Quaff and the stand-cell wording deviate from approved spec text without asking the owner
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `verified_source` | **Category:** `unasked deviation / documentation drift`
- **Location:** `Decisions taken without asking (rows 2 and 5); Task 8 Step 2; Task 8 Step 6 item 2`
- **Verification Hint:** Spec section 1.2 'One posture helper' bullet and section 2's Recover row; the plan's Decisions table and Task 8 Step 6 item 2.
- **Finding:** Without asking, the plan decides that a sleeper's Recover offers Eat or drink and Quaff (a tap wakes the player), while spec section 2's posture row reads 'asleep: Wake' and hands-on step 2 expects 'Recover shows Wake' alone. It also replaces spec 1.2's 'the stand cell shows its first' with 'its getting-up entry', but Task 8 Step 2 only adds a parenthetical next to the sentence it contradicts, so the approved spec ends up inconsistent.
- **Evidence:** Decision: "a sleeper's Recover holds Wake, and Eat or drink and Quaff when carried". Hands-on step 2: "Recover shows Wake". Task 8 Step 2 appends "(built as postureRow; the stand cell shows its getting-up entry ...)" after spec 1.2's sentence.
- **Failure Scenario:** A tester carrying starting food sees Eat or drink while asleep and marks hands-on step 2 as failed. A later reader of spec 1.2 finds two contradicting statements.
- **Impact:** A behaviour the owner never ruled on reaches players, and an approved spec becomes internally inconsistent. Low risk.
- **Recommendation:** Put the asleep Eat/Quaff choice in the plan's Questions for the owner, or restrict asleep Recover to Wake. Rewrite spec 1.2's sentence instead of appending to it, and make hands-on step 2 match the ruling.
- **Source Findings:** `F-019 (ruleset-compliance)`
- **Adjudication Rationale:** Supported by the ruleset and test-integrity challenges and proven from the spec and plan text. Kept separate from F-004, which is about dead code rather than the unasked decision.

### A-007: Typed dismiss behaviour changes (RemoveCompanionRecord) outside spec 6a's change table, unasked
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `verified_source` | **Category:** `scope beyond spec / decision that should be asked`
- **Location:** `Decisions taken without asking, row '`dismiss` removes the record it resolved'; Task 6 Steps 1-3; Task 8 Step 5; Deploy notes`
- **Verification Hint:** Compare spec section 6a's 'What changes for anyone not on the touch deck' table with the plan's dismiss decision row and Deploy notes.
- **Finding:** Spec 6a says no command's own behaviour changes beyond its table. The plan changes typed `dismiss` to remove the record it resolved and records this only under Decisions and Deploy notes, not in Questions for the owner, even though it already has a dismiss question there. The playtest types only `dismiss <name>` with one companion, so the changed twin path is never typed in game.
- **Evidence:** Spec 6a: "no command's own behaviour changes". Plan: "the project rule widens scope for a flaw found mid-task". Task 8 Step 5 playtest: a single companion with `dismiss <name>`.
- **Failure Scenario:** A typed-command change ships in a touch-deck PR without the owner's sign-off or an in-game check of `dismiss 2.<name>`. If the pointer-identity removal misbehaves, typed dismiss silently removes nothing or the wrong record.
- **Impact:** Small and probably correct, but it goes beyond the approved spec and is not exercised by the plan's own sanity check.
- **Recommendation:** Keep the fix in this PR, since the Dismiss button's N.name refs depend on it, as the architecture challenge notes. Add it to spec 6a's change table and to the owner's Questions, and add a typed `dismiss 2.<name>` against twins to the playtest.
- **Source Findings:** `F-017 (intent-requirements)`
- **Adjudication Rationale:** The architecture challenge correctly argues against splitting the fix into its own PR, because the button depends on it. The finding is upheld with the recommendation changed to recording the change and asking the owner.

### A-008: In-fight Recover assertion is vacuous: the fixture carries nothing, so Recover is hidden
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `test strength`
- **Location:** `Task 3 Step 1 TestRecover_PostureRowByPosition, the fight block`
- **Verification Hint:** Task 3 Step 1 fight block and fact J38.
- **Finding:** The fight block of TestRecover_PostureRowByPosition runs with edqScene's emptied pack and bandolier. By the plan's own rule, Recover then has no entries in a fight and is hidden, so `NotContains(recoverKeys(fight), "stand")` either passes whatever the code does or fails because a hidden group's path is refused. The one-home rule for Stand versus the Flee cell (R16/O15) is not reliably pinned by this test.
- **Evidence:** J38: edqScene's "pack and bandolier emptied". Decision: "on your feet in a fight with nothing to eat or quaff, More has no Recover". J2: levelNow refuses a hidden group's path. The assertion is `require.NotContains(t, recoverKeys(t, fight), "stand", ...)`.
- **Failure Scenario:** postureItem drops its `s.combat` check, so prone in a fight it would offer Stand. In this fixture Stand would then show and the test might catch it, but if moreLevel fails on a refused path, correct code fails the test instead. Either way the test does not isolate the rule.
- **Impact:** Test quality only. Task 7's guard 6 walk partly covers the rule.
- **Recommendation:** Carry a potion before the fight check and assert Recover's keys are exactly [quaff]. Put the player in a real fight with the helper TestStand_KnockedDownInAFightFleesCellWarns uses.
- **Source Findings:** `F-018 (intent-requirements), F-021 (test-integrity)`
- **Adjudication Rationale:** Duplicates, merged as every challenge recommended. The vacuity is provable from J38 and the plan's own visibility rule.

### A-009: holdsPosture omits the fight check postureItem applies, so a stale Recover Stand can run in a fight
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `one-home (R16) / stale press`
- **Location:** `Task 3 Step 4 (postureItem, holdsPosture)`
- **Verification Hint:** Task 3 Step 4 code for postureItem and holdsPosture. For the author: add a test that builds Recover while prone, starts a fight, and presses Stand.
- **Finding:** postureItem hides posture buttons in a fight (`s.combat ||`), but the press check holdsPosture tests only postureRow. A Stand built out of a fight still passes its press check after combat starts. It then acts as a second fixed home beside the Flee cell's Stand, the R16 overlap the plan's decision row says it avoids.
- **Evidence:** postureItem: `if s.combat || !slices.Contains(postureRow(s.user.Character), p)`. holdsPosture: `return slices.Contains(postureRow(ctx.User.Character), p)`. J12: "a fixed Stand in More in a fight would be a second home".
- **Failure Scenario:** A prone player opens More > Recover out of a fight and is then attacked. A press on the old Stand id passes holdsPosture and runs `stand` while the Flee cell also offers Stand.
- **Impact:** Only reachable through a stale press across a state change. Small, but it contradicts the plan's own R16 reasoning.
- **Recommendation:** Have postureItem and holdsPosture call one predicate: the position offers p and the player is not fighting.
- **Source Findings:** `F-020 (ruleset-compliance)`
- **Adjudication Rationale:** Every challenge supported it. The two predicates visibly differ in the plan's code, so the evidence is verified_source despite the reviewer's original label.

## Concerns (Investigate)

### A-010: Food/potion button names a place but its pile-ref line lets the finder choose a different place
- **Severity:** `medium` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `label/action mismatch`
- **Location:** `Task 5 Step 3 (eachCandidate tkFood/tkPotion; eatsPile/quaffsPile) and Step 5 (eatLevel/quaffLevel Line)`
- **Verification Hint:** For the author: read pilesOf in touch_items.go to see whether items.Stacks merges candidates that share a stack key across places, then add a same-id pack+bandolier fixture.
- **Finding:** eachCandidate yields candidates per pool with a place, and the aria names it, but the line is `eat|drink|quaff @pile:<key>` with no place. FindFood reads the pack first and FindPotion the bandolier first. If one stack key is in both the pack and the bandolier, and pilesOf builds one button per place, the button labelled with the second place takes from the first.
- **Evidence:** `place: pool.place` per pool; `it.Line = verb + ` ` + p.ref()`; J17 pile ref has no place; Task 4 finder orders.
- **Failure Scenario:** The player has Herbal Tea in both the pack and the bandolier (food routes into a worn bandolier, spec F11). Tapping 'Drink Herbal Tea, in your bandolier' drinks the pack copy, and a screen-reader user is told the wrong place.
- **Impact:** Buttons say one thing and do another whenever a stack is split across places. Frequency unknown.
- **Recommendation:** Merge one stack key across places into a single button that names the place the finder reads first, with the count summed. Or seed a both-places fixture and assert which pool lost a copy.
- **Source Findings:** `F-005 (architecture-anti-sprawl), F-010 (ruleset-compliance)`
- **Adjudication Rationale:** Whether this happens depends on how pilesOf groups candidates, which is not shown. It is kept separate from the proven weak-assertion finding, following the no-merge rule for proven and speculative items.

### A-011: Stale-press tests may pass because the level path vanishes, not because Holds refuses
- **Severity:** `medium` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `test passes for wrong reason`
- **Location:** `Task 6 Step 5 TestCompanions_AStalePressIsRefused; Task 5 Step 1 TestRecover_StaleAndSpoiled; Task 3 Step 1 TestRecover_StalePostureIsRefused`
- **Verification Hint:** For the author: read buttons.Press and openEntry (touch_more.go:104-133) to see whether a press re-resolves the path before calling Holds.
- **Finding:** In TestCompanions_AStalePressIsRefused, removing Spirit Wolf leaves only Spirit Wolfhound, so companionAt('Spirit Wolf') fails. In TestRecover_StaleAndSpoiled, Items=nil empties Eat or drink. If Press re-resolves the path first (J5), the refusal comes from the missing path, so the name-only binding the plan rejected would still pass, and the binding holes found elsewhere go undetected.
- **Evidence:** Post-dismiss only 'Spirit Wolfhound' remains; `user.Character.Items = nil`; J5: openEntry opens a path only while the entry's item still shows.
- **Failure Scenario:** Holds is weakened to `GetCompanion(ref) != nil` or dropped for piles, and every stale test stays green.
- **Impact:** The 'bound to that record' decision has no test that can fail. This depends on how Press is implemented, which is not shown.
- **Recommendation:** Keep the level alive with different contents (a new 'Spirit Wolf' record with another MobId; a second food left behind), or call the item's Holds directly.
- **Source Findings:** `F-013 (test-integrity)`
- **Adjudication Rationale:** Supported, and extended to the posture stale test by the test-integrity challenge. It depends on Press internals that are not shown, hence Tier 2.

### A-012: Eat/quaff reach and filter are stated twice (finders and eachCandidate/recoverTakes), against spec 3.2
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `duplicated logic / drift`
- **Location:** `Task 5 Step 3 (eachCandidate, recoverTakes) vs Task 4 (FindFood, FindPotion)`
- **Verification Hint:** Task 5 Step 3 eachCandidate comment and spec section 3.2 'One reach per verb'.
- **Finding:** Spec 3.2 asks that each verb's reach be stated once, as actions.CarriedThrowables does for Throw. The plan states the pool order and filter in FindFood/FindPotion and again in eachCandidate plus recoverTakes. The drive test walks only listed buttons, so it cannot catch the list leaving out something the command takes, or a later change in the finders' order.
- **Evidence:** eachCandidate comment: "TestRecover_EachButtonTakesWhatItNames drives the real commands, so this order cannot drift from theirs". The test loops over moreLevel's listed items only. Spec 3.2: "stated once in usercommands".
- **Failure Scenario:** FindPotion is later changed to read another place. The deck list keeps its own order, every listed button still takes one copy, and the guard stays green while the list and the command disagree.
- **Impact:** A maintenance drift risk, not a defect that ships now.
- **Recommendation:** Have the finder and eachCandidate read one pool slice, or test both directions: assert the listed stack keys equal the set of carried stacks the finder accepts.
- **Source Findings:** `F-015 (architecture-anti-sprawl)`
- **Adjudication Rationale:** The architecture challenge identified this as the root cause behind the place and filter concerns. The impact is future drift, so it is a low-severity concern.

### A-013: Eat or drink filters by Subtype Edible while the verb is chosen by Type Drink; real drinks may be misfiled
- **Severity:** `low` | **Confidence:** `low` | **Evidence Basis:** `target_text_only` | **Category:** `fragile data assumption`
- **Location:** `Task 5 Step 3 recoverTakes; Task 5 Step 5 eatLevel; Task 5 Step 1 tests`
- **Verification Hint:** For the author: grep the world item YAML for `type: drink` and check each item's subtype against recoverTakes.
- **Finding:** recoverTakes lists food by Subtype Edible and potions by Subtype Drinkable, but eatLevel picks the drink verb by Type Drink, and FindFood falls back to a potion and then to anything (J13). If world Drink-type items carry Subtype Drinkable, they drop out of Eat or drink and appear under Quaff, sent as `quaff`.
- **Evidence:** `return it.GetSpec().Subtype == items.Edible && !it.IsSpoiledFood(now)` vs `if p.st.Item.GetSpec().Type == items.Drink`. J16 does not say which subtype Drink-type items carry.
- **Failure Scenario:** A world ale is Type Drink, Subtype Drinkable. It is missing from Eat or drink and listed under Quaff.
- **Impact:** Possible mislisting of drinks, depending on world data that is not shown. The edq fixtures would catch it at build time if they are typical.
- **Recommendation:** Base the filter on FindFood's own first-pass predicate, and add a real world drink to the tests.
- **Source Findings:** `F-014 (hostile-generalist), F-025 (intent-requirements), F-026 (ruleset-compliance)`
- **Adjudication Rationale:** Merged duplicates. Severity is low, per the test-integrity challenge that the fixture tea would self-check at build time.

### A-014: RemoveCompanionRecord's pointer identity assumes no callee mutates Companions between lookup and removal
- **Severity:** `low` | **Confidence:** `low` | **Evidence Basis:** `target_text_only` | **Category:** `ordering assumption`
- **Location:** `Task 6 Step 3`
- **Verification Hint:** For the author: trace every call between GetCompanion and the RemoveCompanion sites in dismiss.go for writes to Character.Companions.
- **Finding:** RemoveCompanionRecord matches `&c.Companions[i] == comp` against a pointer captured at GetCompanion time. The plan has the implementer read only dismiss.go lines 65-116, not the mob-release, hook or event callees, which could reorder or remove records.
- **Evidence:** `if &c.Companions[i] == comp {`; "read lines 65-116 to confirm".
- **Failure Scenario:** A synchronous hook during mob release removes a record. The pointer then aliases the next record, which is removed, or nothing is removed and no error is reported.
- **Impact:** Wrong-record removal or a silent no-op. Theoretical until such a mutator is shown.
- **Recommendation:** Re-find the record by index or value copy just before removal, or trace the callees as part of the check.
- **Source Findings:** `F-022 (hostile-generalist)`
- **Adjudication Rationale:** No challenge disputed it, but it depends on unshown callee behaviour.

### A-015: Look line `companion <ref>` can parse as rename or assist toggle for crafted nicknames
- **Severity:** `low` | **Confidence:** `low` | **Evidence Basis:** `target_text_only` | **Category:** `input parsing`
- **Location:** `Task 6 Step 7 companionActions Look item; fact J24`
- **Verification Hint:** For the author: read companion.go:39-89 for the order of the suffix and ' name ' tests.
- **Finding:** companion's form is chosen from substrings in the rest of the line (' name ' renames; a trailing ' assist on/off' toggles, J24). Nicknames are free text, so a nickname containing those tokens turns the Look button into a state change.
- **Evidence:** `Line: `companion ` + ref`; J24 lists the form tests.
- **Failure Scenario:** A companion nicknamed 'Shield name Bearer': tapping Look sends `companion Shield name Bearer`, which tries to rename.
- **Impact:** A rare state change on a Look tap, depending on player-chosen names.
- **Recommendation:** Leave Look out for refs matching the parser's tokens, or have rename refuse nicknames that contain them.
- **Source Findings:** `F-023 (hostile-generalist)`
- **Adjudication Rationale:** Supported by one challenge. It depends on the parser's order, which is not shown.

### A-016: `companions` coverage row is marked built but no deck button sends `companions`
- **Severity:** `low` | **Confidence:** `low` | **Evidence Basis:** `target_text_only` | **Category:** `coverage drift`
- **Location:** `Task 7 Step 9; Task 6 Step 7 moreTop entry verbs; Task 7 Step 2 command list`
- **Verification Hint:** For the author: check the usercommands registry and alias table for `companions`.
- **Finding:** Task 7 Step 9 marks all ten 3b-1b rows built, `companions` included. J8 lists `companions` as its own registry entry. The Companions group's verbs are `companion` and `dismiss`, and the one-home walk leaves `companions` out.
- **Evidence:** J8: '`companion` and `companions` `{true, true}`'; `verbs: []string{`companion`, `dismiss`}`.
- **Failure Scenario:** Guard 2 accepts the `companions` row as built while no button runs it, so the coverage table claims a home that does not exist.
- **Impact:** Coverage records drift from the deck, unless `companions` is an alias, which is not shown.
- **Recommendation:** Confirm whether it is an alias. If not, point the row's home at the Companions group listing with a note, or mark it typed only, and add it to the one-home walk.
- **Source Findings:** `F-024 (hostile-generalist)`
- **Adjudication Rationale:** The intent challenge strengthened it with J8, but whether it is a real gap depends on alias handling that is not shown.

## Observations (Informational)

_None._

## Coverage & Blind-Spot Audit

**Overall Assessment:** The review covered the task's checklist well. The plan's most serious problems are on the companion side. The press binding cannot tell apart records that share an id, and the Stay redraw after Dismiss contradicts the plan's own decision. Together they allow an irreversible Dismiss on the wrong companion. On the Recover side, the one-reach-per-verb guard cannot fail for its stated reason, the sleepAllows check changes nothing, and several decisions (asleep Eat/Quaff, the reduced 6a sanity check, the typed dismiss fix) depart from the approved spec without asking the owner. No reviewer timed out.

### Charter Coverage

| Charter | Status | Notes |
| --- | --- | --- |
| ruleset-compliance | covered | Covered spec 6a sanity-check compliance, the unasked spec 1.2 rewording and asleep behaviour, the R16 gap between holdsPosture and postureItem, and place labelling against spec 3.2. |
| intent-requirements | covered | Checked spec requirements against tasks (Recover posture row, Eat/Quaff, Companions List all, renew deferred to 3g), the unasked dismiss behaviour change, the decision-row contradiction on Stay, and the coverage row for `companions`. |
| architecture-anti-sprawl | covered | Identified the duplicated reach statement against spec 3.2's 'stated once' rule, the shifting-ref root cause shared by the companion path and binding, and sleepAllows as a second asleep rule source. |
| hostile-generalist | covered | Covered double-tap Dismiss loss, equal-id twin stale presses, pointer-identity removal, nickname parsing, and the subtype filter assumptions. |
| test-integrity | covered | Found the length-only drive assertion, the vacuous fight assertion, stale tests that pass because the path vanishes, the untested sleepAllows wiring, and twin fixtures that miss J27's case. |

### Blind Spots

- No reviewer checked names and signatures used across tasks against the fact table. For example, eatLevel uses `p.st.Item` and `p.ref()`, while J20 lists carriedPile fields as `key`, `ref`, `place`, `holds`. The author should confirm that these members exist.
- The companion and pile claims that depend on buttons.Press, pilesOf and companion.go parsing order were reasoned from the plan text only. Workspace source was not read.
- No reviewer checked whether Task 7's golden-record expectations ('Anything else is a bug') match every scene, for example scenes that already carry food or potions in a fight.

### Recommended Follow-ups

- Settle companion identity once: put a per-record identity in both the level path and the press binding, and close the level after Dismiss.
- Rewrite TestRecover_EachButtonTakesWhatItNames with stack-key assertions and a fixture that puts one stack in both the pack and the bandolier.
- Add the owner questions: asleep Eat/Quaff, the 6a waiver or full run, and the typed dismiss fix.
- For the author: check that eatLevel's `p.st.Item` and `p.ref()` match the carriedPile members built in 3b-0.

## Dismissed Candidates

_None._
