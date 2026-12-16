# Skeptics' Council Review Report

## Run Metadata
- **Mode:** `car`
- **Target:** `diff:origin/master..HEAD`
- **Provider:** `claude`
- **Charters:** ruleset-compliance, intent-requirements, architecture-anti-sprawl, hostile-generalist, test-integrity, product-ux-design
- **Rules:** `docs/superpowers/plans/2026-12-16-follow-unification-f3b-followers-setting.md`, `docs/superpowers/specs/2026-12-14-follow-unification-design.md`
- **Target Kind:** `code`
- **Scope Tier:** `large`
- **Panel Cap:** 6
- **Matched Signals:** docs/, help text, migration, override, priority, secret, token, usage
- **Duration:** 7m 05s
- **Completed At:** `2026-12-16T22:48:39Z`
- **Summary:** 4 Findings (Actionable), 3 Concerns (Investigate), 2 Observations (Informational), 0 Dismissed

### Warnings
- stopped staging surrounding repo files: reached max_staged_files cap (500) before repo/internal/characters/actor_identity.go
- truncated 1 Stage 4 title(s) exceeding 120 runes

## Triage Summary

| ID | Tier | Severity | Confidence | Basis | Title | Location |
| --- | --- | --- | --- | --- | --- | --- |
| A-001 | Finding | medium | medium | verified_source | No new test asserts message categories, so rule N1 (CategorySystem only to the acting player) is unguarded | internal/usercommands/follow_setting_test.go; internal/hooks/companion_followers_off_test.go; internal/follow/setting.go:44,60,75,99 |
| A-002 | Finding | low | high | verified_source | Logout party-line test calls HandleLeave directly, so the registered PlayerDespawn listener chain is never tested | internal/hooks/companion_followers_off_test.go:153 (TestFollowersOff_ALeaderLogoutSendsThePartyLine) |
| A-003 | Finding | low | high | verified_source | Weak assertions: 'already OFF' wording, the no-op re-broadcast, and the silent mob refusal are not pinned | internal/usercommands/follow_setting_test.go TestFollowersSetting_OffOnAndBare (repeated-off block) and TestFollowersOff_AMobFollowIsRefusedSilently; internal/usercommands/set.go cmdSetFollowers already-branch |
| A-004 | Finding | low | medium | verified_source | PartyJoined sends a duplicate 'stay put' line to a joiner already held as the off leader's follow follower | internal/follow/setting.go:69-78 (PartyJoined); call site internal/usercommands/party.go:282 |
| A-005 | Concern | low | medium | target_text_only | tryCatchUp's followersOff gate looks unreachable, has a wrong 'loaded save' comment, and the guard only checks the call… | internal/follow/catchup.go:87-93; internal/guards/follow_fork_guard_test.go followersGateConsumers |
| A-006 | Concern | low | medium | verified_source | Newly promoted leader with a saved Followers-off setting is never told it now holds the whole party | internal/follow/setting.go:88-106 (PartyLeaderChanged) |
| A-007 | Concern | low | medium | target_text_only | No test covers companion flee or shadower stepping with Followers off, despite owner ruling (2) | internal/follow/step.go:106,118-119; internal/hooks/companion_followers_off_test.go; internal/guards/follow_fork_guard_test.go followersCompanionFaults |
| A-008 | Observation | low | medium | verified_source | A held follower who types `follow <leader>` sees 'already following' with no mention of Followers off | internal/follow/follow.go:317-346 |
| A-009 | Observation | low | medium | verified_source | Fork guard checks that PartyLeaderChanged is called, not that the old leader id was read before Leave | internal/guards/follow_fork_guard_test.go partyEngineFaults; internal/usercommands/party.go; internal/hooks/PlayerDespawn_HandleLeave.go; internal/follow/setting.go:89 |

## Findings (Actionable)

