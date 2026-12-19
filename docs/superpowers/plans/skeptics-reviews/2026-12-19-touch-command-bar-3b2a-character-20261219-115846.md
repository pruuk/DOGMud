# Skeptics' Council Review Report

## Run Metadata
- **Mode:** `car`
- **Target:** `C:\Users\Calabe Davis\workspace\worktrees\DOGMud-touch-character\docs\superpowers\plans\2026-12-19-touch-command-bar-3b2a-character.md`
- **Provider:** `claude`
- **Charters:** ruleset-compliance, intent-requirements, architecture-anti-sprawl, hostile-generalist, test-integrity, product-ux-design
- **Rules:** `docs/superpowers/specs/2026-12-09-touch-3b-more-items-design.md`
- **Target Kind:** `spec`
- **Scope Tier:** `standard`
- **Panel Cap:** 6
- **Matched Signals:** aria, button, buttons, contract, layout, menu, specs, usage
- **Duration:** 6m 12s
- **Completed At:** `2026-12-19T18:58:46Z`
- **Summary:** 9 Findings (Actionable), 3 Concerns (Investigate), 3 Observations (Informational), 0 Dismissed

### Warnings
- stopped staging surrounding repo files: reached max_staged_files cap (500) before repo/internal/items/handle_test.go
- target-cited path seeding hit cap (raw_limit=4096, matched_limit=200); some cited files were not prioritized
- staging caps dropped 506 prioritized file(s) (touched_tests=506): "internal/items/handle_test.go", "internal/items/item_behavior.go", "internal/items/item_behavior_test.go", "internal/items/items.go", "internal/items/items_test.go" (+501 more); narrow focus_paths or split the diff

## Panel Snapshot

- **ruleset-compliance** (`covered`): Checked the plan against spec section 6a, the sleep rules and the verified facts. Produced the staff id, wake, F14, test-gap and sanity-check findings. Stage 3 completed.
- **intent-requirements** (`covered`): Checked the plan's statements and decisions against the applied code. Produced the staff id, wake, test-gap, F14 and faction-wording findings. Stage 3 completed.
- **architecture-anti-sprawl** (`partial`): Covered the reason-string coupling, staff table choice, name lookup and F14. The cost of the lookup could not be judged because internal/users is not staged.
- **hostile-generalist** (`partial`): Covered staff id loss, filter parsing, leaderboard setup order and closed-bounty endings. LoadUser caching and side effects, and the full repo's tests, were out of reach because staging was truncated.
- **test-integrity** (`partial`): The plan's bounty tests were read in full and their gaps confirmed. Tests could not be run, the fourteen deliberate breaks were not reproduced, and the runScreen helper was not found in staging.
- **product-ux-design** (`covered`): Covered the bounty wording, id entry, filter feedback, sleeper behaviour and empty leaderboard. This was a source review only; nothing was seen on a phone.

## Triage Summary

