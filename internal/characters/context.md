# DOGMud Characters Package Context

## Overview
The `internal/characters` package is the core character system for DOGMud, handling both player characters (PCs) and non-player characters (NPCs/mobs). It provides a comprehensive character model with stats, equipment, skills, combat mechanics, and various character states.

**DOGMud Differences from upstream GoMud:**
- Level system disabled — progression is skill/stat-use-based
- Mana removed — spells use Conviction resource pool
- Three resource pools: Health, Stamina, Conviction
- Six stats renamed: Strength, Dexterity, Perception, Vitality, Willpower, Charisma
- Species system replaces races (all players are Human)
- 10 core DOG skills + 15 legacy GoMud skills coexist

## Key Components

### Core Character Structure (`character.go`)
- **Character struct**: The main character entity containing all character data
- **Character creation and management**: Factory functions and lifecycle management
- **Stat calculations**: Dynamic stat computation with conditions, equipment, and species modifiers
- **Skill-based progression**: Skills and stats improve through use (`progression.go`)
- **Persistence**: Character data serialization/deserialization

### Character Statistics System
- **Six core stats**: Strength, Dexterity, Perception, Vitality, Willpower, Charisma
- **Stat scaling**: Stats over 100 use `SQRT(overage)*2` formula for diminishing returns
- **Dynamic modifiers**: Equipment, conditions, pets, and mutations affect final stats
- **Use-based improvement**: Stats improve organically through gameplay

**Gear-effectiveness integration (chunk 2.2a):** `Character.StatMod()` multiplies
the Equipment portion of `Mods` by `mutations.GearEffectivenessMultiplier(c.Mutations)`
before summing with Conditions and Pet contributions. This cascades through `RecalculateStats()`
into all downstream consumers (stat values, mitigation, recovery, skills, spells).

### Skill System (`progression.go`)
- **Use-based progression**: Skills improve through gameplay use, not training points
- **Exponential decay curve**: ~50% chance at rank 0, ~2.5% at soft cap (rank 50)
- **Skill aliasing**: `skillNameMap` supports mapping legacy skill names to DOG equivalents
- **16 core DOG skills**: combat (weapon-combat, unarmed-combat, ranged-combat, spellcasting, rhetoric) + non-combat (skullduggery, search, bartering, blacksmithing, alchemy, tailoring, cooking, jewelcrafting, enchanting, salvage, manifestation)
- **15 legacy GoMud skills**: Still functional alongside DOG skills
- **Combat skill routing**: `GetCombatSkillTag()` selects weapon-appropriate skill:
  weapon → `weapon-combat`, unarmed/fists → `unarmed-combat`,
  ranged (subtype `shooting`) → `ranged-combat`

### Difficulty-Scaled Progression
`OnSkillUseScaled(skillName, userId, bonusMultiplier, isLoss)` accepts a
difficulty bonus that flows into `CheckSkillProgression`. `OnSkillUse` delegates
with 1.0 and `isLoss` false for backwards compatibility. Spell resolution passes
`1.0 + difficulty * SpellDifficultyProgressionScale`, craft completion passes
`1.0 + skillMinimum * CraftDifficultyProgressionScale`.

### The Best-of firing convention (U10b-1, `progression_award_resolved.go`)

`AwardResolved(userId int, won bool, candidates ...progression.Candidate)` is
**the** entry point for progression on a resolved action. One action produces
**one** event, for the single highest-rolling candidate (`progression.BestOf`),
at full weight on a win and at `Balance.ProgressionFailureFraction` on a loss.
The actor is always the attacker side, so `won == false` becomes
`Outcome.Defended: true`.

It is the **only** place `ProgressionFailureFraction` is read. `internal/
progression` is deliberately dependency-free and reads no config, so the knob
has to enter at this boundary; keeping the boundary one function is what stops
call sites from each fetching it and drifting.

`AwardResolvedScaled(userId int, won bool, bonus float64, candidates ...)` is
the same seam with a difficulty multiplier. `AwardResolved` is exactly
`AwardResolvedScaled(..., 1.0, ...)`. Spell casts and craft completions carry a
difficulty bonus (the two expressions at the top of this section) and MUST use
the scaled form.

⚠️ **Two ways to get this wrong, both of which compile and pass:**

1. Routing a bonus-carrying site through plain `AwardResolved` **silently drops
   the bonus**. There is no error and no log line; difficulty simply stops
   mattering.
2. Folding the bonus into the failure fraction instead does nothing **on a
   win**, because `progression.OrdinaryEventsScaled` only touches the LOSING
   side. A caster who lands the spell would get no difficulty credit at all.

The bonus is therefore applied to the event's `Multiplier` after the events are
built, not to `frac` and not inside `progression`. Anything that reads like "the
bonus and the fraction are the same dial" is the bug above wearing a
simplification's clothes.

`CandidateFor(skill string) progression.Candidate` builds the standard
candidate: the skill's level, and one `dice.RollStat` against
`primaryStatValue + level*SkillWeight`. It leaves `Candidate.Stat` empty, which
means "the skill's primary". An unknown skill returns the zero `Candidate` --
inert, and logged, rather than a named candidate rolling `GetStatValue("") == 0`.

