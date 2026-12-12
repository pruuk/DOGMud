# Skeptics' Council Review Report

## Run Metadata
- **Mode:** `bar`
- **Target:** `C:\Users\Calabe Davis\workspace\DOGMud\docs\superpowers\plans\2026-12-12-touch-command-bar-3b1a-more-frame.md`
- **Provider:** `claude`
- **Charters:** ruleset-compliance, intent-requirements, architecture-anti-sprawl, hostile-generalist, test-integrity, product-ux-design
- **Rules:** `docs/superpowers/specs/2026-12-09-touch-3b-more-items-design.md`
- **Target Kind:** `spec`
- **Scope Tier:** `standard`
- **Panel Cap:** 6
- **Matched Signals:** layout, onboarding, secret, specs
- **Duration:** 7m 44s
- **Completed At:** `2026-12-12T15:14:44Z`
- **Summary:** 13 Findings (Actionable), 5 Concerns (Investigate), 2 Observations (Informational), 0 Dismissed

### Warnings
- truncated 1 Stage 4 title(s) exceeding 120 runes

## Unanswered Task Questions

- Do the plan's Go snippets compile against the real buttons and usercommands APIs (e.g., itemKey, checkItem on Opens items, interactScan.ctx)? No reviewer verified this against source.

## Triage Summary

| ID | Tier | Severity | Confidence | Basis | Title | Location |
| --- | --- | --- | --- | --- | --- | --- |
| A-001 | Finding | medium | high | verified_source | More entries carry a hand-copied combat flag the plan's own decision rejects; unhood's flag is never checked | Decisions row on fight flags; Task 4 Step 4 moreEntry/moreGroups; Task 4 Step 2 TestMore_FightFlagsAreTheRegistrys |
| A-002 | Finding | medium | high | verified_source | inOnboarding widens D7's 'in the tutorial' to finished-onboarding players and to characters with empty quest progress | Task 2 Step 5 (inOnboarding); Task 5 Step 3 (hintForward); Task 5 Step 1 cases; Decisions row 'Still onboarding' |
| A-003 | Finding | medium | high | verified_source | Spec section 6 Hint test missing: no secret case and the hint command is never driven alongside the shortcut | Task 2 Steps 1 and 8; Task 5 Step 1 |
| A-004 | Finding | medium | high | verified_source | Task 4 promises a one-home check for unhood that Task 7 never builds; guard fixture cannot reach Stealth | Task 4 Step 4 closing note; Task 7 Step 2 |
| A-005 | Finding | medium | high | verified_source | No fight-state tests for Hint's Interact item or More's Stealth combat filtering | Task 5 Step 1; Task 4 Step 2; Task 4 Step 4 moreGroup.items |
| A-006 | Finding | medium | medium | verified_source | Spec-required B31 stale-press and screen-reader label tests missing for Shadow's pick, Tutorial and More items | Task 4 Step 2; Task 6 Step 1 |
| A-007 | Finding | medium | medium | target_text_only | Hint shortcut shows to a sleeper on the sideways grid but not upright; placement rule split across two GridOf checks | Task 5 Step 3 (hintItem, hintProvider.Face); Decisions row 'Hint's row 5 cell is shortcut-1'; Task 5 Step 1 test table |
| A-008 | Finding | low | high | verified_source | TestMore_AsleepRuleTouchesOnlyMore never exercises the RoleMore slot guard it claims to prove | Task 3 Step 1 and Step 3 |
| A-009 | Finding | low | high | verified_source | Hood test never checks the hooded state shows Unhood sending unhood, nor a light with no hood | Task 4 Step 2 (TestMore_HoodFollowsTheLantern) |
| A-010 | Finding | low | high | verified_source | Hands-on asleep check uses a fresh character whose More is only Help awake or asleep | Task 8 Step 6 item 4 |
| A-011 | Finding | low | medium | target_text_only | File map names sight_guard_test.go but Task 7 writes the guard elsewhere; guard 9 never measures the new providers | File map; Task 7 Steps 1 and 5 |
| A-012 | Finding | low | medium | verified_source | Look around test uses an unordered map and a LongSub assertion that can never fail | Task 6 Step 1 and Step 3 |
| A-013 | Finding | low | medium | verified_source | Asleep sight guard never asserts More or Help was rendered, so it passes if More vanishes asleep | Task 7 Step 1 |
| A-014 | Concern | medium | medium | target_text_only | In The Void, inOnboarding offers Tutorial and forward Hint, possibly letting a new player bypass Start | Task 2 Step 5 inOnboarding; Task 4 tutorialItem; Task 5 hintForward; Task 8 Step 6 item 1 |
| A-015 | Concern | medium | medium | target_text_only | Hint forward for empty-progress fixtures changes Interact's item list almost everywhere; Task 5's 'Expected: PASS' is… | Task 5 Step 4; Task 7 Steps 2 and 4 |
| A-016 | Concern | low | low | target_text_only | Shadow tests assume a creature is seen in the fixture room but never place one | Task 4 Step 2; Task 7 Step 1 premise |
| A-017 | Concern | low | low | target_text_only | lookLevel hand-rebuilds selPickLevel's output while shadowLevel still calls it | Task 6 Step 3 lookLevel; Task 4 shadowLevel |
| A-018 | Concern | low | low | target_text_only | Always-on Look around when blind assumes Scan and Track work without sight | Task 6 lookItem/lookLevel; Decisions row 'Look around is always in Look's long level' |
| A-019 | Observation | low | medium | verified_source | More's top level builds every group's items, including Shadow's room scan, before the asleep filter drops them | Task 3 Step 3 levelNow post-filter; Task 4 moreProvider.Level |
| A-020 | Observation | low | medium | target_text_only | Hood gate narrows the spec's 'Skullduggery 1 or a hooded lantern' to lantern only without a decisions-table row | Task 4 Step 4 hoodItem; spec section 2 Stealth row; plan Decisions table |