| ID | Tier | Severity | Confidence | Basis | Title | Location |
| --- | --- | --- | --- | --- | --- | --- |
| A-001 | Finding | medium | high | verified_source | Staff lose the player id of an offline bounty target on both staff screens | repo/internal/usercommands/admin.bounty.go:324-326, used at :160 and :193; plan line 7, lines 92 and 95, and Task 2 Step 4 last hunk |
| A-002 | Finding | low | high | verified_source | The plan waives the spec's per-plan sanity check without listing it as a decision | Plan line 1072 and decisions table lines 90-100; spec docs/superpowers/specs/2026-12-09-touch-3b-more-items-design.md:441-444, 471 and 486 |
| A-003 | Finding | low | high | verified_source | Fact F11 is wrong: two of three standing contracts give no location | Plan line 36 (F11); repo/_datafiles/world/dogmud/bounties.standing.yaml:13, 17, 21; repo/internal/usercommands/bounty_screen.go:41-42 |
| A-004 | Finding | low | high | verified_source | Fact F14 is wrong: the first leaderboard count runs at once, but can rank nobody | Plan line 39 (F14); repo/modules/leaderboards/leaderboards.go:174-194, 271, 283-296 and 341 |
| A-005 | Finding | low | high | verified_source | The plan does not say that tapping a Character button wakes a sleeper | Plan lines 49, 1071 and 1082; repo/internal/usercommands/usercommands.go:56-67 and :424-428 |
| A-006 | Finding | low | high | verified_source | The bounty screens show #42 but `bounty show #42` is refused | repo/internal/usercommands/admin.bounty.go:176-179 and :274-278; repo/internal/usercommands/bounty_screen.go:71 |
| A-007 | Finding | low | high | verified_source | `bounty list mob <faction>` used to list rows and now finds nothing | repo/internal/usercommands/admin.bounty.go:98-130; plan Task 2 Step 4 |
| A-008 | Finding | low | high | verified_source | A missing faction definition leaves the raw faction id in a player's bounty reason | repo/internal/usercommands/bounty_screen.go:115-124 |
| A-009 | Finding | low | high | verified_source | The plan's bounty tests miss closed bounties, closed endings and list order | repo/internal/usercommands/bounty_screen_test.go:22-36 and :96-125; plan Task 2 Step 1 and Task 3 |
| A-010 | Concern | low | high | verified_source | The screen undoes justice's reason wording with separately typed copies | repo/internal/usercommands/bounty_screen.go:120-123; repo/internal/justice/bounty.go:99-102; repo/internal/usercommands/bounty_screen_test.go:34 and :69 |
| A-011 | Concern | low | medium | target_text_only | The bounty list loads a full player save for every row with an offline target | repo/internal/usercommands/bounty_screen.go:166-180, reached from :32-33 and :103; repo/internal/usercommands/admin.bounty.go:156-160 and :324 |
| A-012 | Concern | low | medium | target_text_only | No line-width check on the bounty screens as the real command prints them | repo/internal/usercommands/bounty_screen_test.go:44-48 and :105-114; repo/internal/usercommands/admin.bounty.go:146 and :187 |
| A-013 | Observation | low | high | verified_source | The Architecture line overstates what staff keep; the open-only table is gone | Plan lines 7 and 92; repo/internal/usercommands/admin.bounty.go:97-114 and :145-148 |
| A-014 | Observation | low | high | verified_source | A shortened faction name answers `No bounties match that.` with no hint | repo/internal/usercommands/bounty_screen.go:152-161; repo/internal/usercommands/admin.bounty.go:131-137 |
| A-015 | Observation | low | medium | verified_source | `from the Watcher's Crossing` reads wrong | repo/internal/usercommands/bounty_screen.go:137; repo/_datafiles/world/dogmud/factions/watchers_crossing.yaml:2 |

## Findings (Actionable)

### A-001: Staff lose the player id of an offline bounty target on both staff screens
- **Severity:** `medium` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `staff-information-loss`
- **Location:** `repo/internal/usercommands/admin.bounty.go:324-326, used at :160 and :193; plan line 7, lines 92 and 95, and Task 2 Step 4 last hunk`
- **Verification Hint:** Read repo/internal/usercommands/admin.bounty.go:160, :193 and :318-336. TestBounty_PlayersReadWordsStaffReadIds in bounty_screen_test.go uses only MobSubject(1).
- **Finding:** The offline-name fallback was added to bountyTargetLabel, the helper both staff screens share, instead of the player-only bountyTargetName. An offline target that used to print player:<id> now prints a bare character name. The plan says staff keep today's table and detail screen because they need ids, and does not list this change.
- **Evidence:** admin.bounty.go:324 `if name := offlineCharacterName(s.Id); name != `` { return name }` precedes `return fmt.Sprintf("player:%d", s.Id)`. The staff table (:160) and staff show (:193) print only this label for the target. parseTargetSpec (:339-355) accepts only a numeric id. Plan F8 records player:930 as today's output. Plan line 92 says staff "need ids and rounds to withdraw or declare".
- **Failure Scenario:** An admin opens `bounty show 42` for an offline offender, meaning to withdraw it and declare a corrected one. It used to print `Target: player:930`. Now it prints `Target: Wrenna`, with no id and no sign that the target is a player, and `bounty declare` needs `player:930`.
- **Impact:** Reachable as soon as this ships, for any bounty on an offline player whose save resolves. Withdrawing still works by bounty number. Online targets already showed no id, so the new loss is limited to offline ones.
- **Recommendation:** Move the offlineCharacterName call into bountyTargetName's player fallthrough, before `Someone long gone`, and leave bountyTargetLabel as it was. Printing name plus type:id on staff `bounty show` would also cover online targets. Add a staff assertion with an offline player target.
- **Source Findings:** `F-003 (hostile-generalist), F-005 (intent-requirements), F-007 (product-ux-design), F-010 (ruleset-compliance)`
- **Adjudication Rationale:** Four reports of one inserted branch, confirmed in source and supported by every Stage 3 reviewer who addressed it. It contradicts the plan's own statement and is the information loss the task asks about. Medium fits because the id can be found elsewhere and withdraw is unaffected.