**Gotcha for the defences.** `combat.DefenceSkillAndStat` awards block as
weapon-combat/**strength** and defy as rhetoric/**willpower**, while those
skills' primaries are dexterity and charisma. A future explicit-stat variant of
`CandidateFor` must roll the **explicit** stat, not the primary, or a block
candidate competes on dexterity and then trains strength with nothing to flag it.

### The roll resolution and `ProgressionChanceFloor` (U10b-0 Phase B)

Every progression roll uses `progressionRollDenominator` (1,000,000) rather than
the 10,000 it used to. At 10,000, any chance below 0.01% produced a threshold of
exactly zero: the stat was not slow, it was **sealed**, and could never progress
again. Measured against `_datafiles/world/dogmud/users/3.yaml` with the shipped
config, two of that character's six stats were in that state (strength
3.98e-05, dexterity 9.25e-12).

`Balance.ProgressionChanceFloor` (shipped 1e-5) is applied as the last step of
`ProgressionChanceForStat` and of `ProgressionChanceForSkill`, after
every multiplier.

**Both halves are required and each fixed a different stat.** Resolution alone
revived strength (threshold 39) but left dexterity dead; the floor is what
revived dexterity (threshold 10). At the old resolution the floor itself would
have quantised to zero.

Two things to preserve if you touch this:

- **`chance > 0` guards both floors.** The mob hard-cap short-circuits return a
  genuine zero meaning "this mob may not progress at all", and the floor must
  not resurrect that. Pinned by
  `TestStatProgressionChance_FloorDoesNotResurrectAHardZero`.
- **The floor is applied in the chance expression, not at the roll site**, so
  every caller of that expression — `CheckStatProgression`, `OnCritReceived`,
  the faucet test — sees the same guarantee.

The knob's validator uses `<= 0`, not the `< 0` idiom the deliberate
off-switches use, because a config that omits it must get the floor back rather
than lose it. That distinction is not academic: `ObservedCritProgressionBonus`
uses `< 0` and is therefore sitting at 0 on any config that omits the key.


### Regen-Based Stat Progression
Every regen tick (every 3 rounds), each resource pool has a small chance to
trigger stat progression based on how depleted it is. This replaced the old
hard 25%-threshold `OnLowResource` system.

**Formula:** `chance = RegenProgressionBase × (1 - current/effectiveMax) ^ RegenProgressionCurve`

**Config knobs:** `RegenProgressionBase` (default 0.01), `RegenProgressionCurve` (default 3.0)

**Resource → Stat Mappings:**
- Health → Vitality, Willpower (enduring injury toughens body + mind)
- Stamina → Strength, Vitality (exertion builds power + endurance)
- Conviction → Willpower, Charisma (mental strain sharpens will + presence)

The existing `StatProgressionMultipliers` still apply on top.
Mob progression uses `MobProgressionRate` as a multiplier.

**Key methods:**
- `OnRegenTick(pool Pool, relatedStats []string, userId int)` — derives the chance, calls CheckRegenProgression per stat
- `regenTickChance(pool Pool) float64` — the chance one tick presents, or 0 for no roll
- `CheckRegenProgression(statName, userId, chance)` — applies mob gating, multipliers, rolls

**The ratio measures the REACHABLE pool, not the raw one (U10b-0 Phase B).**
A character sitting at their reserved cap is not depleted, they are full, so the
denominator is raw max minus `GetPoolReservation`. Reading the raw max there
turns a large reservation into a permanent progression farm — the fyttyn
vitality exploit, 2026-04-16.

`OnRegenTick` takes a `Pool` rather than a `(current, max)` pair specifically so
no caller can get that wrong. Six call sites used to compute the adjusted max by
hand, correctly, with nothing pinning it.

Two traps if you touch this:

- **Do not reach for `EffectivePoolMax`.** It is floored at 1 and never returns
  0, so a fully reserved pool would present `max=1, current=0, ratio=0` — the
  *maximum* chance, permanently. That is the same faucet inverted.
  `regenTickChance` returns 0 for a pool with nothing reachable in it, pinned by
  `TestRegenTickChance_TotallyReservedPoolIsZeroNotMaximum`.
- **Only the progression RATIO moved to the effective max.** The regen AMOUNT
  (`HealthPerRound` / `StaminaPerRound` / `ConvictionPerRound` in
  `resources.go`) deliberately still reads the raw max. See `EffectivePoolMax`'s
  own doc comment.

**Regen progression is NOT floored.** `ProgressionChanceFloor` applies to the
two rank-driven sites only. This chance is deliberately proportional to
depletion and is *supposed* to vanish as the pool fills; flooring it would lift
a near-full-pool chance by orders of magnitude.

**U9: `CheckRegenProgression` now damps by rank.** It used to derive its
chance from pool depletion alone and never fall no matter how much the stat
had already grown, which let a character grind a stat (vitality especially,
since regen is its only progression source) at low health forever -- the
`fyttyn` mechanism (`internal/migration/0.16.0.go`). The unexported
`regenDamperFactor(statName) float64` multiplies the depletion chance by
`CalculateProgressionChance(virtualRank, StatProgressionSoftCap) /
BaseProgressionChance`, so it is exactly `1.0` at rank 0 (a fresh character's
passive growth is unchanged) and falls as the stat's rank climbs. **Rank is
`StatInfo.Training` since U10b-0 Phase C**, not a use counter. It
returns `0` if `BaseProgressionChance <= 0` rather than dividing by zero.
`OnRegenTick` now calls `TrackStatUse` for each related stat *before* rolling,
which is the load-bearing half -- without it vitality's rank stayed at 0
regardless of value, since nothing else in production calls
`OnStatUse("vitality", ...)`.

### The Contest Progression Seam (U9)

`internal/progression` is the pure event layer for contest-driven
progression (melee and the three channel defences: quell, defy, spell). It
computes `[]progression.Event` from the plain facts of one resolved contest
and fires nothing itself. `characters.ApplyProgression` is the single place
those events get applied to a real character -- see
`internal/progression/context.md` for the full event/outcome model.

```go
// ApplyProgression applies every event belonging to one side (an Outcome
// produces events for both sides; callers invoke this once per side). round
// is util.GetRoundCount(); pass 0 for non-combat callers to always claim.
func (c *Character) ApplyProgression(events []progression.Event, side progression.Side, userId int, round uint64)

// ClaimedBonusThisRound reports whether a bonus (crit/fumble/observed) event
// already fired for this skill this round, for any class. Exported so tests
// in internal/combat and internal/hooks can assert the bonus tier ran, since
// bonus events leave no other observable trace (they deliberately do not
// always track a use count -- see the Gotchas below).
func (c *Character) ClaimedBonusThisRound(skillName string) bool

// ToughenStatFor maps a damage channel to the stat RECEIVING a crit in that
// channel trains: "physical" -> vitality, "magical" -> willpower,
// "conviction" -> charisma. Exported because internal/combat and
// internal/hooks fill Outcome.ToughenStat with it. Unrecognised channel
// returns "".
func ToughenStatFor(damageChannel string) string
```

`OnCritReceived(damageChannel, userId)` still exists, but as of U9 it has
**zero production callers** -- every former call site (the player- and
mob-caster magical-crit branches in `internal/hooks/spell_resolution.go`,
and the parallel conviction site in `internal/actions/combat_taunt.go`) was
rewritten to build a `progression.Outcome{ToughenStat: ...}`, take
`progression.BonusEvents`, and call `ApplyProgression` directly instead -- see
the seam guard note below. The method's own implementation was also moved OFF
`CheckRegenProgression` onto `CheckStatProgression` (the decayed curve) and
now calls `TrackStatUse` before rolling, for the same rank-independence
reason as the regen damper above; it is kept as a documented API for any
future non-contest crit-received site, not because anything calls it today.

**`OnCriticalSuccess` and `OnCriticalFailure` were DELETED in U9.** Anything
that still cites them is describing pre-U9 behaviour. Crit and fumble
progression for contest paths now flows exclusively through
`progression.BonusEvents` + `ApplyProgression`.

#### Gotchas (progression seam)

- **Contest-path callers (`internal/combat`, `internal/hooks`) may NOT call a
  progression primitive directly.** `internal/progression/seam_guard_test.go`
  is an AST test that fails any call to `OnSkillUse`, `OnSkillUseScaled`,
  `OnStatUse`, `CheckSkillProgression`, `CheckStatProgression`,
  `OnCritReceived`, `OnCriticalSuccess`, `OnCriticalFailure`,
  `TrackSkillUse`, `TrackStatUse`, or `CheckRegenProgression` from those two
  packages outside a small, commented allow-list. Route through
  `progression.Outcome` + `ApplyProgression` instead. The guard does not walk
  `internal/actions`, so `combat_taunt.go`'s conviction crit site is routed
  the same way by convention, not by enforcement.
  The ~93 non-contest call sites elsewhere (craft, salvage, forage, search,
  steal, and the rest) are deliberately untouched by U9 and are not covered
  by this guard; routing them is a later slice's job.
- **`ApplyProgression`'s ordinary path is NOT a new code path.** For
  `progression.ClassOrdinary` events it calls `OnSkillUseScaled` (tracking,
  mutation cluster drift, the `SkillUsed` quest event, the primary-stat roll)
  exactly as pre-U9 call sites did directly. Only bonus-class events go
  through the new `applyBonusProgression` path.
- **Bonus events track a use count ONLY for `progression.ClassObserved`.**
  This dates from when rank came from the use counter, and
  `CalculateProgressionChance` is monotonically DECREASING in rank, so tracking
  a crit or fumble would have punished the very achievement the bonus rewards.
  **Since U10b-0 Phase C rank is `Training` / the skill level, so tracking no
  longer affects difficulty at all** -- the counters are telemetry. The
  asymmetry is retained because the dashboard still reports those counts, but it
  no longer has a balance consequence. The observed party has no achievement to
  punish, and for the crit-received toughening stat specifically, tracking
  is the ONLY thing that ever moves that stat's rank (nothing else calls
  `OnStatUse` for e.g. vitality). This is enforced in the unexported
  `applyBonusProgression`, keyed off `ev.Class == progression.ClassObserved`.
- **Bonus events are deduped once per round per (skill, stat, class) via the
  unexported `claimBonusProgression`**, backed by the unexported
  `bonusProgressionRound map[string]uint64` field on `Character`
  (transient, not persisted). Ordinary per-swing events are deliberately NOT
  deduped -- only the bonus tier needed protection from a margin-driven crit
  rate firing on nearly every swing of a lopsided fight. A `round` of `0`
  always claims, so non-combat callers are never silently suppressed. The key
  includes the stat, not just the skill, because an observed crit and an
  observed fumble on the same skill can carry different stats (toughening
  stat vs. defence stat) and must not consume each other's slot.
- **`ApplyProgression` rolls a stat a second time only when `ev.Stat` differs
  from the skill's own primary stat** (`skills.GetSkillPrimaryStat(ev.Skill)`).
  `OnSkillUseScaled` already rolled the primary stat, so this guards against a
  double roll for the common case and only fires for the two cases that
  genuinely diverge: a spell's own `primarystat` override, and the
  crit-received toughening stat.

### Progression text delivery

Progression never builds an `events.Message`. Banners go through
`notifyProgressionBanner`, the regen gain line and the crit and fumble lines
through `notifyProgression`; both call `notifyProgressionAt`, which calls the
callback registered with `SetProgressionNotifier`. The callback is handed a
render function, `func(width int) string`, not text: `main.go` registers
`hooks.ProgressionNotifyCallback`, which holds the user, calls it with
`user.WrapWidth()` (so a banner's rule fits the reader, plan 3b-3) and sends on
`messaging.CategorySkillProgress`. The callback exists because `messaging`
imports `characters`. With no callback registered (unit tests) nothing is
sent; `progression_notifier_guard_test.go` asserts the boot registration and
`raw_events_message_guard_test.go` forbids a raw send here.

### Equipment System (`worn.go`)
- **Equipment slots**: Weapon, Offhand, Head, Neck, Body, Belt, Gloves, Ring, Legs, Feet
  (the full list is `(*Worn).AllSlots()`, which every slot walker should read;
  it returns a `[wornSlotCount]WornSlot` array, so a caller that ranges over
  it allocates nothing; a new slot means raising `wornSlotCount`).
  Lighting plan 5a added the `Light` slot (`Worn.Light`, yaml `light`, item type
  `items.Light`): it is in `AllSlots()`, `GetSlotPointer`, `wearArmorSlot` and
  `RemoveFromBody`. `Wear` resets a light item's condition records with
  `ResetLight` AFTER the permanent-condition refresh, so a fresh equip is always
  full strength with the hood open even when the displaced item shared the record.
- **Stat modifications**: Equipment provides stat bonuses aggregated across all slots
- **Item management**: Worn item tracking and validation
- **Permanent-condition refresh**: `reapplyPermanentConditions()` takes no
  arguments since plan 5a. It builds one `map[int]bool` of "this condition still
  has a source" (permanent ids, species, pet, every item still worn, and an
  ambient-potions bandolier's attuned conditions via
  `AmbientBandolierConditions`, keyed `AmbientBandolierMiscKey`) and removes
  a held permanent record nothing sources. The old `removedItems` parameter
  subtracted a displaced item a second time and could strip a condition the new
  item still granted.

### The Vitalis Bandolier (`bandolier.go`, #794)

Owner ruling 2026-11-06. A `preserves_contents` belt holds each potion at
peak; one taken out rots at once. An `ambient_potions` belt takes only
helpful potions.

- `slotPotion` (from `StoreItem` and `SortPotionItems`) marks a potion
  `items.Item.Preserved` when the belt preserves. `PotionAging(i, now)` reads
  a held one at peak (`Item.PeakAging`) only when it carries the mark, else
  `Item.AgingAt`, which reads a Preserved potion as spoiled. So every removal
  path rots the potion with no hook of its own. `RotsOnRemoval` and
  `HeldInPreservingBandolier` also need the mark.
- `AmbientBandolierRefusal(i, now)` returns a `BandolierRefusal`
  (`BandolierWrongKind`, `BandolierSpoiled`, `BandolierDuplicate`: a slotted
  potion already gives one of its conditions, so one per held condition id,
  not per item; `BandolierFull` is the capacity check's). `StoreItem` routes a
  refused item to the backpack; `SortPotionItems` returns `(moved, refused
  []BandolierRelease)`.
- `PreserveBandolier(now)` (the wear path right after a belt swap, the
  pinnacle tick, login) keeps what the belt marked, takes the rest in order
  under the same rules plus its capacity, lets go of the others to the
  backpack unmarked (sound, never in the hold), and marks what it keeps.
  Returns `[]BandolierRelease`; the wear path stores it for
  `TakeBandolierReleases` (the equip command).
- Lines (no numbers): `BandolierRefusalLine`, `BandolierReleaseLine` ("still
  sound"), `BandolierRotLine`, and `BandolierRefusal.Why`.
- `BandolierSustainsAny(conditionIds)`: the attuned set holds one as a
  permanent record. `actions.Quaff` refuses such a drink.
- A species that closes the belt slot spills the bandolier to the backpack
  (`spillBandolier`, as `RemoveFromBody`) and records a
  `DisplacedPotionSoured` `DisplacedGear` (with `From`, the belt) per potion
  that soured.
- `spillPreservedOnBeltSwap(old, new)` (from `wear`, after its reverts,
  like `SortComponentItems`, because it writes outside `c.Equipment`): a belt
  swap away from a preserving belt spills its potions to the backpack, as
  `RemoveFromBody` does; a swap onto one spills any Preserved potion so it
  cannot read as held. `BeltChangeRots()` and `RotsOnRemoval(i)` let the
  remove, equip and get commands name the potions that sour.

### Slot choice (`wear_slot.go`, sight and gates parity 5a)

`Wear` is now `wear(i, place)` in `worn.go`: the shared gates (type, unrecognised item; `MinStrength`; `HandsRequired > 2`; the U7b reservation snapshot/revert; the curse pass on whatever `place` displaced) wrapped around a `place` function. `Wear(i)` passes `wearChosen(i, 0)` (hands) or `wearArmorSlot(i, spec)` (everything else); `WearInArm(i, arm)` passes `wearChosen(i, arm)` for a named arm 1 to 6 (`equip X armN`), so both share every gate and cannot drift. `wearChosen` calls `ChooseWornSlot(i, arm)` and applies the returned choice.

`ChooseWornSlot(i items.Item, arm int) (SlotChoice, string)` is the one place a ring, wrist, weapon or shield's target slot is decided, over the 2 to 6 arms and however many wrists the character actually has; the itemvalue scorer calls it too (`internal/itemvalue/context.md`), so a mob's upgrade check and its actual `Wear` agree. `arm == 0` is the automatic choice; `arm 1..6` goes through `chooseArm`, the `equip X armN` path (see below). For hands, rings and wrists it builds an ordered `[]slotCandidate` (`slotCandidate{slots, displaced, guarded}`) and applies ONE rule via `chooseFrom`: fill the first candidate with nothing to displace, else swap the first candidate whose `guarded` items are all uncursed, else refuse with `CursedRefusal` of the first candidate's first cursed item. `fill` and `swap` are usually the same list; they differ only where today's code fills in one order and swaps in another (a 2H pair's free-pair-then-cheapest-to-displace fill order versus ruling 13's shield swap, below). With nothing cursed the choice is always today's (pinned by the golden oracle test).

`CursedRefusal(it items.Item) string` is the one statement of the equip curse rule: a cursed worn item (`it.ItemId > 0 && it.IsCursed()`) cannot be displaced by putting something else on, full stop — no Health or Spellcasting exception (ruling 8; `remove` keeps its own Spellcasting-4 exception via `actions.CursedHolds`, so a caster frees the slot with `remove` first, then equips).

Hand candidates (`handCandidates`): a two-hander only offers whole pairs, ordered free-pair-first then fewest-occupants-first (today's `FindFirstFreePair`/`FindCheapestPairToDisplace`, now one `sort.SliceStable`). A shield offers `Offhand` first unless the main hands hold a two-hander, then the extra arms in arm order (`handSlotCandidates`); **ruling 13**: beside a two-hander with every hand full, the swap list instead walks arms from the HIGHEST down, skipping any pair whose First holds a two-hander, so the shield takes the last free hand rather than being refused ("Your two-handed weapon leaves no room for a shield." only when even that swap finds nothing cursed-free — it can still fire if every candidate is cursed). A one-hander offers `Weapon` (or its two-hander's First via `twoHanderSlot`, which also carries off a stray in the pair's Second) then `Offhand` only for a dual-wielder or claws-over-claws, then the extra arms.

`chooseArm(i, spec, arm)` is `equip X armN` (rulings 11, 12): the same shape refusals `Wear` gives (weapon/shield only, no shield in arm 1, `HandsRequired > 2`, a two-hander needs an odd arm with a partner), then the one slot the arm names via `ArmLabel`'s pairing (`(arm-1)/2`, `(arm-1)%2`). A cursed item there refuses outright; it never falls through to another arm.

`ChooseWornSlot` never mutates; `SlotChoice.apply(i)` (called by `wearChosen`) writes `i` into `Slots[0]` and clears every later entry.

**Deleted**: `wearWeaponOrShield`, and from `hand_slots.go` the three `Find*` helpers (`FindFirstEmptySlot`, `FindFirstFreePair`, `FindCheapestPairToDisplace`) and `PairIsFree`/`PairOccupantCount`, which had no callers left once `ChooseWornSlot` absorbed their logic as a stable sort. `hand_slots.go` gained `ArmLabel(arm int) string`, the arm-to-label lookup `chooseArm` and command wrappers share. `(*Character).ArmDisplayName(arm int) string` is the player-facing name of arm N ("weapon hand", "offhand", then "arm 3" to "arm 6"; "" for an arm the character lacks, #270); `ArmLabel` stays the slot key.

**The golden oracle** (`wear_slot_golden_test.go`) keeps verbatim copies of the pre-5a `wearWeaponOrShield`, the three `Find*` helpers and the ring/wrist cases (`legacyWear` and friends) and diffs `Wear` against them over ~27,000 non-cursed placements (2, 3, 4, 6 arms; three species sizes; dual wield on/off). Two placements are deliberately carved out (`sanctionedDivergence`) because the owner changed them on purpose with nothing cursed: the old disabled-`Ring`/`Wrist1` fallback (legacy wrote the `ItemId -1` marker into a disabled slot; `ChooseWornSlot` never writes a disabled slot), and the shield-beside-a-two-hander swap at 3+ arms (ruling 13, above). Both carve-outs have their own explicit tests in `wear_slot_test.go`.

`Size() species.Size` (`size.go`) is the one reader of a character's size (#680): the species size, stepped to Large when `mutations.GrowsLarge` is true (Titan Growth's `size` effect at its rank). An unregistered species reads as Medium instead of panicking, which matters because the itemvalue scorer reaches it for every weapon candidate it weighs and several test fixtures build characters with no species registry. `gripsInEveryHand()` (`size.go`) says whether a Large character holds a two-hander alone in every hand: a Large species, or the `colossal-grip` flag (Colossus Form).

`HandsRequiredAt(i items.Item, slot string) int` (`worn.go`) is the per-hand grip count: shooting weapons ignore size; a Large species holds anything in one hand; a character grown Large by mutation does so in the `wielded` hand only, and in every hand with `colossal-grip`; Small needs one more. `HandsRequired(i)` is `HandsRequiredAt(i, "")`, the grip in every hand, used by the "too many hands" checks and the whole-pair two-hander search.

The body is a Conviction reservation source (#680): `mutationReserveWithMax` totals the owned mutations' `ReserveUnits`, and `reserveSources.body` marks it so the status reserve row names the body. `MutationReservePoints(units int) int` prices any unit count on the current Conviction max with the same floor and ceiling clamp; the companion release in `internal/hooks` uses it with the saved `MutationReserveHeld` mark (the units last acknowledged) to release companions only for the body's growth. Bloom's advance and seed paths go through `mutations.CanGain`, so they cannot push Titan Growth or Extra Arms past the reserve budget.

`(*Character).IsBlockedBy2H(slot string) bool` (`hand_slots.go`) says whether a pair's second slot (`"offhand"`, `"extra arm 2"`, `"extra arm 4"`) is filled by a two-hander in its partner. It goes through `HandSlot.Is2H`, so it reads the wearer's `HandsRequiredAt` for that slot: a Large wearer's two-hander leaves the partner free, a Small wearer's one-hander fills it (#681). It was a `Worn` method reading the item's own `Hands`, which hid a Large wielder's offhand in `inventory`/`look` and dropped its offhand fist. The `character/inventory` and `character/inventory-look` templates call it as `.Character.IsBlockedBy2H`, so every caller of those templates passes a `Character` key; `collectAttackWeapons` in `internal/combat` uses it to skip a blocked partner's fist and its weapon (#680).

### Carried light and item nouns (plan 5a)
- `LightTerms() []float64` (`light.go`): one light-scale term per held light
  record (`Conditions.LightSources` then `Condition.LightNow`), what
  `internal/rooms` feeds into the room's combine.
- `EmitsLight() bool` (`light.go`): any term at all. A shut hood or a source
  trimmed to nothing does not count. It replaced the retired `lightsource` flag.
- A darkness record (lighting plan 5d) is never a light term, so a darkness
  bearer does not `EmitsLight`: no sneak beacon, no `lit` adjective, no woken
  sleepers. There is no darkness twin of `LightTerms` on `Character` (#221
  deleted the unused one); read the records with
  `Conditions.DarknessSources()` and `Condition.LightNow`. `internal/rooms`
  walks `Conditions.LightAndDarknessSources()` the same way when it composes
  a room's light.
- `FindItemNoun(word) (noun, desc string, ok bool)` (`itemnouns.go`): an EXACT
  match on `ItemSpec.Nouns` across worn items first, then the backpack and
  bandolier. Exact on purpose: `look` runs it before item matching, and a prefix
  would let "hood" shadow an item named "hooded lantern".

### Busy observers (`busy_observers.go`, #375 phase 0)

`characters.BusyStateChanged` is a `func(userId int)` hook that `internal/users`
sets at init. `Character.WireBusyObservers()` registers one observer
(`menu_busy_gate`) on each of the CombatPhase, Life, Activity, Position and
Control machines, via their `RegisterObserver`, and calls the hook with the
player's user id on every transition. The hook lands on
`UserRecord.CheckMenuInterrupts`, so an open game menu closes the moment its
player becomes busy. Wiring is idempotent per machine instance (a replaced
machine is wired again), `Validate` calls it, and mob characters (user id 0)
notify nothing. The hook is the push half of the menu gate; the shared busy
check filed as #640 replaces the gate. The CombatPhase observer also queues
`events.CombatStateChanged{UserId, InCombat}` when the transition crosses
Idle (into or out of a fight, as `IsInCombat` reads it), so gmcp pushes the
deck and `Commands.State` at once (#779, plan 3c).

### Heard talk topics (`heard.go`, #375 phase 1)

`Character.HeardTopics` (`heardtopics` in the save, omitted when empty) is the
sorted, unique list of talk topics the player has heard, each keyed
`"<mob template id>.<topic key>"` (`dialogue.HeardKey`). It backs a topic's
`heardRequired` gate, the grey (Dim) state of a heard info line and the `[*]`
marker on unheard flagged info.

- `HasHeard(key)` is a binary search; `MarkHeard(key)` inserts in order and
  ignores a repeat. `conversation.PlayerState` wires both into
  `dialogue.PlayerState`.
- `RenameHeardTopics(renames)` runs at load (`users.LoadUser`, with
  `dialogue.HeardRenames()` from the committed topic-key manifest) so a
  renamed topic stays heard. It follows rename chains (`followRenames`, the
  one hop loop, shared with quest steps' `renamedToken`) and always rebuilds
  the list sorted and unique, which also repairs a hand-edited save.
- The list is keyed by mob template, not instance: every copy of an NPC
  remembers the same conversation. Nothing ever removes a key.

### Quest step counts (`quests.go`, #375 phase 3b slice 4)

`Character.QuestStepCounts` (`queststepcounts` in the save, omitted when empty)
is the saved progress of `count: N` triggers, keyed
`<questId>-<stepId>-t<triggerIndex>` (`quests.CountKey`). Explore (`distinct`)
progress is not stored here: it is read from the map (`VisitedRooms`).

- `QuestStepCount(key)` reads one; `BumpQuestStepCount(key)` adds one and
  returns the new value.
- `clearQuestStepCounts(questId)` drops every key with the `<questId>-` prefix.
  `GiveQuestToken` and `ClearQuestToken` call it, so a quest's counts go when
  its progress moves or is cleared. `ShelveQuest` (phase 5) does not call
  it: a shelved step keeps its counts.

### The quest shelf (`quests.go`, #375 phase 5)

`Character.ShelvedQuests map[int]string` (`shelvedquests` in the save, omitted
when empty) holds quests the player set aside: quest id to the step reached.
A shelved quest has no `QuestProgress` entry, so every reader of "held"
(`HasQuest`, triggers, dialogue gates, the log, the map) sees it as not held
with no change. Flags and step counts stay where they are for the resume.

- `ShelveQuest(questId) bool`: moves the step from `QuestProgress` to the
  shelf and clears `LastQuestId` if it was the focus. Refuses a quest not held
  or at `end`.
- `IsShelved(questId) bool`: backs `dialogue.PlayerState.Shelved`.
- `ResumeShelvedQuest(questId) (step string, ok bool)`: puts the step back,
  clears the shelf entry, sets `LastQuestId` (not for a secret quest) and marks
  the quest resumed.
- `TakeResumed(questId) bool`: reads and clears that mark once. The grant
  banner (the hook's, or `GameBridge.GrantQuest`'s) reads it to say "You take
  up ... again" instead of "given a new quest". The mark is runtime only
  (`resumedQuests`, not saved).
- `GiveQuestToken` calls `ResumeShelvedQuest` for any `N-start` token, so every
  grant path (dialogue, questengine, behaviour tree, overlays) resumes the
  same way, and returns true.
- Migrations reach the shelf as they reach `QuestProgress`: `RenameQuestSteps`
  renames shelved steps, `RetiredShelvedSteps(retired)` lists retired shelved
  steps (logged by `users.LoadUser`, left as is, like `RetiredQuestSteps`),
  `users.DoQuestStepMigration` resets a removed shelved step to `start` and
  drops a deleted quest, and `ClearQuestToken` deletes the quest's shelf entry
  so a removed quest cannot come back on the next accept.

### Actions done early (`quest_early.go`, spec 2026-12-09)

`Character.QuestEarly []string` (`questearly` in the save, omitted when
empty) holds the step tokens of actions done before their step opened, for
triggers with `counts_early` (`questengine/early.go`). `RememberEarly` (once
per token), `RemembersEarly`, `ForgetEarly`. A quest's tokens go when its run
ends: `GiveQuestToken` reaching `end`, `ClearQuestToken` and `MarkOpened`
(quest 30) call `clearQuestEarly`. A shelve keeps them, as it keeps counts.
`RenameQuestSteps` moves them through the step-id manifest with the same
`renamedToken` helper progress and the shelf use (`renameQuestSteps` writes a
progress entry only when a rename applies to it). `DropDeletedQuestEarly`
drops the tokens of a quest that no longer exists; the step migration
(`users.migrateQuestSteps`) calls it beside its progress and shelf drop.
`RememberedEarlyAt` is the game turn a token was remembered in, kept
unsaved (`questEarlyAt`) and dropped or moved with the token, so the engine
can tell a look counted in the command it was typed in.

### Opened without the rite (`quests.go`, `migrations.go`, #375 phase 7)

Quest 30 at `end` is the "Opened" state every gate in Pothole Coulee reads.
`MarkOpened()` writes it directly, without the banner or reward line the grant
pipeline would pay, for a character who skips the rite: the veteran start route
(`usercommands.autoAwaken`) and `MigrateNewbieAwakening`, which runs once from
`LoadUser` for pre-Pothole characters. That migration does not count quests 21
and 28 as veteran progress, because a new character can hold them at the pool
before the rite, with no marker yet (`CreateUser` does not run `LoadUser`). The
rule lives in the function as `preRiteQuests`.

### Repeatable quest counts (`quests.go`, #375 phase 2)

`Character.QuestCompletions` (`questcompletions` in the save, omitted when
empty) is the number of completed runs of each repeatable quest, by quest id.
It survives save, load and restart.

- `RecordCompletion(q)` counts one run of a repeatable and stamps its cooldown
  (`SetQuestCooldown`); the completion pass in `internal/hooks` calls it beside
  the progress reset. Non-repeatables are ignored.
- `RepeatCapReached(q)`: the run count has reached `q.RepeatLimit` (false when
  the limit is 0). `LastRepeat(q)`: the next run is the last one the limit
  allows (the card says so).
- `QuestOpen(q)`: true for a non-repeatable (its gates decide), and for a
  repeatable only off cooldown and under its cap. It backs
  `dialogue.PlayerState.QuestOpen`.
- `HasQuest(t)` is true for the current step and the steps passed before it on
  the player's own path of a branched quest (`quests.IsTokenPassedOnPath`),
  and never for a step of another side (#958). `GiveQuestToken` moves forward
  only on that path (`quests.IsTokenAfterOnPath`), so it refuses a step of the
  other side, and a side's step while no side is chosen (the branch flag
  unset). A quest with no branched steps behaves as a straight line. Both read
  the player's flags through `GetQuestFlag`.
- `QuestBranchMismatches() []string` lists, sorted, the held and shelved
  quests whose branched step disagrees with the branch flag ("progress
  11-rhett (flag 11-branch=sylara)"). Such a save keeps moving on its step's
  side.
- `MigrateQuestProgress() (dropped []int, mismatches []string)` is the one
  migration `users.LoadUser` and `UserRecord.SwapToAlt` run (through
  `users.logQuestMigration`, which logs what it returns): `DropRetiredQuests`,
  then `RenameQuestSteps`, then `MigrateQuest11SidedStep` (`migrations.go`: a
  save on quest 11's retired `sided` step moves to its side's fetch step, or
  return step when it carries the item, or back to `start` with no side; the
  shelf too), then `QuestBranchMismatches`. Each part is idempotent, so no
  marker.
- `RenameQuestSteps(renames)` runs at load (`users.LoadUser`, with
  `quests.StepRenames()` from `quests/step-ids.txt`) so saved progress follows a
  renamed step id. It follows rename chains and ignores a rename that changes
  the quest id. It renames `ShelvedQuests` the same way.
- `DropRetiredQuests(retired) []int` runs whenever a character comes into play
  (`users.LoadUser` and `UserRecord.SwapToAlt`, with
  `quests.RetiredQuests()`): a quest retired whole in `quests/step-ids.txt`
  is cleared from progress and the shelf through `ClearQuestToken`, which
  also moves the focus off it. Idempotent, no marker, so alts are safe
  (#375 phase 7: quest 29 Two Roads).

### The keyring (`inventory.go`)

`KeyRing` maps an entry to a value. `key-<lockId>` holds a physical key's item
id and lasts forever. A bare `<lockId>` holds a lock solution, complete or
partial (`picklock` stores the pins entered so far). A lock solution is good
only until the server restarts (owner ruling 2026-11-18): locks use a secret
seed made at every boot (`util.LockSequence`), `SetKey` stamps a solution with
`KeyRingBoot = util.BootID()`, and `DropStaleLockSolutions` removes every
solution from an older boot. `GetKey`, `SetKey` and `KeyCount` call it, as
do `users.LoadUser` and the `keyring` command, so a stale solution is never
read or shown. `HasKey(lockId, gamelock.Lock)` compares a solution to the
lock's current sequence, `gamelock.Lock.Sequence`, the one `picklock` asks
for: every relock gets a new combination, by `SetLocked` or on the timer, so
a solution learned before the last relock stops counting (#781). Callers pass the live
lock (the exit's or the container's), never a difficulty alone.

`Character.RemoveItemAt(idx)` (`inventory.go`) removes the backpack item at an
index and returns it, for a caller that already holds the index of the copy it
means: twins that share an id make `RemoveItem`'s search pick the wrong one
(the combat reload uses it). Like `RemoveItem` it only deletes from the slice.

### The let-go lookups (`inventory_let_go.go`, #940)

A copy a quest handed out (`items.Item.IsQuestGiven`) fades when it leaves
its holder, so every command that lets an item go finds it with
`FindInBackpackToLetGo`, `FindInBackpackToLetGoWhere` (with a filter of its
own, as storage's), `FindInPotionsToLetGo`, `FindInComponentsToLetGo`, or
`FindInComponentsToLetGoWhere` (with a filter of its own, as salvage's
crafted-item gate):
when the word fits a quest copy and an ordinary copy of the same item, the
ordinary one is taken. A handle (`@uuid`, or a pile ref below) or an explicit
N. count is the player's own pick and is kept as typed, and only a copy of
the same item is ever swapped in. `FindInComponentsWhere` is the component
bag's twin of `FindInBackpackWhere`; `FindInComponents` is it with no
filter. It reads a pile ref first (touch 3b-0a Task 8), so storage add's
bag pass takes a pile ref, the filter still applying. It reads an
`@<uuid>` handle as a name, as it always did (review A-001): typed
`sell @<uuid>` and `storage add @<uuid>` never reach the bag by handle;
`FindItem` alone reads the bag by `@<uuid>`.

### Item handles and the pile ref (`inventory_handle.go`)

The handle grammar lives in package `items` (`items/handle.go`:
`ItemHandleSigil`, `PileRefPrefix`, `PileRef`, `ParseHandle`, `Handle`,
`IsHandle`, `FindHandleIn`), so storage (`users.Storage.FindItem`, through
`items.FindHandleIn`) reads it without importing this package. A target
starting with `items.ItemHandleSigil` ("@") is a handle, read only against
the character's own items. Each handle-first finder tests items with the
one `handleMatch`, and reads `@<uuid>` exactly as before the pile ref came:
`FindItem` (pack, bandolier, worn, bag; it says where in the same words for a
handle as for a name, `InBackpack`, `InBandolier`, `InComponentBag` or the worn
slot, #1030), `FindInBackpackWhere` (an exact
pick bypasses keep), `FindInPotionsWhere` (keep applies), `FindOnBody`;
`FindInComponentsWhere` reads only the pile ref. A pile ref names any copy,
so every keep filter applies to its copies (review A-006):

- `@<uuid>`: that one item (the web panel's tiles).
- `@pile:<key>` (`items.PileRef(key)`, `items.PileRefPrefix`): the first copy, in the
  finder's order, whose `items.StackKey` with this character's spoiled test
  (`SpoiledNow`, which is `ShowsSpoiled` at this round: only an alchemist of
  rank 6 or more sees a potion as spoiled) is key. It names a pile, not one copy, so a touch deck item
  button for a stack sends it and two quick taps act on two copies, as
  typing the line twice would (owner ruling 2026-12-10). A UUID never starts
  with "pile:", so every older form reads as before; the key is one
  lowercase word, so `give` and `plant`, which lowercase their input, keep it.

### Character States and Modifiers
- 🔑 **Timed state is `Character.Conditions` and nothing else.** Read
  `internal/conditions/context.md` before adding, reading or displaying anything
  that lasts a number of rounds. The parallel combat condition enum
  (`conditions.go`, `CombatCondition`, `HasCondition`, `AddCondition`,
  `TickConditions`) was deleted on 2026-09-12 by slice 1 of the conditions
  unification; its ten conditions became NINE records, 79, 80 and 117 to 123
  (blinded had no producer and was deleted rather than ported), combat reads
  them through `Conditions.Effect`, and producers write them through
  `Character.AddConditionMagnitude` (`conditions.go`). A guard in `internal/guards`,
  `timed_state_guard_test.go`, fails `go test ./internal/guards/` on a second collection or on
  any of those spellings coming back.
- **Aggro system** (`aggro.go`): Combat targeting and threat management
- **Conditions integration**: Status effects that modify character capabilities.
  `RemoveCondition` expires a record, and the next prune tells its end line;
  `DiscardCondition` deletes it outright, so no end line prints, for an ending
  whose caller says something else (#275, a quarry logging off).
- **Perception of hidden creatures** (`character.go`): `Perceives(other)` is
  true for yourself, for anyone not hidden, or when you have see-hidden from any
  source (condition or mutation). No pet is involved. The room listing and
  `rooms.Room.FindByNameSeenBy` both read it.
- **Cooldowns** (`cooldowns.go`): Time-based ability restrictions.
  `CooldownReady` is the read-only admission query; `TryCooldown` consumes only
  after successful admission.
- **Prone system** (Stage 7.5): Knockdown condition with stat-based recovery mechanics

### Resource Pools
- **Health**: Physical hitpoints, based on Vitality
- **Stamina**: Physical endurance, based on Vitality (used for movement and combat actions)
- **Conviction**: Mental/magical resource, based on Willpower + Charisma (used for spells)
- Mana has been removed entirely

#### Pool mutation API

`internal/characters/pools.go` (chunk U5a) holds the primitives every pool
mutation routes through. U5a added them; U5b-1 routed the call sites and deleted
the hand-rolled clamp that used to sit beside each one. Direct writes to
`c.Health` / `c.Stamina` / `c.Conviction` are now the exception and are guarded
(see Gotchas).

```go
// Pool identifies one of the three resource pools. Deliberately a string,
// matching the vocabulary already used by GetPoolReservation and
// ConditionSpec.TickPool.
type Pool string

const (
	PoolHealth     Pool = "health"
	PoolStamina    Pool = "stamina"
	PoolConviction Pool = "conviction"
)

// CostResult reports what a partial cost charge actually did.
type CostResult struct {
	Charged int  // amount actually taken from the pool
	Short   bool // the actor could not pay in full
}

func (c *Character) PoolValue(p Pool) int
func (c *Character) CanAfford(pool Pool, amount int) bool

// EffectivePoolMax is poolMax - GetPoolReservation, floored at 1 (U7 Task 11).
// The denominator for every percentage-OF-MAX threshold. NEVER for affordability.
// It never returns 0, deliberately: see the Gotchas note on the floor.
func (c *Character) EffectivePoolMax(p Pool) int

// Same value, keyed by the pool's plain name, FOR TEMPLATES ONLY. text/template
// cannot convert an untyped string constant to Pool, so the typed form above is
// unreachable from status.template.
func (c *Character) EffectivePoolMaxNamed(pool string) int

// PoolCeiling is the highest value a pool may HOLD: poolMax - GetPoolReservation,
// floored at 1 for health and 0 for stamina and conviction (#285). ApplyRestore,
// SetPoolFraction and the RecalculateStats reservation clamp all use it.
func (c *Character) PoolCeiling(p Pool) int

// SetPoolFraction sets a pool to frac of its RAW max, capped at PoolCeiling, and
// returns the value written. Spawn, respawn, companion summon and recovery,
// ReviveOnDeath and admin restore use it; 1.0 means "full".
func (c *Character) SetPoolFraction(p Pool, frac float64) int

func (c *Character) ApplyCost(pool Pool, amount int) bool
func (c *Character) ApplyCostPartial(pool Pool, amount int) CostResult

// Quote is read-only; commit is owner-bound, snapshot-validated, and single-use.
// The valid owner's first commit attempt consumes the quote, even if snapshot
// validation rejects it; a wrong-owner attempt cannot consume it.
func (c *Character) QuoteActionCost(req ActionCostRequest) CostQuote
func (q CostQuote) Affordable() bool
func (c *Character) CommitCost(q CostQuote, policy CostPolicy) CostCommitResult

// CostFullOrRefuse is atomic refusal; CostPartial writes off unpaid whole debt.
// Status is CostNoCharge, CostPaid, CostPartiallyPaid, or CostRefused.
func (r CostCommitResult) Short() bool

// ApplyCostFloat charges a FRACTIONAL cost, banking the sub-integer remainder
// in the per-character, per-pool carry so the average converges (U7 Task 3).
// It delegates the deduction to ApplyCostPartial and remains available for
// legacy or specialized callers. Registered action costs use the read-only
// QuoteActionCost path above and CommitCost for atomic admission and charging;
// both paths retain fractional carry. See Gotchas.
func (c *Character) ApplyCostFloat(pool Pool, amount float64) CostResult

// ApplyCostFloatOrRefuse banks the remainder exactly as ApplyCostFloat does but
// pays the whole part IN FULL or refuses outright. The affordability decision is
// taken before anything is written, so a refused action leaves both the pool and
// the carry untouched and cannot accumulate debt. Movement is the caller.
func (c *Character) ApplyCostFloatOrRefuse(pool Pool, amount float64) bool

// Does not initialize or prune Cooldowns.
func (c *Character) CooldownReady(trackingTag string) bool

func (c *Character) ApplyHarm(pool Pool, amount int, source state.ActorRef) int
func (c *Character) ApplyAttrition(pool Pool, amount int, source state.ActorRef) int
func (c *Character) ApplyRestore(pool Pool, amount int) int

// DisplayHealth returns Health clamped at 0 for player-facing output (U5b-2).
// The model stores overkill; the wire must not show it.
func (c *Character) DisplayHealth() int
```

`DisplayHealth()` is the only sanctioned clamp. U5b-2 routed every display
surface through it: the nine reads in `internal/users/userrecord.prompt.go`,
`modules/gmcp/gmcp.Char.go` (own vitals and the enemy list),
`modules/playtest/beacons.go`, and the `healthStr` helper in
`internal/templates/templatesfunctions.go`. `renderVitalBar`,
`targetHealthDesc` and `modules/gmcp/gmcp.Party.go` already clamp internally and
were deliberately left alone.

`ApplyHarm` ends a craft or salvage in progress (#514): health harm that
actually lands (`applied > 0`) transitions the Activity machine to Free with
`TriggerDamageInterrupt` via the unexported `interruptWork`, after the vital
change, so a killing blow is already at zero health when the craft-ended hook
reads it. The state change is immediate; the hooks package defers the
interrupt lines to the end of the round so they read after the hit line
(owner ruling 2026-10-13). Stamina and conviction harm never interrupt. `ApplyAttrition` applies
identical harm through the shared unexported `harm(..., interrupt bool)` with
the interrupt off, for health loss that is not an attack: the pinnacle blade
toll, toxicity sickness and stuck-mob decay (#514 R2). A new health-loss site
that is an attack calls `ApplyHarm`; one that is not calls `ApplyAttrition`.
The guard `damage_interrupt_seam_guard_test.go` (internal/guards) keeps
`TriggerDamageInterrupt` out of every other file.

`source` is `internal/state.ActorRef`. Unexported support: `poolMax`, `setPool`,
and `applyVitalChange` (the single signed pipeline behind harm and restore).
`setPool` is unexported on purpose so no caller can bypass the floor rules.

#### Gotchas

- **Three floor rules, and they are not symmetric.** A cost never drives a pool
  below 0. Harm floors stamina and conviction at 0. Harm does **not** floor
  health. The health rule exists to preserve overkill magnitude for margin-scaled
  work and because `validatePoolClamps` carries an explicit "No lower Health
  clamp" comment -- **not** because death detection reads the negative value,
  which it does not (every gate tests `< 1` or `<= 0`).
- **Health stores overkill; stamina and conviction do not.** `ApplyHarm` floors
  stamina and conviction at 0 and deliberately does NOT floor health, so a
  killing blow leaves a negative value that U6 reads for magnitude.
  `validate.go` carries a matching explicit "No lower Health clamp". Clamping
  belongs at the display layer: call `Character.DisplayHealth()`, never re-add a
  floor here. As of U5b-2 all seven remaining per-site floors are gone, so this
  is uniform.
- **Cost policy is explicit at commit.** U8 voluntary named actions use
  `QuoteActionCost` plus `CommitCost(..., CostFullOrRefuse)` before secondary
  state. Autoattack, the winning defence, flee, and grapple maintenance use
  `CostPartial` because exhaustion must weaken rather than suppress those
  life-preserving resolutions. Lower-level `ApplyCost*` methods remain for
  legacy and non-U8 consumers; do not bypass the action quote for a registered
  action.
- **Every write that raises a pool stops at `PoolCeiling`** (#285), the raw max
  less the reservation. `Heal()` capped at the raw `HealthMax` and is gone; its
  callers (drain, area drain, the lifesteal proc, player health regen) call
  `ApplyRestore(PoolHealth, ...)`. Absolute sets go through `SetPoolFraction`.
  Before this, regen, potions, heals and lifesteal filled a reserved pool past
  what it could hold and the prompt showed the inflated value until the next
  RecalculateStats clamp pulled it back. `resources.go` is no longer exempt from
  the pool-mutation guard.
- **`CostCommitResult.Short()` strips only the governing skill term** for a
  partially paid autoattack, winning defence, flee, or grapple participant. The
  action still resolves and does not inherit unpaid debt.
- **`ApplyCostFloat` and `CommitCost` bank a fractional remainder, and the bank is the reason
  U7's tuning is visible at all.** Every U7 cost is
  `base x encumbrance x inverse-skill x per-action modifier`, so it is almost
  never a whole number, and the pools are ints. Round each action and the small
  factors vanish: dodge, parry and block collapse onto the SAME integer for a
  low-skill character at every base this game would ship, which makes the
  modifiers decoration. The bank is `costCarry map[Pool]float64`, an UNEXPORTED
  field on `Character` (`character.go`), per pool and per character. Each call
  adds the amount to the carry, charges `floor` of the total through
  `ApplyCostPartial`, and leaves the fraction behind. Cumulative charged is
  therefore `floor(cumulative amount)`: it under-charges by strictly less than
  one over any run of actions, and that bound does not grow.

  **What resets it:** nothing in the game does, deliberately, and nothing needs
  to. It is **NOT persisted** (an in-flight fraction is worth less than the byte
  it would cost in a save file, and a stale one after a reload would be
  indistinguishable from a rounding bug), so it starts empty on every load,
  spawn and relog. There is no `yaml:"-"` tag on purpose: an unexported field is
  already invisible to the marshaller, and a yaml tag on one is a silent no-op
  that misleads the next reader.

  **Two contracts that look wrong and are not:**

  - A charge that floors to zero is **not `Short`**, even on an empty pool.
    `Short` means "the actor could not pay what this action demanded", and a
    floored charge of zero demanded nothing; the whole amount went into the
    bank. Returning true would penalise a free action, and would then penalise
    the SAME fraction again on the later action that floors it to one or more.
  - Once the carry hands a whole number to the pool, the full floored amount is
    removed from the carry **even when the pool was too empty to cover it**, and
    the unpaid part is written off rather than re-banked. Otherwise an exhausted
    actor accumulates unbounded debt and is slammed with the backlog on the
    first tick their pool refills. Being short already costs the skill term; it
    must not also become a loan.

  **A non-finite amount is free and banks nothing.** NaN and infinity are
  reachable here because a cost is a product of four config-sourced floats, and
  letting one through poisons that pool's carry PERMANENTLY: NaN survives the
  floor, every later charge floors to NaN, `int(NaN)` converts to the minimum
  int64, and `ApplyCostPartial` reads that as non-positive and charges nothing.
  One bad value makes the pool cost-free for the rest of the session with no
  log, no panic and no failing test. Note `amount <= 0` alone does NOT catch NaN
  (NaN fails every comparison), which is why the guard tests it explicitly.

  **Template invariant.** `mobs.newMobByIdInternal` shallow-copies the mob
  template (`mob := *m`) and re-makes `PlayerDamage` on the next line precisely
  because a shallow copy shares maps. `costCarry` is NOT re-made there, and is
  safe only because it is lazily allocated by `ApplyCostFloat` or `CommitCost`
  and a template's `Character` is never charged. Anything that charges a
  template through either path (a balance preview tool, an offline simulator)
  would allocate the map ON THE TEMPLATE and hand every instance spawned
  afterwards the same shared carry. Re-make it alongside `PlayerDamage` before
  doing that.
- **The flee handoff (`flee_admission.go`, slice 4a) is a Character field for
  the same reason `costCarry` is: the command and the round that resolves it
  run on the same goroutine under `util.LockMud()`, so no mutex is needed, and
  a mob's shallow-copied template is safe because `fleeHandoff` is a VALUE
  field, not a pointer or map.** `PublishFleeAdmission(FleeAdmission)` writes a
  pending admission (before the command's `Disengaging` transition) or a ready
  one (after the cost is committed). `TakeFleeAdmission() (FleeAdmission,
  bool)` consumes only a READY admission — a pending one is left for the
  command to finish, so a round that observes `Disengaging` inside the
  command's own handoff window cannot consume an attempt whose cost is not
  decided yet. `CancelFleeAdmission() bool` retracts either and reports
  whether there was one; the `hooks` terminal-cancellation callback uses it
  when combat ends before the round can resolve. All three are nil-receiver
  safe. `actions.BeginFlee` and `actions.ResolveFlee` (`internal/actions`) are
  the only callers; before slice 4a this handoff lived in the player's temp
  data (`usercommands`) and a mob had no equivalent.
- **`CanAfford` reads the RAW pool, not reserve-excluded, and that is correct.**
  `RecalculateStats` already clamps the CURRENT pool to `max - reserve` every
  round, so a cost that subtracted the reservation a second time would charge the
  reserve twice. A companion or enchantment holder should **have less, not pay
  more**. The original 2026-08-12 U7 spec contained exactly that double
  subtraction and it was deleted for this reason; do not re-add it.
- **`EffectivePoolMax` is the denominator for percentage-OF-MAX thresholds, and
  ONLY for those.** A threshold taken off the raw max is compared against a
  reserve-clamped current value, which is the same double charge from the other
  direction. That was a live bug: `stand` demanded `StandMinStamina` (0.15) of
  the RAW max, so a 30%-reserved character was asked for 21.4% of the pool they
  could actually fill, and past **85% reservation** the gate demanded more
  stamina than the pool could ever hold -- a permanent lockout reported as
  exhaustion, which resting cannot fix. U7 Task 11 routed `stand` and every
  `combat.ResourceMultiplier` denominator through it. The refusal message now
  discloses reservation in a descriptive band (`reserveShareBand` in
  `internal/usercommands/assess.go`), never a raw number.
- **`EffectivePoolMax` is floored at 1, NOT at 0, and it never returns 0.**
  Total reservation is reachable (stacked Chrysalis enchantments; a two-handed
  item doubles its reserve share). Every consumer treats a non-positive max as
  "no penalty at all" and bails to the neutral answer -- `ResourceMultiplier`
  returns `1.0`, `IsLowGrappleStamina` returns `false`,
  `grappleStaminaMultiplier` returns `1.0` -- so a floor of 0 gave a character
  with a permanently EMPTY pool full swing count, full hit chance and full melee
  damage, the exact inversion of the pre-U7 behaviour. A floor of 1 makes that
  character compute ratio `0/1 = 0` and take the MAXIMUM depletion penalty. It
  matches the pool-max clamp `validatePoolClamps` already applies
  (`validate.go:135-137`). The `if eff <= 0` guards at the call sites are
  therefore dead code, kept as belt and braces.
  One consequence is intended and must not be "fixed": `stand` computes
  `int(1 * StandMinStamina) = 0`, so a fully reserved character stands for free.
  There is no stamina left to charge, and refusing would recreate the permanent
  floor-lockout Task 11 removed.
- **Regen RATE deliberately still reads the RAW max.** `HealthPerRound`,
  `StaminaPerRound` and `ConvictionPerRound` in `resources.go` are the named
  exception: making them reserve-aware is a NERF to reserved characters, and the
  faster refill relative to the usable pool is what offsets the depletion penalty
  they carry. Each carries a comment saying so. It is not drift. What regen
  fills UP TO is `PoolCeiling`, applied by `ApplyRestore` (#285).
- **Regen is percentage-of-max everywhere, never a flat amount** (Stage 29.5).
  `HealthPerRound()`, `StaminaPerRound()` and `ConvictionPerRound()` each read
  one of six `Balance` knobs -- `PlayerHealthRegenPct`, `PlayerStaminaRegenPct`,
  `PlayerConvictionRegenPct` for `!c.IsMob`, `MobHealthRegenPct`,
  `MobStaminaRegenPct`, `MobConvictionRegenPct` for mobs -- add the matching
  `HealthRecovery` / `StaminaRecovery` / `ConvictionRecovery` StatMod
  (reinterpreted as a percentage-point bonus, e.g. StatMod 5 = +5 percentage
  points), then compute `int(pct * float64(poolMax))` against the **raw** max
  (see above), floored at a minimum of 1. All six knobs have live consumers;
  none are dead. Shipped `config.yaml` doubles every player rate over its Go
  default (players 0.02 vs default 0.01 each); the mob rates ship unchanged
  from their defaults (`MobHealthRegenPct` 0.01, `MobStaminaRegenPct` and
  `MobConvictionRegenPct` 0.02).
- **Resting multiplies the per-round result, not the percentage.** All three
  `*PerRound` methods scale the already-floored base by
  `RestRegenMultiplier()` (through `applyRestRegen`), then truncate again.
  It is `Balance.SleepRegenMultiplier` (shipped 5.0 in `config.yaml`) while
  `HasConditionFlag(conditions.Sleeping)`, else `Balance.SitRegenMultiplier`
  (shipped 2.0, #637) while `IsSitting()`, else 1. The two never stack: a
  sleeping sitter gets the sleep rate. Owner ruling 2026-10-19: sitting stays
  below sleep (`internal/configs/config_sitregen_test.go` pins it).
- **Mutation regen multipliers are NOT uniformly wired.** `stamina_regen_multiplier`
  (`mutations.GetStaminaRegenMultiplier`) is applied inside `StaminaPerRound()`
  itself. `health_regen_multiplier` and `health_regen_if_lit_multiplier`
  (`mutations.GetHealthRegenMultiplier`,
  `mutations.GetConditionalHealthRegenMultiplier`) are **not** applied inside
  `HealthPerRound()` at all -- they are applied by the caller,
  `internal/hooks/NewRound_AutoHeal.go`, and only on the out-of-combat player
  branch. A mob's health-regen mutations and a player's in-combat
  Regenerating tick never see them. All three effect types are multipliers
  (`0.15` = +15%), matching the "never a flat `health_regen` effect" rule; the
  bounds enforced in `internal/devtools/magnitude_bounds_test.go` are
  `health_regen_multiplier` [-0.3, 0.6] and `stamina_regen_multiplier`
  [-0.4, 0.4].
- **Heal spells regenerate via a timed record, not a direct restore call.** The
  spell's `effect_magnitude` YAML field becomes the regen multiplier
  (`spellData.EffectMagnitude`, e.g. 3 = 3x base regen, floored at 1.0; help
  spells do not crit). `internal/hooks/spell_help_effects.go`'s
  `applySpellHeal` queues the spell's own heal condition (its one
  `condition_ids` entry, a `regen_mult: magnitude` record in the heal family;
  messaging M6 slice 1) for `healTriggers` rounds: the heal's authored
  `triggercount` scaled by the caster. Each round after that,
  `NewRound_AutoHeal.go` reads `Conditions.HasEffect(conditions.EffectRegenMult)` and
  `Conditions.Effect(conditions.EffectRegenMult)` and multiplies that round's
  `HealthPerRound()` result by it -- in combat this is the ONLY health regen a
  player gets; out of combat it stacks on top of the base regen described
  above.
- **Condition-tick healing (`tick_pool`/`tick_percent` on a `ConditionSpec`) is a
  DIFFERENT primitive**, `conditions.ComputeTickAmount(maxPool, percent, variance,
  minAmount, scalingMult)` in `internal/conditions/tick.go`, not the
  `*PerRound`/Regenerating path above. It rounds (`math.Round`), not
  floors, and layers a random variance term and a caller-supplied scaling
  multiplier before rounding -- so "floor(poolMax * fraction)" describes the
  three `*PerRound` functions but not this sibling mechanism.
- **NPCs regen differently by pool.** Mob health regen only runs out of
  combat (unless a `regen_mult` record is held, which still applies in combat);
  stamina regens at the same rate out of combat but 1/4 rate in combat;
  conviction regens every tick regardless of combat state. See the mob loop in
  `NewRound_AutoHeal.go`.
- **Harm and restore are one signed pipeline** (`applyVitalChange`) behind two
  positive-only wrappers. Sign inversion is this codebase's signature failure
  mode; the wrappers exist so no call site can get the direction wrong.
- **Both return the APPLIED delta**, which differs from the requested amount when
  a floor or ceiling bites. A caller keeping a result struct in sync must add the
  return value.
- **`ApplyHarm`'s source is not universally available.** Direct combat, spell and
  maneuver sites have an actor; damage-over-time, toxicity and attrition sites do
  not, because `conditions.Condition` has no applier field. Those pass the zero value.
- **`ApplyRestore` no-ops on non-positive input.** `conditions.ComputeTickAmount`
  returns a negative value for `TickPercent < 0`, so a signed tick must be split
  into `ApplyHarm` and `ApplyRestore` by sign, never passed to `ApplyRestore`
  whole, or every health damage-over-time condition silently vanishes. `Heal()`
  carried that trap until #285 retired it.
- **`ApplyHealthChange` is a wrapper, not a legacy path.** It owns the
  `CancelCombatConditions` on crossing below zero, which reaches `Validate(true)` and
  a full stat recalculation, and 8 melee call sites depend on it. `ApplyHarm`
  deliberately does not do this. Do not add new callers, and do not "simplify" it
  into `ApplyHarm`.
- **Direct pool writes are guarded.** `pool_mutation_guard_test.go` in
  `internal/guards` fails any production assignment to `.Health`/`.Stamina`/`.Conviction`
  outside five declared exemption classes: the primitives themselves, the clamp
  layer, construction/spawn, admin commands, and a test fixture that compiles
  into the binary. A temporary sixth block holds the sites U5b-2 and U5c still
  owe. Add a file there only with a written reason; if you cannot write one, you
  want a primitive.
- **No direct pool mutation emits an event**, and neither primitive does. The two
  indirect emitters (`ApplyHealthChange` via `Validate`, and `Life_Cascades`'
  respawn set) are deliberate.
- **There are no action points** (#401, owner ruling 2026-11-16). The
  inherited GoMud movement throttle (`ActionPoints`, `ActionPointsMax`, the
  per-turn `hooks.ActionPoints` credit and the mob settle) was removed;
  movement is paid in stamina alone through `actions.ChargeMove`, and a heavy
  load costs more stamina a room through the shared encumbrance curve. An old
  save's `actionpoints:` key is ignored on load, and a prompt saved with the
  `{ap}` token shows nothing in its place.

  `CanAffordCostFloat(pool Pool, amount float64) bool` (`pools.go`, after
  `ApplyCostFloatOrRefuse`) is the read-only twin of
  `ApplyCostFloatOrRefuse`: it reports the same verdict, against the same
  private `costCarry`, without writing anything. It exists because a caller
  deciding whether to ISSUE a step it will charge later (a mob's path walker
  choosing whether to take its next step) needs the charge's own verdict, and
  `QuoteActionCost` cannot price a step, whose cap applies after the hidden
  and mutation multipliers `costs.Calc` cannot express.

  **Only `actions.ChargeMove` prices and pays a step.** The guard
  `move_wrapper_guard_test.go` (internal/guards) fails if `usercommands/go.go`
  or `mobcommands/go.go` price or charge a step themselves.
- **Legacy deductors no longer exist.** Registered actions use
  `QuoteActionCost` and `CommitCost`. Autoattack prices its pre-resolution swing
  plan once; defence quotes every candidate and commits only the winner; flee
  commits once before its asynchronous blocker resolution; grapple maintenance
  commits each participant independently before drift.
- **Defence costs are one config formula, not per-defence Go arithmetic.** U7
  Task 6 deleted `GetDefenseStaminaCost` and with it the three per-defence base
  knobs (`DodgeBaseStaminaCost`, `ParryBaseStaminaCost`,
  `BlockBaseStaminaCost`). All five defences now price through `costs.Calc`:

  - dodge / parry / block: `DefenceBaseStaminaCost` × encumbrance ×
    inverse-skill × `{Dodge,Parry,Block}CostModifier` (1.25 / 1.10 / 1.15).
  - quell / defy: `QuellBaseConvictionCost` / `DefyBaseConvictionCost` ×
    inverse-skill, modifier a neutral 1.0. **No encumbrance term** — their
    `costs.ActionQuell` / `ActionDefy` registry rows are `Physical: false`, and
    that row is the only thing keeping it off them.

  Every action with a governing skill takes the inverse-skill discount, mental
  and social included: quell is governed by spellcasting and defy by rhetoric.
- **Movement is priced by the same formula.** U7 Task 8 put
  `GetMovementStaminaCost` on `costs.Calc`: `MovementBaseStaminaCost` × terrain ×
  encumbrance × inverse-skill (governing skill `search`, from the
  `costs.ActionMove` registry row), then the mutation speed modifier, the hidden
  multiplier and the `MovementMaxStaminaCost` cap, in that order. It returns a
  **float**, and `go.go` charges it through `ApplyCostFloatOrRefuse` so the
  remainder is banked and movement still refuses when unaffordable. It used to
  return an int and ceil each move independently, which flattened the whole
  1.0-to-5.0 encumbrance range into three distinct prices, measured in-game as a
  single step with flat shoulders. `MovementCostFloor` was deleted with the
  ceiling: a banked sub-1 charge is not free, and any floor at or above 1
  re-flattens the curve it was meant to protect. The encumbrance term it replaced was written inline here and
  was flat 1.0 until the actor **exceeded** carry capacity, so it priced nothing
  for anyone not deliberately overloaded. The base drops to **0.5** to pay for
  the curve now charging from the first pound: ordinary travel gets slightly
  cheaper, travel at capacity markedly dearer. Terrain rides inside `Base`
  because `Calc` clamps the product of the actor-derived multipliers and terrain
  is a property of the move, not the actor; the clamp is inert for movement
  either way (5.0 × 1.10 = 5.5 against a 6.0 ceiling) and
  `MovementMaxStaminaCost` is the real cap.
- **`EncumbranceTier(carried, capacity float64) (label, color string)`** is the
  ONE place carried weight is turned into something a player sees. It is a
  package-level function, not a method, because callers already hold the two
  floats and some of them (the `encumbranceQuality` template func) do not hold a
  `*Character` at all. Two consumers today: the `inventory` command and the
  `status` sheet. It lives here rather than beside either of them precisely
  because it has two: a second copy of the thresholds would drift, and the drift
  would be invisible, since both copies would render a plausible word, just not
  the same word for the same load. It returns a WORD and never a number, and a
  capacity of `<= 0` reports `crushed` (correct reading, and it keeps the
  division safe). Now that weight prices every physical action, this word is a
  balance readout, so it is under the no-hard-numbers rule.
- **Map a defence through `DefensePool` and its registered action.**
  There are FIVE defences, and M4b-2 collapsed them to ONE declaration:
  `combatvocab.Defence`, in `internal/combatvocab`. `characters.DefenseDodge` /
  `DefenseParry` / `DefenseBlock` / `DefenseQuell` / `DefenseDefy` are deleted;
  every characters function that used to take one of those untyped strings now
  takes `combatvocab.Defence` (`combatvocab.DefenceDodge`, `DefenceParry`,
  `DefenceBlock`, `DefenceQuell`, `DefenceDefy`). Dodge/parry/block cost
  stamina; quell (mental-spell defence, `Willpower + spellcasting × SkillWeight`)
  and defy (social defence, `Willpower + rhetoric × SkillWeight`) cost
  **conviction**. Grepping for a stamina cost on either finds nothing and proves
  nothing.

  ```go
  func DefensePool(defenseType combatvocab.Defence) Pool                      // legacy compatibility
  func (c *Character) QuoteDefenseCost(defenseType combatvocab.Defence) (CostQuote, bool)
  func (c *Character) QuoteActionCost(req ActionCostRequest) CostQuote
  func (c *Character) CommitCost(q CostQuote, policy CostPolicy) CostCommitResult
  ```

  The quote preserves fractional carry and per-defence modifiers. Melee and
  channel resolvers quote all eligible candidates without mutation, decide the
  best contest result, then commit that winner with `CostPartial`. No production
  resolver charges through the legacy integer helper.

  The pairing matters independently: pool and amount must be read off the SAME
  defence name. An unrecognised name maps to `PoolStamina` at cost 0, so the pair
  charges nothing rather than draining an arbitrary pool.
- **`GetDefenseSequence` was deleted by U6b Task 2** (a tombstone comment
  marks the site in `combat.go`). Its equipment gate — dodge always; parry and
  block by weapon, dual-wield and shield — lives on as the only remaining copy
  inside `combat.DefenceEntriesFor` (`internal/combat/defence_sets.go`), which
  now builds the defence-name set for every attack, melee included. The
  eligibility table itself (which defences answer which `(AttackType,
  DamageType)` pair) lives in `internal/combatvocab.EligibleDefences`.

### Found baubles and `StoreItem`

`StoreItem` clears a bauble's placement (`items.Item.ClearBaublePlacement`):
a found bauble someone picks up no longer lies anywhere, belongs to no
household and never vanishes. Every pickup goes through `StoreItem`, which is
why the clearing lives here and not in each command (docs/baubles).

### Combat and Interaction Systems
- **Kill/Death statistics** (`kdstats.go`): PvP and PvE combat tracking
- **Charm system** (`charminfo.go`): Mind control and pet mechanics
- **The Followers setting** (`followers.go`, follow plan F3b): the field
  `FollowersOff` (`yaml:"followers_off,omitempty"`; the zero value is on, so
  old saves need no migration) is written only by `set followers`
  (`usercommands.cmdSetFollowers`) and read only by
  `(*Character).FollowersAreOff()`, which every consumer asks (the follow
  engine's gate `follow.followersOff`, the `set` screen's row). The fork
  guard `internal/guards/follow_fork_guard_test.go` pins both. See
  `internal/follow/context.md`, "Followers".
- **Mob mastery** (`mobmastery.go`): Character proficiency with specific creature types
- **Shop system** (`shop.go`): NPC merchant capabilities with restocking mechanics
- **Combat health regen** (`resources.go`): `CombatHealthRegenPerRound()` is
  the health a heal spell's Regenerating record restores each combat round
  (`HealthPerRound` times the record's `EffectRegenMult`, or 0 with no
  record), before toxicity and the room multiplier. `NewRound_AutoHeal`'s
  in-combat branches and `combat.PredictFight` both read it, so the fight
  read and the live round agree (#301).

### Character Presentation
- **Formatted names** (`formattedname.go`): Rich text rendering with adjectives and color coding.
  The `aggro` suffix (bright red) requires a real viewer, `viewingUserId > 0`,
  whose id matches the character's combat target. Viewer-0 renders
  (`GetCharacterName(true)`, room broadcasts) never carry it; until slice B
  (2026-09-12) they carried it for every character not fighting a player,
  because both sides of the comparison were 0.
  `GetCharacterName(true)` is the narration name: the identity tag alone
  (suffix colour kept), with no adjective span, quest star or " and <pet>"
  (#453). Every production caller feeds a narrated line, where "(hidden)" or
  "(☀️Lit)" is a state tag, not prose. `GetPlayerName` and `GetMobName` keep
  every decoration for `look` and the rosters.
- **Adjectives system**: Visual indicators for character states (sleeping, charmed, poisoned, bleeding, prone, etc.)
- **Quest indicators**: Visual markers for quest-relevant NPCs

### Pool Reservation and the Ceiling (U7b, `reservation.go`)

Some gear and every fielded companion **reserve** part of a pool: the points are
still counted in the max but can never be spent. `GetPoolReservation`
(`validate.go`) is the total; `reservation.go` owns the ceiling on that total,
the per-item arithmetic behind it, and the words shown to the player.

Total reservation on a pool is capped at `PoolReservationCapPct` (Go default
0.66, absent from `config.yaml`) of that pool's max, per pool. The breaching
action is **refused** rather than allowed through and clamped, and a character
already over the ceiling keeps everything they have: only additions are refused.

```go
// The ceiling.
func (c *Character) ReservationCap(p Pool) int
func (c *Character) WouldBreachReservationCap(p Pool, added int) bool

// Before/after overage, for the seams that cannot price their own delta.
type ReservationSnapshot struct{ Health, Stamina, Conviction int }
func (c *Character) ReservationOverages() ReservationSnapshot
func (before ReservationSnapshot) Worsened(after ReservationSnapshot) (Pool, bool)

// Per-item arithmetic, shared with GetPoolReservation so the total and the
// single-item figure cannot drift apart.
func (c *Character) ItemReserveOnPool(itm items.Item, p Pool) int
func (c *Character) EnchantReserveAt(enchantType string, tier int, hands int, p Pool) int

// Raw reservation + pool max together, for the equip disclosure. Distinct from
// ReservationSnapshot, which records overage past the cap.
type ReservationTotals struct {
	Health, Stamina, Conviction          int
	HealthMax, StaminaMax, ConvictionMax int
}
func (c *Character) ReservationTotals() ReservationTotals

// The equip line and its mirror on remove, or "" when no pool's reserved SHARE
// moved in that direction. Callers must treat empty as "say nothing".
func (c *Character) ReservationIncreaseNotice(before ReservationTotals) string
func (c *Character) ReservationDecreaseNotice(before ReservationTotals) string

// Player-facing words. Never a raw number.
func ReserveShareBand(reserve, maxPool int) string
func (c *Character) ReservationBandName(pool string) string
func (c *Character) ReservationRefusal(p Pool, added int) string
```

### Companions (`companions.go`)

`RemoveCompanionRecord(comp)` removes the record `comp` points at (one
`GetCompanion` returned) and returns a copy, nil when it is not one of the
character's. `dismiss` removes by it (plan 3b-1b): `RemoveCompanion` takes
the first record with an instance id, and every companion with no live
creature shares id 0 (a fallen bonded one).

```go
const ManifestationPoolCoefficient = 5

// Companion stat pool. base = charisma + manifestationSkill*5; for a
// corpse-consuming raise the corpse pool is averaged into base FIRST, and the
// pet multiplier is applied to the result. Floors at 1.
func CalcCompanionPool(charisma, manifestationSkill int, petMultiplier float64, corpsePool int) int

// The behaviour-tree add scaler. NOT the companion formula.
func CalcSpawnPoolFromBase(baseStatPool, charisma, manifestationSkill int) int

// round(CompanionReserveDefault * petMultiplier). A multiplier <= 0 means
// "unscaled" and returns the raw default.
func CompanionReserveBase(petMultiplier float64) int

// Applies the manifestation-skill and Manifester-mutation reductions and then
// composes the U7 inverse-skill rider on top. Floors at 1.
func (c *Character) CalcCompanionReserve(baseCost int) int
```

`CanAffordCompanion` was **deleted** in U7b. With `CompanionCastingFloorPct`
defaulting to 0 it reduced to a 100% cap on conviction alone, which the ceiling
now supersedes on all three pools.

### Gotchas

1. **`GetPoolReservation` has no `IsMob` gate.** Companions reserve, and they do
   so on prod today: hand a companion enchanted gear and the reserved portion
   shows in its bars. Any code that assumes reservation is player-only is wrong.
2. **`Worsened`, not a cap test, at the equip seam.** A cap test would refuse an
   already-over-cap character an equal-for-equal swap, and so force them to
   strip. Grandfathering (D4) rules that out. `ReservationSnapshot` records
   overage only, never signed headroom, so one pool improving cannot mask
   another pool breaching.
3. **`Wear` reverts by restoring the whole `Worn` value.** That is only sound
   because the placement helpers touch nothing outside `c.Equipment`.
   `SortComponentItems` was moved out of `wearArmorSlot` into `Wear` for exactly
   this reason. Anything new added to a placement helper that mutates state
   outside `c.Equipment` breaks the revert silently.
4. **`CalcCompanionPool` applies the multiplier AFTER the corpse average.**
   Folding it into the base collapses the pet tiers as corpses grow: under the
   old shape five times the price bought about 15% more pet at a large corpse.
5. **`CalcSpawnPoolFromBase` is NOT the companion formula.** It is the
   behaviour-tree add scaler, its only caller is
   `behaviortree.actSummonCompanion`, and its callers are authored boss
   encounters tuned against its exact curve. Moving them onto the companion
   formula would nerf the Sentinel's adds roughly fivefold.
6. **`CalcCompanionReserve` composes the U7 rider onto the existing reduction,
   it never replaces it.** Replacing is strictly worse at every rank: the U7
   curve bottoms at 0.40 while the existing reduction already reaches 0.45 at
   manifestation 55. Composed, it is a 10% penalty at rank 0 and a discount
   past rank 25, which is deliberate.
7. **ONE ladder, two vocabularies.** `reserveLadder` in `reservation.go` holds
   both spellings of every rung side by side, `reserveRungOf` holds the only
   copy of the edges, and both are keyed to the **cap**, not the pool, so the
   words report remaining headroom. `ReserveShareBand` returns the prose half
   (it has to read inside a sentence), `ReservationBandName` the short half (the
   status sheet's column is 13 wide). Change a rung and you change both halves
   of it, in one place. They were keyed differently until 2026-08-16 and the
   result was three vocabularies contradicting each other at the same instant:
   the equip line said "a significant portion" of health and "a heavy share" of
   conviction while the sheet, one line away, said `heavy` and `near limit`.
   Separately, the sheet was cap-keyed on its top rung only, which made the row
   read `notable` through three consecutive refusals. `near limit` is the rung
   of warning before `at limit`.
8. **`EnchantReserveAt` scales the enchantment share by the wearer's enchanting
   rank, and the item's own `reserve_*_pct` not at all.** The rider is applied
   to the percentage before the floor, so it cannot be rounded away on a small
   pool. Calling `enchantments.GetTierReservePct` directly gives an unridden
   figure and will disagree with the character's real total.
9. **The two notices compare SHARES, not points.** `reserve_*_pct` is a
   percentage of the pool max, so any item that raises a pool raises the
   reserved points on gear already worn. A points comparison would announce a
   reservation increase for a plain +Vitality helmet, which is why
   `ReservationTotals` carries the maxima alongside the reserves. `shareShrank`
   is written out rather than expressed as `!shareGrew`: an unchanged share is
   neither, and the negation would make the remove line fire on every remove.
10. **Bars measure `EffectivePoolMax`, everywhere.** The prompt gauge
    (`users.renderVitalBar`), the `status` vitals row and the web client's
    `availablePct()` all divide by the reachable pool. Drawing the reserved
    share as a distinct band inside a ten-block ASCII gauge does not work:
    `internal/util`'s downgrade table maps both the filled block and the
    crosshatch to `#`, so the reserved band read as filled and a bleeding
    character saw a full bar.
11. **Reservation messages name only the sources actually loaded.**
    `reserveSourcesOn` walks the same two places `GetPoolReservation` totals,
    and `subject()` / `verb()` / `remedies()` build the sentence from what it
    finds; `ReservationHolders` exports the subject and verb for
    `internal/hooks`. A fixed "Your gear and bonds" told a 2026-08-16 playtest
    character holding one companion and wearing nothing that its gear was the
    problem, and the fixed remedy list told it to take off gear it did not
    have. Note the two gear kinds are tracked apart, because disenchanting
    cannot help a pinnacle item whose own spec reserves.

## Stage 7.5: Prone Condition System

### Prone State Fields
The prone condition is tracked via three fields in the `Character` struct:

```go
Prone                    bool   `yaml:"-"`  // Currently knocked down
ProneRoundsRemaining     int    `yaml:"-"`  // Minimum prone duration counter
RecoveryPenaltyThisRound bool   `yaml:"-"`  // Limits attacks to 1 during recovery attempt
```

**Field Descriptions:**
- `Prone`: Boolean flag indicating character is knocked to the ground
- `ProneRoundsRemaining`: Countdown for minimum prone duration (set to 2 when knocked down)
  - Must reach 0 before auto-recovery attempts begin
  - Decremented each round in combat hook processing
- `RecoveryPenaltyThisRound`: Flag set during failed recovery attempts
  - Reduces character's attacks to 1 for the current round
  - Represents struggling to stand while fighting
  - Cleared at end of each round tick

### Prone Adjective Display
The `GetAdjectives()` method in `character.go` includes "prone" when `c.Prone == true`:

```go
func (c *Character) GetAdjectives() []string {
    retAdjectives := []string{}

    if c.Health < 1 {
        retAdjectives = append(retAdjectives, `downed`)
    }
    if c.Prone {
        retAdjectives = append(retAdjectives, `prone`)
    }
    // ... other adjectives
}
```

This makes prone status visible in character descriptions and room listings.

### Automatic Recovery System (U10: opposed contest, not a solo stat curve)
`AttemptRecovery(contestWin func() bool) (bool, bool)` is the once-per-round
FREE stand attempt for a prone/supine character. The old solo Dex-log curve
(`min(90, 25 + 20*ln(dex/25))` vs `dice.RollStat(50)`) is gone.

```go
func (c *Character) AttemptRecovery(contestWin func() bool) (bool, bool) {
    if !c.IsProne() && !c.IsSupine() {
        return false, false
    }

    // #398 auto-stand guard: counts every tick on the floor, fires before
    // the MinRecoveryRounds gate and the contest.
    roundsDown := c.Position.CountRoundDown()
    if limit := int(configs.GetBalanceConfig().ProneAutoStandRounds); limit > 0 && roundsDown >= limit {
        return c.standFromRecovery()
    }

    // MinRecoveryRounds gate, read from ProneData/SupineData, unchanged.
    if minRounds > 0 {
        c.Position.ConsumeRecoveryRound()
        _ = c.AddConditionMagnitude(conditions.ConditionIdRecovering, 1, 0, "prone recovery")
        return false, false
    }

    success := true
    if contestWin != nil {
        success = contestWin()
        c.AwardResolved(c.GetUserId(), success, c.CandidateFor(string(skills.UnarmedCombat)))
    }

    if success {
        return c.standFromRecovery() // TransitionToStanding(TriggerRecoveryRoll)
    }
    _ = c.AddConditionMagnitude(conditions.ConditionIdRecovering, 1, 0, "prone recovery")
    return true, false
}
```

**Auto-stand guard (#398, owner 2026-10-05 and 2026-10-19).** After
`ProneAutoStandRounds` round ticks in one knockdown (shipped 5 in
`config.yaml`; 0 turns it off), the character stands through the same
`standFromRecovery` a won recovery uses and the call returns `(true, true)`,
so both round ticks print their ordinary won-recovery lines. It lives here so
players and mobs share it. The count is `ProneData/SupineData.RoundsDown`,
bumped by `Position.CountRoundDown()` on every tick on the floor, including
`MinRecoveryRounds` and stomp extensions; a fresh knockdown starts it over.
No contest runs, so no progression is awarded. A grappled character is not
Prone or Supine and never reaches the guard; a dying player is skipped by
`UserRoundTick` and a dying mob by `MobRoundTick` before the call; a mob in
an idle zone is not ticked at all, so its count waits with it.

**The recovery penalty is a record, and it bites.** Condition 118 Recovering carries
`attacks_cap: 1` as a LITERAL, so the `magnitude` argument above is unused and
passed as 0; `calcSwingCount` reads it through
`Conditions.Effect(conditions.EffectAttacksCap)`. The record lives exactly one tick, so
both round ticks call `AttemptRecovery` AFTER their condition tick and the record
is live when `DoCombat` runs. `UserRoundTick` called it before the tick until
slice 1b (owner ruling 2026-09-14), which is why players never felt the cap
while mobs always did. `UserRoundTick` also skips the attempt for a character
at `Health <= 0` or with `DeathQueued` set: a lethal bleed or poison tick just
above can queue the death, and a dying player must not scramble to their feet
(the mob tick skips a dying mob the same way). See `internal/conditions/context.md`.

**Contested vs. free — caller decides:**
- `contestWin == nil` → automatic stand once `MinRecoveryRounds` is consumed.
  No roll, no progression. This is the case when nobody has aggro on the
  recoverer.
- `contestWin != nil` → the caller-built opposed contest (see
  `internal/hooks/recovery_contest.go`) against whoever is holding the
  character down. **Progression on either outcome** (U10b-1 task 18c): one
  `AwardResolved(..., success, CandidateFor(UnarmedCombat))` fires whether the
  contest was won or lost, because failing to scramble up is exactly what
  teaches you to. A FREE stand ran no contest and fires nothing.
- `AttemptRecovery` itself never touches `internal/combat` or `internal/contest`
  — it only calls the injected closure. All contest-building (score formula,
  opponent selection, `combat.RunContest`) lives in the caller, which is why
  the site-guard allowlist entry is on `recoveryContest`, not on this method.

**Integration with Combat Hooks:**
Called every round in `NewRound_UserRoundTick` and `NewRound_MobRoundTick`,
both of which pass `recoveryContest(...)` (nil when nobody qualifies):

```go
if attemptMade, success := user.Character.AttemptRecovery(recoveryContest(user.Character)); attemptMade {
    if success {
        user.SendText(messaging.CategorySystem, "You scramble to your feet!")
        room.SendText("<user> clambers to their feet in a rushed panic.", user.UserId)
    } else {
        user.SendText(messaging.CategorySystem, "You attempt to stand, but slip back down!")
        room.SendText("<user> attempts to stand, but slips and falls.", user.UserId)
    }
}
```

The manual `stand` command (`internal/usercommands/stand.go`) is the separate,
deliberate PAID exit: it spends stamina for an uncontested stand and does not
call `AttemptRecovery` at all.

### Cooldown System Usage
The cooldown system (`cooldowns.go`) is used for special combat moves:

**Special Move Cooldown:**
- Key: `"combat-special"`
- Duration: 5 rounds (config: `SpecialMoveCooldown`)
- Shared across bash, trip, and kick commands

**Usage Pattern in Commands:**
```go
// Check cooldown before executing special move
if !user.Character.Cooldowns.Try("combat-special", fmt.Sprintf("%d rounds", cfg.SpecialMoveCooldown)) {
    user.SendText(fmt.Sprintf("You can't use special moves yet! (%d rounds remaining)",
        user.Character.Cooldowns.Get("combat-special")))
    return true, nil
}

// Execute special move...
```

**Cooldown Mechanics:**
- Stored in `Character.Cooldowns` map (map[string]int)
- Auto-decremented via `RoundTick()` called in combat hooks
- `Try(key, period)` checks if cooldown expired and resets if action performed
- `Get(key)` returns remaining rounds for display purposes

## Species Base Hydration, and the Two Accessors U10b-0 Added

`Validate` pass 1 fills in a stat's `Base` from the species record. The test is
**`Base == 0` AND `!BaseAuthored`** — both halves matter and removing either
breaks something:

- Drop `Base == 0` and every rolled character has its stats overwritten with the
  species baseline on the next `Validate`.
- Drop `!BaseAuthored` and a stat the data deliberately set to zero gets its
  species baseline handed back. Two mob templates rely on this: a scrubland
  dog's willpower and a scavenger bird's vitality were authored as the exact
  negation of their species base, so folding that into `base:` produces a real
  zero. See `stats.StatInfo.BaseAuthored`, which is set by the yaml.v2
  unmarshaler when a `base:` key was actually present.

Two accessors on `Character` back the progression re-key:

```go
func (c *Character) GetStatTraining(statName string) int
func (c *Character) StatPoolTotal() int
```

`GetStatTraining` is the progression curve's rank input. Unlike `GetStatValue`
it excludes `Base` (the baseline started with) and `Mods` (equipment and
spells), so difficulty depends only on gains actually made — equipping a stat
item must never make that stat harder to train.

`StatPoolTotal` is "how much creature is there":
`sum(Base) - speciesBase + sum(Training)`. Four systems need that number —
`assess`'s essence bands, `corpseRaisePool`, charm resistance, and the charm
re-roll contest — and all four used to open-code it as a sum of `.Training`,
which only worked while a mob's authored stats and spawn pool both lived there.
The expression is invariant across both U10b-0 data moves, which is why the
accessor could land before them. Species baselines are not uniform (0 to 6000
across the roster), so the subtraction is a per-species lookup, and a nil
species record contributes no baseline because such a character's `Base` was
never hydrated either.

One consequence worth knowing: `assess` does not filter player corpses (`raise`
does, on `UserId != 0`), and a player's `Base` is a gaussian roll rather than a
species baseline, so a player corpse now reports the whole character rather than
only its trained points. Deliberate.

## Hearing quiet lines

`HearsQuiet()` reports whether the character takes in a quiet line
(`events.Message.IsQuiet`, a say's echo next door): only with the
`superhearing` condition flag. It is the one statement of that rule: the
delivery hook (`hooks.Message_SendMessage`), the ambient budget
(`ambient.HearsQuiet`) and `rooms.Room.SendTextToExitsExcluding` (which
skips a neighbour where no player hears quiet lines) all ask it.

## Mitigation System (Three Channels)

The character package provides three mitigation getter methods that compute
total damage reduction across all equipped items and modifications:

**Three Methods:**
- `GetPhysicalMitigation()` — defends against physical damage
- `GetMagicalMitigation()` — defends against spells
- `GetConvictionMitigation()` — defends against taunt/conviction damage

**Gear-effectiveness integration (chunk 2.2a):** Each method separates
gear-derived contributions (equipment slot mitigation) from non-gear
contributions (natural armor from mutations, species baseline, shield spell
magnitude, condition stat mods). The gear portion is multiplied by
`mutations.GearEffectivenessMultiplier(c.Mutations)` before summing.

**Slot coverage:** All 25 equipment slots are included in the three
mitigation getters, completed during chunk 2.2a:
- Physical mitigation: Shoulders, Back, Wrist1/2, Ring, Ring2, ExtraWrist1-4,
  ExtraArm3-4, ComponentBag (all physical-type armor items).
- Magical mitigation: same slots (all items can carry magical mitigation).
- Conviction mitigation: same slots.

This ensures characters with many-armed mutations or high-value jewelry can
leverage their full equipment potential for defense.

## Intrinsic Mutations (chunk 2.5)

`Character.ApplyIntrinsicMutations(species *species.Species)` merges
the species's intrinsic mutations additively into `Character.Mutations`.
No-op on nil species or empty intrinsic map. Cap-aware via
`MutationMaxRank = 4` (matches chunk-2.2a convention; no per-mutation
max field exists today).

Called once at character init AFTER all other mutation logic:
1. Curated SpawnMutations from mob YAML (mob spawn only)
2. Random-roll mutation acquisition (mob spawn + player round tick)
3. Persistent acquired mutations from save file (players only)
4. `ApplyIntrinsicMutations(species)` — this call

Stacks ADDITIVELY: a wolf species with `intrinsic_mutations: { tail: 1 }`
that also rolls `tail` rank 1 ends up with effective rank 2 in
`Character.Mutations`.

File: `internal/characters/intrinsic.go`

Design: `docs/superpowers/specs/completed/2026-05-12-mob-aliveness-2.5-mutations-on-mobs-design.md`

## Key Features

### Character Persistence
- YAML-based character data storage
- Automatic saving with configurable intervals
- Character creation timestamps and history tracking
- Room history for movement tracking

### Dynamic Stat System
- Base stats from species definitions
- Equipment stat modifications
- Helpful and harmful conditions
- Use-based stat improvement through gameplay
- Calculated maximums for Health, Stamina, and Conviction

### Social and Economic Systems
- Gold and banking system
- Player shops and merchant NPCs
- Clan membership support
- Pet ownership and management
- Quest progress tracking. `GetFocusQuestId()` picks the quest that `hint`, the
  web Quests panel and the minimap marker resolve against. It never returns a
  secret quest, and `GiveQuestToken` does not move `LastQuestId` onto one.
  `IsSecretQuest(questId)` is the shared check for other quest surfaces.
  `HasActiveQuest()` is the one "has an active quest" rule (the focus quest is in
  progress and not at `end`), read by the `hint` command and the touch
  deck's forward Hint. `StubSecretQuestsForTest` marks quest ids secret in
  tests.

## Shop Inventory Decoupling (Living Economy)

Merchant NPCs separate trade inventory from character inventory:

- **`ShopInventory`** (in `internal/shops/`) is the live trade state — stock
  levels, dynamic prices, NPC gold for transactions, restock timers. This is
  what `buy`/`sell` commands interact with.
- **`Character.Shop`** (the legacy `[]ShopItem` slice) remains as template /
  seed data and a fallback for non-migrated merchants. It is NOT the live
  inventory.
- **`Character.Gold`** is the NPC's personal gold (loot on death). NPC gold
  for trade transactions is tracked in `ShopInventory.Gold`, not here.
- **`Character.Items`** (backpack) is NOT used for merchant trade stock.
  Crafter mobs do use the backpack transiently to hold raw materials between
  restock and craft, but finished goods go directly into `ShopInventory`.

When reading or writing merchant code, always distinguish between these three
gold/inventory sources to avoid double-counting or routing items to the
wrong pool.

## Combat Phase Machine Integration (chunk 0)

### New field: CombatPhase

```go
CombatPhase *combatphase.Machine `yaml:"-"`
```

Initialized in `New()` and lazily in `Validate()` (for characters loaded
from YAML without a direct `New()` path). **Nothing registers it.**
Cross-character lookups resolve an `ActorRef` on demand against
`internal/users` / `internal/mobs`; the machine's own identity is set by
`SyncMachineSelf` (below). See `internal/state/combatphase/context.md`.

### Actor identity: `ActorRef()` and `SyncMachineSelf()`

`internal/characters/actor_identity.go`

```go
func (c *Character) ActorRef() state.ActorRef   // {UserId, MobInstanceId}
func (c *Character) SyncMachineSelf()           // records it on CombatPhase
```

**`ActorRef()` is the ONLY correct way to build an actor ref.** Hand-building
one as `state.ActorRef{UserId: c.userId}` drops `MobInstanceId`, and a mob's
`userId` is always 0, so the ref comes out zero and
`combatphase.RecordInboundAttacker` silently discards it. That bug meant no mob
was ever recorded as anyone's attacker.

`SyncMachineSelf` records the ref on the CombatPhase machine, used as the
fallback actor when a `TransitionReason` carries none. It is called from
`Validate()` and from `SetUserId()`, because identity arrives at different
moments for the two actor types: a mob has `MobInstanceId` **before**
`Validate()` runs, while every player path assigns `userId` **after** it.

⚠️ **A path that installs a Character without calling `SetUserId` leaves it
with a zero ref for the whole session**, which makes it invisible to combat
targeting. `usercommands/character.go` (`character new`, `view`, `hire`) each
had to be fixed for exactly this.

### New flag: NonCombatant

```go
NonCombatant bool `yaml:"non_combatant,omitempty"`
```

`true` = character is immune to combat targeting (shops, quest-givers,
etc.). Set from `Mob.NonCombatant` during `Mob.Validate()` for mob
characters; set directly in player creation for any exempt player
archetype.

```go
func (c *Character) IsCombatant() bool { return !c.NonCombatant }
```

The `RegisterCombatantVeto` wiring in `CombatPhase_Vetoes.go` calls this
to block `TransitionToEngaging` for non-combatants.

### Internal guard: combatPhaseWired

```go
combatPhaseWired bool `yaml:"-"`
```

Set to `true` the first time `fireCharacterCreated` runs. The `Validate()`
path checks this flag to avoid double-firing `OnCharacterCreated` callbacks
when `Validate()` is called multiple times during a character's lifetime.

### Predicate methods

All read from `CombatPhase` exclusively; they do not read the legacy
`Aggro` field.

```go
func (c *Character) IsEngaged() bool
    // true when Combat Phase == Engaged (actively fighting)

func (c *Character) IsInCombat() bool
    // true when Combat Phase != Idle (any non-idle combat state)

func (c *Character) IsDisengaging() bool
    // true when Combat Phase == Disengaging (flee in progress)

func (c *Character) MarkFleeTriedThisRound()
    // records util.GetRoundCount() on CombatPhase as the round a flee was
    // started in (#951); actions.BeginFlee calls it on an accepted flee

func (c *Character) FleeTriedThisRound() bool
    // true when a flee was already started in the current round (the round
    // it resolves in does not count); actions.FleeGate refuses a second
    // (FleeRefuseThisRound) and UserRecord.WimpyCheck waits for a later round

func (c *Character) EngagedTarget() state.ActorRef
    // current target when Engaged; zero when not Engaged

func (c *Character) CurrentCombatTarget() state.ActorRef
    // current target across all non-Idle states (Engaging/Engaged/Disengaging)

func (c *Character) Attackers() []state.ActorRef
    // snapshot of inbound attacker list from CombatPhase
```

### The Aggro field is gone (U12c-2)

There is no `Character.Aggro` field and no `combat_state_compat.go`. U12c-2
deleted the struct and renamed that file `engagement_storage.go`, which is
where `SetAggro`, `EndAggro` and `IsAggro` live now. Use the predicate methods
above to ask about engagement.

The file also keeps the damage memory: `TrackPlayerDamage` records which
players hurt a character, and `RemembersDamageFrom(userId)` says whether it is
alive and still remembers one (`playerDamageMemoryRounds` since any player last
hurt it). `DistantFoes` (runtime only) lists the mobs a player hurt with a shot
into another room, which starts no engagement; `fightsNow` in
`internal/usercommands/party.go` reads it.

`SetAggro` and `EndAggro` survived the collapse as the storage primitives, and
they write `CombatPhase` alone. `SetAggroWithTrigger` is `SetAggro` with the
combat-phase trigger named by the caller (empty derives it as `SetAggro`
does); only `targeting.Commit` names one, `TriggerCastFold`, and the guard
counts it as the same writer. `AggroType` survived as a parameter, never as
stored state; the file's header comment lists where each of the struct's four
other jobs went. The rule on these two is a CALLER restriction, not a deletion:
everything outside `internal/characters` and `internal/targeting` goes through
the seam, and `aggro_writer_guard_test.go` holds that.

`EndAggro` also clears **`RangedEngagedCueSpoken`** (`yaml:"-"`, U10d). That
bool is the once-per-engagement latch for the shoot wrapper's "you cannot
steady your aim" cue: a shot taken while something in the room targets the
shooter loses its unengaged damage bonus, and the explanation is worth saying
once per fight and no more. The shoot wrapper owns the other half — it stores
`AimedWhileEngaged` back into the field on every shot, so going clear re-arms
the cue — and `EndAggro` owns the engagement boundary. Not persisted; combat
does not survive logout. `ResetForMobInstance` clears it with the other runtime
state.

### OnCharacterCreated callback registry

```go
func OnCharacterCreated(fn func(*Character))
```

Registers a callback that fires once per `Character` the first time it
is fully initialized (after `New()` or on first `Validate()` if loaded
from YAML). Used by the hooks package to wire state-machine vetoes and
observers without creating an import cycle (characters cannot import
hooks; hooks import characters).

Current registrations (all in `internal/hooks/`):
- `wireCombatPhaseVetoes` — wires the seven veto closures
- `wireCombatPhaseBtreeEvents` — wires the btree transition cascade
- `wireCompanionAssist` — subscribes to Attackers-change events

## Awareness Machine Integration (chunk 1)

### New field: Awareness

```go
Awareness *awareness.Machine `yaml:"-"`
```

Initialized in `New()` and lazily in `Validate()` (for characters loaded
from YAML without a direct `New()` path). The awareness machine tracks
whether a character is currently hidden and coordinates state transitions
for sneak attempts, detection, and revealing. It operates independently
of Combat Phase but cascades through the same hook framework.

### New predicate: IsHidden()

```go
func (c *Character) IsHidden() bool
    // true when Awareness == Hidden
    // replacement for the old HasConditionFlag(conditions.Hidden) pattern
```

The only canonical way to check if a character is hidden. It reads directly
from the Awareness machine's state, not from condition #9 (which is now a
side-effect carrier only).

### Cascade pattern: Awareness to Condition #9

The `Awareness_Cascades.go` hook ensures condition #9 ("Hidden" status effect)
stays synchronized with the Awareness machine:

- When Awareness transitions to `Hidden` state, the hook applies condition #9
  to the character (providing stat mods and room broadcast text).
- When Awareness transitions away from `Hidden`, the hook removes condition #9.

**Empathic Shroud is a real hide (#444, `shroud_hide.go`).** Record 31 landing
on a Visible holder enters Hidden as a shroud (`hideForStealthRecord`, through
`awareness.ResolveConcealmentAs`), and the cascade adds NO record 9 for it: a
shroud hide is Hidden plus a live 31. Its score is the record's magnitude,
which the spell stamps as the CASTER's `ShroudScore(stat, spellcastingRank)`
(spell stat plus Spellcasting x `SkillWeight`); a 31 with none uses the
holder's `OwnShroudScore()`. `HideBaseScore()` is what `actions.CalcSneakScore`
starts from: the shroud's score while `HiddenByShroud()`, else
`SneakBaseScore()` (Dexterity plus Skullduggery x `SkillWeight`).

One hide at a time, the stronger (owner, 2026-10-09). A 9 or a 31 landing on a
holder already Hidden goes through `settleHide`: the same kind keeps the hide
(a re-cast 31 keeps the higher of the held and incoming scores, and
`stampShroudRecordScore` writes it back onto the record), a different kind
keeps the higher base score, the incumbent winning a tie. The loser's record
goes by `Conditions.Discard`, so no end line is told; a dropped incoming
record makes its add door return an error so no start line is told either.
A shroud winning over a sneak also clears the `sneaking` misc key. A 9 that
holds the hide (winning, or landing on a sneak hide) is made permanent, as
the Hidden cascade adds it: the event path adds 9 non-permanent and 9 has no
triggercount, so it would otherwise prune at once under a holder still
Hidden. For the same reason `reapplyPermanentConditions` (the
`Validate(true)` rebuild) counts a LIVE 9 on a sneak-hidden holder as
sourced; a 9 a cancel just expired is not live, so a cancel is not undone.
`SneakOverShroud()` is the sneak command's takeover. `Validate` calls
`reconcileShroudHide()` and then `reconcileSneakHide()` right after
`RecalculateStats()` (scores are built on `ValueAdj`, which a load does not
save, so before the recalc a reloaded sneak scored as Dexterity 0): a shroud hide with no
live 31 (expired, removed, purged, cancelled) is revealed with
`awareness.TriggerShroudEnded`; and a Visible holder of a live 31 (a reload,
whose Awareness machine is built fresh and Visible) re-enters the shroud hide
through `hideForStealthRecord` at the record's score. `reconcileSneakHide()`
runs right after it and does the same for a sneak hide (#451): a Visible
holder of a live record 9 (a reload) re-enters the sneak hide through
`hideForStealthRecord(9)`, so the `Validate(true)` rebuild keeps the 9, no end
line is told, and the saved `sneaking` misc key matches. A live 9 on a
shroud-hidden holder (a save that held both records) lands through the same
door, so `settleHide` keeps the stronger hide and discards the other record
silently. Breaking: an observer
winning a roll, combat (31 carries `cancel-on-combat`), death and logout
reveal it like a sneak hide, and the reveal cascade cancels 31, so a revealed
hide is never re-entered.

`DiscardEndedStealthRecords()` drops an expired, unpruned 9 or 31 without its
end line and keeps a live one. It is called at the save boundary only,
`users.loadUserFromPath` before the load's `Validate(true)`: logout forces a
hidden player visible and the save happens before any prune, so the first
prune after login told the room "emerges from the shadows". It must never run
from `Validate` or the reconcile functions, because an ordinary reveal in play
leaves the same expired record and its prune is the end line the room is
owed.

This maintains backward compatibility with systems that check for condition #9
while keeping the Awareness machine as the canonical state source.

### Being attacked reveals: RevealForCombat()

`RevealForCombat()` (`conditions.go`) is what being attacked does to a
defender: `CancelCombatConditions()`, then a hidden character is forced
visible (`ForceVisible`, trigger `TriggerCombatEntered`). It is the one reveal
for every attack: `handleCombatRound` calls it on the defender, and so do the
special-move seams `combat.ExecuteSkillMove` and `combat.ExecuteGrappleMove`
and `actions.ExecuteTaunt`, before any line names the target (#382).
`ExecuteSkillMove` skips it for an area shape (`Shape.Targeting ==
TargetArea`, the boss area drain `actions.ExecuteDrainArea`): a sweep picks no
one out, so a hidden player it clips stays hidden and keeps its conditions.

`RiseForCombat() bool` moves a `Sitting` character to `Standing` under
`position.TriggerCombatRise` and reports whether it did; it is a no-op for
anyone not sitting (a knockdown is untouched). `RevealForCombat` calls it
LAST, after the reveal, so a hidden sitter's leap is narrated only once they
are visible. Its other caller is the CombatPhase Idle-to-Engaging observer
in `internal/hooks/Position_SitRise.go`, so a sitter who starts a fight
stands. An area attack does not stand a sitter it clips (no RevealForCombat
for an area shape; owner ruling 2026-10-19: working as intended). It is deliberately not inside
`CancelCombatConditions`, which a death also runs: a dying sitter must not be
narrated leaping up. The hooks Position observer narrates the rise.

`StandForMove() bool` is the silent twin for a room move
(`TriggerMoveStand`): `rooms.MoveToRoom` calls it for every player move and
`Room.AddMob` for every mob room entry, so walking, flee, recall, teleport,
summon, follow, quest and script moves and respawn all arrive Standing with
no line of their own.

**Sitting is not a knockdown.** `AttemptRecovery` gates on `IsProne() ||
IsSupine()`, so a sitter is never recovered, counted or auto-stood by the
#398 guard (`sitting_test.go` pins it).

### Hidden movement stamina scaling

When a character is `Hidden`, movement stamina cost is multiplied by
`HiddenMoveStaminaMultiplier` (default and shipped value both 3.0). This
is read in `GetMovementStaminaCost()` and applied after the shared cost
composition and before the cap. (There is no floor any more; movement banks its
fractional remainder instead.)

### Integration with Combat Phase

`Awareness_Cascades.go` registers an `AfterTransition` callback on the
Combat Phase machine. On `Idle → Engaging` it triggers the reveal cascade
(`Hidden → Revealing → Visible`), so an attacker who was hiding is visible
the moment they engage — no retaliation required, and no grace period for
a surprise attack. The ambusher still gets their opening strike, which
keys off `Aggro.Type` rather than `IsHidden()`.

### Logout cleanup

The `Logout_AwarenessCleanup.go` hook calls `ForceVisible()` on logout,
ensuring the awareness machine doesn't leak state or block future character
reuses (edge case safety).

## Attributed death (U5c)

`ApplyHarm` does not just move a pool. When `pool == PoolHealth` and the change
drives health below 1 on a live character, it sets `DeathQueued` and queues an
`events.CharacterDied` carrying the killer and the overkill magnitude. The death
itself is resolved by `hooks.RouteAttributedDeath`, never here.

**Why queued rather than killed inline:** `Die` fires its observers
synchronously, and `Death_MobInstanceCleanup` despawns the mob inside that call.
Killing at the harm site would remove instances from under any loop damaging
several targets — `usercommands.Throw`'s AoE loop is a live example.

**`DeathQueued` is NOT "dying".** Two states, and conflating them breaks the
engine's death backstops:

| State | Test | Used by |
|---|---|---|
| dying | `Health < 1 && IsAlive()` | combat targeting, coup de grace rendering |
| death queued | `DeathQueued` | the backstop sweeps, which skip on THIS and never on health |

A character reaped by a sweep is dying but **not** queued: it reached zero
without going through `ApplyHarm`. A sweep skipping on "dying" would skip
exactly the population it exists to reap.

`DeathQueued` also makes the killing blow fire exactly once. A second lethal blow
the same round still lands and still counts toward the damage map, but it does
not re-queue and does not re-attribute.

**`LifeEpoch` is the queued-condition half of the death condition strip.** Runtime only
(`yaml:"-"`). The Alive to Dead cascade in `hooks/Life_Cascades.go` bumps it
beside `CancelConditionsWithFlag(conditions.All)`. Every `events.Condition` producer
(`users.UserRecord.AddCondition` / `AddConditionScaled` / `AddConditionMagnitude`,
`mobs.Mob.AddCondition`) stamps the holder's current epoch, and `hooks.ApplyConditions`
refuses an event from an ended life. Neither `DeathQueued` nor `IsAlive` can
do this job: by the time a condition queued in the killing round flushes, the
player has already respawned and the token is spent.

**`ApplyHealthChange` takes a source and it is required.** It wraps `ApplyHarm`,
and all eight of `combat.go`'s damage sites go through it, so a wrapper that
supplied an empty ref would make every melee death anonymous. A zero ref is
still correct for genuinely sourceless harm; it just cannot be imposed by the
wrapper.

**`Die`'s idempotence is mob-only.** Mobs stay at `Dead`, so the `!IsAlive()`
guard stops a second call. Players cascade `Dead → Respawning → Alive` and are
alive again when `Die` returns, so a second call re-runs the entire death
cascade. See `die.go`.

## Life Machine Integration (chunk 2)

### New field: Life

```go
Life *life.Machine `yaml:"-"`
```

Initialized in `New()` and lazily in `Validate()` (for characters
loaded from YAML without a direct `New()` path). `life.RegisterMachine`
has **no production caller** and `life.lookupMachine` is never called, so
nothing depends on registration. The Life machine is the canonical source
of truth for "is this character alive?".

### Predicate methods

```go
func (c *Character) IsAlive() bool
    // true when Life == Alive

func (c *Character) IsDead() bool
    // true when Life == Dead

func (c *Character) IsRespawning() bool
    // true when Life == Respawning (player only)
```

Note: these predicates call through to the Life machine. Tests that
exercise code paths gated by these predicates must initialize the
Life machine (via `Validate()` or direct `NewMachine()` assignment)
or the call will panic on a nil pointer.

### Die helper (die.go)

```go
func (c *Character) Die(killer state.ActorRef, trigger string)
```

Chains all Life transitions in the correct order. Players complete
all three states (`Dead → Respawning → Alive`) same-tick via
synchronous `AfterTransition` observer chains. Mobs only transition
to `Dead`; the instance-cleanup observer fires synchronously and
despawns the mob.

Prechecks live in `hooks.RouteAttributedDeath`, not at call sites: it
handles `ReviveOnDeath` and the `DeathQueued` token. Harm-driven death is
deduped by `DeathQueued`. (The player command `suicide` and its
`LastSuicideRound` dedupe were removed 2026-12-04, plan 3c O23.)

`Die` is idempotent for a MOB only: a player cascades back to `Alive`, so a
second call re-runs the whole cascade (see `die.go`).

### ResolveRespawnRoom (respawn_home.go)

```go
func (c *Character) ResolveRespawnRoom() int
```

Reads the player's `"home"` setting, looks it up in
`HomeLocations`, and falls back to `"default"` (room 5209, The Mending
Hut) if unset or unrecognized.

`HomeLocations` maps setting key → room ID. `HomeLocationNames`
maps setting key → display string. Both are exported maps consumed
by `sethome.go` (key validation and the list).

**The tutorial home (plan 3c O23).** `TutorialHomeKey` (`"tutorial"`) is
set by a route 1 start (`usercommands/start.go`) and is in neither map, so
`sethome` never offers or accepts it and `ResolveRespawnRoom` answers the
default for it. The respawn hook (`hooks/Respawn_PlayerTeleport.go`,
`respawnRoom`) maps it to the player's own copy of `TutorialRespawnRoom`
(6262, The Proving) through `rooms.CopyOfIn` while the player is in their
copy; `hooks.ResetTutorialHomeOnLeave` clears it when they leave the copy.

Current entries: `default` and `coulee` (5209), `thornwall` (468),
`stillwater` (4123), `newplymouth` (5901), `confluence` (6173),
`greenford` (6291). Read `respawn_home.go` for the display names.

### MobInstanceId field

```go
MobInstanceId int `yaml:"-"`
```

Non-persisted field set to the mob's live `InstanceId` at
character initialization. Used as a cheap gating check in Life
machine observers (`c.MobInstanceId != 0` = mob) without requiring
a cast or registry lookup.

### OnCharacterCreated additions (chunk 2)

The `OnCharacterCreated` registry gains Life-machine wire callbacks.
New registrations (all in `internal/hooks/`):
- `wireLifeMachine` — registers the Life machine and all Death +
  Respawn observer chains

## Activity Machine Integration (chunk 3)

### New field: Activity

```go
Activity *activity.Machine `yaml:"-"`
```

Initialized in `New()` and nil-guarded in `Validate()` (for characters
loaded from YAML without a direct `New()` path). The Activity machine
is the canonical source of truth for "what multi-round action is this
character locked into right now?"

### Predicate methods

```go
func (c *Character) IsFree() bool
    // true when Activity == Free (no activity in flight)

func (c *Character) IsCasting() bool
    // true when Activity == Casting
    // replaces the old c.CastingState != nil check

func (c *Character) IsCrafting() bool
    // true when Activity == Crafting
    // replaces the old c.CraftingState != nil check

func (c *Character) IsSalvaging() bool
    // true when Activity == Salvaging

func (c *Character) IsActing() bool
    // true when Activity != Free (any non-Free state)
    // canonical "is busy" gate replacing the old IsCrafting() gate
    // at special-moves check sites (13 call sites rewired in chunk 3)
```

`IsActing()` is preferred for "should this action be blocked because
the character is busy?" checks. Use the specific predicates only when
you need to distinguish which activity is running (e.g., the craft
command's own re-entrancy check).

### OnCharacterCreated additions (chunk 3)

The `OnCharacterCreated` registry gains the Activity machine wire
callback. New registration (in `internal/hooks/`):
- `wireActivityCrossMachineCascades` — subscribes `activity_life_dead`
  observer to the Life machine. (It does **not** call
  `activity.RegisterMachine`; that has no production caller, and
  `internal/state/activity` has no `lookupMachine` at all.)

### Sunset notes (chunk 3)

The following fields and files were deleted in chunk 3:
- `Character.CastingState *characters.CastingState` field
- `Character.CraftingState *characters.CraftingState` field
- `internal/characters/casting.go` — `CastingState` struct
- `internal/characters/crafting.go` — `CraftingState` struct
- `CraftingState.MiscData["salvage_item_uuid"]` key pattern

All call sites that read `c.CastingState != nil` or
`c.CraftingState != nil` were migrated to `IsCasting()` / `IsCrafting()`
/ `IsSalvaging()` / `IsFree()` / `IsActing()` predicates.

## Position Machine Integration (chunk 4a — scaffold)

### New field: Position

```go
Position *position.Machine `yaml:"-"`
```

Initialized in `New()` and nil-guarded in `Validate()` (for characters
loaded from YAML without a direct `New()` path). The Position machine
is the sole source of truth for body geometry and grapple state. Chunk
4a scaffolded the machine; **chunk 4b completed the full cutover**:
all production writers (W1-W8), all readers (R1-R6 including R4 Life
cascade pre-wire deletion), and the legacy field sunsets (S1-S5) have
all shipped. The legacy `CombatPosition` enum, `PositionRoundsMin`
field, `GrappleControllerId` field, `ConditionGrappleController`
constant, and `internal/characters/combatposition.go` are deleted.

### Predicate methods (chunk 4a + 4b)

**Chunk 4a — 19 predicates** in `position_predicates.go` delegate to
the underlying machine with nil guards. Nil-guard convention:
`IsStanding()` returns `true` on a nil machine (matches `NewMachine()`
default); all others return `false`.

14 per-state predicates: `IsStanding`, `IsProne`, `IsSupine`,
`IsClinch`, `IsBackStanding`, `IsMount`, `IsSideControl`,
`IsKneeOnBelly`, `IsNorthSouth`, `IsCrucifix`, `IsBackGround`,
`IsHalfGuard`, `IsGuard`, `IsTurtle`.

5 rollup predicates: `IsGrappling`, `IsStandingGrapple`,
`IsGroundGrapple`, `IsTopDominant`, `IsOnFloor`.

**Chunk 4b-fixup-2 — control-axis predicates and helpers:**

- `IsController()` — true when `Character.Control.State() ==
  control.Controlling`. Reads the `internal/state/control` FSM on
  `Character.Control *control.Machine`. Replaced the deleted
  grapple-controller condition check (S4 shipped); the condition API that
  check belonged to is itself gone as of the conditions unification.
- `IsBeingControlled()` — true when `Character.Control.State() ==
  control.Controlled` (symmetric to `IsController`).
- `IsLowGrappleStamina()` — true when stamina fraction is below
  `GrappleStaminaLowThreshold` (config, default 0.25). Used by
  `mob_low_grapple_stamina` btree primitive and by
  `Position_Messaging` for the once-per-grapple "you're getting
  gassed" warning.
- `GetPositionSpeedMultiplier()` — replaces the deleted
  `CombatPosition.GetSpeedMultiplier()` helper (S5 shipped). Switches
  on `Position.State()`: Standing 1.0, Prone/Supine/Turtle 0.5,
  Clinch/BackStanding 0.6, ground grapples 0.3.

**Legacy enum — fully removed (T21 sunset, 2026-05-16):** the
`CombatPosition` enum, its `IsGroundPosition()` / `IsGrapplePosition()`
/ `GetSpeedMultiplier()` / `GetPositionColor()` helpers, the
`PositionRoundsMin` / `GrappleControllerId` fields, the
`ConditionGrappleController` constant, and the file
`internal/characters/combatposition.go` are all deleted. The mapping
table below is kept for historical reference (chunk 4c/4d/4e writers
should use these predicates from day one):

| Deleted legacy API | Current FSM predicate |
|--------------------|-----------------------|
| `== PositionProne` | `IsProne() \|\| IsSupine()` |
| `== PositionClinched` | `IsStandingGrapple()` |
| `== PositionGrounded` | `IsGroundGrapple()` |
| `!= PositionStanding` | `!IsStanding()` |
| `.IsGrapplePosition()` | `IsGrappling()` |
| `.IsGroundPosition()` | `IsOnFloor()` |
| `.GetSpeedMultiplier()` | `GetPositionSpeedMultiplier()` |
| the grapple-controller condition check | `IsController()` |

Position predicates also drive the chunk-4c reach utility
(`internal/combat/reach.go`): `IsGrappling()` + `State()` determine the
grapple radius, which scales weapon damage per swing.

### Prompt helpers (chunk 4b R6)

The `{pos}` prompt-token cutover added two private helpers in
`internal/users/userrecord.prompt.go`:

- `positionPromptColor(position.State) string` — returns the ANSI
  color name. Standing white, Prone/Supine yellow, Clinch/BackStanding
  orange, ground grapples red. Replaces the legacy
  `CombatPosition.GetPositionColor()`.
- `positionPromptAbbrev(position.State) string` — abbreviates long
  state names: BackStanding→B.Std, BackGround→B.Gnd, SideControl→SC,
  KneeOnBelly→KOB, NorthSouth→N-S, HalfGuard→H.Gd. Other states
  render verbatim via `State.String()`.

These live in the users package (not characters) because they format
the prompt-substitution output, not the underlying state.

### Chunk-4d submission fields (T2, T5)

Three fields added to the `Character` struct in chunk 4d:

**`SubmissionPolicy SubmissionPolicy`** — controller-side disposition
that resolves when the attempter locks a submission. Four values:
`PolicyMercy` / `PolicySubdue` / `PolicyCripple` / `PolicyLethal`.
Default for players: `PolicySubdue`. Set via `set submission` command.
Mob defaults are archetype-driven via
`DefaultSubmissionPolicyForArchetype(archetype)`.

Persisted: `yaml:"submission_policy,omitempty"`.

**`SurrenderPolicy SurrenderPolicy`** — controlled-side tap signal. A
struct `{Mode SurrenderMode, HpPctThreshold int}`. Three modes:
`SurrenderNever` / `SurrenderAlways` / `SurrenderAutoTap` (fires when
HP% drops below `HpPctThreshold`). Default for players:
`SurrenderAutoTap` at 15%. Set via `set surrender` command.
`DefaultPlayerSurrenderPolicy` (AutoTap at 15) is the policy `New()` gives a
character and the one `Validate` gives a save whose policy is the zero value
(#284).

`String()` is the `set surrender` syntax (`auto-tap-below 15`) that
`ParseSurrenderPolicy` reads back; `Describe()` is the plain-words form the
status sheet prints (`tap out below 15% health`).

Persisted: `yaml:"surrender_policy,omitempty"`.

Only `mercy` policy on the attempter consults `SurrenderPolicy`. The
other three policies proceed regardless of the defender's tap signal.

**`LastDriftRoll DriftRollSnapshot`** — runtime-only snapshot of the
most recent per-round grapple drift roll. Written by
`Position_GrappleTick.go` at the end of each grapple round; read by
`Position_SubmissionTick.go` to decide whether a sub-attempt window is
open without re-rolling. The snapshot includes:
- `Round uint64` — the round number when the snapshot was taken
  (used by `EvaluateSubAttempt` to reject stale data).
- `MarginAttacker float64` — attacker-side drift margin.
- `AttackerZScore float64` — controller's z-score from the drift roll.
- `DefenderZScore float64` — controlled side's z-score.

Not persisted: `yaml:"-"`.

**`LastSubmissionAttempted int`** — round-robin index into the current
position's sub pool (`TopSubmissionsForPosition` or
`BottomSubmissionsForPosition`). Advanced by
`pickSubmissionRoundRobin` each time a sub attempt fires so the same
sub type is not hammered every round. Not persisted: `yaml:"-"`.

**`LastTickCause string` and `LastTickCauseRound uint64`** (conditions
unification, 2026-09-12) are runtime only, `yaml:"-"`. Both round-tick paths
stamp them ("poison" or "bleeding out", plus the round) at the moment a
damaging health tick from a record carrying the `poison` or `bleeding` flag
lands; see `tickCauseFor` in `internal/hooks/tick_cause.go`. They exist because
`Conditions.Trigger` decrements `TriggersLeft` before returning, so a record's last
tick arrives already expired, and `PruneConditions` can remove it before the queued
death event is handled. `deathCauseFor` reads the held record by id first and
only falls back to the stamp, and only within one round of
`LastTickCauseRound`, so a tick from an earlier fight cannot name a later
death.

### Concentration is a contest, not a solo curve (U10)

`CalcConcentrationChance` (the old Willpower-divisor curve) is **deleted**.
Concentration is now resolved by `combat.RunConcentrationContest(casterScore,
disruption)` (`internal/combat/run_concentration_contest.go`), the one place
`Balance.ConcentrationFloor` (0.02) is read. The caster is always the attack
side; `casterScore` is `concentrationScore()`
(`internal/hooks/combat_shared_helpers.go`): `Wil.ValueAdj + spellcasting ×
SkillWeight`. Success = the caster HELD.

**Three independent disruption triggers, all through the same contest:**

1. **Damage-path** (`checkConcentrationBreak` in
   `internal/hooks/combat_shared_helpers.go`): fires when the caster takes
   damage mid-cast, but only at or above `ConcentrationDamageThresholdPct` (10) of
   max HP — chip damage never rolls at all. `disruption = damagePct * 10`.
2. **Position-path** (`processFoldRound`, chunk 4f): fires every fold round
   when the caster is not `Standing`. `disruption` comes from
   `position.PositionDisruptionDmgEquiv(pos, role) * 10` —
   `internal/state/position/disruption.go`. Standing returns 0 (the contest
   is skipped entirely in that case).
3. **Throttle-path** (`ExecuteThrottle`, `internal/actions/combat_throttle.go`):
   a live opposing score instead of a static difficulty — the throttler's
   grip (`Dex + unarmed-combat × SkillWeight`) against the target's hold.
   Telegraphed `NoDamageInterrupt` casts are exempt from all three triggers.

All three can break the same cast in a single round (layered disruption).
Progression is success-only: one `OnSkillUse`/`ApplyProgression` event on a
HELD contest, nothing on a broken one. Tests live in
`internal/characters/casting_test.go`.

### OnCharacterCreated additions (chunk 4a + 4b)

The `OnCharacterCreated` registry gains four Position-related wire
callbacks across chunks 4a and 4b:

- **4a `wirePositionCrossMachineCascades`** — subscribes the
  `position_life_dead` observer to the Life machine; handles
  `Alive → Dead` cascade that resets Position to `Standing`.
- **4b `wirePositionGrappleTick`** — registers the per-round drift
  observer that fires opposed control rolls + grapple stamina cost +
  threshold-triggered position transitions.
- **4b `wirePositionMessaging`** — registers the per-round messaging
  observer that fires gradient ("getting controlled"), transition
  ("you scramble out of mount"), and stamina-warning text with
  per-grapple cooldowns.
- **4b `wirePositionConsistencyCheck`** — registers the periodic
  invariant checker (`ValidateGrapplePair`) that catches pair drift
  (e.g. controller's partner ref doesn't match controlled's ref).

## Presence Machine Integration (chunk 5)

### New field: Presence

```go
Presence *presence.Machine `yaml:"-"`
```

Initialized in `New()` (player path → `NewPlayerPresence()`, starts in
`Connecting`) and in `mobs.Mob.Validate()` after the shallow copy (mob
path → `NewMobPresence()`, starts in `Spawning`). The field is
nil-guarded at all consumers via `m.State()` which returns `Active` on
a nil machine. Not persisted: presence is transient session state that
resets on disconnect/respawn.

The Presence machine is the single canonical source for "is this
character meaningfully present?" — replacing the ad-hoc
`ManualAFK`/`BoredomCounter` fields that were removed in chunk 5.

### CancelAllScheduled helper (T8)

```go
func (c *Character) CancelAllScheduled()
```

Called by the scheduler-cancel observer when Presence enters a terminal
state (`Disconnected` for players, `Despawning` for mobs). Cancels all
pending scheduled transitions across all machines on this character
(Activity casting/crafting timers, Position recovery timers, etc.).
Wired by `hooks.wirePresenceSchedulerObserver` via `OnCharacterCreated`.

### OnCharacterCreated additions (chunk 5)

New registrations (all in `internal/hooks/`):
- `wirePresenceMobVetoes` — registers `Active→Dormant` and
  `Active→Despawning` vetoes that return `ErrVetoed` when
  `IsEssential() || IsCharmed()`.
- `wireCombatPhasePresenceVeto` — populates
  `CombatPhase.RegisterTargetPresenceCheck` with a closure that blocks
  `Idle→Engaging` for `Disconnected`/`Despawning` targets.
- `wirePresenceSchedulerObserver` — fires `CancelAllScheduled()` on
  terminal-state entry.

## Perception Machine Integration (chunk 6)

### New field: Perception

```go
Perception *perception.Machine `yaml:"-"`
```

Initialized in `New()` and nil-guarded in `Validate()` (for characters
loaded from YAML without a direct `New()` path). Also unconditionally
overwritten in `mobs.Mob.Validate()` after the shallow copy, and reset
to nil in `Character.ResetForMobInstance()` so fresh mob instances get
their own machine. Not persisted: perception state is transient and
reconstructed from active conditions at runtime.

The Perception machine tracks whether a character can see: `Sighted`
(default) or `Blinded` (either of two active sources, Condition 3 and Condition 77).
There was a third, a blinded combat condition, deleted in the conditions
unification (2026-09-12) because nothing in the tree ever produced it.
Chunk 6 ships DORMANT: transitions fire correctly
via `AddCondition` and `RemoveCondition`, but no
consumer reads `Perception.State()` yet. The future messaging framework
chunk wires this into broadcast gating (visual broadcasts suppressed
while Blinded), infrared "red shapes" rendering, and look-command
blocking. See `internal/state/perception/context.md` for full details
and `messaging-framework-chunk` project memory for the successor scope.

### IsBlinded predicate

No `IsBlinded()` predicate ships in chunk 6 — the dormant design omits
it intentionally to avoid readers being added before the messaging
framework context is in place. The predicate will land in the messaging
framework chunk alongside the first real consumer.

### Vision window: NightVisionStrength and InfraReach (vision.go, graded lighting plan 2, InfraReach reworked lighting plan 5c)

`internal/messaging.ParticipantSight` reads two numbers off the observer
rather than checking flags directly:

- `NightVisionStrength() int`: how far DOWN the light scale this
  character's usable band shifts. Reads
  `conditions.EffectNightVisionStrength` off `Conditions.Effect` (MAX
  aggregation: two sources never stack into a wider shift than the
  stronger one grants) and `mutations.FlagValue` against the
  `conditions.NightVision` flag name, taking whichever is larger. If both
  are zero but the character still carries a bare `NightVision` flag from
  any source, it falls back to `configs.GetBalanceConfig().LightDefaultVisionStrength`
  (default 12): a bare "sees in the dark" flag with no authored number
  still means something. Backed by the unexported shared body
  `bestVisionNumber`, which this is now the only caller of.
- `InfraReach() int`: how far into the dark this character still reads
  shapes by sensing heat, shapes at any light down to minus this number.
  **Since lighting plan 5c** it no longer takes the best source the way
  `NightVisionStrength` does (owner ruling: reach sources COMBINE, unlike
  nightvision strength). It collects every held condition's value from
  `Conditions.EffectValues(conditions.EffectInfraReach)` (new,
  magnitude-aware exactly as `Effect` reads it) and every mutation's
  rank-scaled value from `mutations.FlagValues(c.Mutations,
  string(conditions.InfraredVision))` (new, one entry per matching pro or
  con), combines them through `lightscale.Combine(cfg.DoublingStep, ...)`
  (the same combine rule room light already uses, a sum of linear
  brightness since lighting plan 6), caps the result at
  `configs.GetLightingConfig().InfraReachCap` (default 50), and rounds
  once with `math.Round`. Example: mutation 40 + spell 30 + potion 25
  reads about 46, not 40. A bare infrared flag with no number still reads
  0 (no sensible fallback). `NightVisionStrength` is unaffected: it still
  reads `Conditions.Effect` (MAX) and still calls `bestVisionNumber`.

These two numbers are independent by design: a creature can sense heat
deeply while being no better than anyone else at using faint light
(`InfraReach` high, `NightVisionStrength` zero), and vice versa. See
`internal/messaging/context.md` for how `SightThroughWindow` and
`ComfortDistance`/`infraDarkCap` turn them into a sight decision and a
sight-roll cost, and `internal/mutations/context.md` for `FlagValue`'s
and `FlagValues`' rank scaling.

### HasAnyBlindSource helper (sight.go)

`Character.HasAnyBlindSource()` in `internal/characters/sight.go` checks
both blind condition sources (`perception.ConditionIdBlinded` and
`perception.ConditionIdFlashbangBlindness`) and returns true if either is
currently active. Used by `reconcilePerception` (same file), which
`Validate` calls right after `Conditions.Validate()`: it moves Perception to
`Blinded` when a source is held and back to `Sighted` when none is, so an
add on any door, `RemoveCondition`, the round's prune, a death or purge, and
a load all agree. Uses `Conditions.TriggersLeft(id) > 0` rather than
`HasCondition(id)` — see `internal/state/perception/context.md` for the
implementation-detail rationale.

## Dependencies
- `internal/stats`: Core statistics definitions
- `internal/items`: Item system integration
- `internal/conditions`: Status effect system
- `internal/species`: Character species definitions
- `internal/skills`: Skill system integration
- `internal/progression`: Pure contest-progression event layer (U9);
  `ApplyProgression` applies its `[]Event` output
- `internal/spells`: Magic system integration
- `internal/quests`: Quest system integration
- `internal/pets`: Pet system integration
- `internal/gametime`: Time-based mechanics
- `internal/colorpatterns`: Text formatting and colors
- `internal/state/combatphase`: Combat Phase state machine (chunk 0)
- `internal/state/awareness`: Awareness state machine (chunk 1)
- `internal/state/life`: Life state machine (chunk 2)
- `internal/state/activity`: Activity state machine (chunk 3)
- `internal/state/position`: Position state machine (chunks 4a + 4b)
- `internal/state/presence`: Presence state machine (chunk 5)
- `internal/state/perception`: Perception state machine (chunk 6)

## Files

53 non-test files (`conditions.go` was deleted by the conditions unification,
2026-09-12; `vision.go` was added by the graded lighting arc's plan 2;
`light.go` and `itemnouns.go` by lighting plan 5a; `flee_admission.go` by
flee parity slice 4a).
`progression_notify.go` is corrected into this table by the same plan 2 pass;
it was already on disk but had drifted out of the list. Every file on disk
appears in exactly one row below, and the rows name nothing that is not on
disk. Grouped by what they own:

| Group | Files |
|-------|-------|
| Core | `character.go`, `validate.go`, `migrations.go`, `overrides.go`, `description.go`, `formattedname.go`, `actor_identity.go` |
| Stats & progression | `progression.go`, `progression_award_resolved.go` (`AwardResolved`, the U10b-1 firing rule), `progression_notify.go` (`SetProgressionNotifier`, the injected notify-text callback), `skills.go`, `effective_stats.go`, `mobmastery.go`, `kdstats.go` |
| Resources & timed state | `pools.go`, `reservation.go`, `resources.go`, `cooldowns.go`, `conditions.go` (holds `Character.AddCondition`, `AddConditionScaled` and the `AddConditionMagnitude` writer door), `sight.go`, `vision.go` (`NightVisionStrength`, `InfraReach`, the window model's two observer numbers), `light.go` (`LightTerms`, `EmitsLight`, plan 5a) |
| Inventory & gear | `inventory.go`, `inventory_handle.go` (`FindItemOrBagRef`: FindItem plus the component bag for an `!<id>:<uuid>` ref, identify's reader, 2026-12-05), `itemnouns.go` (`FindItemNoun`, plan 5a), `worn.go`, `hand_slots.go`, `anatomy.go`, `masterwork.go`, `migrate_enchantments.go`, `migrate_detuned_bows.go` |
| Combat | `combat.go`, `combat_tokens.go`, `position_predicates.go`, `taunt_hold.go`, `submission_policy.go`, `die.go`, `respawn_home.go`, `engagement_storage.go` (was `combat_state_compat.go`; renamed by U12c-2 when the struct it kept compatible was deleted), `flee_admission.go` (`FleeAdmission`, `PublishFleeAdmission`, `TakeFleeAdmission`, `CancelFleeAdmission`, slice 4a) |
| Casting | `cast_helpers.go`, `spells.go` |
| Speech | `speech.go` (`(*Character).TauntPool()` returns "wordless" for Speechless, else "rhetoric", the plain names of `combat.TauntPool*`; `SpeechState`: `Speaks`, `Speechless` from a species with `speech: false`, `Silenced` from the `silenced` condition flag, which wins; M6 slice 3) |
| Mutation | `intrinsic.go`, `bloom.go`, `bloom_mutation.go`, `chrysifier.go`, `mutation_scour.go` |
| Social & economy | `companions.go`, `charminfo.go`, `shop.go`, `quests.go`, `alts.go` |
| Justice | `arrest_policy.go` |

## Gotcha: the position-migration table below is history, not API

The `CombatPosition` mapping table further down lists `IsGrapplePosition()`,
`IsGroundPosition()` and `GetPositionColor()` in its **left** column. Those are
the retired API; they do not exist. The live predicates are in
`position_predicates.go` — `IsGrappling()`, `IsStandingGrapple()`,
`IsGroundGrapple()`, `IsOnFloor()`, `IsBackGround()`, and the rest. Likewise
there is no `IsBlinded()`; use `HasAnyBlindSource()` (`sight.go`).

## Progression rank: trained points, not uses (U10b-0 Phase C)

The chance that a stat or skill improves is keyed to **how far it has already
come**, never to how often it has been used:

- **stat rank** = `GetStatTraining(stat)`, i.e. `StatInfo.Training`
- **skill rank** = `c.Skills[name]`, the level itself

Four sites read it, and all four must agree: `ProgressionChanceForStat`,
`ProgressionChanceForSkill`, `CheckStatProgression`'s debug log, and
`regenDamperFactor`.

Three things this removed, each deliberate:

- **The use counters no longer feed the curve.** Keying on them punished
  frequency: a stat used constantly exhausted its curve while one used rarely
  stayed cheap forever. Counters are still written to saves and shown on the
  admin dashboard, so they remain useful telemetry, and `UsesPerRank` is kept
  only for that display.
- **The anti-exploit value floor is gone** ("if the value exceeds the soft cap,
  use the value as the rank"). It existed because a counter could be low while
  the value was high; that cannot happen when the rank IS the gains.
- **Equipment can no longer make a stat harder to train.** The floor read
  `GetStatValue`, which includes `Mods`, so wearing a stat item raised your own
  difficulty. `Training` excludes both `Base` and `Mods` by construction.

`StatProgressionSoftCap` is **50** trained points, which reproduces both
documented anchors: a fresh stat is ~27% per use and a stat with 50 trained
points ~1.3%. `SkillSoftCap` stays 50 because skills already keyed on level
above it.

`ProgressionChanceForSkill` was extracted from `CheckSkillProgression` in this
phase so the expression has one home. An inline copy is what let the admin
dashboard's chance display drift from production.

Phase E **exported both**, because the dashboard lives in `internal/web` and
could not otherwise call them; it now does, at `bonusMultiplier = 1.0`. Do not
re-introduce a second copy of either expression anywhere.

`ProgressionRollThreshold(chance) int` was exported in the same phase. It is
the `int(chance * progressionRollDenominator)` arithmetic every roll site
compares against, and the dashboard's dead-stat alarm asks the same question
through it rather than hard-coding the resolution. The denominator itself stays
unexported on purpose: a caller that knows the arithmetic cannot drift from
production if the resolution moves again.

## WalkItems (walk_items.go)

`(*Worn).WalkItems` and `(*Character).WalkItems` call fn with a live pointer
to every item a character holds: backpack, component bag, potion
bandolier, every equipment slot, the pet's pack, and each companion's saved
pack and gear. The bauble catalog sweep reads characters through them, and
`MigrateDetunedRangedWeapons` walks with them (it used to miss companions'
gear; owner 2026-09-29: no pre-detune bows are carried by companions on
prod, so that closed a coverage gap with no live behaviour change), as does
`MigrateLegacyMaterials` (`migrate_legacy_materials.go`, CE-3: unmarked,
idempotent sweep clearing stale `Item.Spec` on plain tiered components). A new item field on Character, Worn, Pet or CompanionInfo must be
walked here: `TestItemWalkersVisitEveryItemField` (repo root) fails naming
it otherwise.

## The item tick's holder index (lighting 5e)

`IndexTreedItem(i)` enters this character's MOB in `items`' holder index
when the item names a behaviour tree; `IndexTreedItems()` does it when any
worn or backpack item does. `StoreItem` (before its capacity check, so a
refused or fallback store is covered too), `Wear` and the two spills in
`RemoveFromBody` call the first; mob spawn, `Mob.AdoptCharacter` and the
companion gear restore call the second. A player is never indexed: the tick
walks every online player. Equipping a light still resets its records to full
(`ResetLight`), so a scheduled light is full until the next item tick.

## `MiscRound` (item behaviour slice 2)

`MiscRound(v any) (uint64, bool)` reads a round number stored in MiscData. A
uint64 saved to a player file comes back from YAML as an int, int64 or
float64, so all four read; anything else (nil included) is not a round. It is
the one reader: `hooks.readMiscRound` delegates to it, and the item tree node
`hunger_overdue` reads the `pinnacle_hunger_anchor` through it.

`MiscInts(v any) []int` is its list sibling: a saved `[]int` comes back from
YAML as `[]any`, so both shapes read; anything else is nil. Read by
`AmbientBandolierConditions` and by the shadow sensed record
(`internal/actions/shadow.go`). A live `[]int` is returned as stored, not
copied.

## `ReturnToPack` (2026-10-06, #413)

`ReturnToPack(i)` puts an item the character was already carrying, one just
taken off the body, back into its pack, and never refuses: when `StoreItem`'s
weight limit would refuse, the item goes into the backpack anyway. It never
drops to the ground (owner, 2026-10-06). The crit disarm
(`combat.AttemptCritDisarm`) uses it; before, a full pack lost the weapon.

## Slots closed by species or mutation (#481)

`validateDisabledSlotsForSpecies` and `validateMutationSlots` (run by
`Validate`) move an item out of a slot the species or a mutation closes
(extra arms and wrists, the tail slot, the legs slot under `disable-legs`)
with `ReturnToPack`, so the item is never lost; they used to call
`StoreItem` and ignore its refusal past 2x carry capacity, which destroyed
the item. For a player (non-zero user id), every such removal goes through
`displaceSlotItem` and is recorded as a `DisplacedGear{ItemName, Reason}`
(the name only, so no `WalkItems` has a second item copy to visit). Reasons:
`DisplacedByDisabledLegs` (the tail closed legs), `DisplacedByLostTail`,
`DisplacedByLostArm` (arm or wrist of a lost extra-arms level),
`DisplacedBySpecies` and `DisplacedByTwoHandedGrip`. The last comes from
`releaseTwoHandedPartners`, which `validateMutationSlots` runs after the arm
slots: for every full hand pair whose `First.Is2H(c)` is true for this
wearer, the `Second` item goes to the pack. It covers size shrinking under
worn gear (#680): a scour that takes Titan Growth or Colossus Form makes a
weapon hand or extra-arm two-hander need its pair again, and the partner
must let go. `HasDisplacedGear()` reports a pending record;
`TakeDisplacedGear()` returns it and clears it. The hooks round tick drains
it to tell the player (see `internal/hooks/context.md`). The record is
runtime only, and a mob's displacement is not recorded.

## The caster door (messaging M6 slice 1)

`AddConditionMagnitudeBy(conditionId, triggers, magnitude, source, caster
state.ActorRef) error` is `AddConditionMagnitude` with the record's caster,
stamped through `conditions.Conditions.Stamp`; `AddConditionMagnitude` is
the same door with a zero caster. The spell dot (`applySpellDot`) and every
combat bleed (drain, hamstring, maul, rake, throttle and the item proc) land
through it, so a tick that kills credits the caster (#240).

The ward effects `mitigation_magical` and `mitigation_conviction` are read by
`GetMagicalMitigation` and `GetConvictionMitigation` through
`Conditions.Effect`, beside the statmods they sum with, as `mitigation_flat`
is by `GetPhysicalMitigation`.

## Secret exits (#781)

`KnowsSecretExit(roomId, exitName)` is the one secret-exit rule (#781,
owner rulings 1, 2 and 13): true once the character holds the discovery
`SecretExitDiscoveryKey(exitName)` for that room. `LearnSecretExit` is the
one recorder: `search`, a follower moving behind its leader and an onlooker
watching the exit used all write through it. A player's new find (the
character has a user id, and the record was not there) queues
`events.RoomExitsChanged{UserId, SecretExitFound: true}`, so `modules/gmcp`
re-sends `Room.Info` and `Zone.Map` at once (#781 Task 11b); a re-find and an
NPC's find queue nothing. A nil character knows none. `rooms.KnownExits` and every exit filter call it.

## DispelCondition (touch plan 3g-2)

`Character.RemoveCondition` sets `NoRenew = true` (safe-by-default for cures,
btrees, skill ends, and voluntary cancels). `Character.DispelCondition` expires
a held record with `NoRenew = false` so the prune pass emits
`events.ConditionsEnded`.

## Hooded lantern helpers (`lantern.go`, touch plan 3g-3)

`Character.AdjustableLightRecords()` and `Character.HoodedLanternState()`
provide the single shared check for worn hoodable light sources used by both
`internal/usercommands/hood.go` and `modules/gmcp/gmcp.Char.go`.
