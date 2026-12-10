# Skeptics' Council Review Report

## Run Metadata
- **Mode:** `car`
- **Target:** `C:\Users\Calabe Davis\workspace\DOGMud\docs\superpowers\plans\2026-12-10-touch-command-bar-3b0b-wake-start.md`
- **Provider:** `claude`
- **Charters:** ruleset-compliance, intent-requirements, architecture-anti-sprawl, hostile-generalist, test-integrity, product-ux-design
- **Rules:** `docs/superpowers/specs/2026-12-09-touch-3b-more-items-design.md`
- **Target Kind:** `spec`
- **Scope Tier:** `standard`
- **Panel Cap:** 6
- **Matched Signals:** layout, onboarding, specs
- **Duration:** 6m 42s
- **Summary:** 8 Findings (Actionable), 1 Concerns (Investigate), 1 Observations (Informational), 0 Dismissed

### Warnings
- stopped staging surrounding repo files: reached max_staged_files cap (500) before repo/_datafiles/world/default/mutators/forest_mist.yaml

## Unanswered Task Questions

- Every fact-table claim checked against master source: only G9 (touchdeck.js) was verified. G1-G8 and G10-G17 cite unstaged Go, YAML and coverage files.
- Whether each planned test would actually fail first (Step 2 FAIL expectations) was not examined by any reviewer.
- Whether Wake's key `wake` under the stand cell's single kind `stand` satisfies checkProvider's closed kind rule (G5) was not verified against source.

## Triage Summary

| ID | Tier | Severity | Confidence | Basis | Title | Location |
| --- | --- | --- | --- | --- | --- | --- |
| A-001 | Finding | medium | high | verified_source | Map tab keeps a live Other exits cell and never draws Wake while asleep; plan covers deckCells only | repo/_datafiles/html/public/static/js/touchdeck.js:1031-1049 (mapCells) vs :1059-1081 (deckCells); targets plan Task 2 :149-160, Task 5 Step 5 :242-246 |
| A-002 | Finding | medium | high | verified_source | Void tests never finish onboarding or assert 'exactly once' on go-start and button paths (spec 6) | targets/01-2026-12-10-touch-command-bar-3b0b-wake-start.md:166-184 (Task 3 Step 1); hook at :189-197 |
| A-003 | Finding | medium | high | verified_source | forwardPosture single-return contract and its comment steer 3b-1 into a stand-cell regression or a second rule | targets/01-2026-12-10-touch-command-bar-3b0b-wake-start.md:57 and :118-134; docs/superpowers/specs/2026-12-09-touch-3b-more-items-design.md:152-154, :192 |
| A-004 | Finding | low | high | verified_source | Plan keeps client asleep-blanking despite spec 1.2 and does not record the deviation | targets/01-2026-12-10-touch-command-bar-3b0b-wake-start.md:153-158 and decisions table :52-62; touchdeck.js:1072-1073 |
| A-005 | Finding | low | high | verified_source | No spec 6a per-plan sanity check or playtest goal step, and no stated exemption | targets/01-2026-12-10-touch-command-bar-3b0b-wake-start.md:229-246 (Task 5) |
| A-006 | Finding | low | high | verified_source | Plan omits spec 1.3's sweep of The Void's help text for 'drift' | targets/01-2026-12-10-touch-command-bar-3b0b-wake-start.md:43 (G10), :64-78 (file map), :186 (Task 3 Step 3) |
| A-007 | Finding | low | high | verified_source | Plan moves the wake coverage row from 3b-0b to pending 3b-1, removing the built Wake shortcut from guard checks | targets/01-2026-12-10-touch-command-bar-3b0b-wake-start.md:48 (G15), :61 (decision), :214-226 (Task 4) |
| A-008 | Finding | low | high | verified_source | Stale-Wake test never presses an old Wake id while the cell shows Stand | targets/01-2026-12-10-touch-command-bar-3b0b-wake-start.md:93-96 |
| A-009 | Concern | medium | medium | target_text_only | Touch press flags (CmdButton) untested for Wake press, Void start button and tapped onboarding answers | targets/01-2026-12-10-touch-command-bar-3b0b-wake-start.md:88-92, :173-177, :182-184, :194-196 |
| A-010 | Observation | low | medium | target_text_only | Flee cell's in-fight Stand decision lives outside the 'one posture helper'; scope note only | targets/01-2026-12-10-touch-command-bar-3b0b-wake-start.md:100-101, :118-123; repo/internal/usercommands/context.md fleeProvider description |