### A-002: The plan waives the spec's per-plan sanity check without listing it as a decision
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `mandated-check-omitted`
- **Location:** `Plan line 1072 and decisions table lines 90-100; spec docs/superpowers/specs/2026-12-09-touch-3b-more-items-design.md:441-444, 471 and 486`
- **Verification Hint:** Compare spec lines 471-487 with plan lines 88-100 and 1072.
- **Finding:** Spec section 6a requires a sanity check for each plan before merge and a playtest goal file once per plan. Task 5 cuts this to the `inventory` golden test. The decisions table does not list the cut, and the plan's own edit to 6a does not relax the rule.
- **Evidence:** Spec line 471: "Sanity check, run for each plan before merge". Line 486: "A playtest goal file walks lines 2 and 3 in game once per plan". Plan line 1072: "this plan touches no item command, so `inventory`'s golden test alone".
- **Failure Scenario:** The plan merges with the item and panel checks skipped, while the spec still says they ran for every plan. The owner's approval condition then looks met when it was waived.
- **Impact:** A process gap with little direct risk, since the plan changes no item command.
- **Recommendation:** Add one row to the decisions table, or amend 6a to apply the check to plans that touch item commands or the panel.
- **Source Findings:** `F-030 (ruleset-compliance)`
- **Adjudication Rationale:** Both texts are staged and conflict. Two Stage 3 reviewers supported it. The waiver itself is reasonable, so the fix is only to disclose it.

### A-003: Fact F11 is wrong: two of three standing contracts give no location
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `wrong-fact`
- **Location:** `Plan line 36 (F11); repo/_datafiles/world/dogmud/bounties.standing.yaml:13, 17, 21; repo/internal/usercommands/bounty_screen.go:41-42`
- **Verification Hint:** Compare plan line 36 with repo/_datafiles/world/dogmud/bounties.standing.yaml:13, :17 and :21.
- **Finding:** F11 says the three standing contracts' reasons say who and where. Only the goblin shaman's names a place. The comment on bountyShowScreen repeats the claim.
- **Evidence:** The reasons are `the Chrysalis Phantom`, `the bandit Soren` and `the goblin shaman of the Ironwind Steppe`. The plan's sample detail screen (lines 81-85) shows only the third.
- **Failure Scenario:** A player follows the footer to `bounty show` for the Chrysalis Phantom. They get the target's name again and `Kill the target to collect.`, with no clue where to hunt.
- **Impact:** The owner approves from a sample that is more useful than two of the three shipped contracts. No behaviour is broken.
- **Recommendation:** Correct F11 and the code comment, and show the owner a sparse example. Adding places to the data is optional; seeding skips targets that already have an open bounty, so existing servers would keep the old text.
- **Source Findings:** `F-021 (product-ux-design)`
- **Adjudication Rationale:** Confirmed directly in the data and unchallenged. Wrong facts are an explicit question in the task.