## Findings (Actionable)

### A-001: More entries carry a hand-copied combat flag the plan's own decision rejects; unhood's flag is never checked
- **Severity:** `medium` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `duplicated source of truth`
- **Location:** `Decisions row on fight flags; Task 4 Step 4 moreEntry/moreGroups; Task 4 Step 2 TestMore_FightFlagsAreTheRegistrys`
- **Verification Hint:** Compare the plan's Decisions table fight-flag row with the moreGroups literal in Task 4 Step 4.
- **Finding:** The Decisions row says More's items follow the registry's fight flag, 'not a list of their own'. Task 4 then adds a `combat` field to each moreEntry and a drift test. The hood entry stands in for unhood ('the fight-flag test reads `hood` for both'), so unhood's registry flag is never compared to anything.
- **Evidence:** `{verb: `hood`, combat: true, item: hoodItem}` and 'the fight-flag test reads `hood` for both'.
- **Failure Scenario:** unhood's AllowedInCombat is changed to false. The deck still offers Unhood in a fight, against the typed command, and no test fails.
- **Impact:** Maintenance drift. Nothing is wrong today, because the flags agree (H14).
- **Recommendation:** Remove the combat field. When building the item, read userCommands[<verb of the item's Line>].AllowedInCombat, then delete the drift test or reduce it to a check that each verb exists.
- **Source Findings:** `F-002 (architecture-anti-sprawl)`
- **Adjudication Rationale:** All the challengers supported it. Stage 3 refined the fix to read the flag of the line actually sent.

### A-002: inOnboarding widens D7's 'in the tutorial' to finished-onboarding players and to characters with empty quest progress
- **Severity:** `medium` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `spec compliance / predicate conflation`
- **Location:** `Task 2 Step 5 (inOnboarding); Task 5 Step 3 (hintForward); Task 5 Step 1 cases; Decisions row 'Still onboarding'`
- **Verification Hint:** Compare spec section 2's 'Hint's shortcut (D7, amended)' bullet and the spec Decisions row about newcomers with plan Task 2 Step 5 and the Task 5 Step 1 table.
- **Finding:** `hintForward = HasActiveQuest || inOnboarding`, and `inOnboarding` is Tutorial's eligibility gate. It returns true unless some quest outside 30/31 has progress. That makes it true for `{30:end,31:end}` and for empty progress, so Hint stays forward for good, and Tutorial stays in Help, for players who are past onboarding. The spec's amended D7 says 'in the tutorial ... or has an active quest'. The spec's Decisions row supports Hint for 'a newcomer before their first quest' (empty progress), but nothing supports it for finished 30/31. The plan's tests lock in the wider reading, and its only owner question does not raise it. Narrowing inOnboarding itself would change typed `tutorial`'s gate, so the fix is a separate predicate for D7.
- **Evidence:** Spec section 2: 'Hint comes forward while the player is in the tutorial (D7, unchanged) or has an active quest'. Plan test: `"onboarding, none active": {30: "end"}, want: true`. TestInOnboarding: `require.True(t, inOnboarding(&characters.Character{}))`. Decisions: 'A veteran start with no quest yet also counts'. Aria: 'Hint for your quest'.
- **Failure Scenario:** A player finishes quests 30 and 31 and takes no other quest. Hint stays as Interact's last item (or the row 5 cell) for good, and the screen reader announces 'Hint for your quest' while every tap answers hintNoQuestText. Tutorial also stays in More > Help.
- **Impact:** Shipped and reachable after 3b-1a merges, for every post-onboarding player with no active quest. It departs from an owner-approved condition without a ruling.
- **Recommendation:** Keep inOnboarding as Tutorial's gate. Give D7 its own predicate, for example no progress yet or quest 30/31 present and not at end, add a `{30:end,31:end} -> false` case, and raise the reading with the owner. Consider an aria label that fits the no-quest case.
- **Source Findings:** `F-007 (ruleset-compliance), F-016 (hostile-generalist), F-021 (intent-requirements), F-024 (product-ux-design), F-028 (architecture-anti-sprawl)`
- **Adjudication Rationale:** Five reviewers found this independently, and it can be proven from the plan's code and tests set against the spec's text. The Stage 3 challenges narrowed it: empty progress for a newcomer is spec-backed, and finished 30/31 is not. They also pointed to a separate predicate, rather than narrowing inOnboarding, as the fix.

### A-003: Spec section 6 Hint test missing: no secret case and the hint command is never driven alongside the shortcut
- **Severity:** `medium` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `missing spec-required coverage`
- **Location:** `Task 2 Steps 1 and 8; Task 5 Step 1`
- **Verification Hint:** Compare spec section 6's 'Hint:' bullet with the case map in Task 5 Step 1.
- **Finding:** Spec section 6 requires one test that drives `hint` and the shortcut through the shared helper for: in progress, finished, secret, none, and in the tutorial. TestHint_ForwardOnOneGridAtATime covers active, finished, onboarding and none. It has no secret case and never calls Hint(""). The secret case exists only in the character-level TestHasActiveQuest. Task 2 Step 4 rewrites hint.go's bare branch and relies on the existing hint_test.go. Nothing therefore shows that the command and the shortcut agree, which is the reason the shared helper exists.
- **Evidence:** Spec 6: 'a test drives `hint` and the shortcut through it with a quest in progress, finished, secret, none, and in the tutorial'. Task 5 table: 'an active quest', 'only finished, past start', 'onboarding, none active', 'no quests at all'.
- **Failure Scenario:** hintForward is later rewritten to scan QuestProgress directly instead of calling HasActiveQuest. A player whose only quest is a secret one then sees the shortcut, while tapping it answers hintNoQuestText. Every planned test still passes.
- **Impact:** An acceptance test the spec names is only partly built, so the shortcut/command agreement is unpinned.
- **Recommendation:** Add a secret-only case (stubSecretQuests) to the shortcut table. In the same loop, run Hint("", user, room, 0) and assert it answers hintNoQuestText exactly when no active quest is expected.
- **Source Findings:** `F-003 (architecture-anti-sprawl), F-006 (intent-requirements), F-009 (ruleset-compliance), F-012 (test-integrity), F-025 (hostile-generalist)`
- **Adjudication Rationale:** Five duplicates. Stage 3 asked for a single consistent severity, set at medium, because this is a test the spec names explicitly.

### A-004: Task 4 promises a one-home check for unhood that Task 7 never builds; guard fixture cannot reach Stealth
- **Severity:** `medium` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `internal contradiction / missing guard`
- **Location:** `Task 4 Step 4 closing note; Task 7 Step 2`
- **Verification Hint:** Compare the note after Task 4 Step 4 with the three require lines in Task 7 Step 2.
- **Finding:** Task 4 says 'The one-home guard (Task 7) checks `unhood` is reached only from More.' Task 7 Step 2 adds assertions for help, hint and scan only. Its fixture sets only `QuestProgress {44:start}`, with no Skullduggery and no worn lantern, so hood, unhood, sneak and shadow never appear in the walk. Tutorial and track have no single-home pin either.
- **Evidence:** Task 7 Step 2 adds three `require.Equal` lines: roots[`help`], roots[`hint`], roots[`scan`]. The only fixture change is QuestProgress.
- **Failure Scenario:** A later plan (for example Items in 3b-2) adds a second Unhood or Sneak button. The one-home guard never walks Stealth, so the duplicate home ships without a failure.
- **Impact:** R16's one-home rule is unpinned for six of this plan's nine commands, against the plan's own claim.
- **Recommendation:** In Task 7 Step 2, give the walk's user Skullduggery 3, a creature in the room and a worn hooded lantern, and walk with the lantern in both states. Assert a single root for all nine rows. Otherwise, delete the claim in Task 4.
- **Source Findings:** `F-004 (architecture-anti-sprawl), F-005 (intent-requirements), F-008 (ruleset-compliance), F-011 (test-integrity)`
- **Adjudication Rationale:** Four duplicate reports, and every Stage 3 charter supported merging them. The contradiction is visible in the plan text itself.

### A-005: No fight-state tests for Hint's Interact item or More's Stealth combat filtering
- **Severity:** `medium` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `untested failure mode`
- **Location:** `Task 5 Step 1; Task 4 Step 2; Task 4 Step 4 moreGroup.items`
- **Verification Hint:** Read Task 5 Step 1's comment against its table, and check every TestMore_ test in Task 4 Step 2 for a fight setup.
- **Finding:** TestHint_ForwardOnOneGridAtATime's comment says 'in a fight neither', but every context is built on an idle user. The Interact hint entry depends on the default combat=false. That differs from hint's registry flag (true, H14), and the plan does not note it. moreGroup.items and the Shadow-level branch filter on `s.combat`, but no TestMore_ test puts the user in a fight.
- **Evidence:** Task 5 Step 1 uses `buttons.StateOf(user)` on an idle user throughout. interactActions entry `{key: `hint`, item: hintItem}`. moreGroup.items: `if s.combat && !e.combat { continue }`.
- **Failure Scenario:** Someone gives the hint Interact entry `combat: true`, or drops the s.combat check. Hint then shows in Interact during a fight, or Sneak and Shadow show in a fight where the commands refuse. All planned tests still pass.
- **Impact:** A reachable regression in any fight would go uncaught.
- **Recommendation:** Add a fight row to the Hint table. Expect no Interact hint, and expect shortcut-1 hidden in a fight. Add a TestMore_ case in a fight at Skullduggery 3, expecting Stealth to hold only Hood (with a lantern) or to be absent.
- **Source Findings:** `F-013 (test-integrity)`
- **Adjudication Rationale:** Unchallenged. The gap between the comment and the test body is visible in the plan.

### A-006: Spec-required B31 stale-press and screen-reader label tests missing for Shadow's pick, Tutorial and More items
- **Severity:** `medium` | **Confidence:** `medium` | **Evidence Basis:** `verified_source` | **Category:** `missing spec-required coverage`
- **Location:** `Task 4 Step 2; Task 6 Step 1`
- **Verification Hint:** Compare spec section 6's 'Each provider's walk tests' bullet with the test bodies in Task 4 Step 2 and Task 6 Step 1.
- **Finding:** Spec 6 asks that each provider's walk tests cover the B31 press-time check refusing a stale item, and the screen reader's labels. The plan tests Holds only for Hood. It has no stale-target test for Shadow's pick, no test of Tutorial's Holds, and no Aria assertion anywhere.
- **Evidence:** Spec 6: 'the press-time check (B31) that refuses a stale item, the screen reader's labels'. For Shadow, the plan asserts only `require.NotEmpty(moreKeys(..., "shadow"))`.
- **Failure Scenario:** A Shadow target leaves the room before the press. If the pick's ref check regresses, `shadow <ref>` runs stale and no test notices. An empty Aria on Stealth or Help would also go unseen.
- **Impact:** A reachable stale-press path is not tested, and accessibility regressions would go unseen.
- **Recommendation:** Add a Shadow stale-press case (open the pick, remove the creature, press, expect a refusal) and a Tutorial Holds case (add a non-onboarding quest, then press). Assert Aria for each group, each item and Look around's items.
- **Source Findings:** `F-019 (intent-requirements), F-031 (ruleset-compliance), F-036 (test-integrity)`
- **Adjudication Rationale:** Three duplicates. Stage 3 settled the severity at medium because the stale Shadow press is reachable.

### A-007: Hint shortcut shows to a sleeper on the sideways grid but not upright; placement rule split across two GridOf checks
- **Severity:** `medium` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `inconsistent behaviour across grids / duplicated rule`
- **Location:** `Task 5 Step 3 (hintItem, hintProvider.Face); Decisions row 'Hint's row 5 cell is shortcut-1'; Task 5 Step 1 test table`
- **Verification Hint:** Read Task 5 Step 3's two GridOf checks against fact H5 and the shortcut-1 Decisions row; note Task 5 Step 1 builds every context on an awake user.
- **Finding:** Hint's placement is decided by two inverse grid checks. `hintItem` uses `GridOf != GridSideways` and `hintProvider.Face` uses `GridOf == GridSideways`. Neither reads ctx.State. Upright, R22 hides Interact while asleep, so the forward Hint vanishes. Sideways, `shortcut-1` shows free and asleep (H5), so Hint stays visible. The plan chose shortcut-1 because it shows while asleep, but it never decides whether a sleeper should see Hint, and no test covers it. Spec F9 says the dispatcher wakes a sleeper before any command except sit and rest, so a sideways tap ends the sleep. More > Help staying visible while asleep is the spec's own choice (section 2), so that part is not a plan defect.
- **Evidence:** H5: '`shortcut-1` free and asleep'. Decisions: 'Hint's row 5 cell is `shortcut-1` | It shows free and asleep'. hintItem: `if buttons.GridOf(s.ctx.Deck) == buttons.GridSideways || ...`; Face: `if buttons.GridOf(ctx.Deck) != buttons.GridSideways || ...`. TestHint_ForwardOnOneGridAtATime has no asleep case.
- **Failure Scenario:** A sideways player with an active quest types `sleep`, then taps the row 5 Hint cell. The dispatcher wakes them before `hint` runs. The same player holding the phone upright sees no Hint at all.
- **Impact:** Reachable on sideways phones in this plan: the buttons a sleeper is offered depend on how they hold the phone. 3b-3's wide-deck cell would also need a third grid check kept in step with these two.
- **Recommendation:** Have one function decide where Hint goes from the grid and the state, and have hintItem, hintProvider.Face and hintHelpItem share one Hint item builder. Decide whether a sleeper sees the forward Hint; hiding it while asleep would match upright. Add an asleep row to TestHint_ForwardOnOneGridAtATime.
- **Source Findings:** `F-001 (hostile-generalist), F-014 (architecture-anti-sprawl), F-023 (product-ux-design)`
- **Adjudication Rationale:** All six Stage 3 challengers agreed these three share one root cause. They also agreed that 'high' overstated it, because the spec deliberately keeps Help visible while asleep. The orientation mismatch can be read directly from the plan's own facts and code, so it stays Tier 1 at medium.

### A-008: TestMore_AsleepRuleTouchesOnlyMore never exercises the RoleMore slot guard it claims to prove
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `test name overstates coverage`
- **Location:** `Task 3 Step 1 and Step 3`
- **Verification Hint:** Read TestMore_AsleepRuleTouchesOnlyMore in Task 3 Step 1 against the Slot condition in Step 3.
- **Finding:** The test's comment says another role's items keyed like a group stay. The body only calls moreGroupShown four times. Removing the `d.Slot == RoleMore` condition in levelNow would leave it green.
- **Evidence:** Four `require.*(moreGroupShown(...))` calls; no provider on another role and no levelNow call.
- **Failure Scenario:** A refactor applies the asleep filter to every slot. A provider whose top-level key is `help` or `people` loses that item while asleep, and the test still passes.
- **Impact:** Mostly future-code risk. The guarantee the test claims is not enforced.
- **Recommendation:** Register a FuncProvider on another role with group-named keys, put the viewer to sleep, and assert levelNow keeps those items. Otherwise, rename the test.
- **Source Findings:** `F-010 (test-integrity)`
- **Adjudication Rationale:** Supported by test-integrity in Stage 3, and visible in the plan's own test code.

### A-009: Hood test never checks the hooded state shows Unhood sending unhood, nor a light with no hood
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `happy-path-only coverage`
- **Location:** `Task 4 Step 2 (TestMore_HoodFollowsTheLantern)`
- **Verification Hint:** Read TestMore_HoodFollowsTheLantern in Task 4 Step 2 against hoodItem in Step 4.
- **Finding:** TestMore_HoodFollowsTheLantern asserts Hood's label, line and Holds, then hoods the lantern and checks only that the old item is stale. It never rebuilds the level to assert the label 'Unhood' and the line 'unhood', and it has no case for a worn light without a hood.
- **Evidence:** Assertions: `Label == "Hood"`, `Line == "hood"`, Holds true, Hood(...) runs, Holds false. No re-read of the level.
- **Failure Scenario:** A copy-paste slip sets the hooded branch's Line to `hood`, so the Unhood button re-hoods the lantern. No planned test fails.
- **Impact:** Reachable for anyone wearing a hooded lantern.
- **Recommendation:** After Hood runs, rebuild the Stealth level with a fresh context and assert Unhood/unhood. Add a case with a light that has no hood, expecting no hood key.
- **Source Findings:** `F-027 (test-integrity)`
- **Adjudication Rationale:** Unchallenged. The gap is visible in the plan's test code.

### A-010: Hands-on asleep check uses a fresh character whose More is only Help awake or asleep
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `test passes for wrong reason`
- **Location:** `Task 8 Step 6 item 4`
- **Verification Hint:** Compare Task 8 Step 6 items 1 and 4 with Task 4 Step 2's first assertion.
- **Finding:** Task 8 Step 6 item 4 checks that only Help shows in More while asleep. It uses a character made with `new`, which has no Skullduggery and no lantern. Task 4's own test shows that character's More holds only Help while awake too, so the device check cannot tell a working asleep rule from a broken one.
- **Evidence:** 'Sleep ... tap More: only Help.' Task 4: `require.Equal(t, []string{buttons.GroupHelp}, moreKeys(t, user, room))` with no skill.
- **Failure Scenario:** moreGroupShown is broken and leaves Stealth visible while asleep. The owner's device check still reads 'only Help' and the slice is approved.
- **Impact:** The owner's check of R22-on-More proves nothing.
- **Recommendation:** Run item 4 with Step 5's Skullduggery 3 character wearing a hooded lantern, and confirm Stealth shows awake and is gone asleep.
- **Source Findings:** `F-026 (intent-requirements)`
- **Adjudication Rationale:** Supported by several Stage 3 charters and provable from the plan's own test.

### A-011: File map names sight_guard_test.go but Task 7 writes the guard elsewhere; guard 9 never measures the new providers
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `internal contradiction / missing spec-required guard`
- **Location:** `File map; Task 7 Steps 1 and 5`
- **Verification Hint:** Compare the plan's File map with Task 7 Step 1, and spec section 6's guard 9 line with Task 7 Step 5.
- **Finding:** The file map and Task 7's file list say `internal/buttons/sight_guard_test.go` is modified, but Task 7 Step 1 puts the asleep guard in `internal/usercommands/touch_more_test.go`. Spec 6 says guard 9 'measures each new provider'. Task 7 Step 5 only re-runs the existing pins and expects no change, and adds no measurement for moreProvider's face and level or for hintProvider's face. More's level calls every group's items function, including Shadow's room scan.
- **Evidence:** File map: 'Modify guards: ... `internal/buttons/sight_guard_test.go`'. Task 7 Step 1: 'In `internal/usercommands/touch_more_test.go` add'. Step 5: 'PASS with no pin changed'.
- **Failure Scenario:** A later edit makes hintProvider.Face read the room every round, and no pin catches it. A reviewer looking for the asleep guard in the buttons sight guard finds nothing.
- **Impact:** Future cost regressions would go uncaught, and the plan points reviewers to the wrong file. Shipped behaviour is unaffected today.
- **Recommendation:** Name the one file the guard actually lives in. Add cost pins for More's face and level and for Hint's face, or explain why the existing pins already cover them.
- **Source Findings:** `F-030 (hostile-generalist), F-033 (ruleset-compliance), F-034 (test-integrity)`
- **Adjudication Rationale:** Stage 3 merged these as one root cause. Both the file-map contradiction and the missing measurement the spec requires are visible in the text. F-033's unverified sub-question (whether pins auto-enumerate) does not change that.

### A-012: Look around test uses an unordered map and a LongSub assertion that can never fail
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `verified_source` | **Category:** `weak assertion`
- **Location:** `Task 6 Step 1 and Step 3`
- **Verification Hint:** Read Task 6 Step 1's assertions against lookItem and lookLevel in Step 3.
- **Finding:** After Task 6, lookItem always sets LongSub to `look`, so the blind-case LongSub assertion is constant. The sighted check reads items through a map with require.Contains, so it cannot verify that Look around comes 'first', as the Goal and Decisions row promise, or that the ruleLook items still follow it.
- **Evidence:** lookItem returns `LongSub: `look`` with no condition. Test: `require.Contains(t, here, lookAroundStep)` on map[string]Item.
- **Failure Scenario:** Look around is appended after the room picks, or the selPickItems append is dropped. The test passes.
- **Impact:** The approved order and the room list under Look can regress, and only the golden diff would show it.
- **Recommendation:** Read the level as an ordered slice, assert items[0].Key == lookAroundStep, and assert more than one item in a room with a listed noun or mark.
- **Source Findings:** `F-035 (test-integrity)`
- **Adjudication Rationale:** Supported by three Stage 3 charters and confirmed by the plan's code.

### A-013: Asleep sight guard never asserts More or Help was rendered, so it passes if More vanishes asleep
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `verified_source` | **Category:** `test validity`
- **Location:** `Task 7 Step 1`
- **Verification Hint:** Read the roomLines closure and the asleep loop in Task 7 Step 1 against spec section 6's 'Asleep (R22 on More)' bullet.
- **Finding:** In TestMore_AsleepListsNothingFromTheRoom, the asleep loop asserts only `require.Empty(roomLines(ctx))`. The awake premise is checked only on the upright deck. If More's level stopped rendering while asleep, the test would pass on all three decks, but the spec requires the fixture to render More's level and every group it allows.
- **Evidence:** Premise: `interactCtx(user, room)` (upright only). Asleep loop: only `require.Empty(t, roomLines(ctx), ...)`.
- **Failure Scenario:** A regression hides More entirely while asleep, removing Help and Recover's future Wake home. The guard still passes.
- **Impact:** The guard does not prove what spec section 6 asks of it.
- **Recommendation:** Inside the asleep loop, also assert that the walk visited More's hint and help lines under RoleMore on each deck.
- **Source Findings:** `F-032 (ruleset-compliance)`
- **Adjudication Rationale:** Supported by test-integrity. Stage 3 treated it as distinct from the file-map issue.

## Concerns (Investigate)

### A-014: In The Void, inOnboarding offers Tutorial and forward Hint, possibly letting a new player bypass Start
- **Severity:** `medium` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `cross-component onboarding gap`
- **Location:** `Task 2 Step 5 inOnboarding; Task 4 tutorialItem; Task 5 hintForward; Task 8 Step 6 item 1`
- **Verification Hint:** For the author: read internal/usercommands/tutorial.go for a room -1 or not-yet-started check, and start.go for what Start sets.
- **Finding:** A character in room -1 who has not run `start` has empty QuestProgress, so inOnboarding is true. More > Help shows Tutorial and Hint is brought forward. H12 describes Tutorial moving an eligible character to the start room and mentions no room check. If Tutorial does not refuse room -1, a deck player can skip Start's setup, including the newcomer flag (F18). Task 8's hands-on step with a character fresh from `new` may tap exactly this button.
- **Evidence:** `require.True(t, inOnboarding(&characters.Character{}))`. H12: Tutorial 'else moves them to the start room'. Spec 1.3: The Void's only exit is `start`; F18: Start sets the newcomer flag.
- **Failure Scenario:** A new touch player in The Void opens More > Help, taps Tutorial instead of the start exit, and lands in the coulee without Start's setup.
- **Impact:** Whether every new deck character can reach this depends on Tutorial's unshown room handling. If they can, the hole may predate this plan, and the deck now offers it as a button.
- **Recommendation:** Confirm whether Tutorial refuses room -1. If it does not, hide Tutorial and the forward Hint in room -1 (or gate Tutorial on it), and add a test for The Void.
- **Source Findings:** `F-015 (hostile-generalist), F-022 (product-ux-design)`
- **Adjudication Rationale:** Duplicates. The defect depends on unshown Tutorial code, so it stays Tier 2.

### A-015: Hint forward for empty-progress fixtures changes Interact's item list almost everywhere; Task 5's 'Expected: PASS' is…
- **Severity:** `medium` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `test fragility / shortcut paging`
- **Location:** `Task 5 Step 4; Task 7 Steps 2 and 4`
- **Verification Hint:** For the author: grep touch_interact_test.go and the golden for assertions on Interact's full top-level key list or paging with a default user.
- **Finding:** Because inOnboarding is true for empty progress, nearly every default fixture and golden scene gains a `hint` item at the end of Interact. Task 7 Step 2 sets an active quest 'so the Interact shortcut item exists', which shows the author did not expect this. Existing tests that pin Interact's exact key list or paging may fail, and on a crowded upright deck Hint may land on page 2.
- **Evidence:** hintForward = `HasActiveQuest() || inOnboarding(c)`; inOnboarding({}) is true. Task 7 Step 2: 'give the user an active quest so the Interact shortcut item exists'.
- **Failure Scenario:** An existing Interact test that asserts the full key list for getTestUserAndRoom fails after Task 5, despite 'Expected: PASS'. Or Hint is paged behind More in a busy room.
- **Impact:** Steps may not pass as written. Hint may stop working as a shortcut when Interact pages; how often this happens is unknown.
- **Recommendation:** After Task 5, list every Interact test whose expectation changes, as Task 6 Step 4 does for Look. Decide whether Hint is pinned to the first page.
- **Source Findings:** `F-018 (hostile-generalist)`
- **Adjudication Rationale:** The plan text proves the predicate's reach, but whether existing tests break depends on test code that was not shown.

### A-016: Shadow tests assume a creature is seen in the fixture room but never place one
- **Severity:** `low` | **Confidence:** `low` | **Evidence Basis:** `target_text_only` | **Category:** `test correctness`
- **Location:** `Task 4 Step 2; Task 7 Step 1 premise`
- **Verification Hint:** For the author: check whether getTestUserAndRoom's room holds a mob visible at SightShapes.
- **Finding:** TestMore_HelpAlwaysStealthWhenItApplies expects `[sneak, shadow]` at rank 3, and the asleep guard's premise needs Shadow to list someone. Neither test spawns a creature, and shadowItem hides itself when ruleShadow's list is empty.
- **Evidence:** 'rank 3, creatures seen' and `require.NotEmpty(... "premise: awake, Shadow lists who is here")` with no setup that spawns a creature.
- **Failure Scenario:** getTestUserAndRoom's room has no visible creature. Both tests fail, and an implementer weakens the premise to get to green.
- **Impact:** Steps may not pass as written. The test fails loudly rather than passing falsely.
- **Recommendation:** Spawn a creature explicitly in both tests, as the existing interact tests do.
- **Source Findings:** `F-039 (intent-requirements)`
- **Adjudication Rationale:** Depends on an unseen fixture. Stage 3 noted that the failure mode is a loud failure, not a false pass.

### A-017: lookLevel hand-rebuilds selPickLevel's output while shadowLevel still calls it
- **Severity:** `low` | **Confidence:** `low` | **Evidence Basis:** `target_text_only` | **Category:** `duplicated logic`
- **Location:** `Task 6 Step 3 lookLevel; Task 4 shadowLevel`
- **Verification Hint:** For the author: diff selPickLevel's body in internal/usercommands/touch_targets.go against Task 6 Step 3's hand-built path.
- **Finding:** Today lookLevel delegates to selPickLevel (H18). The rewrite assembles the level from selPickItems plus its own empty-rest check. If selPickLevel does more than that, Look loses it, and the two pick builders can drift apart.
- **Evidence:** H18: '`lookLevel` is `selPickLevel(rest, selectFor(ruleLook), ruleLook.verb)`'. New code: `items = append(items, s.selPickItems(sel, ruleLook.verb)...)`.
- **Failure Scenario:** selPickLevel sets a title or other level-wide behaviour. Look's long level silently loses it, and a later fix to selPickLevel misses Look.
- **Impact:** Depends on unshown selPickLevel internals.
- **Recommendation:** Call selPickLevel for the room list and put Look around in front of its result.
- **Source Findings:** `F-037 (architecture-anti-sprawl)`
- **Adjudication Rationale:** Supported in Stage 3, but whether any behaviour is lost depends on code not shown.

### A-018: Always-on Look around when blind assumes Scan and Track work without sight
- **Severity:** `low` | **Confidence:** `low` | **Evidence Basis:** `target_text_only` | **Category:** `fragile assumption / dead end`
- **Location:** `Task 6 lookItem/lookLevel; Decisions row 'Look around is always in Look's long level'`
- **Verification Hint:** For the author: read scan.go and skill.track.go for sight or blindness checks.
- **Finding:** The plan always puts Look around in Look's long level and always sets the corner mark, including when blind. Its reason cites H16, which only says Scan and Track need no skill. If either refuses a blind player, the mark promises a level whose only actions refuse.
- **Evidence:** Decision: 'Scan and Track apply everywhere (H16)... (even when blind ...)'. H16: 'Scan and Track need no skill'.
- **Failure Scenario:** A blinded player long-presses Look, opens Look around and taps Scan, which says they cannot see.
- **Impact:** Minor friction while blind, and only if the commands check sight. Frequency unknown.
- **Recommendation:** Check whether scan and track work while blind. If they refuse, use the plan's listed fallback and hide Look around without sight.
- **Source Findings:** `F-038 (hostile-generalist), F-040 (product-ux-design)`
- **Adjudication Rationale:** Duplicates, and they depend on unshown command behaviour.

## Observations (Informational)

### A-019: More's top level builds every group's items, including Shadow's room scan, before the asleep filter drops them
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `verified_source` | **Category:** `wasted work`
- **Location:** `Task 3 Step 3 levelNow post-filter; Task 4 moreProvider.Level`
- **Verification Hint:** Trace Task 4's moreProvider.Level root loop against Task 3's post-checkItem filter.
- **Finding:** moreProvider.Level calls g.items(s) for every group, and with it selectFor(ruleShadow), even when buttons will later drop Stealth because the player is asleep. This is wasted work, and the cost guard does not see it.
- **Evidence:** levelNow filters after p.Level returns; the root branch runs `if len(g.items(s)) > 0` for every group.
- **Impact:** Only extra work on More opens while asleep. There is no visible bug.
- **Recommendation:** If 3b-1b's groups make this costly, have buttons pass the set of allowed groups to the provider rather than restating the rule there.
- **Source Findings:** `F-029 (architecture-anti-sprawl)`
- **Adjudication Rationale:** Stage 3 challenged the recommendation, which would duplicate the rule in the provider, but not the observation. There is no concrete failure path, so it is Tier 3.

### A-020: Hood gate narrows the spec's 'Skullduggery 1 or a hooded lantern' to lantern only without a decisions-table row
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `spec reconciliation`
- **Location:** `Task 4 Step 4 hoodItem; spec section 2 Stealth row; plan Decisions table`
- **Verification Hint:** Compare spec section 2's Stealth row with plan fact H13 and Task 4 hoodItem.
- **Finding:** Spec section 2's Stealth row reads 'Hood or Unhood (Skullduggery 1 or a hooded lantern)'. hoodItem shows only with a worn hooded lantern. H13 indicates that `hood` reads only the worn light, so the lantern-only gate is probably the right UX, and the parenthetical probably gates the Stealth group as a whole. The plan does not record this reading.
- **Evidence:** hoodItem: `recs, refusal := lanternHood(...); if refusal != `` { return buttons.Item{}, false }`. H13: hoodedLight reads only the worn light.
- **Impact:** A spec reader may expect a Hood button for a Skullduggery 1 character with no lantern. Building one would produce a button that only ever refuses.
- **Recommendation:** Add a Decisions row: the parenthetical is read as the group gate (Sneak at Skullduggery 1, Hood with a lantern), because `hood` reads only the worn light.
- **Source Findings:** `F-017 (hostile-generalist), F-020 (intent-requirements), F-041 (ruleset-compliance)`
- **Adjudication Rationale:** Three duplicates. Stage 3 agreed this is a documentation gap at low severity, not a missing button.

## Coverage & Blind-Spot Audit

**Overall Assessment:** The plan is well structured and mostly faithful to spec section 2. It has one material spec deviation: inOnboarding is reused as D7's 'in the tutorial', which keeps Hint forward after onboarding. Hint's asleep placement is undecided, and sideways and upright disagree. Several spec-section-6 tests and guards are promised but not built (the Hint matrix, the unhood one-home check, B31/Aria, guard 9), and some tests can pass for the wrong reason. No Stage 2 or Stage 3 timeouts occurred. Every reviewer worked from the plan and spec text alone, without the repo.

### Charter Coverage

| Charter | Status | Notes |
| --- | --- | --- |
| ruleset-compliance | covered | Checked the D7 widening, the spec 6 Hint matrix, the unhood one-home contradiction, the Hood gate, B31/Aria and guard 9 against the spec text. |
| intent-requirements | covered | Traced spec section 2 and section 6 requirements to plan tasks and found the inOnboarding scope drift, missing tests and the weak hands-on asleep check. |
| architecture-anti-sprawl | covered | Found the duplicated combat flags, the split Hint placement rule, the lookLevel rebuild and the asleep filter's wasted work. |
| hostile-generalist | covered | Probed the wake-on-tap behaviour while asleep, The Void/Tutorial bypass, Look around while blind and fixture assumptions. Several of these depend on unverified code. |
| test-integrity | covered | Found tests whose names overstate them, constant assertions, the missing fight and secret cases, and the sight guard's unproven premise. |
| product-ux-design | covered | Covered orientation-dependent Hint while asleep, the misleading 'Hint for your quest' label, The Void's onboarding footgun and dead ends while blind. |

### Blind Spots

- No reviewer read the repository. Tutorial's behaviour in room -1, Scan/Track while blind, fixture room contents, selPickLevel internals and existing Interact test pins are all unverified.
- Whether Tasks 2-6 compile against the real signatures (interactScan fields, checkItem rules for Opens/Sub items, itemKey) could not be checked.

### Recommended Follow-ups

- For the author: confirm whether `tutorial` refuses room -1 and whether scan/track work while blind before finalising Tasks 4 and 6.
- Ask the owner about D7's 'in the tutorial' reading, especially for players who have finished 30/31.
- Decide whether a sleeper sees the forward Hint, and add asleep and fight rows to the Hint test.

## Dismissed Candidates

_None._