## Findings (Actionable)

### A-001: Map tab keeps a live Other exits cell and never draws Wake while asleep; plan covers deckCells only
- **Severity:** `medium` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `ux-consistency`
- **Location:** `repo/_datafiles/html/public/static/js/touchdeck.js:1031-1049 (mapCells) vs :1059-1081 (deckCells); targets plan Task 2 :149-160, Task 5 Step 5 :242-246`
- **Verification Hint:** Read repo/_datafiles/html/public/static/js/touchdeck.js lines 1031-1081. Call TD.mapCells with top {state:'asleep', top:[{kind:'command', cell:<other idx>, label:'Wake'}]}.
- **Finding:** mapCells changes cells only for the 'combat' and 'prompt' states, and the only server button it overlays is Flee in cell 0. While asleep, the Map grid's 'other' cell stays as Other exits and the server's Wake button is never drawn. Plan Task 2 tests only TD.deckCells, and the hands-on step never opens the Map tab. Spec 1.2 cites touchdeck.js:1035 for the blanking, and that line is inside mapCells. The plan retargets the requirement to deckCells:1073 without deciding anything for the Map grid.
- **Evidence:** touchdeck.js:1036-1047 has only `top.state === 'combat'` and `'prompt'` branches, and `out[0] = srvCell(flee, st.pending)`. deckCells :1076-1079 draws every top.top command button. Spec rules :155 cites 'touchdeck.js:1035'. Spec section 6 :339-340 says 'the client shows the cell while asleep'.
- **Failure Scenario:** On a phone with the Map tab open, the player types `sleep`. The Map grid still shows Other exits and no Wake, while the deck would show Wake. The player has to switch tabs or type `wake`.
- **Impact:** This is friction and an inconsistency between the two grids, not a dead end, because typed `wake` works. How often players hit it is unknown.
- **Recommendation:** In mapCells, when top.state is 'asleep', overlay the server's command button at the other-exits cell, as the Flee override already does. Alternatively, record a decision that the Map tab keeps exits while asleep. Add a mapCells jstest for the asleep state either way.
- **Source Findings:** `F-007 (product-ux-design)`
- **Adjudication Rationale:** I verified this directly in the staged touchdeck.js, and every Stage 3 reviewer supported it. Severity stays medium because the hands-on promise ('Wake shows where Other exits was') breaks on one reachable grid.