### A-004: Fact F14 is wrong: the first leaderboard count runs at once, but can rank nobody
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `wrong-fact`
- **Location:** `Plan line 39 (F14); repo/modules/leaderboards/leaderboards.go:174-194, 271, 283-296 and 341`
- **Verification Hint:** Trace newRoundHandler, Update and Reset(l.LBSize) in repo/modules/leaderboards/leaderboards.go, then call newRoundHandler on a module with no saved data and check len(LB_Power.Top).
- **Finding:** F14 says the leaderboard lists nobody until a 15-minute count runs. The count actually runs on the first round after boot or on first use. With no saved non-zero LBSize, the first-round count uses a board size of 0 and ranks nobody, and the command then does not recount. F14 records that setup-order fault as normal behaviour.
- **Evidence:** newRoundHandler calls Update when time.Since(lastCalculated) is 15 minutes or more, which is true for the zero time. Update runs `l.Reset(l.LBSize)` (:194). LBSize is assigned only in RefreshConfig (:176-178), called only from getCurrentLeaderboards (:292), or restored from saved data (:110). Consider loops to MaxSize (:341), so size 0 adds nobody. Update sets lastCalculated (:271), so the IsZero check (:294) is skipped.
- **Failure Scenario:** On a server with no saved leaderboard data, the first round counts into empty boards. A player taps the new Leaderboard button and sees tables with no rows until a later count, although eligible characters exist. A tester trusting F14 accepts this as expected.
- **Impact:** The plan's fact is wrong on every server. The empty board is limited to starts with no saved non-zero LBSize. The code fault predates this plan, which puts it one tap away.
- **Recommendation:** Correct F14 to describe the zero-size first count. Do not write only that it counts at once, because that hides the fault. Calling RefreshConfig at the start of Update is a one-line fix; add it to this plan or record it as a separate defect.
- **Source Findings:** `F-016 (architecture-anti-sprawl), F-017 (hostile-generalist), F-022 (ruleset-compliance), F-027 (intent-requirements), F-029 (product-ux-design)`
- **Adjudication Rationale:** Five reports of one wrong fact. I confirmed the zero-size trace. Stage 3 correctly showed that the rewording in F-016 and F-022 would add a second wrong fact, so the merged fix follows F-017, F-027 and F-029.

### A-005: The plan does not say that tapping a Character button wakes a sleeper
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `unnamed-player-visible-behavior`
- **Location:** `Plan lines 49, 1071 and 1082; repo/internal/usercommands/usercommands.go:56-67 and :424-428`
- **Verification Hint:** Read repo/internal/usercommands/usercommands.go:56-67 and :424-428, then search the plan for "wake".
- **Finding:** The plan says the Character buttons are shown asleep, but not that every one of their commands ends the sleep. The asleep check in Task 5 is also weak: the first tap wakes the tester, so the remaining buttons are tested awake.
- **Evidence:** keepsSleep holds only `sit` and `rest`, and its comment says "every other command still wakes a sleeper". The dispatcher cancels sleep for anything else at :426. Hands-on step 5 says only "Sleep, then open More. Character is there with all seven." The parent spec states the general rule as F9 (line 40), but the plan does not repeat it for these buttons.
- **Failure Scenario:** A player sleeping to recover taps More > Character > Status to check progress, and the tap ends the sleep. The owner approves without seeing this, because hands-on step 5 never taps a button.
- **Impact:** Reachable on the first tap of any Character button while asleep. It matches typed play and an existing owner ruling, so this is a disclosure gap and not a behaviour regression.
- **Recommendation:** Add to the button table that a tap wakes you first, as typing does. Have hands-on step 5 tap one button, and have Task 5 go back to sleep between taps. Do not extend keepsSleep without an owner ruling.
- **Source Findings:** `F-004 (intent-requirements), F-008 (product-ux-design), F-009 (ruleset-compliance)`
- **Adjudication Rationale:** Three reports of one omission, merged. Lowered from medium because the approved spec records the wake rule as F9 and keeps Character for sleepers, and typed commands do the same. It stays a finding because the task asks for player-visible effects the plan does not name.

### A-006: The bounty screens show #42 but `bounty show #42` is refused
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `error-recovery`
- **Location:** `repo/internal/usercommands/admin.bounty.go:176-179 and :274-278; repo/internal/usercommands/bounty_screen.go:71`
- **Verification Hint:** Read repo/internal/usercommands/admin.bounty.go:176 and :274, then run `bounty show #14`.
- **Finding:** The new list names each bounty `#N`, while the show command parses its argument with a bare Atoi and refuses the `#`. `bounty withdraw` has the same parser, and the existing staff messages already print `#N`.
- **Evidence:** bounty_screen.go:71 prints `#%d`. admin.bounty.go:176 and :274 both call `strconv.Atoi(args[0])` and answer `Bad bounty id %q`. Lines 191, 265 and 280 already print `#%d` to staff. The old list table printed the bare number. The new footer shows the bare form, for the first row only.
- **Failure Scenario:** A player reads `#14 Chrysalis Phantom`, types `bounty show #14`, and gets `Bad bounty id "#14"`.
- **Impact:** A clear refusal that any player can hit and recover from by dropping the `#`. Frequency unknown.
- **Recommendation:** Strip one leading `#` in both show and withdraw with one shared parse. Add a `show #<id>` case to the command test.
- **Source Findings:** `F-006 (product-ux-design)`
- **Adjudication Rationale:** Confirmed. Lowered to low because the footer shows the accepted form and the refusal echoes the input. The mismatch is new for the player list but older for staff messages, so the fix is widened to withdraw.

