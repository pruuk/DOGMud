# DOGMud Combat System Context

## Overview

The DOGMud combat system provides comprehensive turn-based combat mechanics with support for player vs player, player vs mob, and mob vs mob encounters. It features skill-based damage calculations, layered defenses (dodge/parry/block), dual wielding, critical hits, special combat moves with knockdown mechanics, prone condition system, backstab mechanics, pet participation, alignment-based consequences, and detailed combat messaging.

**DOGMud Differences from upstream GoMud:**
- Combat uses skill ranks (weapon-combat, unarmed-combat, ranged-combat) instead of character Level
- No Level-based combat formulas — all calculations use stats and skills
- Weapon-aware skill routing: melee → weapon-combat, bows → ranged-combat, fists → unarmed-combat
- Stat names: Dexterity (was Speed), Perception (was Smarts), Willpower (was Mysticism)
- Layered defense system with stamina costs (dodge/parry/block)
- Prone condition with combat modifiers and stat-based recovery
- Special combat moves (bash/trip/kick) with shared cooldowns
- Target switching mid-combat

## Architecture

The combat system is built around several key components:

### Core Components

**Combat Resolution Engine:**
- Turn-based combat with dexterity-based attack frequency
- Multi-attack system based on dexterity differentials
- Weapon-based damage calculations with species bonuses
- Defense reduction and damage mitigation
- Critical hit system with condition effects