### A-002: Void tests never finish onboarding or assert 'exactly once' on go-start and button paths (spec 6)
- **Severity:** `medium` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `incomplete acceptance coverage`
- **Location:** `targets/01-2026-12-10-touch-command-bar-3b0b-wake-start.md:166-184 (Task 3 Step 1); hook at :189-197`
- **Verification Hint:** Compare targets/01-...-wake-start.md lines 169-184 with docs/superpowers/specs/2026-12-09-touch-3b-more-items-design.md lines 335-337.
- **Finding:** Spec section 6 says typed `start`, `go start` and the exit's button must each run Start exactly once in room -1 and leave the player where Start puts them. The plan asserts 'once' only on the typed path. TestVoidStart_GoStartRunsStart says only 'the same'. TestVoidStart_TheDeckOffersStart checks only that the prompt opens. TestVoidStart_AnswersStillReachStart stops after two answers. No test drives the final answer, which also re-runs `start ` through the G11 exit rewrite into `go start`, through to completion or checks the room the player ends in. Stage 3 narrowed F-009's mechanism: the hook `return Start(...)` exits Go at once, so a stale-room move after Start cannot happen. The remaining risk is Start's final step when it is re-entered through Go.
- **Evidence:** Spec rules/01:335-337: 'each run Start exactly once in room -1 and leave the player where Start puts them'. Plan :169-171 asserts 'first question asked once' and 'still in room -1'. :172 says 'the same'. :175 says 'two answers'. :182-184 checks only that the prompt opens.
- **Failure Scenario:** The final onboarding answer is requeued as `start <answer>`, rewritten to `go start`, and sent to Start through the new hook. If Start's completion path misbehaves on that re-entry (it reopens the prompt, or the player is not moved out of room -1), or if the button path asks the first question twice, every planned test still passes.
- **Impact:** This is the path every new character takes. A regression could leave new players stuck in The Void, and the planned suite would not detect it.
- **Recommendation:** Use one table-driven helper over the three entry paths (typed, go start, resolved deck line) that asserts the first question is emitted exactly once. Extend AnswersStillReachStart to answer every question through RoutePromptInput and TryCommand, then assert the prompt is nil and the player is no longer in room -1.
- **Source Findings:** `F-002 (intent-requirements), F-004 (ruleset-compliance), F-009 (test-integrity)`
- **Adjudication Rationale:** All six Stage 3 reviewers merged these three as one gap, and the plan text confirms it. F-009's speculative stale-room mechanism was correctly challenged, but the coverage gap stands. Medium severity because the path is reachable for every new character.

### A-003: forwardPosture single-return contract and its comment steer 3b-1 into a stand-cell regression or a second rule
- **Severity:** `medium` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `leaky abstraction / spec inconsistency`
- **Location:** `targets/01-2026-12-10-touch-command-bar-3b0b-wake-start.md:57 and :118-134; docs/superpowers/specs/2026-12-09-touch-3b-more-items-design.md:152-154, :192`
- **Verification Hint:** Read target lines 57 and 118-134, then rules design.md lines 152-154 and 192.
- **Finding:** The plan's `forwardPosture` returns a single posture. Its doc comment says 3b-1 will add Rest and Sleep 'here' so that the cell and Recover's row never disagree. Spec 1.2 says the stand cell 'shows its first' posture, and the section-2 table orders standing as 'Rest' and sitting as 'Sleep, Stand'. Following the comment would put Rest or Sleep in the stand cell, or force a second list function, which is the duplicate rule the spec wants to avoid. The plan's decision row (:57) records the narrowing, but its stated reason ('3b-1 adds them to the same function') cannot work as written. The spec itself is internally inconsistent on this point.
- **Evidence:** Plan :122-123: 'Plan 3b-1 adds Rest and Sleep here for More > Recover's posture row'. :124 is `func forwardPosture(c) (posture, bool)`. Spec :153 says 'the stand cell shows its first'. Spec :192 says 'standing: Rest; sitting: Sleep, Stand'.
- **Failure Scenario:** In 3b-1 an implementer follows the comment and adds Rest and Sleep cases. A standing player's other-exits cell then shows Rest, and a seated player sees Sleep instead of Stand. Alternatively a separate list function is added and drifts from forwardPosture.
- **Impact:** Players are not affected in 3b-0b, where only Wake and Stand exist. The risk is design debt that lands on 3b-1.
- **Recommendation:** Keep forwardPosture narrow as the getting-up move. Rewrite its comment and the decision row (:57) to say that 3b-1's list function calls forwardPosture for its getting-up entry. Raise the 'shows its first' versus section-2 ordering conflict with the owner. Do not build all four postures now.
- **Source Findings:** `F-001 (architecture-anti-sprawl), F-003 (intent-requirements)`
- **Adjudication Rationale:** Several reviewers agreed F-001 and F-003 share one root cause. Stage 3 consistently preferred F-001's narrow fix over F-003's 'return the list now', which would carry the spec's ordering conflict into this slice.