### A-007: `bounty list mob <faction>` used to list rows and now finds nothing
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `unnamed-behavior-change`
- **Location:** `repo/internal/usercommands/admin.bounty.go:98-130; plan Task 2 Step 4`
- **Verification Hint:** Read repo/internal/usercommands/admin.bounty.go:98-130 and run `bounty list mob thornwall guards` with a Thornwall Guards creature bounty open.
- **Finding:** The old parser used the first filter word and ignored the rest. The new one joins all the words, so a type plus a faction is read as one faction name that does not exist. The plan does not mention this change.
- **Evidence:** The plan's diff replaces the `if filterStr == ""` guard with `strings.Join(words, " ")`. The switch at :118-127 matches only the exact strings `mob` and `player`, and passes anything else whole to bountyFromFaction.
- **Failure Scenario:** A player types `bounty list mob thornwall guards` with such bounties open and reads `No bounties match that.` Before, `bounty list mob thornwall_guards` listed the creature bounties.
- **Impact:** A false empty result on an input that used to return rows. Frequency unknown.
- **Recommendation:** If the first word is mob or player, use it as the type filter and treat the remaining words as the faction. Otherwise, say in the plan and on the help page that only one filter is allowed.
- **Source Findings:** `F-018 (hostile-generalist)`
- **Adjudication Rationale:** Confirmed in the plan's diff and the applied code, and supported by three Stage 3 reviewers. It is a player-visible change the plan does not name.

### A-008: A missing faction definition leaves the raw faction id in a player's bounty reason
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `player-sees-id`
- **Location:** `repo/internal/usercommands/bounty_screen.go:115-124`
- **Verification Hint:** Call bountyReason with FactionIssuer("no_such_faction") and DeclaredReason "Crimes against no_such_faction", following bounty_screen.go:120-123.
- **Finding:** bountyReason replaces the id in `Crimes against <id>` only when the faction's display name resolves. When the definition is missing, the stored text with its id is returned to the player. The murder wording is safe because its suffix is trimmed without a lookup.
- **Evidence:** Line 120 requires `from != `` ` before rewriting. bountyIssuerLabel returns an empty string when GetDefinition is nil (:136, :147), and its comment anticipates this: "Empty when the faction or creature is gone." Line 123 trims only ` (faction <id>)`. justice/bounty.go:99 writes `Crimes against %s` with the id.
- **Failure Scenario:** A faction file is renamed or removed while one of its bounties is still open. A player runs `bounty show` and reads `Reason: Crimes against old_guards`.
- **Impact:** Breaks the plan's rule that players see no ids. It needs a saved bounty to outlive its faction definition; frequency unknown.
- **Recommendation:** When the name does not resolve, return just `Crimes`. Add a missing-faction case for both reason forms to TestBountyReason_NamesTheFaction.
- **Source Findings:** `F-024 (test-integrity)`
- **Adjudication Rationale:** Confirmed in source, and Stage 3 narrowed it to the one wording. Kept apart from F-001 because shared format constants would not fix it. Low because the precondition is unusual.