### A-001: No new test asserts message categories, so rule N1 (CategorySystem only to the acting player) is unguarded
- **Severity:** `medium` | **Confidence:** `medium` | **Evidence Basis:** `verified_source` | **Category:** `test-integrity / unverified invariant`
- **Location:** `internal/usercommands/follow_setting_test.go; internal/hooks/companion_followers_off_test.go; internal/follow/setting.go:44,60,75,99`
- **Verification Hint:** Grep 'Category' in repo/internal/usercommands/follow_setting_test.go and repo/internal/hooks/companion_followers_off_test.go. Then change setting.go:44 to CategorySystem and run go test ./internal/usercommands -run FollowersOff.
- **Finding:** The task asks for a rule N1 check. Every new F3b test compares only the drained text. None asserts the category (Group for party lines, Emote for follow lines, Refusal for refusals, System only for the acting player's reply). Changing any of these categories would leave all tests green.
- **Evidence:** setting.go sends with CategoryGroup (lines 44, 75, 99) and CategoryEmote (line 60), which I verified. A Stage 3 grep of 'Category' in staged *follow*_test.go files returned 0 matches.
- **Failure Scenario:** A refactor changes setting.go:44 to messaging.CategorySystem. Rule N1 is now violated for party members who did not act, and every FollowersOff test still passes.
- **Impact:** A category regression on the party, follow, or refusal lines would reach CI unnoticed. Today's code uses the correct categories.
- **Recommendation:** Add one table-driven test that reads the category of each queued message and asserts it. Use the existing drain helpers; do not add a new layer.
- **Source Findings:** `F-002 (test-integrity)`
- **Adjudication Rationale:** Test-integrity supported this finding and no one challenged it. The scope is the new test files, which are all staged, so truncation does not affect the absence claim. I lowered confidence to medium only because tests outside the staged set could assert categories.

### A-002: Logout party-line test calls HandleLeave directly, so the registered PlayerDespawn listener chain is never tested
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `test-integrity / spec compliance`
- **Location:** `internal/hooks/companion_followers_off_test.go:153 (TestFollowersOff_ALeaderLogoutSendsThePartyLine)`
- **Verification Hint:** Compare repo/internal/hooks/companion_followers_off_test.go:153 with repo/internal/hooks/companion_follow_test.go:877, and read docs/superpowers/plans/2026-12-16-follow-unification-f3b-followers-setting.md:787.
- **Finding:** TestFollowersOff_ALeaderLogoutSendsThePartyLine calls HandleLeave(events.PlayerDespawn{UserId: 1}) directly. The spec and plan Task 4 Step 2 require the logout site to be tested by dispatching PlayerDespawn through the registered listeners, as the precedent at companion_follow_test.go:877 does with events.DoListeners. Because the test skips listener registration and ordering, it cannot catch a regression in how HandleLeave is wired.
- **Evidence:** I grepped the staged test file. Its only dispatch is line 153, HandleLeave(events.PlayerDespawn{UserId: 1}), and it has no DoListeners call. The requirement is in rules/02 lines 672-673 and 856-859, and rules/01 line 787.
- **Failure Scenario:** Someone later unregisters HandleLeave from PlayerDespawn, or reorders it after a listener that clears the party. Real logouts then stop sending the Followers party line, and this test still passes.
- **Impact:** Players see nothing wrong today because the shipped wiring is correct. One written acceptance criterion is unmet, so a regression in listener wiring or order would go unnoticed.
- **Recommendation:** Register the listeners as the companion_follow_test.go:877 setup does, and dispatch events.DoListeners(events.PlayerDespawn{UserId: 1}) in place of the direct call.
- **Source Findings:** `F-005 (intent-requirements), F-006 (ruleset-compliance)`
- **Adjudication Rationale:** F-005 and F-006 report the same defect. All six Stage 3 reviewers agreed they share a root cause, and I confirmed the direct call by grep. The test fails to meet a stated spec requirement, so this is upheld as Tier 1 at low severity.

### A-003: Weak assertions: 'already OFF' wording, the no-op re-broadcast, and the silent mob refusal are not pinned
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `test-integrity / weak assertions`
- **Location:** `internal/usercommands/follow_setting_test.go TestFollowersSetting_OffOnAndBare (repeated-off block) and TestFollowersOff_AMobFollowIsRefusedSilently; internal/usercommands/set.go cmdSetFollowers already-branch`
- **Verification Hint:** Grep 'Followers are already' and 'is following you' in repo/internal/usercommands/follow_setting_test.go. Mutation check: hard-code ON in set.go cmdSetFollowers' already-branch, then run go test ./internal/usercommands -run TestFollowersSetting_OffOnAndBare. It still passes.
- **Finding:** TestFollowersSetting_OffOnAndBare checks only the substring 'Followers are already' after a repeated `set followers off`. That leaves owner ruling (1) ('Followers are already OFF.') unpinned. The already-ON path is never run, and the no-op runs with no party member or follower present, so a re-broadcast could not be detected. TestFollowersOff_AMobFollowIsRefusedSilently asserts only NotContains 'is following you'. A refusal line sent to the leader would still pass, so 'silently' is not actually checked.
- **Evidence:** Grep of the staged test file found only require.Contains(t, told[1], "Followers are already") for the no-op case, with no OFF or ON check. The mob test asserts only the absence of 'is following you'.
- **Failure Scenario:** Three edits would all pass the tests: (a) cmdSetFollowers' already-branch prints ON; (b) follow.FollowersSet(user) moves above the early return, so every repeated `set followers off` re-broadcasts to the party; (c) FollowMob starts sending followersRefusedLine to the leader.
- **Impact:** Owner ruling (1) and the rules on silent mob refusal and no line on no change have no regression guard. The shipped code behaves correctly today.
- **Recommendation:** Assert the exact line, or 'already' together with 'OFF' after stripping ANSI. Add the ON case. Run the no-op in a scene with a party member and a follower and assert neither gets a line. In the mob test, assert told[1] contains no "isn't taking followers" text, or is empty.
- **Source Findings:** `F-004 (hostile-generalist), F-007 (test-integrity)`
- **Adjudication Rationale:** Stage 3 agreed that the overlapping half of F-004 and F-007 has one root cause, and I merged them, keeping F-004's mob-silence half. I verified the weak assertions directly. The task explicitly asks whether each test could fail.

### A-004: PartyJoined sends a duplicate 'stay put' line to a joiner already held as the off leader's follow follower
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `verified_source` | **Category:** `correctness / messaging`
- **Location:** `internal/follow/setting.go:69-78 (PartyJoined); call site internal/usercommands/party.go:282`
- **Verification Hint:** Read repo/internal/follow/setting.go:69-78 and 53-62. Reproduce with startFollowing(cad,'aliceia'); setFollowers(t,1,'off'); partyCmd invite and accept, then count 'You stay put' lines read by player 3.
- **Finding:** PartyJoined checks only whether the leader has Followers off before sending FollowersOffPartyLine. It does not check whether the joiner already follows that leader by `follow`. Such a joiner was already held and already received followersOffFollowLine from FollowersSet. Their walking does not change at the join, yet they get the line again. This contradicts the task's rule that lines go only to those whose walking changed.
- **Evidence:** I verified setting.go:73-76 in the source: `if followersOff(Who{UserId: p.LeaderUserId}) { ... u.SendText(messaging.CategoryGroup, FollowersOffPartyLine) }`, with no check of kindOf or the follow link. FollowersSet (lines 53-62) had already sent the follow line to that follower.
- **Failure Scenario:** Cadwyn types follow aliceia. Alice types set followers off, and Cadwyn reads 'Aliceia has turned followers off. You stay put when they leave.' Alice then invites Cadwyn, Cadwyn accepts, and Cadwyn reads 'Your party leader has turned followers off. You stay put when they leave.' Cadwyn was held before the join and is still held after it.
- **Impact:** A duplicate status line that players can reach in normal play. Movement and state are unaffected.
- **Recommendation:** In PartyJoined, skip the line when the joiner already follows p.LeaderUserId by `follow`. Add one assertion for the follow, then off, then join order. The plan text at rules/01:82 should be amended with owner approval to match.
- **Source Findings:** `F-010 (hostile-generalist)`
- **Adjudication Rationale:** Three Stage 3 reviewers supported or extended this, and none rejected it. I confirmed in the source that no follow-link check exists. The code matches the literal plan row but breaks the spec principle the task asks reviewers to check.

## Concerns (Investigate)

### A-005: tryCatchUp's followersOff gate looks unreachable, has a wrong 'loaded save' comment, and the guard only checks the call…
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `redundant enforcement / guard checks wiring not behaviour`
- **Location:** `internal/follow/catchup.go:87-93; internal/guards/follow_fork_guard_test.go followersGateConsumers`
- **Verification Hint:** Read repo/internal/follow/catchup.go:10-14, 57-93 and repo/internal/follow/setting.go:28-36. Invert line 90 and run go test ./internal/usercommands ./internal/hooks ./internal/guards.
- **Finding:** catchup.go:87-93 re-checks followersOff in tryCatchUp. Its comment says 'a loaded save' can produce a record, but catchup.go:13 says the records are memory-only, and line 83 drops a record whenever the leader is offline. FollowersSet drops records at off (setting.go:35), and keepCatchUp keeps none under off (catchup.go:64). So the branch appears unreachable through shipped write paths. The fork guard lists tryCatchUp in followersGateConsumers and checks only that the call exists, so an inverted or no-op version would still pass, and the redundant third enforcement point is locked in.
- **Evidence:** Verified catchup.go:64-66, 82-93 and setting.go:34-36. The unreachability depends on FollowersOff having a single writer. The fork guard enforces that, but the workspace is truncated, so not every write path could be checked.
- **Failure Scenario:** A future F3c change to the catch-up rule updates keepCatchUp but misses tryCatchUp, so records are silently deleted. Or someone inverts the gate and no test fails.
- **Impact:** Maintenance cost only. Players are not affected in shipped play.
- **Recommendation:** Delete the gate and its comment, and remove "tryCatchUp" from followersGateConsumers. If a defensive check is kept, fix the comment.
- **Source Findings:** `F-008 (architecture-anti-sprawl), F-012 (test-integrity)`
- **Adjudication Rationale:** All reviewers agreed F-008 and F-012 share a root cause, and I merged them. This is a dead-code claim over a truncated workspace, so it is Tier 2 with target_text_only evidence.

### A-006: Newly promoted leader with a saved Followers-off setting is never told it now holds the whole party
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `verified_source` | **Category:** `product UX / discoverability`
- **Location:** `internal/follow/setting.go:88-106 (PartyLeaderChanged)`
- **Verification Hint:** repo/internal/follow/setting.go:88-106; docs/superpowers/plans/2026-12-16-follow-unification-f3b-followers-setting.md:82 and 766-767.
- **Finding:** PartyLeaderChanged skips the new leader, and no code at promotion tells them their own Followers setting is off. The setting persists with the character, so it can date from an earlier session. If both old and new leader are off, members get no line either. The party is stranded, and the only player who can fix it gets no hint.
- **Evidence:** setting.go:95 is `if uid == p.LeaderUserId || uid == oldLeaderId { continue }`, and nothing sends to p.LeaderUserId (verified). The plan (rules/01:82, 766-767) specifies that the new leader reads no line.
- **Failure Scenario:** Bob turned followers off last week. Alice logs out and HandleLeave promotes Bob, who reads only 'You are now the leader of the party.' Bob walks east, the party stays behind, and nothing explains why.
- **Impact:** Reachable at every leader-change site and confusing for players, but no data is lost. Frequency unknown.
- **Recommendation:** Raise this as an owner product question. If approved, send the new leader one line inside PartyLeaderChanged when their own setting is off. The owner must approve both the wording and the category, since rule N1 bars CategorySystem to a non-acting player.
- **Source Findings:** `F-001 (product-ux-design)`
- **Adjudication Rationale:** The behaviour is confirmed in the source. Two reviewers challenged it because it matches the approved plan, so it is a product gap, not an implementation defect. I demoted it to a Tier 2 concern and lowered severity from medium to low.

### A-007: No test covers companion flee or shadower stepping with Followers off, despite owner ruling (2)
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `test-integrity / missing coverage`
- **Location:** `internal/follow/step.go:106,118-119; internal/hooks/companion_followers_off_test.go; internal/guards/follow_fork_guard_test.go followersCompanionFaults`
- **Verification Hint:** Read repo/internal/follow/step.go:94-120 and list the test functions in repo/internal/hooks/companion_followers_off_test.go. The fleeFollowers file is not staged.
- **Finding:** The new companion tests cover walk, recall-carry, away catch-up and a refused step, but not flee. The shadow exemption at step.go:106 is not exercised with Followers off either. The guard's companion check parses only track.go, so a gate added to the CauseFlee branch in step.go, or removal of the KindShadow exemption, would pass both the guard and the staged tests.
- **Evidence:** step.go:118-119 routes CauseFlee to fleeFollowers outside the gated walk branch. fleeFollowers is declared in an unstaged file (workspace truncated at 500 files), so other flee tests may exist outside the staged set.
- **Failure Scenario:** A maintainer adds `if followersOff(mover) { break }` under CauseFlee. Companions then stop fleeing with an owner who has Followers off, breaking owner ruling (2), and no staged test or guard fails.
- **Impact:** Future-code risk only. Today the flee branch has no gate and the shadow exemption is present.
- **Recommendation:** Add one hooks test for companion flee under Followers off and one shadower step test. Alternatively, extend the existing guard's no-gate check to the flee helper.
- **Source Findings:** `F-003 (test-integrity)`
- **Adjudication Rationale:** This absence claim is made over a truncated workspace (Stage 3 test-integrity extension), so it belongs in Tier 2 with target_text_only evidence.

## Observations (Informational)

### A-008: A held follower who types `follow <leader>` sees 'already following' with no mention of Followers off
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `verified_source` | **Category:** `UX / error clarity`
- **Location:** `internal/follow/follow.go:317-346`
- **Verification Hint:** repo/internal/follow/follow.go:317-346; docs/superpowers/plans/2026-12-16-follow-unification-f3b-followers-setting.md:80.
- **Finding:** The alreadyFollows branch returns before the followersOff refusal, so a held follower never sees the reason they are stuck. The plan chose this order deliberately, and a mutation proof pins it.
- **Evidence:** rules/01:80 decision row and :638 mutation proof; follow.go alreadyFollows comes before the followersOff check.
- **Impact:** Possible player confusion. The link is kept, so nothing is lost.
- **Recommendation:** Raise with the owner. If approved, append the existing off clause through HideNames with follower sight.
- **Source Findings:** `F-011 (product-ux-design)`
- **Adjudication Rationale:** The intent-requirements reviewer showed this is a deliberate, approved design choice. It is kept only as a UX suggestion.

### A-009: Fork guard checks that PartyLeaderChanged is called, not that the old leader id was read before Leave
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `verified_source` | **Category:** `fragile coupling / guard granularity`
- **Location:** `internal/guards/follow_fork_guard_test.go partyEngineFaults; internal/usercommands/party.go; internal/hooks/PlayerDespawn_HandleLeave.go; internal/follow/setting.go:89`
- **Verification Hint:** repo/internal/follow/setting.go:88-91 and repo/internal/parties/parties.go Leave.
- **Finding:** Each leader-change site must read LeaderUserId before Leave and pass it to PartyLeaderChanged. The guard's partyEngineFaults flags only a function that changes the party and lacks the call. If a site reads LeaderUserId after Leave, PartyLeaderChanged silently returns early at setting.go:89, and the guard does not catch it.
- **Evidence:** Verified setting.go:89, `p.LeaderUserId == oldLeaderId` returns early. All current sites pass the correct id.
- **Impact:** Future-code risk only. No shipped site is wrong.
- **Recommendation:** Document in the guard's doc comment that it checks only that the call exists. Changing the Leave signature touches every caller and is optional.
- **Source Findings:** `F-009 (architecture-anti-sprawl)`
- **Adjudication Rationale:** Reviewers supported this but it has no shipped failure path. Stage 3 noted that the Leave-signature fix is risky, so I kept it as an informational Tier 3 observation.

## Coverage & Blind-Spot Audit

**Overall Assessment:** F3b looks functionally correct in the staged source. The gates, the categories in setting.go and the leader-change logic match the plan. Upheld issues are mostly test-integrity gaps (logout dispatch, weak assertions, no category checks) plus one real duplicate-line defect in PartyJoined. No critical or high-severity defects were found.

### Charter Coverage

| Charter | Status | Notes |
| --- | --- | --- |
| ruleset-compliance | covered | Logout-through-listener spec requirement checked (F-006). Duplicates in Stage 3 were merged. |
| intent-requirements | covered | Owner rulings (1) and (2), and the 'only those whose walking changed' principle, were checked (F-005, F-010 challenge context, F-001/F-011 challenges). |
| architecture-anti-sprawl | covered | Redundant tryCatchUp gate (F-008) and guard granularity (F-009) were examined. |
| hostile-generalist | covered | Weak assertions (F-004) and duplicate join line (F-010) were found and confirmed. |
| test-integrity | covered | Category assertions (F-002), flee/shadow coverage (F-003), no-op assertions (F-007) and the gate test (F-012) were reviewed. |
| product-ux-design | partial | Leader promotion feedback (F-001) and the already-following reply (F-011) were reviewed. Help template wording (follow/party/set templates) was not explicitly examined. |

### Blind Spots

- The workspace was truncated at 500 files, so fleeFollowers, hooks.go listener registration and other follow-package files were unstaged.
- Help templates for follow, party and set were staged, but no reviewer checked that their text matches the owner-approved wording.
- No reviewer ran the tests or the mutation probes; mutation claims are reasoned from the source.

### Recommended Follow-ups

- Run go test ./internal/usercommands ./internal/hooks ./internal/guards with the cited mutations to confirm the weak-test claims.
- Ask the owner whether a newly promoted leader with Followers off should get a notice, and in which category.
- Review the help/*.template files for followers wording against the owner rulings.

## Dismissed Candidates

_None._