### A-004: Plan keeps client asleep-blanking despite spec 1.2 and does not record the deviation
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `undeclared-deviation`
- **Location:** `targets/01-2026-12-10-touch-command-bar-3b0b-wake-start.md:153-158 and decisions table :52-62; touchdeck.js:1072-1073`
- **Verification Hint:** repo/_datafiles/html/public/static/js/touchdeck.js:1072-1078; rules design.md:155-156; target :52-62, :153-158.
- **Finding:** Spec 1.2 and spec 6 say the client stops blanking the stand/other cell while asleep. The plan keeps the blanking at touchdeck.js:1072-1073 and edits only its comment, relying on the server's button being drawn over the blank (G9). The decisions table does not list this deviation. Stage 3 also noted the spec's line reference (1035) points into mapCells, so the requirement's scope is ambiguous (see the mapCells finding).
- **Evidence:** touchdeck.js:1072-1073 blanks 'other' and 'dark' when `top.state !== 'free'`. Spec :155-156: 'The client stops blanking that cell while asleep'. Plan :155-156: 'keep it as the lock and change no code'.
- **Failure Scenario:** If the server sends no button at that cell while asleep (a stale top, or the face refused), the cell shows blank instead of its normal content. A reviewer comparing the code against spec 1.2 also finds an unrecorded deviation.
- **Impact:** No visible change today while the server overdraws the cell. This is a process gap against the plan's own 'decisions taken without asking' rule.
- **Recommendation:** Add a decisions-table row saying the blank stays because the server overdraws it (G9), and name which grid(s) the spec requirement covers. Alternatively, drop asleep from the blanking condition.
- **Source Findings:** `F-010 (ruleset-compliance)`
- **Adjudication Rationale:** Stage 3 supported this unanimously and I verified it in source. It is kept separate from F-007 because the defect is a different one (an unrecorded deviation versus a missing Map-tab behaviour).

### A-005: No spec 6a per-plan sanity check or playtest goal step, and no stated exemption
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `spec-compliance`
- **Location:** `targets/01-2026-12-10-touch-command-bar-3b0b-wake-start.md:229-246 (Task 5)`
- **Verification Hint:** rules design.md lines 360-400 versus target Task 5 lines 229-246.
- **Finding:** Spec 6a lists The Void's exit change as a 3b-0 change and requires a sanity check and a playtest goal file 'for each plan before merge', which was the owner's approval condition. Plan Task 5 neither runs these nor says they do not apply to 3b-0b.
- **Evidence:** Spec rules :373 lists 'The Void's exit | drift | start | 3b-0'. :384 says 'Sanity check, run for each plan before merge'. :399 says 'A playtest goal file walks lines 2 and 3 in game once per plan'.
- **Failure Scenario:** The plan merges without the per-plan check the owner made a condition of approval, and nothing records whether 3b-0b is exempt.
- **Impact:** Little is likely to break, since 3b-0b changes no item code. The gap is in auditability of the approval condition.
- **Recommendation:** Add one line to Task 5: either run the 6a check and playtest goal, or state that 6a's item checks do not apply to 3b-0b and say why.
- **Source Findings:** `F-017 (ruleset-compliance)`
- **Adjudication Rationale:** Two Stage 3 reviewers supported this and I checked it against the spec text. Low severity.