### A-009: The plan's bounty tests miss closed bounties, closed endings and list order
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `test-gap`
- **Location:** `repo/internal/usercommands/bounty_screen_test.go:22-36 and :96-125; plan Task 2 Step 1 and Task 3`
- **Verification Hint:** Delete the switch at repo/internal/usercommands/bounty_screen.go:55-62, or flip the comparison at admin.bounty.go:143, then run `go test ./internal/usercommands -run Bounty`.
- **Finding:** The plan's bounty tests use only open bounties, and its command test declares just one. Three stated behaviours can therefore break with those tests still green: players' `--all` hiding closed rows, the three closed-bounty endings, and sorting by reward and then number.
- **Evidence:** Both fixtures are StatusOpen (:32, :34), and the only Declare call is at :101. The player `list --all` case checks only the faction wording. Row choice (admin.bounty.go:110-114), screen choice (:145), the sort (:139-144) and the status switch (bounty_screen.go:54-62) are separate branches. Task 3's break list names no break for closed rows, closed endings or ordering.
- **Failure Scenario:** A later edit loads AllRows() for a player's `--all` while still drawing the word screen, or drops the status switch. Players then see collected bounties under `Open bounties`, or read `Kill the target to collect.` for one already claimed. The plan's bounty tests still pass.
- **Impact:** The shipped code is correct today, so this is regression risk only. Two of these behaviours are rows in the plan's own decisions table.
- **Recommendation:** In the command test, add an equal-reward bounty, a higher one and a withdrawn one. Assert the order, that the withdrawn one is absent from the player's `list --all`, and that staff `--all` includes it. Add a four-status table over bountyShowScreen.
- **Source Findings:** `F-011 (test-integrity), F-012 (test-integrity), F-019 (intent-requirements), F-023 (ruleset-compliance), F-025 (test-integrity), F-026 (hostile-generalist)`
- **Adjudication Rationale:** Six reports of one fixture gap, merged. The claim is limited to the plan's own test file, which is fully staged. Lowered from medium where rated so, because every report agrees the shipped code is right.

## Concerns (Investigate)

### A-010: The screen undoes justice's reason wording with separately typed copies
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `duplicated-logic`
- **Location:** `repo/internal/usercommands/bounty_screen.go:120-123; repo/internal/justice/bounty.go:99-102; repo/internal/usercommands/bounty_screen_test.go:34 and :69`
- **Verification Hint:** Compare repo/internal/justice/bounty.go:99-102 with repo/internal/usercommands/bounty_screen.go:120-123.
- **Finding:** bountyReason matches the exact English that internal/justice writes, using its own literals. The plan's tests also type the strings by hand, so a wording change in justice would put faction ids back on the player screen with those tests still passing.
- **Evidence:** justice writes `Crimes against %s` and `Murder (faction %s)`. The screen compares with `Crimes against `+id and trims ` (faction `+id+`)`. The test sets both strings as literals.
- **Failure Scenario:** Someone changes the murder reason to `Murder (by faction %s)`. Neither match fires, and players read `Reason: Murder (by faction thornwall_guards)`.
- **Impact:** Both current strings convert correctly, so this is future-change risk and not a leak today.
- **Recommendation:** Simplest: have justice write `Murder` and `Crimes` with no id, since the bounty already stores its issuer. Let the screen add the name, and keep the conversion for saved rows only.
- **Source Findings:** `F-001 (architecture-anti-sprawl)`
- **Adjudication Rationale:** The coupling is verified, but harm depends on a future edit, so Tier 2 and low instead of medium. Deleting the id from the text is simpler than sharing constants and also covers new rows in the missing-faction case.

### A-011: The bounty list loads a full player save for every row with an offline target
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `performance`
- **Location:** `repo/internal/usercommands/bounty_screen.go:166-180, reached from :32-33 and :103; repo/internal/usercommands/admin.bounty.go:156-160 and :324`
- **Verification Hint:** Read repo/internal/usercommands/bounty_screen.go:166-180 and its callers, then check LoadUser and NewUserIndex in internal/users, which is not staged.
- **Finding:** offlineCharacterName opens the user index and loads the whole user record on each call, with no reuse within a screen. The player list calls it per row. Staff `bounty list --all` does too, over every stored row, because the call sits in the shared label helper.
- **Evidence:** The function calls users.NewUserIndex(), FindByUserId and users.LoadUser(account, true) just to return Character.Name. Before this plan the fallback was a formatted string. internal/users is not staged, so whether LoadUser reads from disk or caches is unconfirmed, and nothing was timed.
- **Failure Scenario:** Several factions hold bounties on the same offline player. One tap of Bounties loads that save once per row, and staff `--all` repeats it over all closed rows.
- **Impact:** Work grows with bounty rows, and any player can trigger it with one tap. The delay and typical row counts are unmeasured; frequency unknown.
- **Recommendation:** Moving the call out of bountyTargetLabel, as the staff id finding advises, removes the staff cost. If the player list needs it, keep a map from user id to name for one render. Do not store the name on the bounty: saved rows would lack it, and it can go stale.
- **Source Findings:** `F-013 (architecture-anti-sprawl), F-014 (hostile-generalist)`
- **Adjudication Rationale:** The call pattern is proven, but its cost depends on unstaged code, so this is Tier 2 and low. Five Stage 3 reviewers rejected storing the name at declaration, so the recommendation is replaced with the smaller fix.