**Attack Result System:**
- Comprehensive result tracking for damage, hits, and effects
- Multi-target messaging system for attacker, defender, and rooms
- Round combat never crosses rooms: a target in another room is released
  before any line is drawn, so swing and wait lines are same-room only (#541)
- Condition application tracking for combat effects

**Combat Calculations (`calculations.go`):**
- Hit chance calculations based on dexterity statistics
- Critical hit probability based on stats and combat skill ranks
- Damage reduction through defense statistics
- Power ranking system for combat assessment
- Alignment change calculations for PvP consequences

## Combat Skill Resolution

### Weapon-Aware Skill Routing
```go
// GetCombatSkillTag() selects the appropriate DOG combat skill:
// - Equipped ranged weapon (bow/crossbow) → ranged-combat
// - Equipped melee weapon (sword/axe/etc.) → weapon-combat
// - No weapon or claws → unarmed-combat

// GetCombatSkillLevel() returns the rank of the appropriate skill:
// 1. Try the weapon-appropriate DOG skill
// 2. Fall back to legacy Brawling skill
// 3. Minimum return: 1
```

### Combat Types
- Player vs Mob combat with damage tracking
- Player vs Player combat with alignment consequences
- Mob vs Player combat with AI integration
- Mob vs Mob combat with charm attribution

### Natural-Attack Subtype Resolution

One function holds the weapon-type rule (#541 slice 2):
`AttackSubtype(char)` (`combat_helpers.go`) returns the main-hand weapon's
subtype, else the species' `NaturalAttack` (via `species.GetSpecies`), else
`items.Unarmed`. `buildWeaponSetup` asks the same rule per weapon slot through
`attackSubtypeWith(char, weapon)`, so an empty off-hand on an armed wolf still
bites. `GetWaitMessages` draws its wait pool and hit band from
`AttackSubtype`, and the "too entangled to defend" lines take their category
from it, so a creature waits and swings with the same thing. The natural
subtypes are `bite`, `claws`, `slam`, `gore`, `sting`, `siphon`, `trample`,
`lash`, `blast`, `maul` and `pounce`. An equipped weapon's own `Subtype` always takes
precedence. This is what makes non-human mobs' basic attacks and wait rounds
read as bites or claws instead of punches.

**Engage lines (#541 slice 2, owner ruling A).** The moment an attack
command starts a fight is one coordinated draw from the attacker's
`prepare` pool: `EngageMessages(attacker, defender, attackerType,
defenderType)` (`engage_messages.go`) returns `EngageLines` (actor, actee
and observer line plus the hit band from `CategoryForWeaponSubtype`). The
pool comes from `AttackSubtype` directly, never `meleeDisplaySubtype`, so a
bow user squares up with `shooting.yaml`'s own prepare lines. It does not
call `IncrementAttackCount`. `EngageLineFor(sight, authored, plain, names)`
is what a participant reads (owner ruling D2): the authored line only at
`messaging.SightFull`, otherwise the plain hand-written line with the other
party's name hidden by `messaging.HideNames`, because an authored line names
the weapon. An empty authored line (store not loaded, as in command tests)
also falls back to the plain line. The callers are the attack commands
(`usercommands/attack.go`, `mobcommands/attack.go`); they send the observer
line through `Room.SendTextVisualHidingNames`, falling back to the plain
room line when it is empty, and keep their `engaged`, `!isSneaking` and
`alreadyFighting` double-announce gates. The token map is shared with
`GetWaitMessages` through `preAttackTokens` (`combat.go`).

**What was retired with it (#541 slice 2).** The `separate` split (the
cross-room blow) left the store, its type, its decoder and both render
branches: round combat releases a target in another room before any line is
drawn, so it could never render. Every combat-message file now has one
`together` pool per intensity. `shooting.yaml` keeps only `prepare` and
`wait`, because `items.MeleeSwingNarratedAs` makes a Shooting swing borrow
Bludgeoning's lines (see "Bludgeon narration" and "Combat Messaging System" below).

**The slam split (#541).** `trample` (horse), `lash` (slime, fungal colony)
and `blast` (the water, air, fire, magma, sand, storm and ice elementals)
were split off `slam`, which keeps the earth elemental and automaton.
`CategoryForWeaponSubtype` (`attackresult.go`) renders `trample` and `lash`
in `CategoryHitBlunt` with `slam`, and `blast` in `CategoryHitCaster` with
`siphon` and the caster weapons. All three keep their own vocabulary in
`meleeDisplaySubtype` (no bludgeon swap). `attackresult_slam_split_test.go`
pins the bands; `slam_split_render_test.go` proves a slime, a horse, a sand
elemental and an automaton each render from their own file. The groups and
how to choose a type: `internal/species/context.md`.

**Maul and pounce as default attacks (#541 slice 2, owner ruling D).**
Bears (`natural_attack: maul`) swing from `maul.yaml` and cats
(`natural_attack: pounce`) from `pounce.yaml` in ordinary combat.
`CategoryForWeaponSubtype` puts both in `CategoryHitNaturalSharp` with
`claws`, and `meleeDisplaySubtype` leaves them their own vocabulary.
`maul_pounce_render_test.go` proves a bear and a cat each render from their
own file.

## Key Features

### Advanced Combat Mechanics
- Dexterity-based multiple attacks per round
- Dual wielding with skill-based penalties
- Surprise attack: one contested opening strike per engagement (U10d)
- Pet participation in combat (20% chance)

### Hit Calculation System
```go
// Hit chance based on dexterity statistics
// hitChance = 30 + (attackDex / (attackDex + defendDex)) * 70
// Clamped between 5% and 95%
```

### Critical Hit System
```go
// Critical hit probability uses combat skill ranks, not Level
// Base crit chance modified by:
// - Strength + Dexterity stats
// - Combat skill rank differential
// - Accuracy condition (doubles crit chance)
// - Blink condition on target (halves crit chance)
// - Grapple position: `c.IsController()` + IsStandingGrapple -0.2, IsGroundGrapple -0.4 (chunk 4b R1)
// - U10d surprise opening strike: crits on a clean contest win, ONE swing
```

Crit damage is `CritDamageBase + CritDamagePerSkill x min(rank, CritDamageRankCap)`
(`CritDamageMultiplier`; a cap of 0 means no cap). Skill ranks in score
formulas go through `configs.WeightedSkill`, never `SkillWeight` directly.

### Dual Wielding
- Skill level 2: 50% chance to use both weapons
- Skill level 3+: Always dual wield
- Claws (natural weapons): Always dual wield
- An empty hand is not a wielded weapon (owner ruling 2026-11-01). The penalty
  is due only when `wieldedWeaponCount` finds two or more real weapons in the
  round's plan, players and mobs alike. Fist and claw items count with empty
  hands, as they do in `Character.ParryCapableArmCount`. A shield, a disabled
  slot and a hand blocked by a two-hander are not in the plan and never count.
  `empty_hand_not_dual_wielding_test.go` holds the ruling and its guards.
- A weapon beside an empty hand still swings the free-hand fist (`a0c23c7ef`), at
  no penalty. That fist keeps the off-hand swing-count modifier in
  `calcSwingCount`, which is a separate rule keyed on `isOffhand`.
- Hit penalty, subtracted from the attack score: continuous scale in
  `Balance.DualWieldPenalty*`, shipped 50 at skill 0 down to 10 at skill 50
  - Formula: `penalty = Base - (weapon-combat rank / RankDivisor) * Reduction`
  - Floor: `DualWieldPenaltyFloor`, shipped 10
- Past the off hand: `DualWieldPenaltyPerExtraArm`, shipped `+20` for the third
  planned swing and `+40` for the fourth. Real weapons plan first, so an empty
  hand never moves a weapon's slot. With two real weapons held, every swing in
  the round pays, a fist from an empty extra arm included.

## Stage 7.5: Tactical Combat Enhancements

### Layered Defense System (Best-of-All)
Combat defense uses a best-of-all system where ALL available defenses are
rolled and the one that won by the widest margin is selected. This replaced
the old sequential short-circuit approach. Benefits: every defense type gets
fair representation in combat text, and having multiple defense types is
always better (wider net).

**Defense Types:**
1. **Dodge** - Unarmed Combat + Dexterity, dearest to mount, always available
   - Reduced by heavy armor and encumbrance
   - -50% effectiveness when prone
2. **Parry** - Weapon Combat + weapon parry rating, cheapest, requires weapon
   - Two-handed weapons get bonus to parry
   - Can parry with either hand when dual wielding
   - -30% effectiveness when prone
3. **Block** - Weapon Combat + shield block rating, requires shield
   - Highly effective; priced between parry and dodge
   - -20% effectiveness when prone (shield still works from ground)

**Defense Floor:** `ContestFloor` (0.125) is symmetric and lives inside
`RunContest`, so a massively outclassed defender still saves at the floor rate
and a massively outclassing attacker is still stopped at the same rate. U6 Task
8 deleted the old melee-only `MinDefenseChance` / `MinAttackHitChance` pair;
they were applied after crit resolution had already returned, so the attack
floor was only ever evaluated on the swings a defence crit did not consume.

**Defence Costs:**
- Only the winning defense (best margin) costs anything — losing defenses are free
- Every eligible defence is quoted without mutation. Its candidate score
  includes the governing skill only when that quote is affordable. The contest
  winner alone commits with `CostPartial`; a short winner pays what remains and
  resolves without only that governing-skill term.
- Defence costs are one config formula, not per-defence Go arithmetic. U7 Task 6
  deleted `GetDefenseStaminaCost` and the three per-defence base knobs
  (`DodgeBaseStaminaCost` / `ParryBaseStaminaCost` / `BlockBaseStaminaCost`)
  with it. Quote composition applies the configured base, physical encumbrance,
  inverse governing skill, and defence modifier while preserving fractional
  carry.
- Dodge, parry, and block use Stamina. Quell and defy use Conviction and are
  non-physical, so encumbrance does not enter those quotes.
- `ResourceMultiplier` is attack-side only. It does NOT penalise defence today —
  shortage instead removes only the selected defence's governing skill term.

**Implementation:**
- `runBestOfAllDefense()` in `combat_helpers.go` builds each defense's score and
  delegates the rolling and selection to `RunContest` (U1, floored in U6). It no
  longer rolls anything itself.
- `resolveDefenseOutcome()` processes the best result. Order is fumbles →
  winner (already decided, and already floored, by `RunContest`) → crit →
  normal outcome. Crit fires only for the side that WON, and never on a floored
  outcome, whose margin is the ±1 sentinel rather than a real one.
- Defence narration runs once per swing, after the crit floors, in
  `narrateDefenceOutcome` (called from `resolveDefenseOutcomeWithFloors`, which
  `resolveDefenseOutcome` wraps with the configured floors). A defensive crit
  sends one line to each audience and the swing loop then skips
  `buildAttackMessages`, so no miss-pool line follows it; a deflection sends
  the room line only. A defensive crit still rolls the feint it rolled when
  `buildAttackMessages` narrated it (U6 Task 14): the swing loop passes a
  `swingFeint` (the swinging weapon's skill, subtype, roles, opener flag),
  and a feint's lines (`sendFeintLines`) stand in for the defence lines, so
  it is still one line per audience. Tests that need narration without a
  random floor promotion or feint call
  `resolveDefenseOutcomeWithFloors(..., 0, 0, nil)`.
- One floor, `ContestFloor`, applied once inside `RunContest`. There is no
  second post-crit floor any more.
- Defense crit detection (z > 2.0): parry crit → disarm, dodge crit → grapple opportunity

### Attack rounds are planned and admitted before resolution (U8 Task 8)

`resolveCombatRound` is the shared player/mob path. It builds an `attackPlan`
containing prepared weapon setups and each weapon's swing count, quotes the
aggregate `totalSwings`, commits once, and only then calls `calculateCombat`.
The calculator consumes that snapshot and never rebuilds weapons, recalculates
swings, or charges the attacker.

```go
plan := buildAttackPlan(sourceChar, targetChar)
costResult := ChargeAttackCost(sourceChar, plan.totalSwings)
ctx.omitAttackSkill = costResult.Short()
attackResult := calculateCombat(sourceChar, targetChar, sourceType, targetType, plan, ctx)
```

`ChargeAttackCost(attacker *characters.Character, swings int)
characters.CostCommitResult` is a thin raw-request admission wrapper. It quotes
`ActionAttack` against `PoolStamina` with `AttackBaseStaminaCost`,
`AttackCostModifier`, and `Units: swings`; `QuoteActionCost` owns registry,
encumbrance, equipped-skill and multiplier composition. It then commits once
with `CostPartial`. Never pass a composed per-swing value back as `Base`.

Points that bite:

- **Every planned swing is attempted, even on a short commit.** `SwingsThrown`
  counts swings THROWN, not swings that landed. It is
  incremented in `calculateCombat` before resolution and outside the per-swing
  flag reset, and it accumulates across every weapon in the round because
  `attackResult` outlives the weapon loop. A missed swing is effort spent.
- **The skill rank comes from `GetCombatSkillLevel`**, which picks the skill
  matching the EQUIPPED weapon (weapon / unarmed / ranged combat), not the
  registry's nominal `skills.WeaponCombat`. An unarmed brawler's practice
  discounts their swings. It returns a minimum of 1, so a fresh character lands
  on the rank-1 multiplier rather than the rank-0 one.
- **A nil attacker or a non-positive swing count is no-charge and not short.**
  `Short()` is true only for `CostPartiallyPaid`; the unpaid whole portion is
  written off, so there is no debt on the next round and Stamina never goes
  negative.
- **A short commit omits only the equipped combat-skill addend from the hit
  score.** Skill-driven swing planning was already snapshotted and damage still
  uses its skill multiplier. Crit/fumble, mitigation, contest floors, resource
  multipliers, and progression hooks are unchanged. The Stamina hit multiplier
  deliberately sees the post-commit pool.
- **Only player sources receive the private shortage explanation**, exactly
  once per combat round. Mobs use the same admission and resolution mechanics
  without receiving that player-facing message. On the melee path
  `sendDefenceShortageOnce` sends it on the winning defence's category
  (`CategoryForDefenseVerb`), marked `TaggedMessage.AlwaysShow` so the hooks
  verbosity drain delivers it at Light and Medium as it did on
  `CategorySystem`, and dedupes on any of Dodge, Parry or Block; the
  channel paths send `ChannelDefenceShortageText` on the category of the
  defence triad beside it (M7 slice 4, #371).
- **This replaced a once-per-round `DeductAttackStamina` call** in each of the
  four wrappers. A twelve-swing build attacked twelve times for the price of one
  while the defender paid on every incoming swing, which is the single largest
  reason offence was effectively free next to defence.
- The returned `CostCommitResult` must reach `resolveCombatRound`; dropping it
  would silently restore the equipped skill on partially paid attacks.

### Defence sets are a property of the attack (M4b-2, formerly U6 Task 11)

The table itself lives in `internal/combatvocab` (`EligibleDefences(Attack)
([]Defence, bool)`), keyed on the `(AttackType, DamageType)` pair, not on a
single flattened channel string:

| Pair | Defences | N |
|---|---|---|
| `Melee` (physical) | dodge, parry, block | 3 |
| `Ranged` (physical) | dodge, block | 2 |
| `Thrown` (physical) | dodge, block | 2 |
| `Spell` + physical | dodge, block | 2 |
| `Spell` + mental | **quell** | 1 |
| `Spell` + social | **defy** | 1 |
| `Rhetoric` (social) | **defy** | 1 |
| `None` + non_harm | (none — uncontested) | 0 |

Adding a defence to a pairing is one row in `combatvocab`'s eligibility table
and nothing else. Parry is deliberately excluded from ranged, thrown and
physical spells — you cannot parry a bolt. Dodge is REUSED for physical
spells; there is no separate physical-spell defence. A pair the table does not
know returns `ok == false`; `combat.DefenceEntriesFor` logs it and resolves
uncontested rather than defaulting to the melee set.

**quell and defy are NEW player-facing verbs** (chosen 2026-08-13; both were
previously called "resist", which collided). `combatvocab.DefenceQuell` scores
`Willpower + spellcasting × SkillWeight` and answers a mental spell;
`combatvocab.DefenceDefy` scores `Willpower + rhetoric × SkillWeight` and answers
a social attack. **Both cost CONVICTION, not stamina** — grepping for a stamina
cost finds nothing and proves nothing.

A set of size one is still a contest, not a different mechanism. That
unification is what let `avoidance.go` be deleted in Task 12.

**Wired everywhere since U6b Task 2, through `DefenceEntriesFor`.** The bare
table is no longer consumed directly by any resolver. `DefenceEntriesFor(
shape combatvocab.Attack, defender, opts)` (`defence_sets.go`) intersects
`combatvocab.EligibleDefences(shape)` with the defender's equipment gate —
`equipmentGatedMeleeDefences`, the only surviving copy of the deleted
`characters.GetDefenseSequence` — and is THE defence-set name builder for
every attack. `ResolveChannelAttack` (`defence_multiplier.go`) calls it for
ranged, thrown, every spell pairing and rhetoric; melee's `calculateCombat`
calls it for `combatvocab.Melee(TargetSingle)` and keeps its own scoring loop
(`runBestOfAllDefense`) over the names it returns. Editing a row in
`combatvocab`'s table now reaches every consumer of that pairing, subject to
the equipment gate (dodge, quell and defy are ungated; parry and block are
equipment-gated).

The checklist below predates that flip. Quell and defy are still absent from
melee's row, so the melee-pipeline items below stay latent rather than live —
but wiring them in is now a one-row edit plus the knobs each item names, not a
second pipeline.

**Every consumer downstream of a defence name was written against a CLOSED
three-way set.** All of them are `switch`/map/`==` over a string-family type, so
a `"quell"` or `"defy"` value falls through silently — **not one of these is a
compile error**. Audited 2026-08-15; Task 12 status against each, worst first.

1. **Defender progression.** **FIXED.** `combat.AwardDefenceProgression`
   (`defence_multiplier.go`) is now THE per-defence mapping for all five, and
   both `ResolveChannelAttack` and `hooks.processDefenderProgression` call it
   rather than each carrying a switch. Note the stat change on the spell row:
   the deleted `TrySpellDeflection` awarded **perception**, because perception
   was what it contested; quell contests **willpower**, so willpower is what it
   trains. Losing perception as a spell-defence stat is the intended outcome of
   the unification, not a cost of it.

   **U9** split the skill/stat mapping out into its own function,
   `DefenceSkillAndStat(defenceType string) (skill, stat string)`, which
   `AwardDefenceProgression` now calls rather than carrying the switch itself.
   `awardChannelDefenceBonus` (also `defence_multiplier.go`) reads the SAME
   function to fill a `progression.Outcome` for the crit/fumble bonus tier --
   see "Contest core" below. Parry's second stat (strength, alongside
   dexterity) is deliberately NOT in `DefenceSkillAndStat`'s single return;
   `AwardDefenceProgression` adds it as a special case afterward, preserved
   verbatim from pre-U9 behaviour. An unrecognised defence returns two empty
   strings from `DefenceSkillAndStat` rather than guessing -- passing an empty
   skill on is not inert, `CheckSkillProgression("")` still takes the roll.

   **U10b-1 Task 9** gave `AwardDefenceProgression` the OUTCOME (`won bool`,
   Task 8) and then made both callers pass the real one, so a LOST defence is
   awarded at `Balance.ProgressionFailureFraction` instead of nothing (melee) or
   full weight (channel). Three things follow that a reader of either call site
   needs.

   The channel predicate is `!res.Success && !side.ForceCrit`, never bare
   `!res.Success`: `contest.Result.Success` means the ATTACKER won, and
   `ForceCrit` forces the attack win even when the defence took the margin.
   `out.Defended` is not assigned until well after the award and cannot be used.

   **The two paths still disagree on FUMBLES, and that divergence is OPEN.**
   Melee treats a fumble as absolute: all three fumble branches in
   `resolveDefenseOutcomeInner` return before `attackWon` is computed, so a
   fumbled swing is a loss for the defence whatever the margin said. The channel
   seam has no fumble branch before its award, so the same situation (attacker
   fumbles, defence takes the margin) is paid there as a WIN. Do not "fix" it
   inside U10b-1: which reading is right is a resolution question and belongs to
   **U10b-1b**. Blast radius is roughly the 2.3% attacker-fumble rate, and both
   paths are a gain over pre-U10b-1, which paid such a swing nothing.

   Melee no longer keys on `AttackResult.DefenseUsed`. It reads
   `AttackResult.SwingDefences` -- one entry per CONTESTED swing carrying the
   defence that rolled best (`contest.Result.Winner`, populated win or lose),
   that roll, and whether the defence won -- and `hooks.processDefenderProgression`
   picks ONE with `progression.BestOf`. Three defence records on `AttackResult`
   now mean three different things: `DefenseUsed` is a defence that WON (and is
   round-scoped, not per-swing), `DefenseAttempts` is everything TRIED, and
   `SwingDefences` is the per-swing best ROLL. Consequences: an uncontested
   round awards nothing, and the round's single award replaces the old
   once-per-winning-defence-type loop, which is a cut for a shielded defender
   (parry and block both train weapon-combat) and a gain for a defender with one
   defence.

   **The ATTACKER side mirrors this, through `WeaponHitInfo.BestRoll`.** Each
   entry in `AttackResult.WeaponHits` carries the highest attack roll that
   weapon threw across the round (`contest.Result.AttackRoll.Value` from its
   best swing), and `hooks.attackerCandidates` keys candidates by SKILL rather
   than by weapon, OR-aggregating `CleanHit` across a skill's weapons. So two
   fists are one candidate, and `hooks.processAttackerProgression` awards the
   round's single event to whichever SKILL rolled best. Selecting on a roll that
   ACTUALLY HAPPENED is the point: re-rolling with `characters.CandidateFor`
   would stack a second randomness source on top of the roll that already
   decided the swing. `BestRoll` is always populated, because `contest.Run`
   rolls the attack before it looks at any defence, so an uncontested swing
   carries a real roll too.

   ⚠️ What `BestRoll` canNOT do is discriminate between two different SKILLS on
   their own merits. `calcAttackScore` takes its skill term from
   `characters.GetCombatSkillLevel`, which resolves the MAIN-HAND weapon's tag
   for every entry in the plan, so an offhand fist rolls on a score built from
   WEAPON-combat's rank. The fix is a **U10b-1b** item. Until then the two hands
   are effectively iid, which is what lets the offhand fist take the round's
   award about two rounds in three (4 fist swings against a longsword's 2, so
   the overall maximum falls in the fist's draws 4 times in 6). That share is
   load-bearing for the multipliers solved in
   `tools/balance/u10b1_solve_v4.py`, and it is the line to re-derive when each
   hand starts rolling its own skill.
2. **`sendDefenseMessages` progresses the WRONG skill and prints broken
   grammar.** **FIXED defensively, still unreachable.** Its switch
   (`combat_helpers.go`) can still leave `skillToProgress` and `defenseVerb`
   empty for an unmatched defence, but both are now guarded: the progression
   call is skipped rather than rolling `TrackSkillUse("")` and banner-ing a
   nameless levelup, and the verb falls back to `"counter"` rather than
   formatting `"Grimwald s your attack!"`. `itemsDefencePool` deliberately still
   falls through to the zero value, which `items.RenderDefenseMessage` (M4c;
   the melee path's sole banding call since the deletion of
   `items.GetDefenseMessage`) already handles by returning an empty set.
3. **The cost path is stamina-only.** **FIXED.**
   `Character.QuoteDefenseCost` maps every recognized defence to its registry
   action, pool, base, and modifier in one raw request. Both melee and channel
   resolvers commit only the winner with `CostPartial`, so the old stamina-only
   direct-charge shape survives nowhere.
   `GetDefenseStaminaCost` — the stamina-only function that returned 0 for quell
   and defy, which is the trap the pair replaces — was DELETED in U7 Task 6.
4. **Analytics and the admin dashboard lose the swing entirely.** **DEFERRED,
   and not currently reachable.** `analytics.go` is fed from
   `AttackResult.SwingEvents`, which only the melee pipeline populates;
   `ResolveChannelAttack` does not build an `AttackResult` at all. So spell and
   social defences are invisible to `combatstats` — which was equally true of
   `TrySpellDeflection` and `TryStoicResolve`, so this is not a regression. It
   becomes live the moment quell or defy is wired into melee.
5. **Effectiveness knobs: FIXED. Positional knobs: DEFERRED.** Both melee and
   channel candidate builders apply all five configured values through the
   centralized `defenceEffectiveness` mapping. The prone / clinch / grounded switches in
   `runBestOfAllDefense` were converted from bare string literals to the
   `characters.Defense*` constants, but still have no quell/defy arms: giving
   them one needs `ProneQuellPenalty` and five more knobs that do not exist, and
   the defences do not run through that function anyway. Disclosed in a comment
   at the switch.
6. **A quell/defy defensive crit now answers back.** **FIXED by the U6b
   counter tier (Tasks 10/11).** `AttackResult` still declares only
   `ParryCritDetected` / `DodgeCritDetected` / `BlockCritDetected`, and
   `applyCritEffects` (riposte / sweep / shield slam) remains melee-only —
   but a channel defensive crit is no longer inert: `ResolveChannelAttack`
   returns a 0.0 multiplier (full negation) and its callers fire
   `ExecuteCounter` (or the defy counter-taunt in `internal/actions`), so
   every channel's decisive defence earns its answering move; since the
   counters slice, every defy crit takes the counter-taunt path, area and
   multi attacks earn no counter, and the pool is the winning defence's.
   See `counter.go` in the file table.
7. **The message enum now recognizes all five defences.** `items.DefencePool`
   (renamed from `items.DefenseType` in M4b-2; it is a store key, not a defence
   type) includes quell and defy so channel outcomes can select their data
   pools. `combat.DefenseType`, the old three-valued melee `AttackResult` enum,
   is DELETED (M4b-2): every defence name, melee's `AttackResult.DefenseUsed`
   included, is `combatvocab.Defence`, declared once in `internal/combatvocab`.
   Channel resolution returns `ChannelDefenceResult`, whose defence field is
   named `Defence` (not `DefenceType`), also `combatvocab.Defence`.
8. **`PowerScore` averages three defences.** **DEFERRED.** `calculations.go`
   computes `(dodge + parry + block) / 3.0`, under-weighting a character built on
   mental or social defence (feeds `modules/leaderboards`).
9. **`CategoryForDefenseVerb` falls back to `CategoryDodge`.** **DEFERRED.** Not
   a one-line fix: `internal/messaging` has no `CategoryQuell` / `CategoryDefy`,
   and `ansi-aliases.yaml` has no colour keys for them. Unreachable today for the
   same reason as 4 and 6.
10. **`DriftFromCombat("trickster", ...)`** (`NewRound_DoCombat_unified.go`)
    tests `DefenseUsed == combatvocab.DefenceDodge || == combatvocab.DefenceParry`
    by literal, so quell and defy never signal "evaded a blow". **DEFERRED**;
    flavour only, and unreachable today.

U8 closed the non-physical content gap with `quell.yaml` and `defy.yaml` under
`_datafiles/world/dogmud/defense-messages/`. `RenderChannelDefenceMessages`
consumes the exact `ChannelDefenceResult` returned by resolution, suppresses
attack wins, and delegates coordinated band/index/token selection to
`items.RenderDefenseMessage`. Spell and social callers deliver that one triad
through their existing audience and visibility routes. Callers supply
actor-aware, display-ready `ChannelDefenceIdentities`, including duplicate-mob
indices, so neutral pool tokens work for every player/mob orientation and the
central visibility pipeline can anonymize them. Broader combat-message
unification remains deferred.

### `ResolveChannelAttack` — the channel attack resolver (U6 Task 12, U6b)

Named `ResolveChannelDefence` until U6b Task 4 widened it into THE seam for
every non-melee attack (ranged, thrown, every spell pairing, rhetoric, and all
16 special moves via `ExecuteSkillMove`). Since M4b-2 the channel/side
parameter is a `combatvocab.Attack` value (field name `shape` — `Attack` is
already taken by `AttackSide` on `SkillMoveParams`), not the old flattened
single-string enum it replaced.

```go
func ResolveChannelAttack(room messaging.RoomVisibility, shape combatvocab.Attack, side AttackSide, attacker, defender *characters.Character) ChannelDefenceResult
func RenderChannelDefenceMessages(out ChannelDefenceResult, identities ChannelDefenceIdentities, attack string, indexOverride ...int) items.DefenseMessageTriad
func AwardDefenceProgression(c *characters.Character, userId int, defenceType string, won bool)

// U9: THE skill/stat mapping for all five defences. AwardDefenceProgression
// and the channel crit/fumble bonus tier both read it so the mapping exists
// once. An unrecognised defence returns two empty strings.
func DefenceSkillAndStat(defenceType string) (skill, stat string)
```

**The attack score is caller-supplied via `AttackSide`** (U6b Task 4), which
replaced the deleted internal `ChannelAttackScore` helper (it hardcoded
Willpower + spellcasting / Charisma + rhetoric and returned 0 for melee and
ranged). Callers state `Stat`/`StatName`, `Skill`, the RAW `SkillRank` (the
seam applies `SkillWeight` inside `AttackSide.score()`), a situational `Mult`
(0 reads as unset, 1.0), and `ForceCrit` (the sleeping-victim auto-crit).
Progression and cost read the same fields, so the score and the events cannot
drift apart.

**The room (lighting plan 5b)** is the first parameter. Inside the defence
loop every entry's score is multiplied by `SituationalDefenceMult(defender,
room, shape)`, the defender-side sight row, after the per-defence prone
penalties. The attacker's sight row is NOT applied here; it rides
`AttackSide.Mult` through `SituationalAttackMult`. A nil room is unity. A
caller holding a `*rooms.Room` it has not nil-checked passes it through
`SightRoom`, because a typed-nil `*rooms.Room` in the interface would panic on
`LightLevel`. `ExecuteSkillMove` threads `SkillMoveParams.Room` into the seam.

`ResolveChannelAttack` runs ONE opposed contest and returns the canonical
structured outcome. Damage consumers read `DamageMultiplier`; narration reads
`Defended`, `DefensiveCrit`, `NormalizedDefenceMargin`, and `Defence` from
that same result. It does not reroll or infer a second outcome. The multiplier
is `1.0` when the attack wins, `0.0` on a defensive crit, and between `0.0` and
`0.5` on an ordinary defensive win, off the same `DefenceMitigation` curve
melee uses.

It replaces `TrySpellDeflection` and `TryStoicResolve`, which each ran a SECOND
independent contest on top of their channel's primary roll, on different stats,
and returned a flat configured multiplier. `SpellAvoidanceDamageMultiplier` and
`RhetoricAvoidanceDamageMultiplier` were deleted with them; the endpoints of the
curve are structural, so there is nothing left to tune there. (Both keys may
still sit in `config.yaml`; `yaml.Unmarshal` is non-strict, so an orphan key is
ignored rather than fatal.)

Things that bite:

- **Melee never enters this function.** Its score carries weapon, reach,
  position and resource terms built in `calcAttackScore`, and its swings run
  through `runBestOfAllDefense` — it shares only `DefenceEntriesFor`, the
  progression mapping and the crit bar with this seam.
- **Every spell damage type shares one attack side.** The pairing decides what
  DEFENDS, not what powers the attack: a physical-flavoured spell is still cast
  with willpower and spellcasting, it is simply dodged rather than quelled.
- **The mounted defence is charged and progressed WIN OR LOSE**, matching melee
  (`runBestOfAllDefense` charges the best defence every swing) and matching the
  two deleted functions (which awarded progression unconditionally).
- **The margin is negated exactly once, here.** `contest.Result.Margin` is
  ATTACK-positive and everything after the win check is the defender's. Do NOT
  copy the negation from `normalizedDefenseMargin`, which reads
  `bestDefenseResult.margin` — already DEFENCE-positive. The conventions are
  opposites, mixing them compiles cleanly, and the crit lands on the losing side.
  `contest_sign_test.go` is the guard.
- **A FLOORED save returns the bare 0.5 and never the curve**, same rule as
  melee: the ±1 sentinel is in raw score units, not sigma.
- **U9: `ResolveChannelAttack` also pays a crit/fumble progression bonus
  tier**, via the unexported `awardChannelDefenceBonus`. It classifies the
  finished contest with `progression.Classify(attackCrit, defenceCrit,
  attackFumble, defenceFumble)` -- using the SAME margin-derived crit and
  self-relative fumble signals `defenceDamageMultiplier` and
  `applyCritEffects` already compute, not a re-derivation -- builds a
  `progression.Outcome` (attacker skill/stat straight off the caller-supplied
  `AttackSide.Skill` / `AttackSide.StatName` since U6b Task 4, which deleted
  the hardcoded mapping helper; defender skill/stat from `DefenceSkillAndStat`,
  `ToughenStat` from
  `characters.ToughenStatFor(ToughenChannelFor(shape).ToughenName())`),
  and calls `progression.BonusEvents` -- NOT `EventsForContest` -- because the
  ordinary events are already awarded by `AwardDefenceProgression` above and
  by the attacker's own call site; asking for both here would double-award.
  A floored contest (`res.Floored`) pays nothing, matching
  `progression.BonusEvents`'s own floor rule. `ScaleChannelFor` (`pools.go`)
  maps every spell attack type to `"magical"` (never `"physical"` for a
  physical-flavoured spell -- the damage is still cast off willpower even when
  `target_defense_type: physical` changes which defence answers it) and
  rhetoric to `"conviction"`. `ToughenChannelFor` (`pools.go`) is the scale
  pool EXCEPT for a social attack, which toughens conviction regardless of
  attack type -- matching master's `channelDamageChannel`, whose social
  channel covered taunt (rhetoric) AND charm (a spell), so charm toughens the
  defender's charisma even though it scales magically.

### A defensive win is a PARTIAL DEFLECTION, not a clean miss (U6 Task 10)

**`res.hit == true` no longer means "the defence failed."** A defensive win now
lands as a partially deflected hit and carries a `damageMult` between 0.0 and
0.5. Anything that reads `res.hit` (or `AttackResult.Hit`) as a proxy for "the
attack got through" is asking the wrong question — U6 Task 14 added the signals
that answer it: `hitResolution.defended` is true exactly on the deflection path
(defence won, partial damage through; false on every clean-win, fumble, and
defensive-crit path), and `AttackResult.CleanHit` / `WeaponHitInfo.CleanHit`
aggregate "at least one swing actually won the contest" across the round the
way `Hit` aggregates "damage was dealt". Progression, sounds and weapon break
key on `CleanHit`; damage-scaled consumers (lifesteal, on-hit procs, wimpy)
stay on `Hit`; momentum is per-swing and keys on `res.hit && !res.defended`
inside the swing loop, not on the round aggregate.

`DefenceMitigation(normalizedDefenceMargin)` in `defence_multiplier.go` is the
curve: a bare win removes **50%**, rising linearly to **100%** at
`ContestCritThreshold`. Skill raises the margin, so skill raises mitigation
continuously instead of in a step. A defensive **crit** is not on this curve —
it fully negates and, for a single-target attack, fires the counterattack.

The single composite line each side reads for a deflected melee swing comes
from `deflectedSwingLines`, which draws one index from the winning defence's
`deflected:` pool in `defense-messages/` (generic `deflected.yaml` when the
defence has none) through `items.RenderDeflectedSwing`. With no store loaded it
returns the literal sentences, which equal variant 0 of each pool.

Every incoming hit tells the one hit how badly (#572, owner ruling
2026-10-19). No combat-messages pool line authors `{damage}`, so
`buildAttackMessages` appends `damageTag` ("(light wounds)", the
`GetDamageDescription` band, in the damage colour) to the defender's pool hit
line whenever the swing dealt damage, weapon or natural attack alike, inside a
crit's banner. The attacker's and room's lines carry none. A blind defender's
dark line (`darkLines`) gets the same words for a hit, crit or deflected
swing. The deflected, opening-strike and special-move lines already carried
them.

Before this, a defensive win was zero damage while `TrySpellDeflection` and
`TryStoicResolve` produced a flat 0.5 or 0.0 for spells and taunts: two
mechanisms answering one question. Task 12 folded those channels onto this curve
via what is now `ResolveChannelAttack` and deleted both functions.

Four things that bite:

- **`hitResolution.damageMult` has no safe zero value.** Its zero is 0.0, which
  deletes the swing's damage. Every return path in `resolveDefenseOutcomeInner`
  sets it explicitly; a new path that forgets fails silently.
- **A FLOORED save takes the bare 0.5 and never the curve.** The ±1 sentinel is
  in raw score units, not standard deviations, so normalising it yields
  `1/(stdDev*√2)` — about 0.05 z at typical scores, but **0.71 z** when
  `StdDevFor` clamps at its 1.0 floor for a very weak defender, which would hand
  the weakest defender the biggest floored save. `resolveDefenseOutcomeInner`
  special-cases `best.floored`; `TestFlooredSentinelDoesNotNormaliseToZero`
  records the actual numbers.
- **A floor-promoted defence crit must re-negate.** `applyCritFloors` runs after
  the multiplier is set, so promoting a defensive win to a defence crit also
  resets `res.hit`/`damageMult`. Without that, a floor-promoted crit would deal
  partial damage where a rolled one deals none.
- **U6 Task 13 extended this to skill moves.** `ExecuteSkillMove`
  (`skill_moves.go`) now runs its damage through `defenceDamageMultiplier` too,
  so `SkillMoveResult.Hit == false` with `Damage > 0` is a legal pair — a
  defended bash/trip/kick still lands partial damage, and `Damage` is the
  contest-scaled amount actually applied to the defender's pool, never the
  unscaled base. The maneuver's STATUS EFFECT stays binary, though:
  `StatusApplied` and `KnockedDown` can only be true when `Hit == true` — there
  is no "partially tripped."

The multiplier is applied in `calculateCombat` (`combat.go`), **after**
`calcHitDamage` rather than folded into `sdp.dmgMean`: `dice.RollStat` derives
its spread from the mean it is handed, so scaling the mean would shrink the
variance too and make deflected hits artificially consistent. A non-zero
multiplier floors the result at 1 damage, matching `CritOrMitigatedDamage`'s
rule that a hit which lands must do something (`calcHitDamage` itself floors at
0, not 1).

### Prone / Supine Knockdown System (Position FSM, chunks 4a + 4b)

Characters can be knocked to the ground by special combat moves
(bash/trip/kick) or spell knockdowns, applying severe combat penalties.
Chunk 4a split the legacy single "prone" state into **Prone** (face-down)
and **Supine** (face-up); chunk 4b cut over every writer and most readers
to the new Position FSM.

**Down state (Position FSM):**
- Canonical source: `Character.Position` (`*position.Machine`). Use
  `c.IsProne()` and `c.IsSupine()` predicates; rollup `c.IsOnFloor()`
  covers either + ground grapples.
- Per-state data: `ProneData` / `SupineData` carry
  `MinRecoveryRounds` (replaces legacy `PositionRoundsMin`),
  `KnockdownSource` (the attacker's `ActorRef`), and the
  `TransitionReason`.
- The legacy `CombatPosition` / `PositionRoundsMin` parallel-writes are
  removed (T21 sunset). The legacy enum collapsed Prone/Supine into one
  bucket; the FSM distinguishes them.
- Visual indicator: "prone" adjective added via `GetAdjectives()` (still
  enum-driven; helpfile content enhancement deferred to chunk 4f).

**Why split Prone vs Supine?** Submission paths and recovery
mechanics diverge: Prone is back-take-vulnerable and harder to
recover from; Supine can pull guard (`TransitionToGuard`) and recovers
more easily. Mechanically (4b): both states share the same combat
penalty profile via `IsProne() || IsSupine()` reads in
`combat_helpers.go` (R1). Submission-engine divergence is chunk 4d.

**Combat modifiers** (applied in `combat_helpers.go`, all migrated to
`IsProne() || IsSupine()` in chunk 4b R1):
- Attacker prone: `dmgMean *= ProneDamagePenalty` (config),
  `attackScore *= ProneAttackMultiplier`
- Defender prone: `attackScore *= ProneVulnerabilityMultiplier`
- Dodge/parry/block penalties: `ProneDodgePenalty` / `ProneParryPenalty`
  / `ProneBlockPenalty` (defense penalty switch reads
  `IsProne() || IsSupine()` → prone bucket).

**Behavioral restrictions** (chunk 4b R3, reads
`IsProne() || IsSupine()`):
- Cannot flee from combat (`mobcommands/flee.go` + `handlePlayerFlee`
  apply a 0.5x flee-score penalty; grapple states block flee entirely).
- Cannot move between rooms (enforced in movement commands —
  unmigrated reader, scheduled in the broader sweep).

**Recovery mechanics** (chunk 4b W6 / W7 cutover):

1. **Automatic recovery** — U10 replaced the solo Dex-log curve with an
   opposed contest against whoever is holding the recoverer down (or a free
   stand if nobody is). `Character.AttemptRecovery(contestWin func() bool)`
   (`internal/characters/skills.go`) gates on `IsProne() || IsSupine()` and
   reads `MinRecoveryRounds` from `ProneData` / `SupineData`, decrementing via
   `Position.ConsumeRecoveryRound()`. `contestWin` is built per-call by
   `recoveryContest()` (`internal/hooks/recovery_contest.go`, the
   `contestSiteOwners` entry for this contest): it scores `Dex +
   UnarmedCombat×SkillWeight` for the recoverer and the strongest living
   same-room attacker from `Character.Attackers()`, multiplies each by that
   party's own `messaging.SightMult` in the recoverer's room (lighting plan
   5b; the holder is picked on the raw score first), then runs
   `combat.RunContest`. `nil` (nobody qualifies) means an automatic stand
   with no roll and no progression; a contest that actually ran fires one
   `AwardResolved(..., success, CandidateFor(UnarmedCombat))` whether it was
   won or lost (U10b-1 task 18c). On success fires
   `Position.TransitionToStanding(TriggerRecoveryRoll)`. Called every round
   via `NewRound_UserRoundTick` and `NewRound_MobRoundTick`. Failed/gated
   attempts add the 118 Recovering record (`attacks_cap: 1`, read by
   `calcSwingCount` through `Conditions.Effect(conditions.EffectAttacksCap)`). Both
   round ticks attempt recovery after their condition tick, so the one-tick record
   is live when `DoCombat` reads it, for players and mobs alike (players since
   slice 1b).

2. **Manual recovery** — `stand` command (`internal/usercommands/stand.go`).
   A sitter (`position.Sitting`, #637) is not knocked down: `stand` gets
   them up for free through `actions.StandFromSitting` before any of the
   knockdown rules below apply. `positionBucket` files Sitting under
   "standing" (combat stands a sitter before it swings).
   - Costs `StandStaminaCost` (config, 15% of max). Requires
     `StandMinStamina` remaining.
   - Bypasses `MinRecoveryRounds`. Fires
     `Position.TransitionToStanding(TriggerStandCommand)` BEFORE
     deducting stamina so an FSM-edge failure bails without charge.
   - The legacy `CombatPosition` / `PositionRoundsMin` parallel-writes
     are removed (T21 sunset); the FSM transition is the sole write.

### Grapple mechanics (Position FSM control axis, chunk 4b)

The 11 grapple states (Clinch, BackStanding, Mount, SideControl,
KneeOnBelly, NorthSouth, Crucifix, BackGround, HalfGuard, Guard,
Turtle) live in `internal/state/position/`. Per-round control drift
is resolved through outcome rolls (Hold / Advance / Degrade / Reversal /
Escape), tracked via `GrappleData.IsControllerRole` bool. Canonical
documentation: `internal/state/position/context.md`. Brief summary of
how the combat package interacts:

- **Per-round drift** — `Position_GrappleTick.go` (hooks package) fires
  the opposed Strength + Unarmed-combat roll each round, scaled by
  stamina + encumbrance curves. The roll result resolves via
  `position.ResolveOutcome` to one of five tiers (Hold / Advance /
  Degrade / Reversal / Escape), which may trigger position transitions.
  See `internal/state/position/context.md` for the outcome model.
- **Per-round stamina cost** — `GrappleStaminaCostPerRound` × a
  per-role multiplier (controller 1.0x, controlled 2.0x by default;
  asymmetry is the "smother" feedback loop).
- **Third-party defense filter** — `IsThirdPartyAttack` (chunk 4b R2)
  now reads `target.IsGrappling()` + `GrappleData.Partner` instead of
  the deleted `CombatPosition.IsGrapplePosition()` + `GrappleControllerId`
  fields. Zero-Partner (solo Turtle) preserves the "no controller → not
  third-party" semantics; 4e refines.
- **Crit-threshold bonuses** — controller in any grapple grants a
  crit boost (-0.2 standing, -0.4 ground); reads `c.IsController()`
  (chunk 4b R1, replaces `HasCondition(ConditionGrappleController)`).

The legacy `CombatPosition` enum is fully removed (T21 sunset). All
readers in `combat_helpers.go`, `ai.go`, `grapple.go`, and across
the codebase were migrated in the chunk-4b reader sweep before deletion.

### Special Combat Moves
Three tactical combat abilities with knockdown mechanics and shared cooldown:

**Knockdown is an opposed contest (U10), not a chance-threshold roll.**
`executeSkillMoveWithRunner` (`internal/combat/skill_moves.go`) runs
`RunContest(p.Attack.score()*p.KnockdownFactor, []contest.Entry{{Score:
defScore}})` where `defScore = Defender.Dex + unarmed-combat×SkillWeight`,
standard `ContestFloor`. A lost contest (resist) fires one success-only
unarmed-combat progression event for the defender. The contest runs only
against a Standing defender (`Defender.IsStanding()`, #481): the Position
table knocks down only from Standing, so a defender already prone, supine
or grappled takes the move's damage with no contest and no resist award.
Control-immune defenders and factor 0 are skipped the same way. This is a **named
rebalance**: the deleted `*KnockdownChance` knobs (shipped 50/60/35;
bash's Go default was 40) were thresholds
on a `Normal(50, 7.5)` roll, not literal percentages — they actually
delivered roughly 50% bash / 91% trip / 2.3% kick at parity. The
`*KnockdownFactor` knobs below deliver the originally-intended rates.

**Bash Command** (`usercommands/bash.go`):
- Requirements: Shield equipped (checked via `HasShield()`), in active combat
- Damage: 50% of Strength stat (config: `BashDamagePercent`)
- Knockdown factor: `BashKnockdownFactor` (1.0) — intended-rate anchor ~50% at parity
- Opposed check: Weapon Combat + Strength vs. target's combat skill + Dexterity
- Skill progression: Weapon Combat
- On knockdown: Sets `target.Prone = true`, `ProneRoundsRemaining = 2`

**Trip Command** (`usercommands/trip.go`):
- Requirements: In active combat
- Damage: 25% of Strength stat (config: `TripDamagePercent`)
- Knockdown factor: `TripKnockdownFactor` (1.057) — intended-rate anchor ~60% at parity (the old chance-threshold knob actually delivered ~91%)
- Opposed check: Unarmed Combat + Dexterity vs. target's combat skill + Dexterity
- Skill progression: Unarmed Combat
- Tactical: Low damage, high setup potential

**Kick Command** (`usercommands/kick.go`):
- Requirements: In active combat
- Damage: 40% of Strength stat (config: `KickDamagePercent`)
- Knockdown factor: `KickKnockdownFactor` (0.924) — intended-rate anchor ~35% at parity (the old chance-threshold knob actually delivered ~2.3%)
- Opposed check: Unarmed Combat + Strength vs. target's combat skill + Dexterity
- Skill progression: Unarmed Combat
- Balanced: Moderate damage and knockdown

**Shared Cooldown System:**
- All three moves share a single cooldown (config: `SpecialMoveCooldown`, currently 4 rounds)
- Tracked in `Character.Cooldowns` map with key "combat-special"
- Cooldowns automatically decrement via `RoundTick()` called in combat hooks

**Intentional: Cooldown-blocked specials still initiate combat.**
If a player opens a fight with a special move (kick, bash, trip) while
on cooldown, the move itself fizzles but combat still starts. This is
by design — the player committed to an aggressive action and the target
noticed. This prevents risk-free cooldown probing (try special on a
passive mob, walk away if on cooldown, repeat). The player learns to
track their cooldown timing.
- Prevents knockdown spam, encourages tactical timing

### Anatomy-Gated Special Moves (non-human combat, Phase 2)

Special moves are gated by the actor's species anatomy so non-humanoid
creatures can't use human techniques. The predicate is
`Character.HasBodyPart(part)` (reads the species `body_parts` list).
The `CanUse*` viability checks in `ai.go` enforce:

- **grapple / submit** → require `arms` (a beast with no arms can't
  seize or apply a submission hold). `submit` is additionally
  transitively gated (a controlling ground grapple already needs arms).
- **bash** → requires `(HasShield OR NaturalBash) AND (arms OR
  NaturalBash)`. `NaturalBash` species (golems, elementals) bash with
  their whole body, bypassing both the shield and arms requirements.
  Note `HasShield()` already returns true for `NaturalBash` species.
- **trip / kick** → require `legs`. Wolves/felines (legged) trip and
  kick naturally; serpents/oozes are blocked.
- **hamstring** → requires `legs` AND a `Bite`/`Claws` natural attack.
  It is a beast move (a low slash/bite to the leg tendons), now woken
  into AI selection via `CanUseHamstring`/`ScoreHamstring` and weighted
  in the `aggressive`/`brawler`/`default` AI profiles. `hamstring` is a
  registered mob command, so `handleMobAIDecision` dispatches it like
  the others.

**Three sync points per gated move** (the `// SYNC POINT` contract):
the AI `CanUse*` gate (`ai.go`), the parity check
`actions.CommandIsReady` (`command_readiness.go`), and the action entry
`actions.Execute*` (`combat_*.go`) must all agree. The action entry is
defense-in-depth (unreachable for players, who are always humanoid);
`TestCommandReadinessDrift` rows (`*_no_arms`/`*_no_legs`) assert the
gate and readiness stay in sync.

**Retired: the `bite` special.** Biting is now the Phase-1 basic attack
for fanged species (see Natural-Attack Subtype Resolution above), so the
dedicated `bite` special move (`actions.ExecuteBite` + the `bite` mob
command) was removed. `items.Bite` (the natural-attack subtype) and
`toxic-bite` (a mutation move) are unaffected.

### Beast Moveset (Phase 3)

Six beast special moves with full player↔mob command parity. Identity
is gated at **three sync points** (the `// SYNC POINT` contract), the
same pattern as Phase 2: the AI `CanUse*` viability check in `ai.go`,
`CommandIsReady` in `command_readiness.go`, and the action entry
`Execute*` (defense-in-depth, unreachable for ordinary humanoid players).
`command_readiness_drift_test.go` rows assert all three sites agree.

Beast moves are decided by `SpeciesHasBeastMove` (the species' `beast_moves`); the attack-family predicates were deleted in #541 slice 2 (D6): #563 will want a proper anatomy model. Every gate pairs that list read with its runtime anatomy check; `species.validateBeastMoves` refuses at load a listed move whose body the species lacks. The guard `beast_move_gate_guard_test.go` (internal/guards) fails any gate that reads the attack family, and fails a mob that scripts a beast move its species does not list.

| Move | Gate (listed in `beast_moves`, plus) | Mechanic |
|------|------|----------|
| `rake` | no hands | Damage + short bleed (`claws.yaml` messages reused) |
| `maul` | no hands | Heavier damage + stronger bleed (`maul.yaml`) |
| `pounce` | no hands, legs, not already grappling | Leap opener: knockdown + damage, no bleed (`pounce.yaml`) |
| `gore` | no hands (`horns` body part load-validated for a gore-listing species) | Charge: damage + knockback (`gore.yaml`) |
| `drain` | nothing else (`lifedrain: true` load-validated) | Lifesteal: bleed target, heal attacker = `damage × DrainHealRatio` (0.75) via `Character.ApplyRestore(PoolHealth, ...)` (`narration/special-moves/drain.yaml`) |
| `throttle` | no hands | Damage + the Bleeding record (condition 122) + Throttled condition #89 (stamina DoT) + a cast interrupt gated by an opposed concentration contest (U10): throttler's grip (`Dex + unarmed-combat×SkillWeight`) vs. the target's hold (`Wil + spellcasting×SkillWeight`) via `combat.RunConcentrationContest`, floored only by `ConcentrationFloor` (0.02); the old flat `ThrottleInterruptChance` coin flip is deleted. A lost contest calls the shared `actions.InterruptTargetCast` helper, which reuses the engine's existing `activity.TriggerCastCancel` cancel path (+ conviction refund); a held contest fires success-only spellcasting progression for the target instead. No new silence flag. (`narration/special-moves/throttle.yaml`) A cat lists throttle in `beast_moves`, so the gate allows it, but `ambush_predator` carries no throttle weight (D4, #574), so a cat rarely chooses it. |
| `smother` | no hands (mob-only; the smoke elemental, species 44, #541 slice 2) | `CanUseSmother` / `ScoreSmother` (base 50, +30 against a caster, -30 against a target with `HasAnyBlindSource`). On a hit: damage + Blinded (3) + Smothered (144, stamina DoT) + the same cast-interrupt contest as throttle (`actions.chokeCastInterrupt`); no bleed. (`narration/special-moves/smother.yaml`) |

**New species field:** `LifeDrain bool` (yaml `lifedrain`). Vampire
(species 34) carries `lifedrain: true`; the boar (species 6) received
`horns` added to its `body_parts`. Load validation: a species whose
`natural_attack` is `gore` must declare `horns` in `body_parts` — the
server panics at startup if the field is missing.

**New AI profiles:** `predator` (fanged hunters), `ambush_predator`
(clawed stalkers), `brute` (boars/bears). The new moves are also
weighted into the existing `default` and `aggressive` profiles.

**New config knobs** (`Balance` section):

| Knob | Default | Effect |
|------|---------|--------|
| `DrainHealRatio` | 0.75 | Fraction of drain damage returned as healing to the attacker |
| ~~`ThrottleInterruptChance`~~ | ~~0.75~~ | **Deleted (U10).** The flat coin-flip is replaced by an opposed concentration contest — see the beast-moveset table above and `combat.RunConcentrationContest`. |

**New condition:** `89-throttled.yaml` — stamina tick DoT, no special flags.

### Beast Moveset Refinements (Phase 4)

**The `hands` rule (true-beast gate).** The six beast natural-weapon moves
— `rake`, `maul`, `pounce`, `gore`, `throttle`, and `hamstring` — additionally
require the actor to have **no `hands` body part**, applied at all three sync
points (`CanUse*`, `Execute*`, `CommandIsReady`) + `*_hashands` drift rows. This
is the symmetric counterpart to Phase 2's "humanoid technique moves require
`arms`": humanoid moves need `arms`; beast natural-weapon moves need no `hands`.
Effect: tool-using (monster-)humanoids that carry a beast `natural_attack`
(goblin/skeleton/vampire — they have `hands`) keep grapple/bash + their
claw/bite BASIC-attack messaging but can NOT rake/pounce/etc.; **bears** (`arms`
but no `hands`) pass the hands check. **`drain` is EXEMPT**: it is gated by
the `beast_moves` list alone (the loader requires `lifedrain: true` for it),
not by anatomy, so armed undead (vampire, wraith, spectre) still drain.

**New AI profiles:** `skirmisher` (small fanged vermin — rats/insects:
hamstring/trip dominant, light maul) and `serpent` (legless fanged —
snakes/worms: maul/throttle, no pounce/hamstring). Species→profile assignment
across the beast mobs: canine/reptile/mustelid→`predator`,
feline/bat/raptor/arachnid→`ambush_predator`, boar/bear/deer→`brute`,
rodent/insectoid→`skirmisher`, serpent/worm/fish/carnivorous-plant→`serpent`;
slimes/elementals/humanoids stay `default`.

**Content retags:** `deer` (species 7) → `gore` + `horns` (antlered charge);
`wraith` (32) + `spectre` (33) → `lifedrain: true`. Wraith/spectre are
`pure_caster`/`aiprofile: caster` with spellbooks; since `handleMobAIDecision`
runs `ChooseCastAction` FIRST and only falls to `ChooseSpecialMove` when no
spell is castable, `drain` is their natural OCCASIONAL fallback (their only
viable special — no legs/arms). The `caster` profile carries a modest
`drain: 15` weight.

**Inert combatcommand cleanup:** mob `combatcommands` that listed a move the
mob's anatomy now forbids (a no-op under gating) were removed — e.g.
`sump_dweller`'s `bash` (aberration, no arms/naturalbash) and two legless
elementals' `trip`. Valid ones kept (wolves' `hamstring`; naturalbash
elementals' `bash`).

### Target Switching
Players can switch combat targets mid-fight using `attack <new-target>`:

**Implementation** (`usercommands/attack.go`):
- When already in combat (`user.Character.Aggro != nil`), retargets to new enemy
- Validates new target is in room and attackable
- Updates `Aggro.UserId` or `Aggro.MobInstanceId` to new target
- Automatic retargeting when current target dies (handled in combat death processing)
- Party coordination: Multiple players can target same enemy

**Messaging:**
- Informs user of target switch: "You shift your focus to <new-target>!"
- Room sees: "<player> shifts their focus to <new-target>!"

## Combat Messaging System
- Dynamic message selection based on damage percentage
- Token-based message customization ({actor}, {actee}, {weapon}, etc.)
- One `together` pool per intensity: the cross-room `separate` split was
  retired in #541 because round combat never renders it
- Critical hit and backstab message highlighting

## Power Scoring & Gear Contribution

`combat.PowerScore(char)` is `powerScoreParts(char).total()`. The terms
(`powerScoreTerms`): melee offense, spell offense, mitigation (x300),
avoidance (x2), natural armor, durability, skills, mutations and KD
ratio. `PowerScore` rates the build at full pools (`atFullPools`,
`powerscore_pools.go`); the fight read reads live state. Melee offense
and avoidance are not formulas of their own: they call the fight read's
shared helpers (`meleeOffenseRaw`, `meleeAvoidance`, see "The fight
read"). Equipment contribution flows through the standard pipes; there
is no separate "gear quality" axis.

| PowerScore term | Equipment field(s) that feed it |
|---|---|
| Melee offense (`meleeOffenseRaw`) | every planned swing's mean damage against `neutralTarget()`: weapon `DamageMultiplier`, `SpeedMultiplier`; offhand + ExtraArm weapons |
| Spell offense (magical and conviction raw damage, half weight each) | equipped weapon `SpellDamageMultiplier` |
| Offense (any stat-derived) | equipment `StatMods` → `Stats.X.ValueAdj` |
| Defense (mitigation) | equipment `PhysicalMitigation` / `MagicalMitigation` / `ConvictionMitigation` summed by `char.Get*Mitigation()`, bent through each channel's curve by `EffectiveMitigationFor` (#465) |
| Avoidance (`meleeAvoidance`) | mean of dodge, parry and block, each scored by `defenceEntryScore` exactly as the live contest scores it |
| Durability | `char.HealthMax.Value` / `StaminaMax.Value` / `ConvictionMax.Value` — all reflect equipment stat boosts |
| Skills | not gear-driven |
| Mutations | not gear-driven |
| KD ratio | not gear-driven |

A player swapping a steel sword for an iron one will see
PowerScore drop because (a) the weapon's `DamageMultiplier`
changes (melee offense) and (b) any stat-mod difference flows through
`ValueAdj` into multiple terms. The Incorporeal mutation (chunk
2.2a) further scales gear contributions via
`mutations.GearEffectivenessMultiplier` — an ethereal wraith's
PowerScore reflects gear at the rank-determined fraction.

Consumers: behavior tree conditions `target_power_ratio_above` and
`target_power_ratio_below` (`internal/behaviortree/conditions_combat.go`),
the weakest-mob selection in `internal/targeting` (wired to PowerScore by
`targeting_wiring.go` through `SetPowerScoreFn`), and the power leaderboard
in `modules/leaderboards`. `actions.Consider` does not use PowerScore: it
reads `PredictFight` (next section).

## The fight read (#301)

`consider` and the AI companion read a fight from two layers. Nothing in
either layer may carry its own swing, hit, damage or defence formula: the
drift guards (`internal/guards/fight_read_drift_guard_test.go`, plus
`fight_expect_stat_test.go` and `gap_compression_guard_test.go` here)
fail on a second copy, and PowerScore's melee offense and avoidance sit
on the same helpers so the three cannot drift.

**Layer 1, `fight_expect.go`** (pure: no dice, no state written):
- `expectedSwings(src, tgt, srcType)` plans a round: swings, attack
  score, mean normal and crit damage and crit bar per weapon.
- `meleeDefenceEntries(defender)` scores the melee defence set with
  `defenceEntryScore` (`combat_helpers.go`), the function live contests
  use. `bestCompressedDefence(atkScore, entries)` takes the strongest
  after `compressedDefences` (`run_contest.go`), the shared gap
  compression seam.
- `meleeDamagePerRound(src, tgt, srcType)` applies the contest floor
  (`contestFloor()`, the same clamped value `RunContest` uses) and gap
  compression, with `critShare` / `selfCritShare` for crits. Owner ruling
  2026-10-13. It omits fumbles and partial deflection by design, so the
  read is rough; `fight_expect_stat_test.go` measures how rough.
- `spellDamagePerRound(src, tgt)` is the best damaging spell, via
  `SpellRawDamage` and `SpellMitigation` (`spell_damage.go`, the same
  functions `hooks.rollSpellDamage` calls), over the special-move
  cooldown.
- `meleeOffenseRaw`, `meleeAvoidance`, `neutralTarget` / `neutralCtx`
  and `sourceTypeOf` serve PowerScore and the above.

**Layer 2, `fight_predict.go`:** `PredictFight(you, them)` returns a
`FightPrediction` (net damage per round each way, rounds to kill each
way, `Cost`, `Dent`). `healPerRound` nets out lifesteal (only when
`lifesteal_pct` is above zero), `Character.CombatHealthRegenPerRound` and
`Conditions.PoolTickPerRound("health")`; `nonNegative` and `finish` do
the clamping and the rounds, with infinity for zero damage.
`actions.ReadFight` classifies the result.

## Contest core (chunks U1 to U6)

Every floored opposed roll in this package, in `internal/actions`, in
`internal/forager`, in `internal/hooks` and in `internal/usercommands`
now resolves through `internal/contest`. Callers do not reach that
package directly: they go through `RunContest` in `run_contest.go`,
which reads the one symmetric floor and hands it to
`contest.RunWithFloors`.

### Public API

```go
// run_contest.go: the single flooring entry point (U6). Reads
// Balance.ContestFloor -- the only place in the game that does.
func RunContest(atkScore float64, entries []contest.Entry) contest.Result

// margin_crit.go / crit_floor.go: crit derived from the contest margin.
const ContestCritThreshold = 2.0
func ContestCrit(margin float64, roll dice.RollResult) bool
func AttackContestCrit(margin float64, roll dice.RollResult) bool
func DefenseContestCrit(margin float64, roll dice.RollResult) bool
```

There is nothing to choose any more. U1 to U4 shipped three wrapper
pairs (`RunWithManeuverFloors`, `RunWithSpellFloors`,
`RunWithGlobalFloors`) over eight per-channel knobs, and picking between
them was a statement about the cost of a single failure. U6 deleted all
three along with `contest_floors.go`: config shipped the pairs at
similar values, so the wrong pick was invisible in production and would
have become a live balance bug the first time one pair was retuned.

Single-defender sites pass one unnamed entry, so `Result.Winner` is
`""` for them. Ask `Result.Contested`, never `Result.Winner`, to find
out whether a contest happened.

Melee is no longer an exception. U6 pointed `runBestOfAllDefense` at
`RunContest` and deleted the post-crit `MinDefenseChance` /
`MinAttackHitChance` pair from `resolveDefenseOutcomeCore`, so melee is
floored once, in the same place as everything else.

Callers today are enumerated and OWNED by `TestEveryContestSiteIsOwned`
(`contest_site_guard_test.go`, U6b Task 18): a new production `RunContest`
call site fails that test until it is claimed there. The big consolidation
is `ResolveChannelAttack` — since U6b it is the ONE contest behind every
non-melee attack (the spell sites in `hooks/spell_resolution.go`,
`actions.ExecuteTaunt`, `actions/combat_fire.go`, `usercommands.Throw`,
and the 16 special moves via `ExecuteSkillMove`). Direct sites beyond it:
melee's `runBestOfAllDefense`, `AttemptGrapple`, `RollSubmissionAttempt`,
both flee rolls in `flee.go`, `hooks.processGrapplePair` (grapple drift), and
the U4 out-of-combat sites in `actions/sneak.go`, `actions/shadow.go`,
`actions/steal.go`, `actions/plant.go`, `actions/defuse.go`,
`usercommands/go.go` and
`usercommands/skill.skullduggery.shadow.go`. `dice.OpposedRollStat` and
`dice.OpposedRollStatWithFloors` still exist with zero production callers
and `Deprecated:` markers; the deletion U6 owed is still outstanding.

### Gotchas

- **`calculateCombat` takes BOTH combatants as `*characters.Character`, and they
  must stay pointers.** The signature is
  `calculateCombat(sourceChar *characters.Character, targetChar *characters.Character, sourceType SourceTarget, targetType SourceTarget, plan attackPlan, ctx combatContext) AttackResult`,
  changed from value parameters in U7 Task 1. It took its combatants BY VALUE
  from the day it was written, so every wrapper handed it a copy and every
  in-place mutation a callee made was written to that copy and discarded on
  return. The costly one was the defence charge: `runBestOfAllDefense` charges
  the defender in-place, which means melee dodge, parry and block cost nothing
  in production for the entire life of the code. The attacker's cost historically
  survived because wrappers charged the real character outside this function;
  U8 now commits it through `resolveCombatRound` immediately before resolution.
  Damage survives because it travels home in `AttackResult` and the wrapper
  applies it to the real character. Reverting also re-disables three writes that
  only work through the pointer: cross-round momentum (`UpdateMomentum`), the
  `SurpriseAttack`-to-`DefaultAttack` demotion in `SetAggro`, and defender
  skill-use tracking on mobs. **Nothing about that failure is visible.** The
  compiler is happy either way, and a test asserting that a charge was
  *requested* (`ApplyCostPartial` reports `Charged: 4`) still passes while the
  real character's stamina never moves. Do not "simplify" the parameters back.
- **`runBestOfAllDefense` never excludes an unaffordable defence.** Every
  eligible defence receives a read-only quote and enters the contest. An
  unaffordable candidate omits only its own skill term; another candidate may
  remain fully trained. Only the winner commits and messages, so losing short
  candidates are silent and free.
- **Read `contest.Result.Margin`. Never a `dice.RollResult`'s
  `.Margin`.** The core rolls each side with `dice.Roll`, which does not
  populate `RollResult.Margin`, so `res.AttackRoll.Margin` and
  `res.DefenseRoll.Margin` are always zero. Reading one compiles, passes
  every test, and silently disables crits on that path. This nearly
  shipped in U2 on spell deflection.
- **`Result.Margin` is ATTACK-positive.** Pass it **unnegated** for an
  attacker's crit check (`actions/combat_taunt.go`, the spell sites in
  `internal/hooks`); pass **`-res.Margin`** for a defender's
  (`ResolveChannelAttack`). Mixing the conventions
  compiles cleanly and puts the crit on the losing side. Note that
  `bestDefenseResult.margin` uses the OPPOSITE convention
  (defence-positive) because `runBestOfAllDefense` flips it once at the
  seam, which is why `normalizedAttackMargin` negates and `ContestCrit`
  must not.
- **A floored outcome carries a sentinel margin of `+1` / `-1`**, not the
  real one, and `Result.Floored` records it. The sentinel normalises to a
  near-zero z, which is the only reason a hit handed out by the floor
  cannot also crit. Do not "restore" the real margin.
- **`ContestFloor` is NON-ZERO in a test binary.** This is a behaviour change at
  U6 and it has already broken one test. A Go test binary never loads
  `_datafiles/config.yaml`, so the old maneuver and spell pairs measured **0**
  there and a test could ignore them; `Balance.Validate` replaces a zero or
  out-of-range `ContestFloor` with **0.125**, so the floor is live in every test
  binary. A test that needs a genuine contest on every iteration must pin it:
  `c := configs.GetConfig(); c.Balance.ContestFloor = 0; configs.SetConfigForTest(t, c)`
  (`SetConfigForTest` assigns without validating, so the zero survives). Pinning
  `dice.SetContestFloors` no longer reaches this path at all.
- **`Result.Floored` is read by `defenceDamageMultiplier`** (`defence_multiplier.go`,
  reached via `ResolveChannelAttack` and `ExecuteSkillMove`), which takes the
  bare 0.5 multiplier on a floored save rather than feeding the ±1 sentinel
  margin into the curve. `RunContest` is still the single choke point for every
  opposed contest in the game, so it remains the cheapest place to instrument
  the floor-reliance rate the roadmap wants modelled.
- **`SkillMoveParams` has no legacy scalar-defence fields.** U6b Task 7
  deleted `AttackSkill`/`AttackStat`/`DefenseSkill`/`DefenseStat`; every
  caller passes `Shape combatvocab.Attack` + an `Attack` `AttackSide` carrying
  the RAW skill rank (the seam applies `SkillWeight` inside
  `AttackSide.score()`), and the defender's answer is the equipment-gated
  defence SET from `DefenceEntriesFor`, scored per defence by
  `GetDefenseScoreFor`. The old ranged pattern of folding the defender
  (Dexterity, combat skill, a flat shield bonus) into one scalar died with it
  (U6b Task 8): `actions/combat_fire.go` now sends
  `combatvocab.Ranged(TargetSingle)`, a shield is a real block contest entry,
  and a shot can crit against `CritBarFor`'s pair bar.

## Sight: the verdict and the ramp (M4d, lighting plan 5b)

`combatContext` (`combat_helpers.go`) carries two kinds of sight field, set
once per attack by `newCombatContext` (`combat_helpers.go`), which each of
the four `calculateCombat` call sites in `combat.go` (player-vs-mob,
player-vs-player, mob-vs-player, mob-vs-mob) calls, one call per side:

- `sourceSight` / `targetSight`, both `messaging.SightDecision`
  (`SightFull` / `SightShapes` / `SightNone`), from
  `messaging.ReaderSight(character, room)`, which adds the sleep test to
  the optics. Since plan 5b these are the NARRATION gate only:
  personal-line identity hiding (below) reads them, and no score does. A
  sleeping defender is attacked (the sleeping auto-crit) and reads the
  first hit while still asleep, so they read "something", as the prompt
  and GMCP already said (#455 review; it was `ParticipantSight`, optics
  only, and named the attacker to a sleeper).
- `sourceDark` / `sourceBright` and `targetDark` / `targetBright`, from
  `messaging.ComfortDistance(character, room)`: how far the room's light
  sits outside that side's own comfortable band, as fractions of the way
  to the cap. These are the only sight input the scoring reads:

```go
// combat_helpers.go
attackScore *= messaging.SightScoreMultiplier(ctx.sourceDark, ctx.sourceBright, bal)   // calcAttackScore
...
defenseScore *= messaging.SightScoreMultiplier(ctx.targetDark, ctx.targetBright, bal)  // runBestOfAllDefenseWithRunner
```

`SightScoreMultiplier` is a linear ramp: 1.0 inside the comfortable band,
falling to `Balance.DarknessCombatPenalty` (shipped 0.80) at the blind edge
and to `Balance.DazzleCap` (shipped 0.80) one ramp-width past the dazzle
edge. It replaced M4d PR 2's flat three-verdict band (full 1.0, shapes
0.90, none 0.80) and its `DarknessScoreMultiplier`, now deleted: a
shapes-only combatant used to take a flat 0.90 whatever the light and now
pays by distance, a dazzled one pays too, and a comfortable one pays
nothing. Infra reach does not soften the ramp. A **BLINDED** character is
fully dark (`ComfortDistance` returns dark 1) whatever vision it holds.
A test literal that sets only the verdict fields leaves the comfort fields
at zero, which means "comfortable".

**Score-only rolls in this package (plan 5b Task 5).** Rolls that hand a
hand-built score straight to `RunContest` pay `messaging.SightMult` on the
party who needs to see, once per roll per party:

- `AttemptGrapple(attacker, defender, room messaging.RoomVisibility)` and
  `RollSubmissionAttempt(attempter, recipient, subType, room)`: BOTH sides,
  each through their own eyes. `ExecuteGrappleMove` passes
  `SightRoom(room)`; the submission tick loads the attempter's room.
  `GrappleResult.AttackScore/DefenseScore` and
  `SubmissionAttemptResult.AttackerScore/DefenderScore` report the scores
  after the ramp.
- `ResolveFleeBlockers`: the fleer's score and every blocker's score, each
  through their own eyes, in the room it already takes.
- The knockdown contest inside `executeSkillMoveWithRunner`: the attacker
  side is `p.Attack.score()`, whose `Mult` already carries the attacker's
  sight row; the defender's resistance score (Dex + unarmed x SkillWeight)
  takes `SituationalDefenceMult(p.Defender, p.Room, p.Shape)`, the defence
  twin, so the shape's Y/N sight row stays authoritative. The contest runs
  through `knockdownContestRunner` (production `RunContest`), a test seam
  separate from the channel runner.

Combat's OWN room lines are sight-gated separately, through
`messaging.SendTrio`/`Room.SendTextVisual*`, not through this context.

Before M4d (`b7acfc018`), this context carried `sourceCanSee`/`targetCanSee`
`bool`, filled from `messaging.CanSeeSightImpairedOnly` — combat reading a
messaging PREDICATE BY NAME, one of three that all differed only in their
attention (sleep) handling; see `internal/messaging/context.md`'s
`ParticipantSight` entry for why that split existed and why combat
specifically needed the sleep-blind one. The scoring no longer reads any
sight predicate (only the comfort distances), so the sleep-blind concern is
gone, and the stored verdict is the narration gate, `ReaderSight`.

### Personal-line identity hiding (M4d PR 2)

Weapons too, since the sight-gates playtest fixes (spec F2, ruling R8) and
#446: every weapon token in one `AttackResult` is the attacker's, so the
attacker's own lines (`MessagesToSource`) keep every weapon and the
defender's lines (`MessagesToTarget`) go through `messaging.HideWeapons` at
the defender's sight. Weapons are kept by owner, never by
name: a defender holding a same-named weapon learns nothing more.

`hideIdentitiesInPersonalLines(result *AttackResult, sourceChar, targetChar
*characters.Character, ctx combatContext)` (`combat.go`) is the M4d PR 2
replacement for the deleted `hooks.replaceDarknessMessages`. Where the old
function discarded the composed line entirely and substituted one of twelve
hardcoded Go sentences, this one keeps the composed line — weapon flavour,
the winning defence, and M4c's damage band all survive — and hides only the
OTHER party's name inside it, per READER, by that reader's own
`SightDecision`, for every reader who can see at least shapes. A reader whose
optics are `SightNone` is the exception: see "Dark lines" below.

- `result.MessagesToSource` (the attacker's own lines): the DEFENDER's name
  is hidden by `ctx.sourceSight`.
- `result.MessagesToTarget` (the defender's own lines): the ATTACKER's
  name, and — if the attacker's pet joined the swing — the pet's
  `PlainName()` (never `DisplayName()`'s decorated form; see
  `internal/pets/context.md`), are both hidden by `ctx.targetSight`. The
  pet is added to the DEFENDER's hide list only; the owner's own line never
  hides their own pet's name (owner ruling, M4d PR 2 followup 2).

Both go through `messaging.HideNames(text, names, sight)`, which renders
`SightNone` as "something" and `SightShapes` as "a figure", and leaves the
text untouched at `SightFull`. Room/observer lines are unaffected here —
they are sight-gated separately through `messaging.SendTrio`. Called once
per round, at the end of `calculateCombat`, after every swing's
`buildAttackMessages` and `applyPetDamage` have already composed their
lines.

**Dark lines (M6 slice 2).** When a reader's optics verdict
(`combatContext.sourceOptics` / `targetOptics`, `messaging.ParticipantSight`)
is `SightNone`, `hideIdentitiesInPersonalLines` replaces ONLY that side's
per-swing narration lines (recorded by `AttackResult.sendSwingToSource` /
`sendSwingToTarget`: `buildAttackMessages` and `sendDefenseMessages`) with
one `internal/darkcombat` line per `SwingEvent` (`darkOutcome`, `darkLines`,
`swapSwingLines`), after the name-hiding loops. Every other personal line is
kept with names hidden: pet damage, shortage texts, the entangled / helpless
lines, wait-round lines, and the double-fumble line (which has no dark line
and is the reader's only signal they were knocked prone). A sleeper trips `ReaderSight` but not optics, so it keeps the
composed line with "something". `SwingEvent.Defended` is the per-swing
defensive win the buckets read; `AttackResult.DefenseUsed` is sticky across a
round and must not be used for per-swing questions.

Melee's defence lines (`sendDefenseMessages`, `fillCounterMessages`,
`BuildCounterTauntMessages`) do NOT go through this function — they
substitute pre-tagged identities via `meleeIdentityTag` instead (Task 4c,
above), because those lines are built and dispatched from a different call
path than `AttackResult.MessagesTo*`.

### Wait-round room-line identity hiding (M4d PR 3)

`GetWaitMessages(stepType items.Intensity, sourceChar, targetChar
*characters.Character, ...)` (`combat.go`) is the wind-up message shown when
`RoundsWaiting > 0` (bash cost, weapon wind-up, ranged reload). Its two
personal lines (`toAttackerMsg`/`toDefenderMsg`) still go through
`attackResult.SendToSource`/`SendToTarget`, unchanged. Its two ROOM lines
(`toAttackerRoomMsg` from `roles.Observer`, `toDefenderRoomMsg` from
`roles.ActeeObserver`) used to be handed to
`attackResult.SendToSourceRoom`/`SendToTargetRoom`, pure accumulation whose
real delivery happened downstream through `sendVisualRoomText` in
`internal/hooks` — a path that sight-gates but never calls
`messaging.HideNames`, only the tag-based `messaging.Anonymize`, which by its
own docstring leaves a bare (untagged) name untouched.

Both room lines now go through `messaging.SendTrio`, seated on the
`Observer`/`RemoteObserver` roles and `Room`/`RemoteRoom` audience fields PR 1
added and left unused. `Actor`/`Actee` are deliberately `messaging.NoLine` in
this `Trio` — the personal lines were already sent above via
`SendToSource`/`SendToTarget` — so this call carries only the two room roles.
`RemoteRoom` is set only when the defender's room differs from the
attacker's, the same guard the old `SendToTargetRoom` call used, now
expressed as "is there a second room" rather than "should this text be
sent". Because `SendTrio` always excludes both `ActorId` and `ActeeId` from
the room broadcast (see `internal/messaging/context.md`'s `trio.go`
entry), a PvP wait-round room echo now excludes BOTH combatants; the old
`sendVisualRoomText` drain excluded only the single `viewerUserId` it was
called with, so this migration also fixed a PvP self-echo gap, not only the
name leak.

Since #541 the `RemoteObserver`/`RemoteRoom` half is gone from this call: the
`separate` split it carried was retired, because round combat releases a
target in another room (`hooks.resolveCombatTarget`) before the wait round.
The `Trio` now carries the one room's `Observer` line. The swing path
(`buildAttackMessages`, `combat_helpers.go`) dropped its defender-room line
for the same reason.

`internal/hooks`' `handleCombatWaitRound` no longer drains
`roundResult.MessagesToSourceRoom`/`MessagesToTargetRoom` — `GetWaitMessages`
never populates them now, so the old drain loop was removed rather than left
as dead code (see `internal/hooks/context.md`). Since #541 nothing wrote
`MessagesToTargetRoom` at all, so it and its `SendToTargetRoom` method were
removed; `MessagesToSourceRoom` is the only room-line field left, drained
once into the attacker's room by `dispatchCritAndMessaging`.

## Dependencies

- `internal/characters` - Character stats, equipment, and abilities
- `internal/progression` - Pure contest-progression event layer (U9);
  `defence_multiplier.go` builds `progression.Outcome`s and calls
  `progression.Classify` / `BonusEvents`
- `internal/contest` - The shared contest core (rolling + best-of-N selection)
- `internal/items` - Weapon specifications and combat messaging
- `internal/users` - Player character management and state
- `internal/mobs` - NPC character management and AI integration
- `internal/conditions` - Status effects that modify combat
- `internal/skills` - Skill system for combat skills and dual wielding
- `internal/species` - Species bonuses and unarmed combat specifications
- `internal/rooms` - Room lookup for room-line delivery
- `internal/util` - Dice rolling and random number generation
- `internal/configs` - Configuration for combat behavior and messaging

## Combat Analytics (Stage 30.1–30.2)

### Architecture
The analytics subsystem uses a ring buffer (`eventBuffer`) to capture every
combat action in real time. When the buffer reaches `maxEvents` (configured
via `Analytics.MaxEvents`), the oldest event is dropped (FIFO). A periodic
flush cycle (controlled by `Analytics.FlushIntervalSec`) aggregates the
buffer into an `AnalyticsSummary` and writes it as a single JSONL line to
the configured log path. The log is rotated by lumberjack (50 MB, 10
backups, compressed).

### CombatEvent Fields
- `SourceType` / `TargetType` — `User` or `Mob`
- `AttackType` — e.g. "unarmed", "weapon", "spell", "bash", "kick", "trip"
- `Hit`, `Crit`, `Fumble`, `Backfire`, `Fizzle` — outcome booleans
- `DamageDealt`, `DamageReduced` — integer damage values
- `DefenseUsed` — "dodge", "parry", "block", or ""
- `AttackZScore`, `DefenseZScore` — z-scores from opposed rolls
- `SourcePosition`, `TargetPosition` — "standing", "prone", etc.
- `SourceIsGrappleController`, `TargetIsGrappleController` — booleans
- `RoundNumber` — combat round counter

### AnalyticsSummary Fields
Aggregated totals (hits, misses, crits, fumbles, backfires, fizzles, total
damage), per-attack-type breakdowns (`ByAttackType`), defense success
counts (dodge/parry/block), matchup counts (PvM/MvP/PvP/MvM), position
hit rates, grapple controller hit rates, average z-scores, and round range.

### Recording Functions
- `RecordAttack()` — standard auto-attacks
- `RecordSpecialMove()` — bash, kick, trip, grapple, mutations
- `RecordSpell()` — spell resolution events

### Query Functions (Stage 30.2)
- `GetSummary()` — full aggregated summary of all buffered events
- `GetFilteredSummary(attackType)` — summary filtered to one attack type
- `GetBufferLen()` — current event count in buffer
- `ResetBuffer()` — clears buffer, returns count cleared
- `ExportNow()` — immediate flush to log file
- `GetAttackTypes()` — map of attack type → event count

### Admin Command: `combatstats` (Stage 30.2)
Subcommands: `summary [type]`, `types`, `matchups`, `defense`, `position`,
`reset`, `export`. All output uses `templates.GetTable()` for tabular
display. See `internal/usercommands/admin.combatstats.go`.

## Typical Combat Round Walkthrough (Player vs Mob)

This traces one full round for a player with sword + shield fighting an
armed mob with a shield. The player uses bash on cooldown and occasionally
casts offensive spells. Both characters are standing, not grappled.

### 1. Round Tick Fires: `DoCombat()`

`hooks/NewRound_DoCombat.go` — The engine emits a `NewRound` event each
tick. `DoCombat` is the listener:

```
DoCombat(evt)
  handlePlayerCombat(evt)    // all players act first
  handleMobCombat(evt)       // then all mobs act
  handleAffected(...)        // death/disable resolution
```

### 2. Player's Turn: `handlePlayerCombat()`

`hooks/NewRound_DoCombat.go` — Loops every online user. For each player
in combat:

#### 2a. NoCombat Condition Check
If the player has a `NoCombat` condition flag, skip the entire combat turn. This
check happens before anything else.

#### 2b. (deleted) Shield Decay
There used to be a `handlePlayerShieldDecay(user)` step here, decrementing the
shield condition a SECOND time on every combat round while the condition tick
had already decremented it once. The ward is condition 119 now (Conviction Ward
since messaging M6 slice 1; 135 and 136 are the other two wards), decays once a
round with every other record, and narrates its end wherever it ends rather
than only in combat. The helper and its mob-side twin are deleted (conditions
unification, 2026-09-12). A combat shield therefore lasts about twice as long
as it did on prod. The owner ruled that longer combat duration intended
behaviour, not a regression to fix (2026-09-14).

#### 2c. Fold Casting Check
`handlePlayerFoldCasting(user, userId)` — If the player typed
`cast fireball` last round, `c.IsCasting()` is true (Activity machine
is in Casting state):

1. Prone/disabled check — breaks concentration immediately.
2. Conviction cost — proportional to folds gained this round:
   `roundCost = (totalConvictionCost * foldDelta) / foldsNeeded`.
   If conviction is too low, the spell fizzles.
3. Fold accumulation — folds double each iteration:
   0 -> 1 -> 2 -> 4 -> 8 -> ... until `foldsNeeded` is reached.
4. When complete, calls `resolveSpell()`:
   - Harm spell vs mob: `spellAttack = Willpower + SpellcastingSkill`,
     opposed roll vs target's defense (usually Willpower).
   - Damage: `CalcRawDamage(Willpower, spellcastingRank,
     spellDmgMult * weaponSpellDmgMult, ChannelMagical)`.
   - Applies `GetMagicalMitigation()` from target's gear.
   - Z-score <= -2.0 = backfire (damages caster).
   - Z-score >= 2.0 = crit (skill-scaled damage; skips mitigation up to the
     curve's knee and loses the overflow above it, #465).
5. Triggers spell discovery chance, skill progression.
6. Returns `true` — player skips normal melee this round.

If the player is NOT casting, flow continues to melee.

#### 2d. Aggro Check
If `user.Character.Aggro == nil`, skip (player not in combat).

#### 2e. Cancel Combat-Incompatible Conditions
`CancelConditionsWithFlag(conditions.CancelIfCombat)` — strips conditions like stealth.

#### 2f. Flee Check
`handlePlayerFlee(user, uRoom, userId)` — if the player typed `flee`,
attempts escape. On success, player leaves combat.

#### 2g. PvM Dispatch: `handlePlayerVsMob()`

`hooks/NewRound_DoCombat_helpers.go` — The main player attack sequence:

1. **Target validation** — mob exists, same room (or reachable via exit
   for ranged).
2. **Rounds waiting** — If `RoundsWaiting > 0` (from bash or weapon
   wind-up), decrement and show a preparation message via
   `GetWaitMessages()`. This is how bash costs a round: last round the
   player used bash, it set `RoundsWaiting = 1`, so this round the
   player only sees a flavor message. Skip to mob's turn.
3. **Grapple progression** — `processGrappleProgression()` handles
   clinch to ground advancement.
4. **Moon mods** — `applyMoonMods()` temporarily adjusts stats for
   mutated characters based on moon phase.
5. **THE ATTACK** — `combat.AttackPlayerVsMob(user, defMob)` (see
   Section 3 below).
6. **Post-attack bonuses:**
   - Conviction Surge condition: +15% damage if active.
   - Adrenaline Surge mutation: bonus damage when low HP.
7. **Crit effects** — `applyPvMCritEffects()`: parry crits attempt
   disarm, dodge crits create grapple opportunity.
8. **Apply conditions** from attack result (crit conditions on target).
9. **Dispatch messages** to player, room, defender room.
10. **Mob concentration break** — if the mob was casting and got hit,
    roll Willpower vs damage% to see if concentration holds.
11. **Scripting hook** — `onHurt` mob script fires.
12. **Hostility** — mob's group becomes hostile to the player.
13. **Mob retaliates** — if mob wasn't already aggro'd, it attacks back.
14. **End check** — if either is at 0 HP, end aggro. If player won,
    `handleAutoRetargetPlayer()` finds the next mob.

### 3. The Core Attack: `combat.AttackPlayerVsMob()`

`combat/combat.go` — Wrapper that calls the shared admission/resolution path,
then applies side effects:

```
attackResult, _ = resolveCombatRound(user.Character, &mob.Character, User, Mob, ctx)
mob.Character.ApplyHealthChange(-totalDmg)
mob.Character.TrackPlayerDamage(userId, dmg)  // loot attribution
user.Character.OnStatUse("strength")          // progression
user.Character.OnStatUse("dexterity")         // progression
if hit: user.Character.OnSkillUse(combatSkill)
if crit: user.Character.OnCriticalSuccess(combatSkill)
if fumble: user.Character.OnCriticalFailure(combatSkill)
if dualWield: extra OnSkillUse(WeaponCombat)
user.PlaySound("hit-other"/"miss", "combat")  // MSP sound events
```

### 3a. Inside `calculateCombat()` — Step by Step

`combat/combat.go` — Orchestrator calling helpers in `combat_helpers.go`:

**Step 0: StatMod Bonuses**
```
statModDBonus = sourceChar.StatMod("damage")   // flat bonus to damage
extraAttacks  = sourceChar.StatMod("attacks")  // extra attack passes
openingStrikeLeft = (Aggro.Type == SurpriseAttack)  // U10d: ONE swing, not a
                                                    // guaranteed crit
```

**U10d — the opening strike.** A surprise attack no longer auto-crits and no
longer re-rolls its chance on every swing. `openingStrikeLeft` is set once per
round here, then captured into a per-swing local and cleared **immediately,
before the contest runs**, inside the swing loop. That one swing:

- passes `critOnWin` to `resolveDefenseOutcome`, so it crits if (and only if) it
  wins the contest cleanly, unfloored and unfumbled (`resolveDefenseOutcomeCore`);
- multiplies its crit **mean** by `sdp.openingStrikeMult` =
  `CritDamageMultiplier(skullduggery) × SurpriseOpeningStrikeMultiplier`
  (`OpeningStrikeMultiplier`, `crit_damage.go`).

Clearing on the THROW rather than on the first landing swing is deliberate:
`calcHitDamage` runs only under `res.hit`, so a miss, fumble or deflection would
otherwise leave the flag set and hand the ambush one fresh roll per swing.
Pinned by `TestSurpriseRound_ExactlyOneSwingIsUpgraded`.

**U10d narration (Task 14).** The same per-swing flag drives the copy. Exactly
one line per ambush round is marked as the opener, and the invariant is stated
on the CATEGORY rather than on the banner text: the opener's lines carry
`messaging.CategorySurpriseAttack` and nothing else does, whatever the outcome.
That is the category's first producer, and it appears in NEITHER verbosity
suppression allowlist (`verbosity.go` — the tables are allowlists of what MAY be
dropped, so absence means always-shown), so the deciding swing survives medium
and light verbosity while the ordinary hit bands around it do not.

`surpriseAttackBanner` used to be computed once per round and handed to every
swing, so a four-swing ambush printed four identical banners and nothing told
the player which line was the opener. It is now applied to one swing, and only
when that swing is narrated by the GENERIC weapon message pool. **It is
deliberately absent from `openingStrikeDefendedLines`**, whose prose names the
opening blow itself: the banner costs 20 rendered columns, and a 20-column
marker plus two names plus a damage band cannot fit an 80-column line. Colour is
not a substitute for it (the playtest harness strips colour), which is why the
generically-narrated opener keeps a TEXT marker.

An ANSWERED opener (`openingStrike && defended`) swaps its line for
`openingStrikeDefendedLines`, which names the dodge, parry or block that won.
**Scope trap:** that is the DEFLECTION path only. `hitResolution.defended` has
exactly one assignment site and its own docstring records that it is false on
every clean-win, fumble and defensive-crit path — so a defensive crit does NOT
arrive here, and `sendDefenseMessages` (which keeps its personal AND room lines
there) is what narrates that outcome. The composite replaces the line the swing
would otherwise have carried rather than adding one. It sends no room line when
the swing was deflected, because `sendDefenseMessages` covered the room; it DOES
send one when the deflection let nothing through, which is the only case that
would otherwise lose the room line the pool used to supply. Pinned by
`surprise_narration_test.go`, including an 80-column width guard at the p90
authored mob-name length.

**Step 1: Attack Count** — `calcAttackCount()`
```
attackCount = 1 + floor(Dexterity / 50) + extraAttacks
  e.g., DEX 120: 1 + 2 + 0 = 3 attack passes

Then multiplied by:
  ResourceMultiplier(stamina)    // smooth penalty as stamina drains
  encumbrance penalty            // if overloaded
  minimum 1
```

**Step 2: Collect Weapons** — `collectAttackWeapons()`
- Main hand: sword (ItemId > 0) — added.
- Offhand: shield (Type = Shield, NOT Weapon) — not added.
- Extra arms (mutation): `ExtraArm1`/`ExtraArm2` added as additional weapons.
- A pair's second hand that `Character.IsBlockedBy2H` reports filled by its
  partner's two-hander swings nothing, neither a fist nor a weapon still
  held there (#680: a scour can shrink a grown wearer under worn gear).
- Result: 1 weapon (the sword). No dual-wield penalty applies.

**Step 3: Per-pass loop** (3 passes for DEX 120):

For each pass, for each weapon (just the sword):

**Step 3a: Build Weapon Setup** — `buildWeaponSetup()`
```
ws.weapon      = the item being swung (zero Item = bare hands / a fist)
ws.attacks     = weapon.GetDistributionDamage() attacks (damage distribution,
                 NOT the swing count)
ws.baseDmg     = weapon base damage
ws.weaponDmgMult = item's damage_multiplier (e.g. 1.2)
ws.weaponSpeed = item's speed multiplier, or UnarmedSpeedMultiplier for a fist
ws.isOffhand   = idx > 0
ws.penalty     = calcDualWieldPenalty(...)
// Racial bonus: weapon.StatMod(RacialBonusPrefix + targetSpecies)
```

**Swing count is NOT computed here.** `buildAttackPlan` calls `calcSwingCount`
separately, per weapon:
```
ws.swingCount = calcSwingCount(sourceChar, ws.weapon, ws.weaponSpeed,
                               extraAttacks, ws.isOffhand)
// 1 + (dex-50)/100 * speed * (1 + skill*SkillWeight/softCap)
//   skill = GetCombatSkillLevelFor(ws.weapon) — THAT weapon's skill, not the
//   main hand's (fixed 2026-08-27; a fist beside a sword used to count at
//   weapon-combat)
// offhand: *= 0.5 + (dualSkill*SkillWeight/50)*0.5, dualSkill keyed on
//   IsUnarmedStyle (the STANCE) and deliberately not per-weapon
// then *= stamina, encumbrance, haste, position multipliers
// Conditions.Effect(EffectAttacksCap) > 0: clamps swingCount to that cap (the 118
//   Recovering record ships attacks_cap: 1)
// Hard cap: max 4 swings per weapon
```
`Character.GetModifiedAttackCount` was the pre-`calcSwingCount` version of this
and was **deleted on 2026-08-27**; it had had no production caller since
`calcSwingCount` replaced the old outer-loop `calcAttackCount` × inner-loop
`ws.attacks` double multiplication.

**Step 3b: Build Damage Params** — `buildDamageParams()`
```
rawDmg = CalcRawDamage(Strength, combatSkillLevel, weaponDmgMult,
                        ChannelPhysical)
       = Strength * SkillMultiplier(rank) * weaponDmgMult * 0.30

Example at STR=120, rank=10, weaponDmgMult=1.2:
  SkillMultiplier(10) = 1.0 + (3.0-1.0) * sqrt(10/50) = 1.894
  rawDmg = 120 * 1.894 * 1.2 * 0.30 = 81.8

dmgMean = ApplyMitigation(rawDmg, mob.GetPhysicalMitigation(),
                          MitigationCurveFor(ChannelPhysical))
  e.g., mob has 20% phys mitigation (below the knee, so it counts in full):
  dmgMean = 81.8 * 0.80 = 65.4
critReduction = MitigationCurveFor(ChannelPhysical).CritReduction(mitigation)
  (0 at or below the knee; see "Mitigation curve (#465)")

Further multiplied by:
  ResourceMultiplier(health)         // HP-based melee penalty
  ProneAttackMultiplier (if prone)   // 0.80x
  Mutation damage multiplier         // if any
```

`swingDamageParams` carries NO variance field. Spread is derived at the
point of roll, from the mean actually being rolled, by `dice.RollStat`
(`stdDev = mean * RollSpread`). A stored variance cannot stay correct here:
the struct holds two means (`dmgMean` post-mitigation, `rawDmgForCrit`
pre-mitigation), and the modifiers above move both after the fact.

**Step 3c: Per-swing loop** (e.g. 2 swings per pass):

For each swing:

**i. Attack Score** — `calcAttackScore()`
```
attackScore = Dexterity + combatSkillLevel - dualWieldPenalty
            = 120 + 10 - 0 = 130

Then multiplied by:
  ResourceMultiplier(stamina)          // stamina penalty
  ProneAttackMultiplier (if prone)     // 0.80x
  ProneVulnerabilityMultiplier         // 1.15x if target is prone
```

**ii. Fumble Check**
```
initialAttackRoll = dice.RollStat(130)
  mean=130, stdDev = 130 * RollSpread = 19.5
if ZScore <= -2.0: FUMBLE (miss, ~2.3% chance)
```

**iii. Best-of-All Defense** — `runBestOfAllDefense()`

The mob has defenses: dodge (always), parry (has weapon), block (has
shield). All three are rolled simultaneously:

```
For each defense in [dodge, parry, block]:
  1. Quote without mutation. Nothing is charged here; every eligible defence
     enters, with its skill term included only when affordable.
  2. defenseScore = mob.GetDefenseScoreFor(defenseType, includeSkill)
       dodge: DEX-based
       parry: weapon parry rating
       block: shield block rating
  3. Multiply by the centralized defenceEffectiveness mapping.
  4. Multiply by prone penalties if applicable.
  5. Hand the scores to RunContest: ONE attack roll contested by every defence
     entry, with ContestFloor applied to the outcome. runBestOfAllDefense no
     longer rolls anything (U1) and no longer floors anything itself (U6).
  6. The core returns an ATTACK-positive margin; runBestOfAllDefense flips it
     once at the seam so bestDefenseResult.margin stays DEFENCE-positive
     (margin = defenseRoll.Value - hitRoll.Value).
  7. Keep the defense with the HIGHEST margin, then commit only that candidate.
```

**iv. Resolve Defense** — `resolveDefenseOutcome()`
```
Fumbles first (unchanged, self-relative z <= -2.0), then:

attackWon := best.margin <= 0
  ContestFloor has ALREADY flipped the winner and stamped the +-1 sentinel
  inside RunContest, so this one expression covers floored and unfloored alike.
  There is no second floor here. Do not add one.

if not floored:
  attackWon and attackCrit -> CRIT HIT
  defence won and defenseCrit -> defence crit (disarm / grapple opportunity)
  Crit only ever fires for the side that WON. A floored outcome carries the
  sentinel, not a real margin, so promoting it would hand a decisive result to
  the side that lost the roll. forceCrit (sleeping victim) is exempt from both
  gates: it is decided before the roll, so it forces the win too.
  The AttackCrit debug line logs the value the verdict compared (critZ) and
  its basis: margin, selfz (no defence rolled) or forced (#481), carried on
  hitResolution.critZ / critBasis. It no longer logs the self-relative z.

attackWon -> HIT
otherwise -> defence succeeded. Send the defence message, progress the defence
             skill. A floored save names its REAL winning defence, because the
             contest picked one -- the deleted last-resort path always claimed
             a dodge.
```

**M4c: `sendDefenseMessages` owns no banding rule of its own.** It takes a
`defenceBand{crit, margin}` struct and hands both fields straight to
`items.RenderDefenseMessage` -- the same function every other channel
narrates through. `margin` comes from `meleeDefenceMargin(best
bestDefenseResult) float64`, the ONE derivation of a melee defence's
normalized, defence-positive margin (0 when floored); `DefenceMitigation`
(the damage curve above) and the narration band both read it, so the two can
never disagree about how decisive a defence was. Before M4c, melee banded on
`best.defRoll.ZScore` through the now-deleted `items.GetDefenseMessage` --
the defender's own roll against their own mean, decisive about nothing: a
defender who rolled well for themselves and still barely scraped the swing
narrated as though they had dismissed it.

**Task 4c: `meleeIdentityTag(c *characters.Character) string`** is what
`sendDefenseMessages` and `fillCounterMessages` (`counter.go`) substitute for
`items.TokenActor`/`items.TokenActee` now, instead of a bare `c.Name`. It
dispatches on `c.GetUserId() > 0` to `c.GetPlayerName(0).String()` or
`c.GetMobName(0).String()`, the same FormattedName primitives
`RenderChannelDefenceMessages`' own callers (mobcommands/usercommands'
skill_move_defence.go, taunt.go, throw.go, shoot.go) already use to build
`ChannelDefenceIdentities` -- not a second way to tag an identity. Melee's
`defense-messages/` content still wraps `{actor}`/`{actee}` in the
unregistered `fg="mob"`/`fg="user"` aliases (accepted cost of the owner's
"fix the substitution, not the call sites" ruling: it changes colour for
every player, all the time, not only in the dark), but the SUBSTITUTED value
is now a self-contained `<ansi fg="mobname">Name</ansi>` span regardless, so
`messaging.Anonymize`'s `nameTagPattern` matches it wherever it lands --
nested inside that wrapper, or bare. The content-level guard this enables,
`TestObserverIdentityTagsAreAnonymizable`, lives in
`internal/guards/shipped_narration_data_guard_test.go` alongside `TestNoLegacyRoleKeysInShippedData`,
which it is modeled on.

**v. Momentum** — `sourceChar.UpdateMomentum(hit)` — consecutive
hits/misses affect stance display text.

**vi. If HIT** — `calcHitDamage()`
```
The crit flag is decided during hitroll resolution (see margin_crit.go) and
passed in. calcHitDamage does NOT re-derive it. U10d: the opening-strike flag
does NOT select the crit branch either — only the crit verdict does.

  CRIT: mean = rawDmgForCrit * critDmgMult * (1 - critReduction)
                                         // PRE-mitigation, less the overflow
                                         // above the curve's knee (#465)
        if openingStrike { mean *= openingStrikeMult }        // U10d ambush
        damage = dice.RollStat(mean)
        Apply crit conditions to target.

Normal hit:
  damage = dice.RollStat(dmgMean)  // POST-mitigation
  Round to nearest int, minimum 0.

RollStat derives stdDev from the mean it is given, so each branch gets a
spread proportional to its own mean. Do not reintroduce a shared,
pre-computed variance — the crit branch then inherits the mitigated mean's
(narrower) spread.

For the same reason, chunk 5.11g's critDmgMult multiplies the MEAN, before
the roll. Scaling the rolled result instead would stretch the spread by the
multiplier and make high-skill crits wildly swingier.
```

**vii. Build Messages** — `buildAttackMessages()`
```
Select message template by weapon subtype + damage percentage.
Apply token replacements ({actor}, {actee}, {itemname},
  {damage description}, {stance}, {position}, {momentum}).
Wrap in *** *** for crits, !!! !!! for fumbles.
Send to attacker, defender, room observers.
```

The crit frame is `critBannerOpen` / `critBannerClose`. The close joins the
last word with a no-break space (U+00A0) so the wrapper, which breaks only at
an ASCII space, never strands the closing `***` on a line alone (#455).

**viii. Pet Damage** — `applyPetDamage()` — 20% chance the player's pet
joins in with bonus damage. Its `toDefenderMsg` names the pet via
`sourceChar.Pet.DisplayName()`; `hideIdentitiesInPersonalLines`
(`combat.go`) hides that name from a blind defender the same way it hides
the owner's, by `sourceChar.Pet.PlainName()` (M4d PR 2 followup 2), but
never from the owner's own line.

**Step 4: Accumulate** — all damage from all passes, swings, and weapons
adds up in `AttackResult.DamageToTarget`.

### 4. Mob's Turn: `handleMobCombat()`

`hooks/NewRound_DoCombat.go` — Loops every mob instance:

#### 4a. Pre-checks
Mob alive? Has aggro? Not in NoCombat condition? Load room. Cancel
combat-incompatible conditions. (The inline shield-decay branch that used to sit
here, symmetric with the player helper, is deleted; see 2b above.)

#### 4b. Fold Casting Check
`handleMobFoldCasting(mob, mobRoom)` — Same fold system as players. If
`mob.Character.IsCasting()` is true (Activity machine is in Casting state),
folds accumulate. On completion, spell resolves via `resolveMobSpell()`.

#### 4c. AI Decision: `handleMobAIDecision()`

`hooks/NewRound_DoCombat_helpers.go` — The mob decides whether to use a
special ability instead of basic melee:

```
if rand(100) < mob.ActivityLevel:
  1. Try ChooseCastAction(mob) -- picks a spell if available, off cooldown
  2. If no spell: ChooseSpecialMove(mob, target) -- bash, grapple, etc.
  3. If chosen: mob.Command(chosenMove), return true (skip melee)

Fallback: CombatCommands list
  if rand(100) < mob.ActivityLevel:
    Pick random CombatCommand, execute, return true
```

The mob might bash the player (using the same `Bash()` function, which
sets `RoundsWaiting = 1` on the mob's aggro), cast a spell, or execute a
scripted combat command.

#### 4d. MvP Dispatch: `handleMobVsPlayer()`

`hooks/NewRound_DoCombat_helpers.go` — If the mob does normal melee:

1. **Target validation** — player exists, same room.
2. **Downed grace** — `handleMobDownedGrace()`: if the player is
   disabled (HP/STA/CONV <= 0), the mob circles for
   `CoupDeGraceRounds` before delivering a finishing blow.
3. **Hidden check** — can't hit hidden players.
4. **Reciprocal aggro** — if player wasn't already fighting this mob,
   set their aggro.
5. **Party auto-attack** — `handlePartyAutoAttack()`: party members
   auto-engage the mob.
6. **Grapple progression** — same as player side.
7. **Target switch AI** — 10% chance the mob switches to a different
   player in the room (requires combat skill >= 30).
8. **Weapon pickup** — if disarmed, tries to equip a weapon from
   inventory.
9. **Rounds waiting** — if mob used bash last round, show wind-up
   message and skip this round.
10. **Moon mods** — apply to the defending player (mutated characters
    get stat boosts).
11. **THE ATTACK** — `combat.AttackMobVsPlayer(mob, defUser)`:
    Same `calculateCombat()` pipeline but with Mob as source, User as
    target. `MobDamageMultiplier` config scales mob damage. Player's
    defense sequence: dodge (DEX), parry (weapon), block (shield) —
    the shield is critical here, it provides `combatvocab.DefenceBlock` with a
    high effectiveness.
    - **Defender progression:** Player gets `OnStatUse("dexterity")`
      for reacting to attacks.
    - **Resource depletion progression:** Moved to regen tick in
      `NewRound_AutoHeal.go` — smooth curve replaces old 25% threshold.
      See `characters/context.md` for details.
12. **Ward reduction**: NOT flat damage off the top. It contributes
    mitigation POINTS, read by `Character.GetPhysicalMitigation` through
    `Conditions.Effect(conditions.EffectMitigationFlat)`, summed with gear, natural
    armor, species armor and the `physical_mitigation` statmods, and the whole
    sum is divided by 100 to become the mitigation FRACTION the damage
    pipeline applies. Every ward (119, 135, 136) declares
    `mitigation_flat: magnitude`; 135 and 136 also declare
    `mitigation_magical` and 136 `mitigation_conviction`, read by the
    magical and conviction mitigations the same way. `preferredSpell`
    (`ai.go`) casts `conviction-ward` when no ward is up:
    `Conditions.HasFamily(conditions.FamilyWard)`. Its `heal` branch (below
    30% health) reads the heal family the same way, so it does not recast a
    heal while one is running: `HasFamily(conditions.FamilyHeal)`.
13. **Adrenaline Surge** — mutation check for bonus damage.
14. **Crit effects (defender is player):**
    - Parry crit: player attempts to disarm the mob.
    - Dodge crit: player gets a grapple opportunity.
15. **Charmed mob assist** — charmed mobs in room help the player.
16. **Apply conditions and messages** to player and room.
17. **Concentration break** — if player was casting and got hit,
    Willpower vs damage% check to see if concentration holds.
18. **Offhand break** — chance the player's shield gets damaged.
19. **Mob attacker progression** (Stage 38.3) — if `MobProgressionEnabled`:
    - `mob.Character.OnStatUse("strength")` / `OnStatUse("dexterity")`
    - If hit: `mob.Character.OnSkillUse(combatSkill)`
    - If crit: `mob.Character.OnCriticalSuccess(combatSkill)`
    - If fumble: `mob.Character.OnCriticalFailure(combatSkill)`
20. **End check** — if either at 0 HP, end aggro.

### 5. Resolution: `handleAffected()`

`hooks/NewRound_DoCombat.go` — After all player and mob combat resolves:

**For each affected player and mob** (a backstop: damage routed through
`ApplyHarm` has already queued an attributed `CharacterDied`, which
`RouteAttributedDeath` resolves):
```
if shouldSweepReap(char):   // Health <= 0, alive, no death queued
  char.Die(state.ActorRef{}, life.TriggerHealthZero)
```

`Die` runs the Life machine: a player goes Dead, Respawning, Alive in the
same call (the respawn teleport is the Respawning observer); a mob stays at
Dead and the instance cleanup despawns it. No command is involved; the player
command `suicide` was removed 2026-12-04 (plan 3c O23). The mob command
`suicide` stays, for content's `suicide vanish`.

### 6. Bash Cooldown Flow (Specific Example)

**Round N:** Player types `bash`.
- `usercommands.Bash()` executes immediately (not during the round tick).
- Checks shield equipped, checks `special-move` cooldown.
- Opposed roll: `(WeaponCombat + Strength)` vs `(mobSkill + DEX)`.
- If hit: `CalcRawDamage(STR, weaponCombatRank, BashDamagePercent,
  ChannelPhysical)` with mitigation applied.
- If knockdown roll succeeds: mob goes `PositionProne` for 2+ rounds.
- Sets `user.Character.Aggro.RoundsWaiting = 1` (the attack cost).

**Round N+1:** `handlePlayerVsMob()` fires during the tick.
- `RoundsWaiting > 0`: decrements to 0, shows wind-up message via
  `GetWaitMessages()`. Player does NOT get a normal attack this round.

**Round N+2:** Player attacks normally again (`RoundsWaiting == 0`).
- Full `calculateCombat()` runs.
- If mob is still `PositionProne` from the bash:
  - Player gets `ProneVulnerabilityMultiplier` (1.15x) bonus to attack.
  - Mob defense scores get `ProneDodge/Parry/BlockPenalty`.
  - Mob attack gets `ProneAttackMultiplier` (0.80x) and
    `ProneDamagePenalty`.

### 7. Difficulty Display (`descriptions.go`)

The `GetDifficultyDescription(difficulty int)` function converts spell
difficulty integers (0-75) into qualitative labels for player-facing display:
trivial, simple, moderate, challenging, demanding, formidable, masterwork.
Used in spell UX to communicate challenge without exposing numeric difficulty
values directly.

### 8. File Map After Refactor (Stage 37.1a+)

> **Historical.** This table records the Stage 37.1a refactor and is not
> maintained. The canonical file list is the `## Files` table further down; when
> the two disagree, that one is right.

| File | Contents |
|------|----------|
| `combat/combat.go` | `calculateCombat()` orchestrator (~80 lines), `AttackPlayerVsMob`, `AttackPlayerVsPlayer`, `AttackMobVsPlayer`, `AttackMobVsMob`, `GetWaitMessages` |
| `combat/combat_helpers.go` | Extracted helpers: `AttackSubtype` (the one weapon-type rule), `attackSubtypeWith` (that rule for one weapon slot), `calcAttackCount`, `collectAttackWeapons`, `buildWeaponSetup`, `buildDamageParams`, `calcAttackScore`, `calcCritThreshold`, `calcDualWieldPenalty`, `filterDefensesForThirdParty`, `runBestOfAllDefense`, `resolveDefenseOutcome`, `calcHitDamage`, `buildAttackMessages`, `applyPetDamage` |
| `combat/damage_pipeline.go` | `CalcRawDamage`, `ApplyMitigation`, `SkillMultiplier`, `ResourceMultiplier`, `MitigationCurveFor`, `EffectiveMitigationFor`, `DamageScale`; `GetConvictionDamageDescription` (third person, "their resolve") and `GetConvictionDamageDescriptionToTarget` (the same bands in second person, "your resolve", for the line the taunted or countered player reads, #262); `GetWordlessConvictionDamageDescription` and `GetWordlessConvictionDamageDescriptionToTarget` (the same two readings for a taunt made without words, where the insult bands read as fear and dread instead, M6 slice 3) |
| `combat/crit_damage.go` | `CritDamageMultiplier`, `CritOrMitigatedDamage`, `CritOrMitigatedDamageScaled` (crit reduced by the curve's overflow, #465) |
| `combat/mitigation_curve.go` | `MitigationCurve`, `EffectiveMitigation`, `MitigationCurve.CritReduction` (#465) |
| `combat/margin_crit.go` | `ContestCrit`, `ContestCritThreshold` |
| `combat/crit_floor.go` | `ApplyCritFloor`, `AttackContestCrit`, `DefenseContestCrit`, `AttackCritFloor`, `DefenseCritFloor` |
| `combat/attackresult.go` | `AttackResult` struct (includes `Hit`/`CleanHit` — dealt damage vs. won the contest, see the Task 10/14 section — `DefenseAttempts`, `AttackZScore`, `DefenseZScore`, `ParryCritDetected`, `DodgeCritDetected`), `SwingEvent`, `SwingDefence`/`SwingDefences` (U10b-1; see "Defender progression" below) and message helpers |
| `combat/ai.go` | `ChooseSpecialMove`, `ChooseCastAction`, `GetAIProfile`, AI profiles, viability checks (`CanUseBash`, `CanUseKick`, etc.), scoring functions |
| `combat/criteffects.go` | `AttemptCritDisarm`, `SetGrappleOpportunity`, `HasGrappleOpportunity`, `GetGrappleOpportunityBonus`, `ClearGrappleOpportunity` |
| `combat/grapple.go` | `AttemptGrapple(attacker, defender, room)` (both scores pay their own sight ramp), `ApplyGrappleResult`, `CheckClinchProgression`, `CheckGroundedEscape`, `ApplyPositionProgression`, `IsThirdPartyAttack` |
| `combat/grapple_narration.go` | `renderGrappleEvent` (unexported), reads grapple's `crit_failure` and `disarm` events from `internal/movenarration` for `HandleGrappleCritFailure` and `AttemptCritDisarm`. These two results are shared by both `mobcommands/grapple.go` and `usercommands/grapple.go`, so the rendering lives here rather than in either twin's move_narration.go-style helper (M4e-1) |
| `combat/grapple_move.go` | `ExecuteGrappleMove`, `GrappleMoveResult`, `GrappleMoveDisarmWeapon` |
| `combat/skill_moves.go` | `ExecuteSkillMove`, `SkillMoveResult`, `SkillMoveParams`. U6b Task 10: `SkillMoveResult.IsCounter` echoes `SkillMoveParams.IsCounter` so counter-tier wiring that only sees the result can refuse to fire off a move that IS a counter. Lighting plan 5b: `SkillMoveParams.Room` (a `messaging.RoomVisibility`, nil is unity) is handed to the seam's defender-side sight row; every production caller sets it and builds `Attack.Mult` from `SituationalAttackMult` with the same room (or, for the counter-swing, `messaging.SightMult` alone) |
| `combat/counter.go` | U6b Task 10 counter tier, re-keyed by the counters slice: `ExecuteCounter(defender, attacker, shape, defence, sameRoom) CounterResult` is one free counter-swing for a defensive crit, priced by `CounterDamagePercent` (0 = off-switch, handled here because `CalcRawDamage` treats `itemMult <= 0` as "unset" 0.30), routed through `ExecuteSkillMove` with `IsCounter` so the countered party defends it (charged + progressed: the countered-party economy) and no counter can chain. Four narration-relevant refusals in the primitive (nil or dead participants and the knob off-switch also return early): not `sameRoom` (the cross-room shot), `shape.Targeting != TargetSingle` (area and multi attacks earn no counter, owner ruling 2026-09-18), `defence == DefenceNone` (logged; cannot happen today), and `defence == DefenceDefy` (words answer words: every defy crit counter-taunts via `internal/actions.FireCounterTaunt`, which this package cannot call, so every exit that can see a defy win branches on it first and that function carries the same single-target gate). Narration is rendered from the WINNING DEFENCE's pool, `items.CounterPoolFor(defence)` (counter-dodge, counter-parry, counter-block, counter-quell, counter-defy; bands: weak = turned aside, normal = lands, heavy = crits), damage description appended to the two personal lines only, generic fallback when pools are not loaded. `BuildCounterTauntMessages(counterer, countered *characters.Character, crit, damage, counteredMaxCP)` renders the defy retort triad from counter-defy, tagging both identities with `meleeIdentityTag` (Task 4c) so an infrared-only observer in a dark room can no longer read the raw names off a counter-defy line. A speechless counterer (`characters.Speechless`, M6 slice 3) reads `items.CounterPoolDefyWordless` (counter-defy when it is missing) and the wordless damage text; a silenced counterer never gets here, since `actions.FireCounterTaunt` refuses it before the contest. `CounterResult.CountererUserId` lets wrappers dispatch AFTER the move outcome (`actions.DispatchCounterMessages`) |
| `combat/calculations.go` | Hit chance, crit probability, power ranking, alignment calculations |
| `combat/descriptions.go` | `GetDamageDescription`, `GetHealDescription`, `GetDifficultyDescription` helpers |
| `combat/taunt_messages.go` | Taunt/conviction combat messages; `GetTauntTriad` reads the `rhetoric` pool and `GetTauntTriadFrom(pool, ...)` any named pool (`TauntPoolRhetoric`, `TauntPoolWordless`, `TauntPoolHowl`; an unknown pool is the zero triad); `TauntTriad.WithDefenderDamage(rendered, toDefender)` swaps the damage phrase in `ToDefender` only, so the target reads the second-person form (#262) |
| `combat/analytics.go` | Ring buffer, `CombatEvent`, `AnalyticsSummary`, recording + query functions |
| `hooks/NewRound_DoCombat.go` | `DoCombat`, `handlePlayerCombat`, `handleMobCombat`, `archerReengageable`, `handleAffected`, `applyMoonMods`, `snapshotSleepingVictims` |
| `hooks/NewRound_DoCombat_helpers.go` | The extracted helpers. Rebuild this list with `grep -n "^func " internal/hooks/NewRound_DoCombat_helpers.go` rather than trusting it; as of M4d PR 2 (which deleted `replaceDarknessMessages` — identity hiding moved into `internal/combat.hideIdentitiesInPersonalLines`, above) it defines, in file order: `processAttackerProgression`, `attackerCandidates`, `processDefenderProgression`, `bestSwingDefence`, `defenceTypesUsed`, `defenceSkillFor`, `defenceStatFor`, `attackerBonusSkillAndStat`, `mobDisplayName`, `mobSeenName` (`mobDisplayName` without its hidden check, for a line sent only to readers who perceive the mob, #458), `sendVisualRoomText`, `isExcludedUser`, `sendUnsightedCombatSound`, `sendVisualElseAudible`, `mobActUnseenBy` (who must not read a hidden mob's own act, owner ruling R3, #458), `castingTargetChar`, `recordConcentrationFailure`, `handlePlayerFoldCasting`, `handleMobFoldCasting`, `handlePlayerFlee`, `handleCompanionOwnerAssist`, `handleCharmedMobAssist`, `handleOffhandBreakUserDef`, `handleOffhandBreakMobDef`, `handlePlayerConcentrationBreak`, `ordinaryMeleeEngagement`, `handleMobAIDecision`, `handleMobTargetSwitch`, `handleMobWeaponPickup`, `handlePartyAutoAttack`, `surpriseCandidate` |
| `hooks/combat_shared_helpers.go` | `simulateFoldRound`, `calcFoldConvictionCost`, `checkConcentrationBreak`, `concentrationScore`, `tryWeaponBreak`, `applyCritEffects`, `CritEffectResult`, `calcSpellDamageForCharacter` |
| `hooks/spell_resolution.go` | `resolveSpell`, `resolveAgainstMob`, `resolveAgainstPlayer` (effects apply through `applySpellEffect` in `hooks/spell_effects.go`) |

---

## Mitigation curve (#465)

Every channel sums its raw mitigation from all sources
(`Character.GetPhysicalMitigation` / `GetMagicalMitigation` /
`GetConvictionMitigation`, uncapped) and bends it through that channel's
`MitigationCurve` (`mitigation_curve.go`), read by
`MitigationCurveFor(channel)` from four knobs per channel
(`PhysicalMitigationKnee`, `...Cap`, `...Aim`, `...Bend`, and the same for
`Magical` and `Conviction`; all ship at 0.50 / 0.90 / 0.05 / 0.40):

```
EffectiveMitigation(raw, c)
  raw <= 0 or NaN -> 0
  raw <= knee     -> raw
  otherwise       -> x = raw - knee
                     min(knee + (cap + aim - knee) * x / (x + bend), cap)
```

At the shipped numbers raw 0.75 stops 67%, 1.00 75%, 1.81 84%, 3.70 90%.
It replaced a flat clamp at 0.75 (`MitigationCap(channel)`, deleted).

- **Normal hits:** `ApplyMitigation(raw, pct, curve)` is
  `raw * (1 - EffectiveMitigation(pct, curve))`. Every caller passes
  `MitigationCurveFor` of its channel: melee (`buildDamageParams`), pets,
  `ExecuteSkillMove`, spells (`calcSpellDamageForCharacter`), taunt, counter,
  riposte, throw, and `ReflectDamage`.
- **Armor piercing** (`SkillMoveParams.MitigationMultiplier`, stomp 0.5)
  scales RAW mitigation before the curve.
- **Crits:** a crit skips mitigation up to the knee and loses the overflow
  above it, `curve.CritReduction(pct) = max(0, EffectiveMitigation(pct) -
  knee)`. `CritOrMitigatedDamageScaled` multiplies the crit mean by
  `1 - CritReduction`; melee carries it as `swingDamageParams.critReduction`
  (0 in a literal built elsewhere: a full crit, never no damage). The defence
  multiplier stays skipped on crits.
- **Readers:** `EffectiveMitigationFor(char, channel)` is the value combat
  applies; `PowerScore` averages it over the three channels and the status
  sheet shows it (`effectiveMitigation` template function, `internal/templates`).
  `identify` still describes one item's own points, raw: it bands a single
  item's raw points through `mitigationQuality`, while `status` bands the
  wearer's effective value, so the two screens use the same words on
  different scales.

## Position hit modifiers (chunk 4e)

After `calcAttackScore` returns, `applyPositionHitModifiers(source, target)`
multiplies the score by the two `internal/state/position/modifiers.go`
lookups (attacker-self × target-side). Both default to 1.0 outside grapples,
so standing-vs-standing combat is mathematically unchanged.

In-grapple effect: Mount controller swinging at controlled = 1.32×;
third party attacking a mounted defender = 1.20×; mounted defender
swinging back = 0.74×.

### Outside-damage hooks (chunk 4e §5 + §7)

After each Attack* function applies damage to its target, two hooks
fire at the bottom of the damage block (guarded by DamageToTarget > 0):

- `chunk4eApplyOutsideHitDisruption(attacker, target)` — if target is a
  grapple controller AND attacker is not the partner (per
  `IsThirdPartyAttack`), shifts target's Control state one step toward
  Neutral. Deduped per round via `Character.OutsideHitDisruptedRound`.
  Gated by `Balance.ControlDegradeOnOutsideHit`.

- `chunk4eAccumulateSubInterruptDamage(attacker, target, damage, isCrit)` —
  if attacker is a third party AND the hit is a crit OR damage ≥
  `SubInterruptDamageThresholdPct × HealthMax`, adds to
  `Character.SubInterruptDamageThisRound`. Position_SubmissionTick reads
  the accumulator; if > 0 when a sub fires, forces Bad-tier outcome.

---

## Weapon Reach Utility (chunk 4c)

When a character is grappling, long weapons cannot be swung freely —
the haft catches the attacker's own body. Chunk 4c adds a multiplicative
damage penalty that scales with how much a weapon's reach exceeds the
grapple's effective radius. Short weapons (daggers, fists) pay no
penalty; polearms in mount are severely degraded. All logic lives in
`internal/combat/reach.go`.

### Functions

**`PositionReachRadius(s position.State) float64`**
Returns the effective constraint radius (meters) for a given position:
- Non-grapple states → 0.0 (no penalty, any weapon)
- Clinch, BackStanding → `ReachStandingGrappleRadius` (default 0.5 m)
- All ground grapple states (Mount, Guard, etc.) → `ReachGroundGrappleRadius`
  (default 0.3 m)

**`ReachUtility(weaponReach, posRadius float64) float64`**
Returns `min(1.0, posRadius / weaponReach)`, floored at `ReachUtilityFloor`
(default 0.15). A dagger (0.30 m) in mount (radius 0.30 m) scores 1.0 —
full damage. A sword (1.00 m) in mount scores 0.30 — 30% of normal.

**`ShouldBludgeon(weaponReach, posRadius float64) bool`**
True when `weaponReach > posRadius` (i.e., weapon exceeds grapple radius).
Drives the narration swap described below.

**`CalcReachAdjustedItemMult(weapon Item, attacker *Character) float64`**
Pipeline-integration helper called in `combat_helpers.go:buildWeaponSetup`
for every swing. Resolves weapon reach (via `items.ResolveReach`), reads
the position radius via `PositionReachRadius(attacker.Position.State())`,
and returns the adjusted `DamageMultiplier` (weapon's base multiplier
scaled by `ReachUtility`). Natural-attack paths (mob unarmed, claws, bite)
use `items.ResolveNaturalReach(subtype)` directly and do not go through
this helper.

### Bludgeon narration

When `ShouldBludgeon` fires in `combat_helpers.go:buildAttackMessages`,
the message subtype is swapped to `Bludgeoning` before calling
`items.GetAttackMessage`. Effect: "you slam the iron sword's pommel into
the bandit's ribs" instead of slashing narration. Damage math is unchanged;
the swap is cosmetic only.

**Exempt subtypes (no swap):**
- Natural-blunt: Fist, Claws, Bite, Sting, Slam, Trample, Lash, Blast, Gore, Maul, Pounce, Whipping
- Caster: Wand, Sceptre, Staff

**Affected subtypes (swap fires):** Slashing, Cleaving, Stabbing.

**Always swapped:** a subtype `items.MeleeSwingNarratedAs` re-narrates borrows
that subtype's swing lines regardless of reach. Today that is Shooting, as
Bludgeoning, so `shooting.yaml` authors only `prepare` and `wait` (#541).

### Balance knobs (`Balance` section in config)

| Knob | Default | Effect |
|------|---------|--------|
| `ReachStandingGrappleRadius` | 0.5 m | Constraint radius for Clinch / BackStanding. Weapons longer than this are penalised. |
| `ReachGroundGrappleRadius` | 0.3 m | Tighter constraint for ground grapples (Mount, Guard, etc.). |
| `ReachUtilityFloor` | 0.15 | Minimum damage multiplier from the reach curve. Prevents total nullification. |

---

## Submission System (chunk 4d)

The submission system is an automatic, engine-fired mechanic — no player
command triggers it. Once per grapple round, after `Position_GrappleTick`
stashes the drift-roll snapshot, `Position_SubmissionTick.go` checks
whether either side of the pair has a sub-attempt window open and, if so,
rolls a fresh opposed check and applies the outcome.

### Key files

- `internal/combat/submission.go`: `RollSubmissionAttempt(attempter,
  recipient, subType, room)` (both scores pay their own sight ramp), tier
  classification (`ClassifySubmissionTier`), `SubmissionTier` enum,
  `SubmissionAttemptResult` struct, `Role` enum (RoleTop / RoleBottom).
- `internal/combat/submission_outcome.go` — `ResolveSubmissionOutcome`,
  policy dispatch helpers (`applyBadTier`, `applyMercyRelease`,
  `applyDeathCascade`, `applyBrokenLimbCondition`, `applyStunnedCondition`).
  Also houses `RegisterSubmissionMessaging` — the callback registration
  point for T11 narration hooks (avoids a combat → hooks import cycle).
- `internal/hooks/Position_SubmissionTick.go` — per-round observer.
  Iterates active characters, gates on the controller side, calls
  `EvaluateSubAttempt` to decide role + eligibility, then calls
  `RollSubmissionAttempt` + `ResolveSubmissionOutcome`.
  See `internal/hooks/context.md` "Position_SubmissionTick" for the
  full observer walkthrough.

### Roll formula

`RollSubmissionAttempt` fires a SEPARATE opposed roll from the chunk-4b
drift roll. Drift gates the opportunity window; this roll resolves the
attempt:

```
attackerScore = attempter.Strength
              + attempter.UnarmedCombatSkill × SkillWeight
defenderScore = recipient.Strength
              + recipient.Vitality
              + recipient.UnarmedCombatSkill × SkillWeight
```

Both sides are rolled by the shared contest core: `RollSubmissionAttempt`
calls `RunContest(atkScore, []contest.Entry{{Score: defScore}})`, so the
one symmetric floor applies here like everywhere else.

Note the skill weight: since U6b Task 13 both sides use the global
`SkillWeight`, same as every other additive contest score. The old
sub-only weight knob (1.5, a regime shared with nothing else) is
deleted. See "Contest core (chunks U1 to U6)" above.

### Tier classification

`ClassifySubmissionTier(success bool, stunCrit bool, attackerZ float64)
SubmissionTier` maps the roll result to one of four tiers. `stunCrit` is
decided in `RollSubmissionAttempt` as a margin crit: the normalized
contest margin (`Result.Margin / (AttackRoll.StdDev × √2)`) measured
against `CritBarFor` over both sides' unarmed-combat ranks, never on a
floored outcome (U6b Task 13 — the old self-relative z-threshold was
opponent-blind, a flat ~2%; the margin form models at 18-62% depending
on matchup, accepted for playtest). The bad band stays self-relative ON
PURPOSE: a fumble is the attempter's own blunder.

| Tier | Condition | Effect |
|------|-----------|--------|
| `SubTierBad` | Attacker failed AND attackerZ < `SubBadZThreshold` | Attempter falls Prone; grapple breaks to Standing. |
| `SubTierNeutral` | Attacker failed, z >= threshold | No effect; grapple continues. |
| `SubTierSuccess` | Attacker succeeded, no stun-crit | Apply attempter's `SubmissionPolicy`. |
| `SubTierCrit` | Attacker succeeded, stun-crit (margin >= `CritBarFor`) | Apply policy + apply Stunned condition (id 84) to recipient when policy is mercy. |

### Policy outcome ladder

`ResolveSubmissionOutcome` dispatches to per-policy helpers based on
`attempter.SubmissionPolicy`. It returns a `SubmissionOutcomeEffects`
(`StunnedVictim`, `BrokenLimbVictim`, `BrokenBodyPart`) naming the
silent-start conditions it actually applied, for the caller to narrate: this
package sends no player text, so `Position_SubmissionTick` reads the report
and delivers each condition's authored start line to a player victim.

| Policy | Outcome |
|--------|---------|
| `mercy` | Clean grapple break; both return to Standing. Crit: recipient gets 1-round Stunned condition (id 84). Honors `SurrenderPolicy` tap signal. |
| `subdue` | Death cascade with `NoDeprogression = true`, `GoldLossFraction = SubGoldLossFraction`. Defender wakes at temple with no stat decay. |
| `cripple` | Same as subdue + broken-limb condition (id 83) applied to the body part targeted by the submission type. Choke subs (RNC, Triangle, Anaconda) degrade to subdue because chokes don't break limbs. |
| `lethal` | Full death cascade; `NoDeprogression = false`. Standard stat decay applies. |

**Note on SurrenderPolicy:** Only `mercy` policy consults the defender's
tap signal. Subdue / cripple / lethal proceed regardless of the defender's
`SurrenderPolicy`. This is a deliberate realism call — a killer doesn't
stop because you tap.

### Choke-degradation rule

When `SubmissionPolicy == PolicyCripple` and the sub type is a choke
(`position.CrippleBodyPart(subType) == ""`), `effectivePolicy` degrades
to `PolicySubdue`. This prevents choke-class subs from triggering the
broken-limb condition that requires a physical joint target. The degradation
applies silently — the attempter intended cripple but the choke just
subdues.

### Bottom-sub asymmetry

Top-subs (controller side) open when `MarginAttacker > SubmissionAttemptAlpha`.
Bottom-subs (controlled side) open when the DEFENDER's margin exceeds
alpha OR when `DefenderZScore >= SubmissionAttemptCritZ`. The crit
shortcut lets a dominated-but-lucky controlled fighter occasionally fire
a reversal even when consistently losing drift rolls — by design sparser
than top-subs.

### New conditions

| ID | Name | Duration | Source | Effect |
|----|------|----------|--------|--------|
| 83 | Broken Limb | ~3600 rounds (~1 hr play) | Cripple sub outcome | Reduces combat effectiveness; persists across respawn; cannot be dispelled early |
| 84 | Submission Stunned | 1 round | Crit sub tier (mercy policy only) | Brief combat stagger; auto-clears next round |

### Life cascade integration

Subdue and cripple submissions call `victim.Life.TransitionToDead`
directly (not `victim.Die`) so the new `DeadData` fields can be
populated before observers fire:

- `NoDeprogression bool` — `true` for subdue/cripple; `Death_PlayerCleanup`
  skips stat-decay when this is set.
- `GoldLossFraction float64` — set to `SubGoldLossFraction` (default 0.20);
  `Death_PlayerAnnouncement` transfers this fraction of the defender's
  gold to the attacker.

Lethal submissions use `victim.Die()` with `NoDeprogression = false` —
the normal decay path.

`TriggerSubmission` is the trigger constant added to `internal/state/life/`
transitions in T7. See `internal/state/life/context.md` for the
`DeadData` struct documentation.

### Balance knobs (`Balance` section in config)

Four knobs control submission window eligibility and tier classification.
(U6b Task 13 deleted the sub-only skill weight knob — both sides now use
the global `SkillWeight` — and the sub crit z-threshold, because the
stun-crit tier is a margin crit vs `CritBarFor` with no z knob.)

| Knob | Default | Effect |
|------|---------|--------|
| `SubmissionAttemptAlpha` | 1.0 | Min drift-margin z-score to open a sub window on either side of the grapple. |
| `SubmissionAttemptCritZ` | 2.0 | Defender drift z >= this opens a bottom-sub window regardless of margin. |
| `SubBadZThreshold` | -1.0 | Sub-roll z-score below which the bad tier fires (attempter falls Prone). |
| `SubGoldLossFraction` | 0.20 | Fraction of defender's carried gold transferred to attacker on subdue/cripple. |

See `internal/configs/context.md` "Submission System (chunk 4d)" for
the config-level documentation and `internal/state/position/context.md`
for the submission-type mapping and eligibility predicates.

---

## First-hit crit on sleepers (chunk 3.3, extended to every channel by U6b Task 17)

The melee damage pipeline accepts a `forceCrit bool` parameter on
`resolveDefenseOutcome` (in `combat_helpers.go`): the attack crits,
cannot fumble, and wins even when the defence took the margin.

U6b Task 17 made the same contract reach EVERY channel:

- `hooks.DoCombat` publishes its start-of-round snapshot via
  `PublishSleepingSnapshot(round, userIds, mobInstanceIds)`
  (`situational.go`), and `SleepingForceCrit(defender)` is now THE
  lookup — live Sleeping flag OR this-round snapshot. The melee passes
  in `NewRound_DoCombat.go` and every channel call site read it.
- Channel attacks thread the verdict as `AttackSide.ForceCrit`,
  honoured inside `resolveChannelAttackWithRunner` with melee-mirrored
  semantics: `AttackerCrit` true (floored gate exempt), `AttackerFumble`
  cleared, the WIN forced (`Defended` false, `DamageMultiplier` 1.0),
  and the bonus tier observes the forced verdicts while the erased
  defensive crit pays nothing. The defence is still quoted, charged and
  progressed — it just cannot keep the outcome.

The snapshot approach means: the sleeper is asleep at round start →
the entire first round crits → the first hit wakes them
(`CancelOnDamage` fires) → subsequent hits in the same round still
force-crit from the snapshot, but the sleeper is now active and can
start fighting back next round. A stale snapshot (any other round)
says nothing; only the live flag answers then.

Surprise attack does NOT use this seam. `ctx.forceCrit` upgrades every swing of
the round; U10d's opening strike is deliberately one swing and is contested
rather than forced, so it rides its own per-swing `critOnWin` parameter. Keep
the two distinct — see "U10d — the opening strike" above.

## Shared situational-modifier layer (U6b Task 17)

`SituationalAttackMult(attacker, room, shape)` (`situational.go`) composes
the attacker-side situational accuracy multipliers per a DECLARED
per-channel table (absence is deliberate):

| modifier | melee | ranged | specials | spell | social |
|---|---|---|---|---|---|
| prone attacker (`ProneAttackMultiplier`) | Y | Y | Y | N | N |
| stamina depletion (`ResourceMultiplier`, `StaminaPenaltyMax`) | Y | Y | Y | N* | N* |
| sight (`messaging.SightMult`, lighting plan 5b) | Y | Y | Y | Y | N |

Thrown rides the ranged column. The sight row reads the roller's comfort
distance in `room`; a nil room is unity. A taunt needs no eyes, so social
never pays it. `SituationalDefenceMult(defender, room, shape)` is the
defender-side twin: today one row, sight, on the same four channels, applied
per defence entry inside `ResolveChannelAttack`. Prone defence penalties stay
per-defence in the funnel and in melee. `SightRoom(r *rooms.Room)` converts a
possibly-nil room into a nil interface for both.

Two channel callers take the sight row WITHOUT the rest of the table, because
they never composed prone and stamina: the cross-channel counter-swing
(`ExecuteCounter`, `Mult` was a flat 1.0) and `usercommands.Throw` (`Mult` was
a flat 1.0). Both multiply `messaging.SightMult` into `Mult` directly.

\* spell and social pay resource depletion in their DAMAGE term
(conviction, in `calcSpellDamageForCharacter` / taunt's `convMult`),
so the shared layer returns 1.0 there rather than taxing accuracy a
second time. Encumbrance is cost-side only (U7's domain), never an
accuracy term. Prone-DEFENDER vulnerability stays melee-only in
`calcAttackScore` — this function takes no defender.

Channel call sites (spell/taunt/fire/all `ExecuteSkillMove` callers)
compose it into `AttackSide.Mult`; melee's `calcAttackScore` keeps its
own identical terms (converging that is not Task 17's mandate).

## Files

| File | Purpose |
|------|---------|
| `combat.go` | Round resolution entry points. `resolveCombatRound` builds and admits one aggregate attack plan before resolution, then passes the committed short state into hit scoring. **`calculateCombat` takes both combatants as POINTERS (U7 Task 1). See the gotcha under "Contest core"; value parameters silently switched the whole melee defence cost model off.** Each of the four call sites builds its `combatContext` with `newCombatContext` (`combat_helpers.go`): `sourceSight`/`targetSight` from `messaging.ReaderSight` and the comfort fields `sourceDark`/`sourceBright`/`targetDark`/`targetBright` from `messaging.ComfortDistance`, once per side; see "Sight: the verdict and the ramp". |
| `combat_helpers.go` | Extracted helpers, including the immutable-ish `attackPlan` snapshot consumed by `calculateCombat`. **`runBestOfAllDefense` no longer rolls — it builds defence scores and delegates to `internal/contest` (U1). It performs the one sign conversion between the core's attack-positive margin and `bestDefenseResult`'s defence-positive one.** `combatContext` itself lives here: its `sourceSight`/`targetSight` verdicts only hide names, and the attack and defence scores multiply by `messaging.SightScoreMultiplier` on its comfort fields; see "Sight: the verdict and the ramp". |
| `engage_messages.go` | `EngageLines`, `EngageMessages` (the engage moment drawn from the attacker's `prepare` pool) and `EngageLineFor` (the authored line at full sight, else the plain line with names hidden). See "Engage lines" under "Natural-Attack Subtype Resolution" |
| `damage_pipeline.go` | The unified three-channel damage + mitigation pipeline |
| `mitigation_curve.go` | The mitigation curve (#465): `MitigationCurve`, `EffectiveMitigation`, `CritReduction`. See "Mitigation curve (#465)" |
| `margin_crit.go` | Normalized opposed-roll margin, the source of the crit flag. `normalizedAttackMargin`/`normalizedDefenseMargin` serve melee (5.11d); `ContestCrit` serves spell + conviction (5.11g). **The two take opposite margin sign conventions — read the doc comments before touching either.** |
| `crit_floor.go` | Crit floors, 1% both directions (5.11e). **U6 Task 9 changed the DENOMINATORS: the attack floor applies to swings that WON THE CONTEST and the defence floor to swings the DEFENCE won, keyed on `best.margin` (defence-positive, so `<= 0` is an attack win), not on `res.hit`.** The old hit/miss split stops being answerable once a defensive win deals partial damage, because a deflected swing then has `res.hit == true` while the defence won. A floored outcome and an uncontested swing (`defenseType == ""`) are promoted by neither floor. **`applyCritFloors` must stay the LAST thing `resolveDefenseOutcome` does** — an attack crit forces a hit, so flooring earlier becomes an undeclared second hit floor stacked on `ContestFloor`. **U6 Task 10:** a promotion to a defence crit now also clears `res.hit` and `res.damageMult`, because an ordinary defensive win arrives here already landing partial damage. |
| `defence_multiplier.go` | `DefenceMitigation` — the margin-scaled damage reduction a defensive win now earns (U6 Task 10). 50% at a bare win, 100% at `ContestCritThreshold`. Its 0.5 and its threshold are STRUCTURAL, not config knobs: the threshold is the point the curve has to meet so that full negation by a defensive crit is continuous with it rather than a cliff. Also `ResolveChannelAttack` / `AttackSide` / `AwardDefenceProgression` — the U6 Task 12 resolver (then `ResolveChannelDefence`) that replaced the deleted `avoidance.go`, widened by U6b Task 4 into THE seam every non-melee attack rides, with the attack score caller-supplied via `AttackSide` (the internal `ChannelAttackScore` helper was deleted with the flip). **U6 Task 13** extracted `defenceDamageMultiplier(res contest.Result) float64` from the resolver's tail — it converts a finished opposed contest into the attacker's damage multiplier (1.0 attack win, 0.0 defensive crit, exactly 0.5 on a floored save, 0.0-0.5 off the curve otherwise) and is now the ONE place the sign negation, the floored sentinel, and the sqrt(2) normaliser live, reached through `ResolveChannelAttack` (and so by `ExecuteSkillMove`). |
| `crit_damage.go` | `CritDamageMultiplier` (skill-scaled crit worth) and `CritOrMitigatedDamage` (5.11g) |
| `situational.go` | U6b Task 17: `SituationalAttackMult(attacker, room messaging.RoomVisibility, shape combatvocab.Attack)` — the shared attacker-side situational accuracy layer (prone + stamina depletion on `Melee`/`Ranged`/`Thrown` only; lighting plan 5b's sight row on those and `Spell`, never `Rhetoric`; see "Shared situational-modifier layer"). Lighting plan 5b also added `SituationalDefenceMult(defender, room, shape)`, the defender-side sight row `ResolveChannelAttack` applies per defence entry, and `SightRoom(r *rooms.Room)`, the typed-nil guard. Also the round-start sleeping snapshot: `PublishSleepingSnapshot` (written once per round by `hooks.DoCombat`) and `SleepingForceCrit(defender)` — THE lookup for the sleeping-victim auto-crit contract, consumed by melee's round passes and threaded into channel contests as `AttackSide.ForceCrit`. |
| `calculations.go` | Core combat maths |
| `run_contest.go` | `RunContest`, the single entry point for every opposed contest, wrapping `internal/contest`. The one place `Balance.ContestFloor` is read. U6 deleted the three floor-pair wrappers this replaced. `contestFloor()` (the clamped floor) and `compressedDefences()` (gap compression) are shared with the fight read's `meleeDamagePerRound` (#301), so the prediction and the live contest use one floor and one compression. |
| `fight_expect.go` / `fight_predict.go` | The fight read (#301): layer 1 expected melee and spell output built from live combat's own seams, layer 2 `PredictFight` / `FightPrediction`. See "The fight read". |
| `spell_damage.go` | `SpellRawDamage` and `SpellMitigation`, the pure halves of a spell's damage that `hooks.rollSpellDamage` and the fight read share (#301) |
| `powerscore_pools.go` | `atFullPools`, the one place PowerScore refills a by-value copy's pools (exempted in `pool_mutation_guard_test.go`) |
| `run_concentration_contest.go` | `RunConcentrationContest(casterScore, disruption) contest.Result` (U10) — the single entry point for every concentration contest (damage, position, throttle triggers). The one place `Balance.ConcentrationFloor` (0.02) is read; deliberately its own, much smaller mercy band than `ContestFloor`. |
| `defence_sets.go` | `DefenceEntriesFor(shape combatvocab.Attack, defender, opts)` — the equipment-gated defence-set NAME builder EVERY attack uses: `ResolveChannelAttack` for the non-melee attacks, and melee's `calculateCombat` for the names `runBestOfAllDefense` scores. The eligibility table itself (which defences apply to which `(AttackType, DamageType)` pair) lives in `internal/combatvocab.EligibleDefences` (M4b-2; this file's own flattened-channel enum and its lookup switch, U6 Task 11, are deleted). See "Defence sets are a property of the attack" below. |
| `attack_cost.go` | `ChargeAttackCost(attacker, swings)` — the raw aggregate `ActionAttack` quote and one `CostPartial` commit. Composition remains centralized in `QuoteActionCost`; `Short()` is true only for `CostPartiallyPaid`. |
| `attackresult.go` | The result value passed back to callers. **`SwingsThrown`** counts every swing resolved in the round ACROSS ALL WEAPONS and, like `Hit`/`CleanHit`, is never cleared by the per-swing flag reset (which clears `Crit`/`Fumble`/`DoubleFumble` only). Admission now prices the pre-resolution plan's `totalSwings`, while this result proves all planned attempts ran. |
| `criteffects.go` | Critical and fumble effects |
| `descriptions.go` | `GetDamageDescription` / `GetHealDescription` — descriptive, never numeric |
| `surprise_narration.go` | U10d narration for the opening strike: the `surpriseAttackBanner` constant (applied to ONE swing, and only when that swing is narrated by the generic weapon pool) and `openingStrikeDefendedLines` — the attacker/defender/room composite an ANSWERED opener gets, naming the dodge/parry/block that won it. Only those three are worded; melee's eligibility row returns exactly them, so quell/defy arms would be unreachable. **Covers the DEFLECTION path only** — `hitResolution.defended` is false on the defensive-crit path, which `sendDefenseMessages` narrates instead. The opener's lines are the first producer of `messaging.CategorySurpriseAttack`. |
| `skill_moves.go` | Skill-driven combat moves (bash/trip/kick/...). **U6 Task 13:** `ExecuteSkillMove` scales damage through `defenceDamageMultiplier` instead of gating it on `attackSuccess` alone, so `SkillMoveResult.Hit == false` with `Damage > 0` is a legal pair (a defended attempt still lands partial damage), and `Damage` is the contest-scaled amount actually applied to the defender's health pool, not the unscaled base. `SkillMoveResult` gained `StatusApplied bool`, which stays binary — true only when `Hit == true`. |
| `grapple.go` / `grapple_move.go` | The grappling state machine and transitions |
| `submission.go` / `submission_outcome.go` | Submissions and their resolution |
| `reach.go` | Weapon reach and its interaction with clinch |
| `flee.go` / `flight.go` | Disengaging and flight movement. `ResolveFleeBlockers(fleer, room, includeSkill) (*FleeBlocker, bool)` keeps Dexterity, prone/supine penalty, blocker ordering, blocker Unarmed Combat, and `RunContest`; the fleer and each blocker pay their own `messaging.SightMult` (lighting plan 5b); `includeSkill=false` removes only the fleer's Skullduggery term. It performs **no progression write**: the second return reports whether an opposed roll actually happened, and the two flee wrappers award Skullduggery practice on `contested && includeSkill`. |
| `taunt_messages.go` | Rhetoric channel messaging |
| `ai.go` | Combat-side AI helpers |
| `analytics.go` | Combat statistics collection |

All damage flows through `damage_pipeline.go`. Never emit a raw number to a
player — use `descriptions.go`.