### A-006: Plan omits spec 1.3's sweep of The Void's help text for 'drift'
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `spec-compliance`
- **Location:** `targets/01-2026-12-10-touch-command-bar-3b0b-wake-start.md:43 (G10), :64-78 (file map), :186 (Task 3 Step 3)`
- **Verification Hint:** Compare rules design.md lines 164-165 with target lines 43, 64-78 and 186. On the full repo, run `rg -i drift _datafiles/world/dogmud`.
- **Finding:** Spec 1.3 requires reading the room's idle messages and its help text for 'drift' and for the typed start in the same pass. The plan records only the idle messages (G10) and the room alert (G14). Task 3 changes only -1.yaml and go.go, and no step greps help, description, template or playtest content for 'drift'. The omission itself is proven. Whether any stale 'drift' text exists could not be checked, because the dogmud world data is not staged.
- **Evidence:** Spec rules :164-165: 'The room's idle messages and its help text are read for "drift" and the typed start in the same pass.' Plan G10 covers 'two idle messages that do not name it', and G14 says the alert is 'Type start to begin playing.'
- **Failure Scenario:** A help topic or room description still tells new players to `drift`. After the rename, typing it gets an unknown-command reply while the room shows 'Exits: start', so the instructions contradict each other.
- **Impact:** Possible confusing text in a new character's first room. Nobody gets stuck, because typed `start` works and the alert says 'Type start'. Whether such text exists is unknown.
- **Recommendation:** Add one Task 3 step: run `rg -i -w drift _datafiles tools internal`, fix or confirm each hit, and record the result as a fact row next to G10.
- **Source Findings:** `F-006 (intent-requirements), F-008 (ruleset-compliance), F-013 (hostile-generalist), F-020 (architecture-anti-sprawl), F-021 (product-ux-design), F-022 (test-integrity)`
- **Adjudication Rationale:** Six reviewers reported the same omission. It is proven in the target and spec, so it stays in Tier 1, but the player impact is unverified, so Stage 3's calibration to low applies. The 'alert never re-read' part of F-008 is weakened by G14.

### A-007: Plan moves the wake coverage row from 3b-0b to pending 3b-1, removing the built Wake shortcut from guard checks
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `guard coverage / bookkeeping`
- **Location:** `targets/01-2026-12-10-touch-command-bar-3b0b-wake-start.md:48 (G15), :61 (decision), :214-226 (Task 4)`
- **Verification Hint:** Target lines 48, 61, 222-226; rules design.md lines 170 and 176.
- **Finding:** Fact G15 says the `wake` row today already cites plan `3b-0b`. Task 4 Step 3 adds `3b-0b` to touchPlansBuilt, so left alone the row would become a checked built row. Task 4 Step 2 instead rewrites it to plan `3b-1`, which is not built, so the guard treats the Wake shortcut this plan ships as unbuilt. Spec 1.4 says `wake` gains its shortcut '(built, 3b-0)'. F-015 adds that the knee, stomp and tailsweep rows paraphrase the owner ('no button of its own') where the spec asks for the owner's words.
- **Evidence:** Plan :48 G15 has `wake` at plan `3b-0b`. :222-223 has `wake` at plan `3b-1`. :226 says 'touchPlansBuilt gains 3b-0b'. Spec :176 says '`wake` gains its shortcut (built, 3b-0)'. Spec :170 says 'with the owner's words'.
- **Failure Scenario:** A later change removes Wake from the stand cell, for example while 3b-1 reworks postures. The wake row reads as pending 3b-1 work, so the coverage guard stays green.
- **Impact:** Regression protection is weaker for a shipped button. Players are not affected today.
- **Recommendation:** Leave the wake row at plan 3b-0b, or split it into a built shortcut row (3b-0b) and a pending Recover row (3b-1), which is the plan's own 'if wrong' option. Quote the owner's words in the knee, stomp and tailsweep rows.
- **Source Findings:** `F-014 (hostile-generalist), F-015 (intent-requirements), F-018 (test-integrity)`
- **Adjudication Rationale:** The shared root cause was confirmed in Stage 3. The hostile-generalist and product-ux reviewers showed from G15 that the plan actively reduces enforcement, and I verified that in the target text. F-018's extra guard lists for start and 4e are optional scope growth and are not adopted.