### A-012: No line-width check on the bounty screens as the real command prints them
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `test-gap`
- **Location:** `repo/internal/usercommands/bounty_screen_test.go:44-48 and :105-114; repo/internal/usercommands/admin.bounty.go:146 and :187`
- **Verification Hint:** Find runScreen in the full repo's internal/usercommands tests, then set the width at admin.bounty.go:146 and :187 to 80 and run `go test ./internal/usercommands -run Bounty`.
- **Finding:** The width test calls the screen builders directly with its own widths. The command test runs at 42 columns but checks only short phrases, so nothing visible in the plan's tests proves that the command passes the player's width.
- **Evidence:** VisibleWidth is asserted only on bountyListScreen and bountyShowScreen output. The production width, `min(user.WrapWidth(), users.MaxAutoWrapWidth)`, appears only at the two call sites. The definition of runScreen was not found in the truncated staging, so it may check width itself.
- **Failure Scenario:** A later edit passes a constant 80 at either call site. Long reasons are then laid out for the wrong width on a phone, and the short phrases the test looks for still match.
- **Impact:** The shipped call sites are correct. This is regression risk on the plan's main goal, with the hands-on as the other check.
- **Recommendation:** In the command test, use a reason longer than 42 columns. Assert that every line of `list` and `show` fits 42 and that wrapped lines keep the four-space indent.
- **Source Findings:** `F-015 (test-integrity)`
- **Adjudication Rationale:** Credible and supported in Stage 3, but it depends on an unstaged helper, so Tier 2. Lowered to low because the shipped code is correct.

## Observations (Informational)

### A-013: The Architecture line overstates what staff keep; the open-only table is gone
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `plan-wording`
- **Location:** `Plan lines 7 and 92; repo/internal/usercommands/admin.bounty.go:97-114 and :145-148`
- **Verification Hint:** Compare plan line 7 with line 92, and read admin.bounty.go:97-148.
- **Finding:** The Architecture paragraph says staff keep today's table. Bare `bounty list` now gives staff the player blocks, and the table comes only with `--all`, which also adds closed rows. The decisions table and the spec row both disclose this, so only the Architecture sentence is loose.
- **Evidence:** Plan line 92: "`bounty list` alone gives staff the players' list", with the fallback "Give staff the old table always". Spec line 460 says the same. bounty_screen_test.go:122 asserts it on purpose.
- **Failure Scenario:** An admin who wants issuer ids for open bounties only must pick them out of the full `--all` table by its Status column.
- **Impact:** Minor staff inconvenience. No data is lost.
- **Recommendation:** Change the Architecture sentence to match line 92. If the owner wants an open-only staff table, use the fallback already listed there.
- **Source Findings:** `F-002 (architecture-anti-sprawl)`
- **Adjudication Rationale:** All five challengers showed that the plan discloses the change and offers a reversal. What remains is one loose sentence, so it moves to Tier 3 and low.

### A-014: A shortened faction name answers `No bounties match that.` with no hint
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `error-clarity`
- **Location:** `repo/internal/usercommands/bounty_screen.go:152-161; repo/internal/usercommands/admin.bounty.go:131-137`
- **Verification Hint:** Run `bounty list thornwall` with a thornwall_guards bounty open.
- **Finding:** The faction filter needs the full id or full display name. A near miss gets the same message as a faction with no bounties, with no mention of what filters are valid.
- **Evidence:** bountyFromFaction accepts only an equal id or strings.EqualFold on the whole name without its article. Every miss sends the same line.
- **Failure Scenario:** A player types `bounty list thornwall` with Thornwall Guards bounties open and concludes there are none.
- **Impact:** A misleading but harmless answer. Frequency unknown.
- **Recommendation:** Extend the message, for example: `No bounties match that. Try mob, player or a faction's full name.`
- **Source Findings:** `F-020 (product-ux-design)`
- **Adjudication Rationale:** Accurate, but the message is true and is a listed decision. This is an optional wording improvement.