### A-008: Stale-Wake test never presses an old Wake id while the cell shows Stand
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `weak negative coverage`
- **Location:** `targets/01-2026-12-10-touch-command-bar-3b0b-wake-start.md:93-96`
- **Verification Hint:** Target lines 41 and 93-96.
- **Finding:** TestWake_StaleAfterWaking uses a sleeper who is standing by default (G8), so after waking the cell has no face. Pressing the old id therefore never exercises currentFace's key check against a live Stand face. TestWake_AsleepAndSeatedShowsWakeNotStand checks the new Stand id but never presses the old Wake id. The stale-press risk named in the task is only half locked.
- **Evidence:** Plan :93-94: 'wake the player (remove the condition); Press on the old id is not OK'. :95-96 has no Press call. G8 (:41) says 'a sleeper given only the condition is still standing'.
- **Failure Scenario:** A later change makes currentFace match on cell and slot only. A delayed press of the old Wake id by a seated sleeper who has since woken then sends `stand`, and no planned test fails.
- **Impact:** An unwanted posture change from a stale press. Shipped code already keys ids by content (G6), so this is a missing lock rather than a current bug.
- **Recommendation:** In TestWake_AsleepAndSeatedShowsWakeNotStand, after waking while seated, call buttons.Press with the old Wake id and assert it is not OK and returns no `stand` line.
- **Source Findings:** `F-011 (test-integrity), F-016 (intent-requirements)`
- **Adjudication Rationale:** Duplicates were merged, as all Stage 3 reviewers agreed. The test gap is proven from the plan text.

## Concerns (Investigate)

### A-009: Touch press flags (CmdButton) untested for Wake press, Void start button and tapped onboarding answers
- **Severity:** `medium` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `test-gap / cross-component interaction`
- **Location:** `targets/01-2026-12-10-touch-command-bar-3b0b-wake-start.md:88-92, :173-177, :182-184, :194-196`
- **Verification Hint:** Check internal/usercommands/go.go and start.go for CmdButton/CmdIsRequeue branches, and modules/gmcp/gmcp.ButtonPress.go pressButtonAs (not staged); repo/internal/events/context.md:491-499.
- **Finding:** All the planned Wake and Void tests drive lines through buttons.Press or TryCommand with typed or CmdSkipScripts flags. A real press carries CmdTyped|CmdFromClient|CmdButton through pressButtonAs. Choice answers come in through the owner-checked CommandAnswer path, then are requeued as `start <answer>`, rewritten to `go start`, and passed into Start along with those flags by the new hook. Flag-dependent branches in Go, Start or processInput on this newly reachable path are never exercised.
- **Evidence:** repo/internal/events/context.md:491-499 says CmdButton 'never answers a prompt', that processInput drops CmdButton lines while a prompt is open, and that go.go requeue strips CmdButton flags. Plan :195: `return Start(``, user, room, flags)`. Plan :91-92 uses events.CmdSkipScripts.
- **Failure Scenario:** A new player on a phone answers onboarding by tapping choice buttons. Each answer reaches Go and then Start carrying CmdButton. If Start's prompt routing treats those flags specially, the answer is dropped or the question is asked again, and the typed-only tests still pass.
- **Impact:** Touch onboarding could stall for new phone players. Whether it does depends on go.go, start.go and gmcp flag handling, none of which is staged.
- **Recommendation:** Add one world_button_press_test-style case: an asleep Wake press, and a Void start answer resolved with ResolveMenu and queued through CommandAnswer with real press flags. Assert the next question is asked exactly once.
- **Source Findings:** `F-005 (hostile-generalist), F-019 (test-integrity)`
- **Adjudication Rationale:** Stage 3 found a shared root cause and partial support in the staged events context. Whether the defect exists depends on unstaged Go and gmcp source, so it goes to Tier 2.

## Observations (Informational)