### A-015: `from the Watcher's Crossing` reads wrong
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `verified_source` | **Category:** `player-text`
- **Location:** `repo/internal/usercommands/bounty_screen.go:137; repo/_datafiles/world/dogmud/factions/watchers_crossing.yaml:2`
- **Verification Hint:** List display_name in repo/_datafiles/world/dogmud/factions/*.yaml and compare with bounty_screen.go:137.
- **Finding:** bountyIssuerLabel puts `the` before every faction name. Watcher's Crossing is a place name and is the one staged faction that reads wrong with it.
- **Evidence:** Line 137 returns `the ` plus the name without its article. Of the 22 staged display names, the others are group names or already open with The.
- **Failure Scenario:** A bounty from that faction prints `from the Watcher's Crossing`.
- **Impact:** A small wording flaw, seen only when that faction issues a bounty; frequency unknown.
- **Recommendation:** If it matters, give that one faction a display name that reads correctly after `the`. Do not add a per-faction setting.
- **Source Findings:** `F-028 (intent-requirements)`
- **Adjudication Rationale:** Confirmed against all the staged faction names. It is purely cosmetic and not known to be reached, so Tier 3.

## Coverage & Blind-Spot Audit

**Overall Assessment:** The plan is sound overall, and nothing critical or high was found. Fix one item before approval: staff lose the player id of offline bounty targets, which contradicts the plan's stated reason for keeping the staff screens. The other confirmed items are low severity: facts F11 and F14 are wrong, three player-visible effects or inputs are not covered in the plan (waking a sleeper, combined filters, `#N` refused), one rare case can show a faction id, the bounty tests use only open bounties, and a spec check is waived without being listed. On login names, offlineCharacterName returns only Character.Name, and a test uses an account name that differs from the character name. No path showing the account name was found in the staged bounty screens.

### Charter Coverage

| Charter | Status | Notes |
| --- | --- | --- |
| ruleset-compliance | covered | Checked the plan against spec section 6a, the sleep rules and the verified facts. Produced the staff id, wake, F14, test-gap and sanity-check findings. Stage 3 completed. |
| intent-requirements | covered | Checked the plan's statements and decisions against the applied code. Produced the staff id, wake, test-gap, F14 and faction-wording findings. Stage 3 completed. |
| architecture-anti-sprawl | partial | Covered the reason-string coupling, staff table choice, name lookup and F14. The cost of the lookup could not be judged because internal/users is not staged. |
| hostile-generalist | partial | Covered staff id loss, filter parsing, leaderboard setup order and closed-bounty endings. LoadUser caching and side effects, and the full repo's tests, were out of reach because staging was truncated. |
| test-integrity | partial | The plan's bounty tests were read in full and their gaps confirmed. Tests could not be run, the fourteen deliberate breaks were not reproduced, and the runScreen helper was not found in staging. |
| product-ux-design | covered | Covered the bounty wording, id entry, filter feedback, sleeper behaviour and empty leaderboard. This was a source review only; nothing was seen on a phone. |

### Blind Spots

- Staging stopped at 500 files and dropped 506 prioritised test files, so claims about what the whole repo tests were limited to the plan's own files.
- internal/users and internal/bounties source is not staged, so LoadUser cost, caching and side effects, and the persistence of closed rows, were not checked.
- The tools were read-only. The test suite, lint, boot check and the plan's fourteen deliberate breaks were not run or reproduced.
- The runScreen test helper was not found in staging, so whether it checks line width is unknown.
- The phone layout, the s21-character.html drawing and the web client were not examined.

### Recommended Follow-ups

- Move offlineCharacterName into bountyTargetName and add a staff assertion with an offline player target.
- Correct F11 and F14, and decide whether the one-line RefreshConfig fix ships here or separately.
- State the wake effect in the button table, and change hands-on step 5 and Task 5 to test it properly.
- Extend the bounty command test with equal-reward, higher-reward and withdrawn bounties, and add a four-status table for bountyShowScreen.
- Read users.LoadUser and NewUserIndex in the full repo for disk reads and side effects.
- Add the sanity-check waiver to the decisions table.

## Dismissed Candidates

_None._