### A-010: Flee cell's in-fight Stand decision lives outside the 'one posture helper'; scope note only
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `documentation / scope`
- **Location:** `targets/01-2026-12-10-touch-command-bar-3b0b-wake-start.md:100-101, :118-123; repo/internal/usercommands/context.md fleeProvider description`
- **Verification Hint:** internal/usercommands/touch_combat.go fleeProvider.Face (not staged); target line 41 G8.
- **Finding:** fleeProvider decides Stand versus Flee from actions.FleePosition, separately from forwardPosture. The plan calls forwardPosture 'the one posture helper' but does not say that the in-fight Stand on the Flee cell is outside it. Stage 3 showed the 'wrong line' scenario is mostly neutralised: the dispatcher wakes a sleeper before any command except sit and rest (G8), so a `stand` line wakes and then stands the player. Sleep is also CancelOnDamage.
- **Evidence:** Plan :41 (G8 keepsSleep), :86 (CancelOnDamage), :100-101 (asleep in a fight is the combat state).
- **Impact:** Only the documented 'one helper' invariant is affected; no wrong action is shown to reach players. Frequency unknown.
- **Recommendation:** Add one sentence to the decisions table or the forwardPosture comment saying that the in-fight Stand on the Flee cell is out of scope.
- **Source Findings:** `F-012 (architecture-anti-sprawl)`
- **Adjudication Rationale:** Four Stage 3 reviewers challenged the failure scenario using G8 and CancelOnDamage. What remains is a documentation note with no concrete failure path.

## Coverage & Blind-Spot Audit

**Overall Assessment:** The plan is mostly sound, but its tests and bookkeeping have gaps. The most important finding is that the Void onboarding tests stop before completion and assert 'exactly once' only for typed start. Other confirmed findings: the forwardPosture contract misleads 3b-1, the Map tab ignores Wake while asleep, the spec 1.3 drift-text sweep is missing, and the wake coverage row is moved off the built plan. All Stage 2 IDs are partitioned. Most Go source facts (G1-G8, G10-G17) could not be checked against staged source, because only context.md summaries and client JS are staged.

### Charter Coverage

| Charter | Status | Notes |
| --- | --- | --- |
| ruleset-compliance | covered | Spec 1.2, 1.3, 1.4, 6 and 6a compliance was checked (F-004, F-008, F-010, F-017), and the reviewer gave thorough Stage 3 challenges. |
| intent-requirements | covered | Spec requirement deviations were found in the posture helper, Void tests, drift sweep, wake row and stale press (F-002, F-003, F-006, F-015, F-016). |
| architecture-anti-sprawl | covered | Posture helper contract (F-001), duplicate Flee posture logic (F-012) and change scope (F-020). The stand cell's closed kind rule (G5) was not independently examined. |
| hostile-generalist | covered | Covered the CmdButton answer path (F-005), the wake row regression (F-014) and drift text (F-013). The G15 extension was verified. |
| test-integrity | partial | Test gaps were found (F-009, F-011, F-018, F-019, F-022). Whether each planned test fails first could not be checked, because touch_stand.go, go.go, start.go and the existing tests are not staged. |
| product-ux-design | covered | The Map-tab Wake inconsistency (F-007) was verified in touchdeck.js, and drift discoverability (F-021) was raised. |

### Blind Spots

- The workspace was truncated at 500 files. Go sources (internal/usercommands/*.go, internal/buttons/*.go, internal/guards/*_test.go), the coverage.yaml file and _datafiles/world/dogmud are not staged, so fact rows G1-G8 and G10-G17 were not verified against code.
- Whether stale 'drift' text exists in help or world data could not be determined.
- Flag handling for CmdButton in go.go, start.go and gmcp pressButtonAs is unverified.
- No Stage 2 or Stage 3 timeouts were reported.

### Recommended Follow-ups

- On master 85da0182b, verify fact rows G1-G8 and G10-G17 against the cited source lines.
- Run `rg -i -w drift _datafiles tools internal` and record the result as a fact row.
- Check internal/buttons/layout.go cellKinds and provider.go checkProvider to confirm that a `wake` key under kind `stand` passes the closed kind rule.
- Read go.go and start.go for flag-dependent branches before finalising the Void tests.

## Dismissed Candidates

_None._
