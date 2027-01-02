# actions — Package Documentation

## Overview

The `actions` package provides the core runtime implementations of in-game
actions — both simple queries (Consider) and complex multi-phase operations
(Combat, Skill, Craft, etc.). Each action is implemented as a public function
that accepts an `Actor` (player or mob abstraction) and target context, then
returns a `*Result` struct with outcome data.

**Structure:**
- Actions are called by user commands (`internal/usercommands/`), mob commands
  (`internal/mobcommands/`), and behavior tree primitives
  (`internal/behaviortree/`).
- Each action returns a structured result for programmatic consumption.
- Shared actions own mechanical outcomes. Player-command wrappers retain
  private player-only rendering decisions; in particular, shared cost admission
  returns `characters.CostCommitResult` and never emits a refusal line for an
  actor.
- Skill progression (`OnStatUse`, `OnSkillUse`) is triggered within actions,
  not by callers.

---

## Actor Abstraction

The `Actor` interface unifies player and mob behavior:

```go
type Actor interface {
	GetCharacter() *characters.Character
	GetRoom() *rooms.Room
	SendText(cat messaging.Category, msg string)
	SendBlankLine(cat messaging.Category) // one empty line; screen categories only (#610)
	GetName() string
	IsPlayer() bool
	GetUserId() int                 // 0 for mobs
	GetMobInstanceId() int          // 0 for players
	AddCondition(conditionId int, source string)
	OnSkillUse(skill string) bool
	OnStatUse(stat string) bool
	AwardResolved(won bool, cands ...progression.Candidate)
}
```

`OnCriticalSuccess` / `OnCriticalFailure` were on this interface before U9 and
are gone; crit and fumble progression flows through `progression.BonusEvents`
plus `ApplyProgression` now. A few test fakes still carry the two methods
harmlessly.

`AwardResolved` (U10b-1) is the Best-of firing seam: candidates arrive already
rolled, the highest-rolling one earns a single event, paid at full weight on a
win and at `Balance.ProgressionFailureFraction` on a loss. Like `OnSkillUse` it
takes no userId -- `UserActor` supplies its own, `MobActor` supplies 0. Build
candidates with `Character.CandidateFor` in almost every case: it leaves
`Candidate.Stat` empty, which means "the skill's primary" and pays one roll.

The exception is a site that deliberately trains a stat OTHER than the skill's
primary. `ExecuteGrapple` is the one in this package: it hand-builds a
`progression.Candidate` naming `unarmed-combat` with `Stat: "strength"`, which
is what gives strength a faucet now that the old bare attack-side stat roll is
gone. ⚠️ A populated `Stat` that DIFFERS from the primary makes
`ApplyProgression` pay a SEPARATE stat roll on top of the skill's. That is
intended here and is the whole point, but it is also why you should not
populate `Stat` "for clarity" when it merely repeats the primary: doing so
would silently double-roll. `combat.DefenceSkillAndStat` follows the same rule
for block (weapon-combat/strength) and defy (rhetoric/willpower).

### Action-cost admission

`admitFullCost` is the internal voluntary-action seam. It creates a neutral
single-unit request, then delegates the full-or-refuse decision, pool update,
and fractional carry to `Character.QuoteActionCost` and `Character.CommitCost`.
It performs no direct `ApplyCost*` call and emits no private text. U8 shared
action results carry the returned `CostCommitResult`; user wrappers can
render a refused status through `refusal.Cost` (`internal/refusal`), while
equivalent mob wrappers stay silent.

- **UserActor** (`actor_user.go`): wraps a `*users.UserRecord`, sends text via
  `user.SendText()` and blank lines via `user.SendBlankLine()` (an empty
  `SendText` delivers nothing), skill progression goes through `user.Character.OnSkillUse()`.
- **MobActor** (`actor_mob.go`): wraps a `*mobs.Mob`; `SendText` and `SendBlankLine` are no-ops
  because a mob has no private player connection. A mob's room line goes out
  through `Say`/`Shout`/`SendHeard`/`SendSeen` below, not through the Actor
  interface itself (`SendRoomCommunication` is deleted, sight gates slice
  5b). Skill progression goes through `mob.Character.OnSkillUse()`.
  `MobActor.Skip` lists players that actor's room line leaves out: the
  listeners an ambient line is over budget for (#317, set only by
  `mobcommands.Ambient`). `SendSeen` and `sendSpoken` add it to the room
  line's excludes (`roomLineExcludes`), and `Say` copies it onto
  `events.Communication.ExcludeUserIds` (`ambientSkip`).
  `MobActor.EchoExclude func(*rooms.Room) []int`, set only by
  `mobcommands.Ambient` on an ambient say, names who to leave out of the
  say's echo in each neighbouring room (`sendSayEcho`).

---

## Food (`food.go`, #375 phase 7)

`ConsumeFood(actor Actor, verb string, rest string)` is the ONE food body for
players, mobs and the AI companion: `eat` and `drink` are one command, both
wrappers in `usercommands` and `mobcommands`, and
`internal/guards/drink_wrapper_guard_test.go` (`TestFoodWrappersDoNotReFork`)
fails if a wrapper grows a food rule. `verb` words the prompt and the refusals;
the success line says eat or drink by the item's type. A mob refuses silently
(`SendText` is a no-op), and the room line goes out through
`Room.SendTextVisualHidingNames` as `Quaff`'s do (`food_room_line_sight_test.go`).

On success, for a player actor only, `ConsumeFood` raises the `eat` command
event (`questengine.NotifyCommand`, naming the food with `TargetItem`) after
the meal's conditions are applied; both verbs raise `eat`, a mob raises nothing
(`internal/usercommands/eat_quest_event_test.go`).

The lookup (`FindFood`, exported for the touch deck's press check) and what it
takes (`EatTakes(it, now)`: edible and not gone bad, the deck's Eat or drink
list reads it). `EatWord(it)` is the verb the meal says, "drink" for the
`Drink` type and "eat" for anything else; `ConsumeFood`'s lines, Recover's Eat
or drink and Items' Eat or Drink read it (touch plan 3b-2c). The lookup, in order: edible in the pack, edible in the bandolier
(`Character.FindInPotionsWhere`, oldest first), a potion in either (refused with
`refusal.QuaffPotion`), anything else carried (the "can't" line), nothing
(`refusal.NotCarrying`). An edible match always wins, so `drink tea` drinks the
tea past a "Lake-tonic of Steady Hand".

## Quaff (`drink.go`, drink path unification 2026-09-28; quaff since #375 phase 7)

`Quaff(actor DrinkActor, rest string) DrinkResult` is the ONE potion body for
players, mobs and the AI companion. It was `actions.Drink` until #375 phase 7
(owner ruling 2026-10-30: potions are quaffed; `eat` and `drink` are one food
command, `ConsumeFood` above). Before the unification the mob command was a
separate copy with no toxicity, no aging or crafter scaling and no special
potions. `usercommands.Quaff` and `mobcommands.Quaff` (`quaff.go`) are thin
wrappers, and `internal/guards/drink_wrapper_guard_test.go`
(`TestQuaffWrappersDoNotReFork`) fails if either grows potion rules again.
A bare `quaff` (nothing named) gets the prompt "Quaff what? Try **quaff
&lt;item&gt;**." and `DrinkRefuseNotFound`, before any other check. Food or a
cooked drink (subtype `edible`) is refused with `refusal.NotAPotion`, naming
`eat` or `drink`. The narration still reads "You drink the ...". The types keep
their names (`DrinkActor`, `DrinkResult`, `DrinkRefusal`), and so does the
condition source `drink`.

Its lookup is `FindPotion(char, name)`: the bandolier first (oldest first),
then the pack drinkable first with an unfiltered fallback; `fromBandolier`
says which store to consume from. What it takes is `QuaffTakes(char, it)`: a
drinkable item a worn ambient bandolier does not already sustain. Both are
exported for the touch deck's Quaff list and press check (plan 3b-1b), and
`FirstHealingPotion` (the potion slot) reads `QuaffTakes` too.

- **`DrinkActor`** is `Actor` plus `AddConditionScaled` and
  `AddConditionMagnitude`. It is its own interface, not two new `Actor`
  methods, because many test fakes implement `Actor` and none of them drinks.
  `UserActor` and `MobActor` both satisfy it; each queues `events.Condition`
  through the event door, so the drinker reads the condition's start line.
- **`DrinkResult`** reports `Drank` (true for a spoiled potion too),
  `Spoiled`, `ItemId` and a `Refusal`.
- **`DrinkRefusal`**: `DrinkOK`, `DrinkRefuseBusy`, `DrinkRefuseGrappled`,
  `DrinkRefuseNotFound`, `DrinkRefuseNotDrinkable`, `DrinkRefuseToxicity`.

Every special potion (Ysolde's Purge, the Purging Draught, the Bloom Wafer,
the Catalyst of Unmaking, the Phial of Second Birth) applies fully to a mob
(owner ruling 2026-09-28). `SendText` is a no-op for a mob, so a mob drinks
silently apart from the room line. Both room lines go out through
`Room.SendTextVisualHidingNames` with the drinker's name: an observer at the
shapes tier reads "a figure", one who sees nothing reads nothing, and a player
drinker is excluded from their own line (`drink_room_line_sight_test.go`).
`drink_parity_test.go` holds the player and mob parity table.

`items.IsDetox(itemId)` names the two detoxes (Ysolde's Purge, the Purging
Draught; `ysoldesPurgeItemId` and `purgingDraughtItemId` alias the items
constants). `bypassesToxicityGate` reads it, and so does the Vitalis
Bandolier's refusal (`items.ItemSpec.AmbientBeneficial`, #794).

`Quaff` reads a potion's age through `Character.PotionAging` (#794): a
preserving bandolier's potion drinks at peak, and a potion that left one has
rotted and drinks as spoiled, whatever its kind. The duration multiplier is
`items.PotionDurationMult`. A potion whose condition an ambient bandolier
already sustains (`Character.BandolierSustainsAny`) is refused with
`DrinkRefuseSustained` and kept: the hold holds one record per condition and
would absorb the drink.

`QuoteSale` refuses a potion the Vitalis Bandolier holds under its mark
(`Character.HeldInPreservingBandolier`) with a `Tell` saying it is held and
would sour if taken out, before the buy rules (which would read it as
spoiled). So sell and offer move nothing and never call it spoiled.

`Quaff` no longer snapshots a `tick_pool` condition's per-round amount (tick
amount at apply, 2026-09-28): the old `ComputeTickAmount(...)` /
`Conditions.SetTickAmount(...)` block after `AddConditionScaled` is gone.
`AddConditionScaled` still queues `events.Condition` with no `TickScale`, so
`hooks.setTickAmountAtApply` (`Condition_ApplyConditions`) computes the
amount where the record lands, at the fallback scale of 1.0 — a potion has
no caster to scale by. `DrinkActor` does not need
`AddConditionTickScaled`: a drink's tick amount was already scale-1.0 before
this slice, so nothing about a potion's strength changed, only where the
number is computed.

## Theft rank gate (`steal.go`, #375 phase 7)

Every theft (a creature, a player, a room container, a household's find)
refuses "not advanced enough" when the thief's skullduggery rank is under
`Balance.StealMinRank` (`theftAttempt.belowMinRank`). It was a hardcoded 2.
Players and mob thieves (`mobcommands.Steal`, the btree `try_steal`) share it.
`actions.Plant` has no rank gate.

## Fight read copy (`fight_read.go`, #690)

The verdict and pace lines name no pronoun for the target, which may be a
straw dummy: "it" is the fight. When both paces fall in one band,
`samePaceText` says it once ("Either of you would need an age to end it.").

---

## Combat Actions

### Every player attack path MUST seed aggression

`SeedAggression(user, mob, room, freshAggro)` in `aggression.go` is what makes
an attack visible to the revenge, opinion and justice systems. An attack path
that does not call it is invisible to all three: no assault crime, no faction
rep hit, no bounty check, no witness knowledge, no revenge-mob seeding.

That was not hypothetical. Until 2026-08-14 only `attack`, `shoot` and (half of)
`taunt` seeded anything, so the ten melee specials and `throw` let a player open
on a faction NPC for free. Killing it was still caught by the death hook's
murder record, but assaulting and walking away cost nothing.

**You almost certainly do not need to call it directly.** Admission-gated
physical specials call `StageMeleeTarget` and carry its returned `Actor` into
their shared `Execute*` function. The action resolves that staged target
read-only, admits cost, consumes cooldown, then commits aggro and calls
`SeedAggression`. Invalid, stale, cooldown-blocked, and cost-refused attempts
therefore cannot seed combat side effects. Taunt uses the same staged engagement
contract. `AcquireMeleeTarget` is **deleted**: it was the pre-U8 eager
gate-and-engage helper, it had no production callers left, and keeping it would
have kept an engage-before-paying path available to a future command. `throw`
seeds from its own `engageAfterThrow` because it is an AoE.

The two halves fire on **deliberately different** conditions, and getting this
backwards spams crimes and bounties off a single engagement:

| Signal | Fires when | Why |
|---|---|---|
| `PlayerAttackedMob` event | **every** commitment | Seeder rules 6 and 9 want repeated aggression, not just the opener |
| Opinion bump + assault crime | **fresh aggro only** | Otherwise every kick of a long fight re-logs a crime and re-bumps rep |

"Fresh" is the caller's judgement because it differs by shape. Single-target
moves compare the *attacker's* prior aggro against this mob. An AoE like `throw`
judges it *per mob*, from that mob's own prior aggro, because the attacker's
aggro can only point at one target and attacker-side gating would record the
first mob hit and silently miss the rest.

`RecordAssaultCrime` lives here rather than in `internal/usercommands` for this
reason: the specials engage through this package, and `usercommands` already
depends on it.

### Thrown weapons: `throw` is the grenade verb, aimed throws are ranged

Settled 2026-08-14, recorded here so it is not re-argued:

- **`throw`** (in `internal/usercommands`) is untargeted **by design**. It takes
  an item, never a target, and resolves as a room AoE rolled independently
  against every hostile present. Same shape as an AoE spell. Do not add a target
  argument to it.
- **Aimed thrown weapons** (darts, javelins, throwing knives) belong under
  `ranged-combat` and `ExecuteFire`, which already has single-target resolution,
  cross-room shots, Perception-based aiming, reload machinery, and correct crime
  and revenge seeding. Skullduggery suits an improvised explosive; it does not
  suit a javelin.

Not yet built. The one open problem is that a thrown weapon is its own
ammunition, while `ExecuteFire` requires a wielded ranged weapon via
`findRangedWeaponSlot`. Either such a weapon equips and consumes itself on use,
or a `thrown` weapon subtype gets taught to that resolver. A feature, not a
refactor.

### Basic Attack

**Function:** `combat.AttackPlayerVsMob(user, mob)`, `combat.AttackMobVsPlayer(mob, user)`, etc.

Handled by the combat system (`internal/combat/`), not the actions package.
See `internal/combat/context.md` for full details.

### Special-Move Actions & Anatomy Gating (Phase 2)

The shared special-move actions (`ExecuteGrapple`, `ExecuteBash`,
`ExecuteTrip`, `ExecuteKick`, `ExecuteHamstring`) each carry a
defense-in-depth anatomy guard mirroring the AI `CanUse*` gate in
`internal/combat/ai.go` and the parity check in `command_readiness.go`:
grapple/submit need `arms`, trip/kick need `legs`, bash needs
`(shield|NaturalBash) AND (arms|NaturalBash)`. These three sites form a
`// SYNC POINT` triad — change one, change all; `command_readiness_drift_test.go`
asserts the gate and `CommandIsReady` stay in agreement (the `*_no_arms`
/`*_no_legs` rows). The action-entry guard is unreachable for players
(always humanoid) and reuses the nearest existing failure flag
(`GrappleImmune`, `NoShield`, `NoTarget`) rather than minting a new one.

**Retired:** `ExecuteBite`/`BiteResult` were removed — biting is now the
Phase-1 basic attack for fanged species (species `NaturalAttack`).
`mobOnlyCommands` no longer lists `bite`. `toxic-bite` (mutation) stays.

### Beast Special Moves (Phase 3)

Six new `Execute*` actions gated by the species' `beast_moves` list, read
through `combat.SpeciesHasBeastMove` (#541 slice 2; the attack-family
predicates that gated them before were deleted). Each action checks the
list at entry as defense-in-depth and returns a `Not<Identity>` result if
the caller's species does not list the move or its body lacks what the
move needs. The same read is made in `ai.go` (`CanUse*`) and
`command_readiness.go`; drift rows in `command_readiness_drift_test.go`
(including the `*_notlisted` rows) keep all three sync points in agreement.

**Phase 4 — the `hands` gate.** Each of the six beast actions (incl.
`ExecuteHamstring`, which gained an explicit identity gate in Phase 4)
ALSO rejects an actor with a `hands` body part at the entry — beast
natural-weapon moves are for true beasts, not tool-using humanoids. The
`*_hashands` drift rows pin it. `ExecuteDrain` is EXEMPT (LifeDrain-flag
gated by its `beast_moves` listing alone), so armed undead still drain.

| Action | Gate | Effects |
|--------|------|---------|
| `ExecuteRake` | lists `rake`, no hands | Damage + bleed stack |
| `ExecuteMaul` | lists `maul`, no hands | Heavier damage + bleed stack |
| `ExecutePounce` | lists `pounce`, no hands, legs, not grappling | Knockdown + damage (no bleed) |
| `ExecuteGore` | lists `gore`, no hands | Damage + knockback |
| `ExecuteDrain` | lists `drain` (the species also has the `LifeDrain` flag) | Damage + heal attacker (`damage × DrainHealRatio`) via `Character.ApplyRestore(PoolHealth, ...)`, capped at the reserved ceiling |
| `ExecuteThrottle` | lists `throttle`, no hands | Damage + bleed stack + Throttled condition #89 (stamina DoT) + cast interrupt via `chokeCastInterrupt` |
| `ExecuteSmother` | lists `smother`, no hands (mob-only: the smoke elemental, #541 slice 2) | On a hit: damage + cast interrupt via `chokeCastInterrupt` (run first, so the caster's hold is judged sighted, as throttle's is) + Blinded (3) + Smothered (`conditions.ConditionIdSmothered`, 144, stamina DoT); a partial or miss applies nothing; no bleed. `SmotherResult.NotSmoke` is the identity refusal; `SmotherResult.ActeeSightBefore` is the target's `ParticipantSight` taken before the blinding, which the mob command judges the target's hit and cast_interrupt lines at (owner rule 2026-10-05) |

**Bleeds stack (slice 1b, owner ruling 2026-09-14).** Rake, maul, hamstring,
drain (`ExecuteDrain` and each landed target of `ExecuteDrainArea`) and throttle each add one
stack to the target's 122 Bleeding record on a landed hit, through
`AddConditionMagnitudeBy(conditions.ConditionIdBleeding, rounds, -amount, source, ActorRefOf(actor))`,
which stamps the attacker as the record's caster (see "ActorRefOf" below). The stack's
per-round amount is `bleedPerRound` (`bleed.go`): the attacker's Strength
`ValueAdj` divided by the move's `<Move>BleedStrengthDivisor` knob, floored at
`<Move>BleedMin`; its rounds are `<Move>BleedRounds`. All fifteen knobs live in
the Bleed stacks block of `config.yaml`. Stacks from repeated hits add up and
keep ticking after the fight; see "Stacking records" in
`internal/conditions/context.md`. Each result's `BleedDmg` carries the per-round
amount of the stack just added, and nothing outside this package reads it.

**`InterruptTargetCast`** is a shared helper that reuses the engine's
existing `activity.TriggerCastCancel` cast-cancel path (conviction
refund included). No new silence flag is introduced. `ExecuteThrottle`
and `ExecuteSmother` reach it through one helper, `chokeCastInterrupt`
(`choke_interrupt.go`), run on a hit only, after `ClaimSpecialMove`, so it
fires at most once per special-move cooldown window. It gates the call
behind an opposed concentration contest (U10): the
throttler's grip (`Dex + unarmed-combat×SkillWeight`) against the
target's hold (`Wil + spellcasting×SkillWeight`) via
`combat.RunConcentrationContest`, floored only by `ConcentrationFloor`
(0.02) — not the old flat `ThrottleInterruptChance` coin flip, which is
deleted. A held contest fires success-only spellcasting progression for
the target instead of an interrupt.

---

## Flee (`flee.go`, `relocate_mob.go`, slice 4a)

A player and a mob flee through the same two functions. Before 4a a mob's
flee was free, instant, and ignored roots, standing, and whether it was even
fighting; a player's flee paid stamina, took a round to resolve, and could be
blocked. Now both go through `BeginFlee` (the command half) and `ResolveFlee`
(the round half), and `usercommands.Flee` / `mobcommands.Flee` are thin
wrappers that render the outcome.

- **`FleeGate(c *characters.Character) FleeRefusal`** is every refusal a flee
  can know before it transitions: rooted (`conditions.NoMovement`), no-flee
  (`conditions.NoFlee`), already disengaging, not in combat, a flee
  already started this round (`FleeRefuseThisRound`, #951: a flee may be
  started once every round, whatever the outcome; only the starting round
  counts, so the round a flee resolves in stays free), grappled
  (`IsStandingGrapple`/`IsGroundGrapple`), not standing. The mob AI that asks
  it first (companion flee, archer kiting, pack scatter) therefore does
  something else in a round its flee is spent. It duplicates
  `CombatPhase`'s position veto on purpose, because that veto is registered by
  `internal/hooks`; without the duplicate a flee's outcome in a package that
  does not link `hooks` would silently differ.
- **`BeginFlee(actor Actor, preferredExit string) FleeBegin`** runs the gate,
  publishes a pending `characters.FleeAdmission`, transitions the character to
  `combatphase.Disengaging`, then quotes and partially commits the flee
  stamina cost (`configs.Balance.FleeStaminaCost`, halved by
  `FlightFleeStaminaMult` when `mutations.IsFlying`). A short payment never
  refuses the flee; it drops Skullduggery from the round's blocker contest
  instead (`FleeBegin.Short`). `preferredExit` is carried to the round (a
  kiting archer's retreat-toward-home exit); empty means a random passable
  exit at resolution.
- **`ResolveFlee(actor Actor, room *rooms.Room) FleeOutcome`** is the round: it
  takes the ready admission, refuses a fleer grappled since the command,
  runs `combat.ResolveFleeBlockers`, awards Skullduggery only when the
  contest happened and the fleer paid in full, picks the exit
  (`fleeExit`, preferred-then-random), and settles `CombatPhase.ResolveFlee`
  (success or back to Engaged). It does not move the fleer — the caller does,
  because a player's move differs from a mob's (`Look` and `room_enter` for
  one; `RelocateMob` and the `mob_flee` behaviour event for the other). Who
  flees along with a player is not decided here: `internal/follow` steps the
  fleer's companions still in the old room (F2a).
- **`RelocateMob(mob *mobs.Mob, from *rooms.Room, exitName string, dest *rooms.Room, sneaking bool, cause events.MoveCause)`**
  is the mob's move with no gate and no charge: walking
  (`mobcommands.Go`, after its own lock check, passing `actions.MobIsSneaking(mob)`)
  and a successful flee (`hooks.handleMobFlee`, passing
  `actions.MobIsSneaking(mob)`) both end here. It first calls
  `InterruptWorkOnMove` (#512), then removes the mob from `from`, calls
  `ClearRoomAggroOnDeparture`, adds it to `dest`, narrates both sides
  (sight-gated, with a sound fallback) unless `sneaking`, and plays the
  movement sounds either way. It moves no follower: `internal/follow` steps an
  NPC party after its leader's walk. A sneaking mob sends no exit, entry or next-room
  line, as a sneaking player never has (parity slice 6, ruling D1). The exit
  line is judged by `from` before the move (`Room.VisualSnapshot`, then
  `SendTextVisualWithAudioToSnapshot`), so a mob is seen leaving by the light
  it carries out with it (#456); the entry line is judged after the move.
  Beside each line `LearnSecretExitWatching` (leave) and
  `LearnSecretExitWatchingNow` (arrive) teach its onlookers the secret exit
  it names (#781 ruling 14).
- **`ClearRoomAggroOnDeparture(room *rooms.Room, departingInstanceId int)`**
  moved here from the (still unexported at the call site) `mobcommands`
  version; retargets or releases players and mobs in `room` that were
  targeting the departing mob.
- **The wrappers must not re-fork the mechanics.** `usercommands.Flee` and
  `mobcommands.Flee` may only call `BeginFlee` and render `FleeBegin`;
  `hooks.handlePlayerFlee` and `hooks.handleMobFlee` may only call
  `ResolveFlee` and render `FleeOutcome`. `flee_wrapper_guard_test.go`
  (internal/guards) greps the four files for a second flee-cost or flee-resolution
  implementation.

---

## Movement (`move.go`, movement parity 4b)

Before this slice a mob's walk was free (no action points, no stamina) and
rolled no hidden-detection contest either way; a player's walk paid both and
rolled detection twice (as the sneaking mover and as the newcomer). Every
live mob also held 0 action points, because nothing ever set or regenerated
them (`internal/mobs/context.md`, `internal/characters/context.md`). Now a
player and a mob pay the same price for the same step and run the same
detection contests, through this file. `usercommands.Go` and
`mobcommands.Go` keep their own lock gates, narration and Search roll
placement and call these bodies once, right before relocating.
`move_wrapper_guard_test.go` (internal/guards) greps both wrapper files for a
second price or detection implementation.

**Mover refusals (`move_block.go`, follow unification F1b).**
`PlayerMoveBlock(user, dest)` is the one test of whether a player could take a
step, returning a `MoveBlock`: `MoveFree`, `MoveBlockedFighting`,
`MoveBlockedQuestLock`, `MoveBlockedNoMovement`, `MoveBlockedDead` or
`MoveBlockedExhausted`. `dest` may be nil, which skips the dead and exhausted
tests. Exhaustion is a `QuoteMove`, so asking spends nothing.
`PlayerMoveBlockText(user)` is the quest lock's message (the only reader of
`questSequenceLock`). `usercommands.Go` asks it once and prints the refusal;
the follow catch-up asks it silently. The dead and exhausted refusals come
before door and exit-message checks. `follow_fork_guard_test.go` fails if Go
tests a fight or NoMovement itself again.

`MobMoveBlock(mob, dest)` is mob go's own test, asked the same way: NoMovement
first, then the quoted price when `dest` is not nil. Fighting is not a mob
refusal (a companion walks out of a fight), so `mobcommands.Go` calls
`MobMoveBlock(mob, nil)` and the follow catch-up adds the charmed kind's own
fight rule.

**Moving a mob with no walk (`relocate_mob_to.go`, F2a).**
`RelocateMobTo(mob, to)` is the one move of a mob into a room with no exit: it
removes the mob from its old room, clears both sides' aggro
(`ClearRoomAggroOnDeparture` and `ClearAggroIfTargetAbsent`) and adds it to
`to`. It returns the old room, the old room's `VisualSnapshot` for the
caller's departure line, and whether it moved. It sends no line, interrupts no
work (forced moves are #528) and raises no `Cause*`, so no follower steps
behind it. Callers: `mobcommands.Go`'s `go <roomId>` path and
`hooks.PushCompanionsToRoom`. `ClearAggroIfTargetAbsent(mob, destRoom)` moved
here from `internal/hooks` so these callers can reach it;
`RelocateMobTo` and `follow.companionLanded` (a companion's walked step) call it.

**Known exits (#781).** `FindKnownExit(room, char, name)` (`go.go`) is
`FindExit` for a mover who knows only some exits (`Room.FindKnownExitByName`):
a secret exit the mover has not found is not found. Every player path uses it
or `FindKnownExitByName` (`ResolveLook`, `ShotSight`, `ExecuteFire`,
`resolveDefuseLockTarget` here; `go`, `lock`, `unlock`, `picklock`, `shoot`
in `usercommands`), so an unfound secret exit is not looked, shot or walked
through. Mob moves keep `FindExit` (`QuoteMobStep`, `mobcommands.Go`), since
a scripted route takes its secret exits; `internal/guards/exit_lookup_guard_test.go`
registers every unfiltered lookup with its reason, and every read of an exit
by its key (`GetExitInfo`, `Exits[...]`) in this package, `usercommands` and
`parser`.

Following through secret exits (`follow_secret.go`, #781 rulings 2 and 13;
shadowing is following):
- `LearnSecretExitFollowing(c, room, exitName)`: a follower moving behind its
  leader through a secret exit learns it, when the follow step is issued so
  the step passes the follower's own rule. Called by the step rule in
  `internal/follow` (`stepFollower`, for party, `follow` and charmed
  followers and shadowers).
- `NPCMayFollowThrough(c, room, exitName, leaderUserId)`: an NPC takes an
  exit it knows; at a secret one it has not found it learns it and goes on
  behind a mob leader (plan D17) or the player who charmed it, and any other
  NPC following a player stops. `internal/follow` leaves the NPC where it is and keeps the
  link (only a choice or leaving the game ends one), the shadow hook drops
  the shadow quietly (`DropShadow`).
- `FollowExitTo(room, leader, toRoomId)`: the exit key a follower or
  shadower steps through. The move names no exit, so the one the leader could
  have used wins (plain, then temporary, then a secret one the leader knows,
  then any secret one), so a follower never learns a secret exit the leader
  did not take. The order is `Room.ExitsTo`'s, the one ranking `FindExitTo`
  and `FindKnownExitTo` share; this adds only the leader's knowledge.
- `LearnSecretExitWatching(room, exitName, mover, players, npcs)` (owner
  ruling 14): an onlooker who reads a movement line naming a secret exit
  learns it. `players` is the `rooms.VisualSnapshot` the line was delivered
  against and `npcs` the `rooms.MobVisualSnapshot` taken at the same moment,
  so learning follows the line's own per-reader decision with no second sight
  rule: `SightFull` and `SightShapes` learn (a shapes-only line still names
  the exit), `SightNone` does not, and only readers in the room now and in the
  snapshot count (`Room.SnapshotReaders`, `Room.MobSnapshotReaders`). The
  mover is skipped. Called beside the leave lines of `usercommands.Go` and
  `RelocateMob` and the arrive line of `usercommands.Go` (the arrive line's
  exit is the one leading back, `""` for "arrives", which teaches nothing).
  The snapshots cost light composition per occupant, so those callers take
  the NPC one only when `Room.IsSecretExit` says it will be read and the line
  is sent (not sneaking).
- `LearnSecretExitWatchingNow(room, exitName, mover)`: the same for a line
  sent live (judged by the room as it is now). It asks `Room.IsSecretExit`
  first and only then takes both snapshots, so an ordinary step pays nothing.
- Owner ruling 15 (seen use teaches) calls it beside every line that shows
  someone using a secret exit: picking (`tries to pick` included), unlocking
  or locking its lock (`usercommands` `picklock`, `unlock`, `lock`, and
  `go`'s `unlockExit`), disarming its trap (`clearDefuseTrap` here), peering
  through it (both peer lines and the far room's "is looking into the room
  from the <exit>"), a shot crossing it (`fire_depart` and the
  `arrival_known_*` lines, player and mob), and a mob finding it locked
  (`mobcommands.Go`). On a far-side line `mover` is the party the line leaves
  out (a shot's target). It records the exit only: a lock's sequence is the
  picker's keyring entry (`Character.SetKey`) and no onlooker gets it.
  Called after `RelocateMob`'s arrive line and `hooks.handlePlayerFlee`'s
  flee line.

**Cost:**

```go
type MoveRefusal int
const (
	MoveOK MoveRefusal = iota
	MoveRefuseExhausted
)

type MoveCharge struct {
	Refusal     MoveRefusal
	StaminaCost float64 // fractional stamina price, banked through the carry
	Winded      bool    // paid, and stamina is now under a quarter of its reachable max
	Never       bool    // refused, and this actor could not pay the step even fully rested
}
func (m MoveCharge) OK() bool

func MovePrice(c *characters.Character, dest *rooms.Room) (staminaCost float64)
func QuoteMove(actor Actor, dest *rooms.Room) MoveCharge  // prices, spends nothing
func ChargeMove(actor Actor, dest *rooms.Room) MoveCharge // pays the stamina, or refuses and takes nothing
func QuoteMobStep(mob *mobs.Mob, exitName string) MoveCharge // quotes a mob's next step by exit name; a step that does not resolve quotes as affordable
func TrainSearchOnMove(actor Actor) // the rare Search training a completed step earns
func InterruptWorkOnMove(c *characters.Character) activity.State // stops Crafting/Salvaging; returns the work interrupted, or Free
func IsCompassDirection(name string) bool // go.go: the ten compass words (exit.IsCompassWord); a player's and a mob's go both read it to spot a move attempt
```

**`InterruptWorkOnMove` is movement's one interrupt** (#512, owner ruling
2026-10-13): a move stops a craft or salvage, for a player and a mob alike,
through this one helper so the two cannot drift apart. It transitions
Crafting or Salvaging to Free with `activity.TriggerMovementInterrupt` and
returns the work it interrupted, read before the transition and returned even
if a veto holds it, so a player's go tells them as it did before the helper
existed (`activity.Free` when there was no work, including a nil character or
Activity). Casting is never interrupted by movement and is
left alone. Callers: `usercommands.Go` (which tells the player "Your movement
interrupts your crafting." or "...salvaging."), `mobcommands.Go` on any move
attempt, before its failure checks (owner ruling A), `RelocateMob` (mob walk
and flee; on a walk it finds the mob already Free), `follow.carryCompanions`
(a companion carried with its owner) and the forager recall teleport
(`behaviortree.tickForagerRecalling`). The last two keep a cast across the
move (owner ruling B). Call it before the room change: the
craft-ended hook narrates the stop to the crafter's current room. Forced
relocations (admin teleport, `rooms.MoveToRoom` for a player, companion
sweep, caravan regroup and reset, ferry factor stuck recovery, spawn and
despawn) do not call it, matching a player, whose forced moves keep their
work.

`MovePrice` reads the destination biome by NAME (`rooms.GetBiome(dest.Biome)`)
and multiplies by `FlightMoveStaminaMult` when the mover is flying. **Stamina
is the whole price** since #401 (owner ruling 2026-11-16): action points were
removed. A step costs `MovementBaseStaminaCost` x the destination biome's
movement cost x the shared encumbrance curve (`costs.EncumbranceMultiplier`)
x the Search discount, capped by `CostTotalMultiplierMax` and
`MovementMaxStaminaCost` (`characters.GetMovementStaminaCost`); a heavy load
slows a traveller by costing more stamina a room. Flee does not come through
here: it pays its own stamina partially and is never refused for lack of it
(owner ruling). `Never` is true
when the actor could not pay the step even fully rested (pool max below the
price), so a walker can tell "wait, it will recover" from "give up, it never
will" (spec deviation: added beyond the spec's plain refusal).
**`ChargeMove` must run AFTER a wrapper's lock gate and any exit-message
requeue**, so a door that stays locked costs nothing and a requeued step is
charged once, not twice.

**Detection:**

```go
type EntryDetectionResult struct {
	StillSneaking bool // false once a sneaking mover has been spotted
}
func EntryDetection(mover Actor, dest *rooms.Room, sneaking bool) EntryDetectionResult
```

(Spec deviation: the spec names both a function and its result type
`EntryDetection`; Go forbids that, so the result type is
`EntryDetectionResult`.) Symmetric for a player or a mob mover (owner ruling
3): a sneaking mover rolls against every player observer first (the one who
spots it is told) then every mob observer (silent), skipping the mover's
allies (`alliesOf`). For a player that is its player party, as on master,
plus its own charmed mobs and companions (`GetCharmIds`); for
a mob it is its NPC party and, when charmed, its owner, the owner's party and
the owner's other charmed mobs and companions. Once the mover is not
sneaking, whether it never was or was just spotted, it rolls against every
hidden occupant of `dest` and calls `mover.AwardResolved` on BOTH outcomes
(U10b-2), win or lose, because a search roll happened either way. A mob
newcomer skips its `alliesOf` side there too, so a pet or party member
following a hidden leader never reveals it or trains Search on it; a player
newcomer skips only itself, exactly as on master. Moved from `usercommands.Go`, unchanged in shape; a mob mover's lines
differ only in name colour (`moverName`).

**The rare Search roll** (`movementTrainsSearch`, `TrainSearchOnMove`) is
unchanged in mechanism from before this slice, moved here so a mob's
completed step can earn it too. The full rationale, moved verbatim from
`usercommands.movementTrainsSearch`:

> U7 prices movement partly on the actor's search rank, so travelling has to
> be able to earn that discount -- today movement trains nothing at all,
> which leaves nearly every live character at rank one with no way to
> improve it by walking. But walking must stay the SLOW road: search is
> already easy to raise through forage, search and track, and it should
> never be the case that the best way to become a tracker is to pace back
> and forth.
>
> The rarity is in whether the use is RECORDED, not in the odds attached to
> it.
>
> NOTE: the original reason no longer holds. CheckSkillProgression derived
> its decay from the use count (virtualRank = useCount / UsesPerRank), so
> recording a use per step would have buried the counter and devalued
> forage, search and track. Since U10b-0 Phase C the rank IS the skill
> level, so frequency no longer exhausts the curve and UsesPerRank drives
> nothing.
>
> The gate stays anyway, on the simpler ground below: a roll now happens on
> every recorded use, so recording one per room step would make walking the
> fastest route to a search rank regardless of how the curve decays. Scaling
> the odds down instead is not equivalent -- it would still pay out steadily
> for an activity that costs the player nothing.
>
> STALE FIGURES, kept for intent only: at the shipped 1-in-200 gate this was
> reckoned at roughly 7,700 room moves to search rank 10 and around 33,000
> to rank 35, against roughly 8,300 moves to rank 35 at a 1-in-50 gate.
> Those numbers were computed under the retired useCount/UsesPerRank model
> and have NOT been recomputed against the level-keyed curve or the Phase D
> multipliers. The intent they encode still stands -- "an eye for the road
> picked up over a very long time", not a training strategy -- but do not
> quote the counts.
>
> Second-order effect, and deliberate: search also feeds hidden-creature
> detection on room entry (Perception + Search against Dex + Skullduggery)
> and foraging yields. So a well-travelled character slowly grows harder to
> sneak up on and slightly better at living off the land. That is the
> intended flavour of the change -- please do not "fix" it.
>
> A zero or negative `MovementSearchTrainChance` switches the feature off.

---

## Sight and gates: get, look, remove, equip, craft (slice 5a)

A mob now gets, looks, removes, equips and crafts by the same rules a player
does, through five shared bodies. `sight_gates_wrapper_guard_test.go`
(internal/guards) is an AST test over `internal/usercommands/{get,look,remove,equip,
craft,gearup}.go` and their `internal/mobcommands` twins: it parses each file
with comments stripped and fails if a wrapper itself evaluates
`ParticipantSight`/`CanSeeClearly`/`CanSeeShapes`, `IsCursed`/`Spellcasting`/
`IsActing`, or touches hand-pair internals (`GetHandPairs`, `HandsRequired`,
`ItemPtr`) directly instead of calling into the shared body below. A sixth
row pins `usercommands/equip.go`'s arm branch to `Character.WearInArm` rather
than reimplementing placement.

**`get.go`**: `ErrTooDark` (`:19`) refuses a pickup when
`messaging.ParticipantSight` is `SightNone`; shapes are enough to grope for
an item, so only total darkness gates it. `ErrExploding` (`:22`) stops a
sweep on an item tagged `exploding`. `TooDarkToGet(actor Actor) bool` (`:27`)
is the one statement of that sight rule, asked first by the player's `get` so
its container, corpse and bag branches stay refused too. `TakeFloorItem(actor
Actor, item items.Item, stash bool) error` (`:42`) is the shared body: dark,
then exploding, then `ErrHouseholdBauble` (never for a stash pull), then
`TransferItemToBackpack`. `GetItemFromFloor(actor, itemName, stash)
GetItemResult` (`:69`) asks `TooDarkToGet` BEFORE searching the floor, so a
blind actor learns nothing about what is there (`Found: false, Err:
ErrTooDark`) rather than a refusal naming an item it should not be able to
see. `GetGoldFromFloor(actor, amount) error` (`:83`) refuses the same way
before `FloorPickupGold`.

`ErrInventoryFull` (`transfer.go`, M7 slice 1) is returned by
`TransferItemBetweenChars` (and so `GiveItemToChar`) and by
`TransferItemToBackpack` when the receiver cannot carry the item. It is a
refusal for the giver, not a server fault: test with `errors.Is`, and answer
with `refusal.RecipientFull` (as `usercommands/give.go` does), never
`refusal.Failed`.

**The acquire seam** (#375 phase 3a) lives in its own leaf package,
`internal/acquire` (see its `context.md`), because this package imports
`internal/questengine` and the quest bridge must acquire too. Every
acquisition route here (buy, craft, forage, plant, salvage, search_bauble,
steal) calls `acquire.AcquireItemForChar` with the actor's ids instead of
`StoreItem` plus a hand-placed `ItemOwnership`. `TransferItemToBackpack` gains
through it with `acquire.AcquireGet`; `TransferItemBetweenChars` takes a
`reason acquire.AcquireReason` as its last parameter (`GiveItemToChar` passes
`AcquireGive`, the behaviour tree's `return_item` passes `AcquireTreeGive`),
and the giver's loss event queues after the receiver's gain. A refused store
raises nothing.

**Quest gear** (`quest_given.go`, #940, owner ruling 2026-11-22). A copy a
quest handed out (`items.Item.IsQuestGiven`, marked by the acquire seam) is
ordinary gear while its holder keeps it and fades whenever it leaves their
hands. `VanishQuestGiven(char, userId, mobInstanceId, itm, room) bool` is the
one way it leaves: for a quest-given `itm` it removes it, queues the loss,
tells a player holder `QuestGearFadesLine` ("The X fades away. Quest gear
lasts only while you carry it.") and, with a non-nil room, tells the room;
it reports true and the caller must not move the item. For any other item it
does nothing and reports false, so a way out calls it first.
`VanishQuestGivenFrom(actor, itm, room)` is the Actor form, and
`FadeQuestGivenOffHand(char, userId, mobInstanceId, itm, room) bool` the same
fade for a copy already out of the carry lists on its way to the floor (gear
displaced by an equip or taken off while overloaded, here in
`remove_equip.go`; a pet refusing it back; a spoiled bomb out of the
bandolier). Here the fade runs in `TransferItemToFloor` (drop; returns
`ErrQuestGivenVanished`), in `TransferItemBetweenChars` itself whenever
`questGivenLeaves` says the copy leaves the player's side (another player,
any mob but the giver's own charmed one, or a mob giving it to anyone but its
charmer; a tree's `return_item`, `AcquireTreeGive`, keeps it), so no caller
can skip it, and in a plant at the moment it succeeds (`plantQuestGearFades`;
a failed plant keeps it, and so does a plant on a target that cannot carry
it, `Character.CanCarry`). Salvaging quest gear destroys it with
`QuestGearSalvageLine` and recovers nothing: no roll, no award, no success
(owner ruling 2026-11-22); the salvage command does it at once, with no
rounds. `QuoteSale` refuses it with the seller's own line
(`SellTellQuestGiven`, which appraise also sends before any fee), `sell all X` stops at the quest copy as a completed
sale, `sellSweep` skips it, and a trade-in (`findTradeInItem`) never takes it
as payment. Every way out finds its item with the let-go lookups
(`characters.FindInBackpackToLetGo` and kin), which take an ordinary copy of
the same item before quest gear. `QuestGearLookLine` is the line `look` shows
under it and `QuestGearListTag` the inventory row's mark. The ways out in
`usercommands` (put, stash, storage and stow, mail, guild donate),
`mobcommands` (put) and `modules/auctions` (only when a listing would start)
fade it too, and `usercommands.Give` hands quest gear back from an NPC or a
pet that is not the giver's own companion. The guard
`internal/guards/quest_given_ways_out_guard_test.go` classifies every
`RemoveItem` call and every floor drop (`Room.AddItem`) with a pinned count
per function, so a new way out fails CI until it is decided.

`NoSightLine(kind LookKind) (line string, refused bool)` (`look.go`) words
the refusal for `LookBlind` and `LookTooDark`, for `look`, `scan`, `search`
and the exits line alike (moved from `usercommands.noSightRefusal` 2026-11-26
so `Scan` can use it).

**`look.go`** (new file, slice 5a): `ResolveLook(actor Actor, lookAt string)
LookResolution` (`:49`) is the shared look body, in the player's exact order:
sight first, then no-target (the room), then a creature (resolved with the
looker itself as `ResolveTargetOptions.Viewer`, so nothing it does not
perceive can be named; 3n: a creature or player the words did not name in
full, by `rooms.NamedExactly`, gives way to a room noun or found hidden noun
named in full, `Room.NounNamedInFull`, in `lookNounBeatsCreature`; owner
2026-12-07, "Same rule as items"), then a sealed crate or a known room
container, then
an exit (direction alias resolved), all three in one rooms method,
`rooms.Room.LookObjectBeforeNouns` (3n), whose crate or container comes back
to the player look in `LookResolution.Object`; then the exit's
through-sight, then lock. The old `lookNamesAnObject` is gone into that
method. `LookKind` (`:12`) is `LookBlind`, `LookTooDark`,
`LookRoom`, `LookCreature`, `LookExit`, `LookExitTooDark`, `LookExitLocked`,
`LookExitShapes`, `LookOther`, `LookOwnGearByTouch`, `LookFigure`. `LookFigure` (owner
ruling 2026-10-17) is a player at shapes naming a figure by the aim word
(`look figure`, `look 2.shape`, AimBySight's figures), checked before the
creature step and never for a mob looker; the player wrapper reads it as a
corpse at shapes ("You can make out no more than its shape.", one constant
in `usercommands/look.go`) and names no one; a looked-at player reads
"<looker> is looking at you." at `LookResolution.TargetSight` (nothing when
they see nothing), the room by sight. A count past the last figure
falls through to `refusal.NotHereCreatureLine` (the player wrapper reads any
missing aim word that way, `NamesAFigure` in `sight_aim.go`, and every other
missing name as `refusal.NotHereThingLine`, at every light, #609). `LookExitShapes` (lighting plan 6, owner
ruling O6) is an exit the light here is too poor to see through
(`messaging.SeesThroughExit` false) whose next room heat still reaches
(`messaging.SensesHeatThroughExit`); a locked exit under heat is still
`LookExitLocked`. A `room_gate` that would refuse this player the step also
stops a look or a scan as a lock does (`exitQuestGated`, `look.go`): the look is
`LookExitLocked` with `ExitGated` set, and the player wrapper reads the gate's own
line through `QuestGateRefuses`; a scan reads "the exit is locked", and a shot
through it gets the locked exit's refusal (`ShotExitClosed`, which `resolveShootTarget`
asks too, so no pre-fire guard answers for who is there). A mob's `go` passes a
gate, so it sees and shoots through one. The player wrapper prints one `messaging.UnseenFigure`
per occupant from `FiguresSensedIn(viewer, room, selfUserId)` (`scan.go`),
never a name, the room's title or its description; the mob wrapper is
silent on it, as on every refusal. `Scan` takes the same heat path per
exit, listing figures where the light test fails, under a bare `north:`
direction label: the next room's title (`north (Town Square):`) shows only
when the light here sees out (#428), never with heat-only figures or
`too dark to make anything out`. Both read one occupant filter,
`listedOccupants` (`scan.go`), the room roster's rule (`rooms.GetDetails`):
a mob actually in the room that the viewer `Perceives`, and every other
player the viewer `Perceives`, so a hidden mob shows to see-hidden and a
stale listing never. Scan's structured `ScanResult` (for mob callers) and
its player-facing list both read it, behind one reach rule, `scanReach`
(#251). Sight `SightNone` splits by cause (#364): `LookBlind` for a
looker whose `Perception` is `Blinded` (the same check `ParticipantSight`
answers `SightNone` on first), `LookTooDark` for one the room is too dark
for, so a caller can say that light would help. At `SightNone` a `lookAt`
naming an item the looker wears or carries (`Character.FindItem`) resolves
first to `LookOwnGearByTouch` with `LookResolution.TouchItem` (#218): the
player reads "You run your hands over your <item>." (name only, never the
description), the mob is silent.
`LookOther` is deliberately one bucket for "anything else": the crate and
container case defers to it rather than getting its own kind, so each
wrapper's own noun and item resolution (which differs between the player and
a mob) runs in its own order afterward, exactly as it does today.
`LookResolution.PetUserId` (`:40`) is set only at `NamesCreatures` (clear
sight) and is NOT a `LookKind`: the player resolves a pet AFTER carried items
and room nouns, so turning it into a kind would move the pet check ahead of
those and change look order. Each wrapper reads `PetUserId` at its own
existing pet step instead.

**`remove_equip.go`**: `CursedHolds(char, item) (holds, overridden bool)`
(`:127`) is the one statement of the remove-side curse rule: a cursed item
stays on a living wearer (`char.Health <= 0` lifts it, since a corpse holds
nothing back) unless `Spellcasting >= 4`, which overrides it silently
(`overridden` reports that for callers that want to say so). Equip's own
curse rule is separate and has no override — see
`characters.CursedRefusal` in `internal/characters/context.md`.
`RemoveEquipment(actor, itemName) RemoveEquipResult` (`:142`) gates Busy
(`IsActing`, checked before any lookup, so a busy actor with nothing worn
still gets the busy line) then not-found then, through the shared
`removeWorn(actor, matchItem) RemoveEquipResult` (`:155`), Cursed.
`RemoveEquipResult` (`:108`) carries `Busy`, `Cursed` (the curse holds, item
stays on) and `CursedOverridden` (it was cursed but Spellcasting lifted it)
alongside the existing `Removed`/`Err`. `RemoveAllEquipment(actor)
RemoveAllResult` (`:200`) is `remove all` for both actors: one Busy check,
then every worn item taken through `removeWorn` BY IDENTITY off
`char.Equipment.GetAllItems()`, not by name — so two same-named items, one
cursed, cannot make the loop re-test the cursed one in place of the other.
`RemoveAllResult` (`:190`) reports `Removed` and `Cursed` (left on) as
separate slices; a wrapper renders both, one line summarizing which pieces
would not come off.

`EquipItemInArm(actor, itemName string, arm int) EquipItemResult` (`:36`) is
`equip X armN` (spec ruling 11): the same `equipItem` body as `EquipItem`
(`:29`) but placement is forced through `Character.WearInArm` instead of
plain `Wear`, so the arm path gets every gate `Wear` has (strength, hands,
curse, reservation) instead of the old hand-rolled arm placement.
`EquipItemResult.ArmLabel` (`:20`) is set only by `EquipItemInArm`, from
`Character.ArmDisplayName(arm)`, and names the hand that took the item
("weapon hand", "offhand", "arm 3") for the wrapper's line.

**`craft.go`**: `StationSatisfied(char, recipeStation, roomStation) bool` is
the single guarded station check (pinned by `craft_station_test.go`): any
non-empty `roomStation` satisfies any non-empty `recipeStation` (generic
crafting stations, CE-3 Stage 2), `recipeStation == ""` always passes, and
Walking Chrysalis (`mutations.HasPortableWorkshop`) satisfies any station
anywhere. `GenericStationName` (`"crafting station"`) and
`StationRefusalText(verb)` centralize player-facing station refusal copy
across crafting, enchanting, and recipe UI.

`TooDarkToCraft(actor Actor) bool` is
`!messaging.CanSeeClearly(...)`: crafting is fine work, so shapes by infrared
are not enough — it needs full, awake sight, unlike the `get`/`look` gates
above which pass at shapes. `InitiateCraft` checks it FIRST (`:148`), before
`IsCrafting`, so a dark room refuses immediately with no other gate's state
leaking through. `CraftResult.CannotSee` (`:51`) carries the refusal; every
other `CraftResult` field is unset on that path. The player's `usercommands.
Craft` asks the same gate before its storage pull and enchanting branch, so
neither can start work `InitiateCraft` would refuse.

Immediate crafts (`TimeRounds <= 0`) in `InitiateCraftWithChoices` route through
`crafting.CompleteCraft` (CE-1 Stage 5): legacy recipes (`Stage == ""`)
succeed unconditionally (`HasContest: false`), while staged instant recipes
(`Stage != ""`) run `crafting.RunCraftContest`, set `CraftResult.ImmediateFailed`
and `CraftResult.SalvagedItems` on failure (delivering salvaged returns via
`acquire.AcquireOrDrop`), or `CraftResult.CraftError` if validation fails.

**Constrained material selection & shared preconditions (CE-6b):**
- `SelectedMaterialsFromChoices` / `ChoicesFromSelectedMaterials` are the single
  converter pair mapping between `[]crafting.IngredientChoiceKey` and leaf
  `[]activity.SelectedMaterial` values (`""` / `"poor"` / `"fine"`), shared by
  `actions`, `hooks`, and `usercommands`.
- `ValidateCraftPreconditions(actor, recipe) CraftResult` is the single
  authority for pre-ingredient craft gates (`TooDarkToCraft`, `AlreadyCrafting`,
  `RecipeNotFound`, `RecipeNotKnown`, `SkillTooLow`, `WrongStation`).
- `InitiateCraftWithChoices(actor, recipeName, choices) CraftResult` resolves
  the recipe, calls `ValidateCraftPreconditions`, checks
  `crafting.HasIngredientsWithChoices` and
  `crafting.CheckOwnComponentsWithChoices`, uses
  `crafting.SelectIngredientsWithChoices` and
  `crafting.ConsumeIngredientsWithChoices` for instant crafts (both success and
  failed auto-salvage), and stores `SelectedMaterials` on
  `activity.CraftingData` for multi-round crafts. `InitiateCraft` is a one-line
  delegate to `InitiateCraftWithChoices(actor, recipeName, nil)`.

**`refine.go`** (CE-3 Stage 3a):
- `CarriedMaterialPools(char)` returns pointers to carried item slices in
  deterministic precedence order: component bag (`ComponentItems`) →
  backpack (`Items`) → bandolier (`PotionItems`).
- `ListRefinableMaterials(char) []RefinableMaterialSummary` summarizes all
  carried raw materials (`RefinesTo > 0`) grouped by `(ItemId, MaterialQuality)`
  in cheapest-first order, using scalar fields only.
- `RefineDifficulty(tier)` computes
  `RefineBaseDifficulty + max(tier-1, 0)*RefineTierDifficultyStep`.
- `Refine(actor, target) RefineResult` gates on `TooDarkToCraft(actor)` and
  `StationSatisfied(char, "station", room.Station)`, parses optional
  `"poor "` / `"fine "` / `"standard "` prefixes, picks the cheapest matching
  raw material via `items.CompareCheapestMaterial`, runs
  `crafting.RunCraftContest` with `CraftScore(Perception, Search) * SightMult`,
  calls `actor.AwardResolved(res.Success, char.CandidateFor("search"))`,
  consumes exactly 1 unit from the matched pool, destroys it on failure, and
  on success mints `items.New(spec.RefinesTo)` with
  `crafting.RollMaterialQuality(crafting.NormalizeContestMargin(res), raw.MaterialQuality, true)`
  delivered via `acquire.AcquireOrDrop(..., acquire.AcquireCraft)`.
  `RefineResult` holds scalar fields only (never an `items.Item`).

---

## Speech and emotes (sight gates 5b)

Player speech and free-form emotes used to name the actor to every listener
in any light, while mob speech was two-tier with a lit-room shortcut that
named the speaker to a blinded listener, and a mob shout neither revealed the
shouter nor carried its words next door. Five shared bodies now own every
speech and emote room line for both a player and a mob; `speech_wrapper_guard_test.go`
(internal/guards) is an AST test over `internal/usercommands/{say,shout,rally,
warcry,emote}.go` and their `internal/mobcommands` twins: it fails if a
wrapper itself hides a name, judges sight, reveals, walks the neighbours or
wakes sleepers, and it also pins each wrapper's call count on its shared
body, one per room line the wrapper sends.

**`say.go`**: `Say(actor Actor, text string) SayResult` reveals a hidden
speaker, echoes "You hear someone talking." through the exits
(`sendSayEcho`: `Room.SendTextToExits`, or for a `MobActor` with
`EchoExclude` set, an ambient say, `Room.SendTextToExitsExcluding` with
each neighbour's over-budget listeners left out, #317), fires
`events.Communication`, then sends the room line through the private
`sendSpoken`. `FormatSayText` builds the line
itself, so both the player and the mob path share the one formatter
(`speech_wrapper_guard_test.go`'s `TestSayRoomLineHasOneFormatter` pins it).

**`shout.go`**: `Shout(actor Actor, text string) ShoutResult` reveals a
hidden shouter, sends the room line through `sendSpoken` on
`messaging.CategoryShout`, fires `events.Communication{CommType: "shout"}`
(the web client's Chat window, built by `modules/gmcp` `shoutDeliveries`),
then walks every adjacent room
(`Room.ForEachAdjacentRoom`) with an anonymous line carrying the words: a
player's copy goes out through `otherRoom.SendTextCommunication` (still
deafen-filtered, byte-identical to before), a mob's through plain
`otherRoom.SendText` (authored, unfiltered). Through a secret exit (#781,
owner ruling 16) a listener who has not found it reads "Someone shouts from
nearby" instead of the exit's name, by `Room.HeardLines`, the split
`SendTextToExitsExcluding` uses too. A player's queued named line carries
the allow-list (`Room.SendTextCommunicationTo`, #781 D43), so a walk-in
reads only "nearby"; a mob's goes per listener at once; nothing is learned.
`wakeSleepers` wakes every other sleeper in the shouter's own room; next
door is out of scope.

**`room_lines.go`**: the three senders every speech and emote wrapper calls
into, never its own room line:

- `SendHeard(actor, cat, text)` is for authored text that is heard, not
  chatter (a rally, a warcry): every listener hears it whatever they can
  see, through `Room.SendTextHidingNames` with `messaging.HideNames`. Never
  deafen-filtered. A player actor excludes itself from its own line.
- `SendSeen(actor, cat, text, chatter)` is an emote's visual twin: the name
  at clear sight, "a figure" at shapes, nothing for a listener who cannot
  see. `chatter` is true only for a player's free-form line, which routes
  through `Room.SendVisualCommunicationHidingNames` to keep the deafen
  filter; every other line (empty, alias, and every mob emote) goes through
  `Room.SendTextVisualHidingNames` unfiltered (owner ruling 6). A hidden
  actor's emote reaches no one (#274, owner R3, 2026-10-08): silence, not an
  anonymous line. The player `emote` command tells its own hider so. It
  returns whether the line went out, for a caller that acts on what
  onlookers saw (`mobcommands.Go`'s locked-exit line, ruling 15).
- `sendSpoken(actor, room, cat, line, stillHidden)` (unexported) is what
  `Say` and `Shout` share: every listener hears the words, the speaker's
  name hidden per listener. A player's line goes through
  `Room.SendCommunicationHidingNames` (deafen-filtered); a mob's through
  `Room.SendTextHidingNames` with `messaging.HideSpeakerNames` (unfiltered).
  A speaker still hidden after the reveal attempt is rewritten to
  `messaging.SightNone` for everyone first (`HideSpeakerNames`), so a speaker
  who somehow stayed hidden is unseen by all.

**The deafen split (owner rulings 3, 6 and 7)**: a player's own words are
chatter and the Deafened moderation flag still applies to them
(`events.Message.HiddenFromDeafened`, read by `internal/hooks`); an NPC's
lines are authored content and are never deafen-filtered, whatever the
wrapper's own `chatter` argument says for a mob caller. Rally, warcry and an
authored emote are heard/seen by sight rules only, with no deafen check at
all, because `SendHeard`/`SendTextHidingNames`/`SendTextVisualHidingNames`
never consult the flag.

**`merchantSay` now only calls `Say`.** The unexported `merchantSay` in
`internal/actions/sell.go` and the package-local `merchantSay` in
`internal/usercommands/offer.go` (used by both `offer` and `appraise`) each
call `actions.Say(&actions.MobActor{...}, line)` and nothing else; neither
hand-rolls a room line any more. `internal/hooks/justice_wiring.go`'s guard
`say` callback is the same shape: it only calls `actions.Say`.

The `Social` files row (`say.go`, `emote.go`, `emote_aliases.go`) gains
`shout.go` and `room_lines.go`.

`emote.go` has one formatter body. `FormatEmoteText` builds the line and
`FormatMobEmoteText` is it with the mob's name color. Neither wraps:
`CategoryEmote` and `CategoryMobEmote` both wrap at each reader's width in the
pipeline, as `FormatSayText` and `formatShoutText` leave `CategorySpeech` and
`CategoryShout` to. A formatter that wrapped would wrap the line twice and
strand a word on its own line (#430). A line for one actor alone wraps at
`actorWrapWidth`.

---

## Naming and aiming in the dark (follow-up slice A)

- **`ResolveTargetOptions.Viewer`**: every player command that names a creature
  passes the player; a creature they do not perceive cannot be named. Staff
  tools and mob callers pass none. `lookup_viewer_guard_test.go` in
  `internal/guards` registers every lookup as viewer or plain, with the reason.
- **`FindAttackTarget(rest, room, userId, mobId, viewer)`**: the named branch
  and the `*`, `*mob`, `*user` pools skip what `viewer` does not perceive.
- **`VisibleHere(viewer, room) Visible`** (`visible_here.go`, #779 D18): what
  a player can see in a room, built from `messaging.ParticipantSight` (the
  light rule `look` reads; the dark shows nothing) and `aimFigures`' hiding
  rule, with `look`'s ground rules for items (valid, not a fixture),
  containers (`ContainerVisibleTo`, sorted by name) and corpses (`Listed`,
  named by `NameAt`). Each `VisibleThing{Kind, Ref, Name, Sight}` carries its
  id form (`@N`, `#N`, `!<ItemId>:<uuid>`, `corpse!<serial>`, a container's
  name) and whether it is named (`SightFull`) or a shape. `Visible.Find(ref)`
  and `Visible.Sees(ref, need)`; the touch buttons check each level item with
  it at press time. `aimFigures` (and so `VisibleHere`) skips a mob listed
  here whose `Character.RoomId` is another room, as `look`'s roster does.
- **`VisibleLabels(viewer, room, v) map[string]string`** (`visible_labels.go`,
  #779 D19): the touch deck's label for each ref in `v`. A creature at clear
  sight is its name title-cased as `look` renders it (`casing.Title`), with
  `look`'s ` #N` from `rooms.Room.PerceivedMobOrdinals`
  (a hidden twin is never counted); two listed corpses of one name are
  numbered in serial order; a player or creature at shapes is `Figure`,
  numbered in `aimFigures`' order when several. Built when a level is built,
  never per round. `FigureRef(ref) (id, player, ok)` is the one parse of an
  `@N` or `#N` figure ref (`aimIdForm` and `figureThing` call it).
  `VisibleThing.Shape()` reports a figure made out only as a shape (the
  `Figure` case above); the deck's Interact keys such an item's cell by its
  label, never its ref (B40).
- **`VisibleHereCalls`, `VisibleLabelsCalls`** (`atomic.Int64`, #779 plan 3d
  Task 2): test-only counters each function bumps per call. Nothing in the
  game reads them; the touch deck's guards (`usercommands`'
  `touch_targets_guard_test.go`) read them to hold that the per-round top
  build makes no labels and scans the room no more than pinned.
- **`AimBySight(viewer, selfUserId, room, name, verb) (string, string)`**
  (`sight_aim.go`, #454): the one rule for a creature name a player types.
  Clear sight admits the name as typed; shapes only admits the aim word
  `figure` / `N.figure` / `figure#N` (`messaging.FigureWord`, the word the
  room shows: "Also here: a figure"; the older `shape` is still accepted as
  an alias, and the hint names `figure` only) (rewritten to the figure's
  `@<userId>` or `#<mobInstanceId>`; figures are perceived players then
  mobs, in room order; the rewrite applies at clear sight too), an id form (`@N`, `#N`, what party auto-assist types) and an empty
  name, and answers any other name with `AimShapesHint(verb)`; no sight
  admits nothing (`refusal.NothingToAimLine` for an aim word or no name,
  `refusal.NotHereCreatureLine` for a name; an out-of-range `N.figure` also
  answers `refusal.NotHereCreatureLine`). The constants moved to
  `internal/refusal` in M7 slice 1 (`AimNothingLine` and `AimNotHereLine`
  are gone); see `internal/refusal/context.md`. `NamesAFigure(name)` (same
  file, #609) reports the aim word in any form, `all.figure` included; `look`
  uses it to read a missing aim word as `refusal.NotHereCreatureLine`. It returns the name to
  resolve and the refusal to tell, "" when admitted. Player commands that name a creature run it (the list is
  in `internal/usercommands/context.md`), except three left ungated on
  purpose (plan D-H2-12): `look <creature>` (`look.go`, which names a
  creature only when `NamesCreatures`, i.e. at full sight, and refuses with
  no sight), `sell` to a named merchant (`usercommands/sell.go`), and hiring
  a merc with `buy <x> from <merc>` (`buy.go`). Mob commands never run it
  (mobs act on shapes, D8), with one exception: `admitCastAim` applies the
  rule to every caster, a mob included (see `InitiateCast` below). It does
  not return the sight it judged (a recorded choice): most callers need only
  the name, and those that also need the sight (`attack`, `give`, `party`,
  `rep`, `show`, `target`, `follow`, `StageMeleeTarget`) call
  `messaging.ParticipantSight` themselves, a cheap read of the same
  moment's state, rather than every caller taking a third result.
- **`UserActorAtSight(user, room) Actor`**: the actor a gated command hands
  its action. At shapes only it anonymizes every identity tag in the lines
  the action tells the player ("a figure"), since they aimed at a shape and
  never learned the name; otherwise it is a plain `*UserActor`.
- **`RefuseIfAsleep` / `RefuseMobIfAsleep`** (`sleeping_target.go`) hide the
  sleeper's name at the player's sight in their own room ("A figure is fast
  asleep."), since an `ask` or `give` aimed at a shape never learned it. The
  hint is aimed at the same sight by `wakeAim`, because `HideNames` hides a
  name only as spelled and a lowered `wake marn` would slip past it: clear
  sight hints `wake <name>` in lower case, shapes hints the figure the
  sleeper is (`wake figure`, `wake 2.figure`), and no sight hints
  `shout wake up` with no name, since `wake` reaches no one in the dark.
- **`RefuseIfShopClosed(room, user) bool`** (`sleeping_target.go`) is the one
  closed-shop gate of list, buy, sell, offer and appraise: no merchant at all
  answers false (the caller says no merchant); every keeper asleep gives the
  asleep line (`ShopClosedForSleep`); a keeper here only off shift
  (`OffShiftMerchant`, `mobs.Mob.OffShift`) says their segment's
  `offshift_line` or `OffShiftFallbackLine`, name hidden at the player's
  sight. The dim-light check runs after it. The shop verbs reach it through
  `usercommands.shopOpenFor`, which wakes a keeper asleep in their own shop
  first, so the asleep branch is reached only for a keeper outside their own
  shop, and through `RefuseIfAsleep`.
- **`ShotSight(viewer, room, rest) messaging.SightDecision`**
  (`combat_fire.go`): what a shooter makes out of the room a shot is aimed
  into, parsing `rest` as `ExecuteFire` does: their own room, or `scanReach`
  through an exit. `usercommands.Fire` refuses below full sight before any
  name resolves. **`ShotFallsBackHome(viewer, room) bool`**: a shot through an
  exit that finds no one beyond retries the whole phrase in the shooter's own
  room only for a mob shooter or a player at full sight of that room;
  `ExecuteFire` and the command's pre-fire `resolveShootTarget` both ask it.
  (With the shipped `LightExitsAbove` 55 over `LightDimBelow` 50 a shooter
  who sees through an exit always sees home fully; a config with the exit
  threshold below the dim one would otherwise leak.)
- **`CastCooldown(spell)`** returns the cooldown a cast claims `(key, rounds)`:
  `conjure` (`Balance.ConjureCooldown`) for a corpse-free summon, else the
  shared `special-move` key. `InitiateCast` claims it and `castReadiness`
  Gate 8 reads it (skipped under `IgnoreMoveCooldown`), so a button, a
  trigger and the cast agree; the readiness reason is `<key> cooldown`.
- **`CastReadiness(actor, spell)`** is `castReadiness` past its spell lookup
  (gates 2 to 9) for a spell already resolved; `castReadiness` calls it and
  sets `ReadinessResult.Spell` to `spellInfo.SpellId` on `ActionReady` (even
  through user aliases via `ExpandAliases`). The touch deck's Cast button
  reads it per known spell (plan 3e).
  **`CastComponentsPresent(char, spell)`** is its gate 9, exported: the deck
  reads it before `CastReadiness`, so a spell missing its component stays
  hidden while a cooldown runs (gate 8 would otherwise defer it, dim).
  `CastReadiness` keeps its gate order; triggers read it.
- **`AutomationReadiness(actor, cmd)`** (`action_readiness.go`, plan 3g-1,
  spec §10.3 / R21) is the single server gate for `Char.Action.Try`: defers
  with `PauseStaleness: true` when `MenuOrPromptOpen()` or `Sleeping`, defers
  when `IsActing()` (including non-cast/non-move commands) or `ActionReadiness`
  defers (which also gates `assess` on `"assess"` cooldown).
- **`InitiateCast`** runs `admitCastAim` (`cast_admission.go`) for every
  caster's single-target casts of either kind and harmful multi casts. It
  does not check `IsPlayer`, so a mob caster is held to the same sight rule
  (refusals go to its no-op `SendText`); this is the one place a mob is. The sight rule
  is `AimBySight`'s (verb `cast <spell>`); the cast adds the self-cast
  exemption and lets no name at shapes aim at the caster's own foe only.
  Refusals are narrated, set `RefusalExplained`, and spend nothing.
- **`AreaHarmTargets(actor, room)`** (`cast_area.go`) is the one list a
  harmful area spell lands on: never the caster; a player caster spares the
  players `CanPvp` protects and the creatures `mobs.CheckPlayerHarm` blocks;
  a mob caster spares its allies (`AreaHarmSpares`, #480); sight plays no
  part. `InitiateCast` reads it (empty: `NoTarget`, before anything is
  spent); `AreaHarmHasTarget` asks the same tests, stopping at the first,
  and the touch deck dims an area spell by it (owner ruling 2026-12-05).
- **`HelpCharmAlly(m, sideUserId)`**: the one rule for which charmed mobs a
  helpful spell from `sideUserId`'s side may land on: charmed by that player
  or by a member of that player's party. `InitiateCast`'s single-target help
  (through `HelpSingleMobAllowed`, which the touch deck's spell target list
  also asks) and `hooks.spellHelpAreaTargets` both call it. A mob caster's single-target help follows the same sides: a charmed
  mob helps any player and its owner's side; an uncharmed mob helps itself
  and mobs charmed by no one (its packmates, a boss add's named boss), never
  a player or a pet. A refused help target is plain `NoTarget`, so a player
  hears `You don't see "x" here.` A mob's NAMED help target that is not in
  the room is `NoTarget` too (#480): it used to fall through and begin a
  cast with no target, whose cast line rendered `{actee}` empty.
- **`SendCounterTrio(room, res, countered, counteredUserId)`**: the one counter
  dispatch, used by `DispatchCounterMessages` and `hooks.fireSpellCounterTier`.
  It goes through `messaging.SendTrio`, so a counter in the dark names nobody.
- **`FireCounterTaunt(room, shape, counterer, countered, countererRecipient,
  countererId, counteredRecipient, counteredId)`**: the defy answer's shared
  dispatch, used by `hooks.fireSpellCounterTier` (a defied charm), which tells
  the retort at once. Taunt's `counterTauntExit` calls the unexported
  `fireCounterTaunt`, which holds the retort in `CounterTauntResult.Send`: the
  taunt command (`usercommands.Taunt`, `mobcommands.narrateMobTaunt`) defers
  `Send`, so the retort reads below the taunt and defence lines it answers
  (#263). Refuses a `shape` whose targeting is not single, the same
  gate the swing primitive carries. Dispatches directly via
  `SendText`/`SendTextVisual`, not `messaging.SendTrio`; moving the retort onto
  the darkness seam is M4d's.
- **`RetargetNotice(room, userId, target)`** (`retarget_notice.go`): builds
  "You turn your attention to X!" with X hidden by the reader's
  `ParticipantSight`; ok=false when target no longer resolves. Shared by
  `hooks`'s two round-driver retarget sites and `mobcommands`'s
  mob-departure retarget, since neither package is importable from the
  other but both import `actions`.

## Raise corpse gate (`cast_raise_corpse.go`, #282)

A raise spell (`SummonRequiresCorpse`) needs a usable corpse. The one gate
both raise sites run is `FindRaiseCorpse(room, caster, spellInfo, spellRest)`,
returning the corpse's index in `room.Corpses` and its pool, or -1 and the
refusal line. The match follows the caster's sight as `rooms.FindCorpseIndex`
does (#587): below clear sight a named raise gets the plain no-match line,
and only the generic word ("corpse", "2.remains") reaches a corpse; a nil
caster reads as clear sight. The id form a touch button sends,
`corpse!<serial>` (plan 3e P15), names one corpse at every sight through
`FindCorpseIndex`, and `SelectRaiseCorpse` then runs on that corpse alone, so
every rule still applies; a serial not here gets the no-match line. It changes nothing; the caller removes the corpse only once
every other gate has passed. `usercommands.Cast` runs it at cast start and
`hooks.resolveCompanionSummon` at resolution (the backstop for a corpse that
went away mid-channel). Both run it BEFORE the companion-count and reservation
gates, and resolution also before consuming the component: selection spends
nothing, so a player at the ceiling with no usable corpse hears about the
corpse, not about reserve they would free up only to fail again.

- `ParseRaiseTarget(spellRest)`: "corpse", "2.corpse", "corpse#2" match by
  index; any other word is the name filter with its index stripped
  ("2.goblin" filters on "goblin").
- `SelectRaiseCorpse(corpses, nameFilter, targetIndex, minPool)`: the
  targetIndex-th valid mob corpse; on none, the most actionable
  `RaiseSkipReason` among name-matching near misses (`RaiseHasLoot` over
  `RaiseTooWeak` over `RaiseWasCharmed` over `RaiseNoMatch`). Player corpses
  and prunable remains never count. A corpse scores by `StatPoolTotal`, the
  number `assess` reports.
- `RaiseCorpseRefusal(reason, nameFilter)`: the `refusal.Remains*` /
  `refusal.NoRemains*` line, sent on `CategoryRefusal` by both sites.

## Rhetoric gates (`combat_rally.go`, `combat_warcry.go`, #779 plan 3e)

`RallyActive(char)` and `WarcryActive(char)` report whether the shout's own
condition (`conditions.ConditionIdRally`, `conditions.ConditionIdWarcry`) is already on the
character: `ExecuteRally` / `ExecuteWarcry` refuse another while it holds,
`CommandIsReady` reads them, and the touch deck's Cast > Rhetoric greys the
move while it holds (owner ruling 2026-12-05; it hid it before). One rule,
three readers.

## Cast hazard (`cast_risk.go`, #779 M8)

`CastAtRisk(char)` is the one hazard rule: true when the position and control
role the casting round reads (`posState`, `ctrlState` in `processFoldRound`)
give `position.PositionDisruptionDmgEquiv` above zero. Standing is false;
sitting, prone, supine and any held grapple position are true. A nil
character or a character with no position machine is false. The touch deck's
hazard stripes read it, so they cannot drift from the round's own roll.

## Skill Actions

### Consider

**Function:** `Consider(actor, target) ConsiderResult`

Reads a fight from `actor`'s side (#301): `ReadFight` (fight_read.go)
classifies `combat.PredictFight` into a `Verdict` and two `Pace`s.
- Returns `ConsiderResult`: `Read FightRead`, `Quality ReadQuality`,
  `OnCooldown`, `TargetName`, `TargetIsPlayer`.
- **Player:** claims the shared special-move cooldown (`ClaimSpecialMove`;
  refused with the standard recover line when it is running), then rolls
  Perception + Search x `SkillWeight`, times `messaging.SightMult` in the
  reader's room, against Charisma + Rhetoric x `SkillWeight` through
  `considerContest` (an alias of `combat.RunContest` tests pin). The roll sets
  `ReadClear` / `ReadFair` / `ReadMuddy`; a muddy read slides a middle verdict
  toward barely (`muddySlide`), and its pace line is the fixed hedge
  `muddyPaceText` (via `paceLineFor`) instead of the exact paces.
- **`fight_read.go`:** `Verdict` (eight values; `Lethal()` and `Danger()`),
  `Pace` (moments, short, long, age, never, cut by `paceFor` from the
  `ConsiderPace*` knobs), `ReadQuality` (`ReadNone` for a read with no
  roll, then clear, fair, muddy), `FightRead` (verdict, both paces and the
  `combat.FightPrediction`), `ReadFight(you, them)` (the roll-free read),
  `classifyFight` and `FightReadPlain` (untagged verdict then pace words
  for the AI companion). Band order in `classifyFight` matters: untouched
  first (a target that cannot hurt you is never hopeless), then stalemate
  (both paces an age, so a slow pillow-hitter is not zero chance), then
  hopeless (their dent too small), then scratches, hurt, barely, likely
  lose, lose badly by `Cost`. `muddySlide` only moves scratches, hurt,
  likely lose and lose badly one step toward barely. `readQualityFor`
  turns the roll into clear, fair or muddy with `ConsiderClearReadZ`.
- **Progression:** `actor.AwardResolved(won, CandidateFor("search"))`, only
  behind the cooldown claim (`consider_no_progression_test.go`).
- **Messaging:** opener, verdict line and pace line to a player. A mob actor
  (including the AI companion, which words the read with `FightReadPlain`)
  gets the bare `ReadFight`: no roll, no cooldown, no training, no text.

---

## Skullduggery Actions (chunk 2.7)

### Sneak

**Function:** `Sneak(actor) SneakResult`

Attempts to transition the actor from Visible through Concealing to Hidden
after an opposed roll against every eligible observer in the room. A player
actor excludes themself and its `alliesOf` side (party members and its own
charmed mobs and companions, so your own pet never notices you); a mob excludes
itself.

- **Readiness and admission:** Already-Hidden, combat, activity, awareness,
  and room checks are read-only and run before cost admission. A valid attempt
  commits `ActionSneak` against Stamina using `SneakBaseStaminaCost`,
  Skullduggery's inverse-skill multiplier, physical encumbrance, and
  full-or-refuse policy. Only a paid admission may call
  `TransitionToConcealing` or roll observers.
- **Structured result:** `SneakResult.Cost` is the
  `characters.CostCommitResult` from admission. `CostRefused` means no
  awareness, cooldown, round, contest, or progression mutation occurred.
  `AlreadyHidden` and `InCombat` are pre-admission outcomes and therefore have
  a zero-value cost result.
- **Roll:** The sneaker uses `CalcSneakScore`: `Character.HideBaseScore()`
  (effective Dexterity plus Skullduggery x `SkillWeight`, or while Empathic
  Shroud hides the actor the shroud's score in their place, #444) plus stealth
  bonuses, modified by light conditions per observer. The same score is every
  opposed roll against a hider: the 11 `CalcSneakScoreVsObserver` sites.
  Each observer uses effective Perception plus the Search skill multiplier,
  priced by `sneakObserverScore`: by sight (`CalcDetectionScore`) when it
  makes out anything, by ear (`CalcHearingScore`, `Balance.SneakHearingMult`,
  skipped for the superhearing flag) when it sees nothing (#333, owner
  2026-10-08). A sneaking arrival (`sneakerSpotted`) prices observers the same
  way. Resolution flows through `combat.RunContest`.
- **Success/failure:** Success resolves Concealing to Hidden, queues the Hidden
  condition mirror, sets the `sneaking` misc key, and returns `Success`. The first
  observer who wins resolves the actor back to Visible and populates
  `SpottedBy` (the observer's character, not a name). The observer's notice
  (`sneakNoticeLine`) names the sneaker only as far as the observer sees, and
  says only "You hear someone trying to move quietly." when it sees nothing;
  the sneaker's line (`SpottedLine`) names the spotter only as far as the
  sneaker sees (#215). `RollHappened` distinguishes a contested attempt from
  an empty-room success.
- **Under a shroud (#444):** an actor the shroud hides is `AlreadyHidden`
  unless their `SneakBaseScore()` beats the shroud's score; then the sneak pays
  the normal admission and takes the hide over with
  `Character.SneakOverShroud()` (record 31 dropped without its end line,
  record 9 added, no reveal, no roll) and returns `Success` with
  `ReplacedShroud` and `RollHappened` false.
- **Player wrapper ownership:** The user command owns the skill gate, busy and
  prior-failure-cooldown messages, stamina-refusal text, and player-facing
  success/failure text. It checks the prior failure cooldown with read-only
  `CooldownReady`; only a spotted paid attempt may apply
  `SneakFailCooldown`, and an absent/zero value remains disabled. Player
  Skullduggery progression runs only when `RollHappened` is true and only after
  paid resolution. A `ReplacedShroud` result reads "You let the shroud fall
  away and slip into the shadows on your own." and awards nothing.
- **Mob wrapper ownership:** The mob command renders no refusal text and has no
  player failure cooldown. It returns immediately on `CostRefused`; a paid
  attempt awards Skullduggery through `AwardResolved` win or lose, except a
  `ReplacedShroud` takeover, which ran no contest.
- **`MobIsSneaking(mob *mobs.Mob) bool`** (`sneak.go`) is the one derivation of
  a mob's sneaking state: `IsHidden()` (the Awareness-backed condition), or
  the `sneaking` misc-data flag set while not yet hidden (`Sneak` sets it
  synchronously, ahead of the hidden condition's event landing). Walking
  (`mobcommands.Go`, both its ordinary exit step and its forced
  `go <roomId>` path used by `callforhelp`) and a successful flee
  (`hooks.handleMobFlee`) all call this rather than re-deriving it, so they
  cannot drift the way flee once did by checking only `IsHidden()`.

### Steal

**Function:** `Steal(actor, opts) StealResult`

Pickpockets a target mob or player, or robs an item from a room container.

**Three paths:**

1. **Mob pickpocket** (`opts.TargetMobInstanceId` set; `stealFromMob`):
   - Refused for any companion (charmed, the thief's own included, or bonded to
     the AI companion: "X is someone's companion. You can't steal from them.",
     reason `companion`), then for non-combatant or player-attack-immune mobs
     (`mobs.CheckPlayerHarm`), and below `Balance.StealMinRank`.
   - One contest (`combat.RunContest`): the thief's Dexterity +
     skullduggery x SkillWeight (+ StealHiddenBonus when hidden) against
     `stealVictimScore` (the mob's Perception + skullduggery x
     SkillWeight). Skullduggery is awarded won or lost: for a mob thief on
     the roll, for a player at the reveal (`resolve`), since a skill-up line
     at the roll would give the outcome away, and a chance lost trains
     nothing. A player already in a pickpocket's pause starts no other
     (`pocketPending`: "Your hand is still in someone's pocket.").
   - `takeFromMob` reads the acquire seam's answer for the stolen item. One
     too heavy to carry falls in the thief's room, the line names it "too
     much to carry: it falls at your feet", and the thief's `item_gain` (so
     a `reason: steal` quest step) is not raised (`ec613d49c`, #375 phase 7).
   - A MOB thief's outcome is at once. A PLAYER's is held back for a pause
     (`steal_pocket.go`, `startPocketAttempt`): "You attempt to pick X's
     pocket...", then after `PocketDelay` (StealPocketSeconds at Dexterity 100,
     scaled by 100/Dexterity, kept between StealPocketMinSeconds and
     StealPocketMaxSeconds) the outcome is revealed under the mud lock
     (`resolve`). `StealResult.Pending` is set meanwhile. A FAILED roll is
     caught however the pause ends (owner ruling 2026-09-29; `caught`): with
     the thief and the mark both still in the theft room, `caughtByMob` as
     below; otherwise, or offline, the mark cries thief in its own room and
     `theftCrime` records the crime against the thief in the theft room, away
     mode (through the `pocketCrime` seam). The mark reveals and attacks
     only when it and the thief have both left the theft room and are
     together again (`markAttacksThief`); the bystanders there witness
     nothing. An online thief is told and trained on the loss. A mark that
     is gone or dead catches nobody. A SUCCESSFUL roll whose thief has left the room, gone offline, started
     fighting or come under attack by then, or whose mark has moved, died or
     gone, loses the chance ("You lose your chance at X's pocket."): nothing
     taken, nothing trained.
   - Success (`takeFromMob`): 75 to 100% of the mob's gold, one random item,
     and, for a player, a bauble: the one the mark carries
     (`carriedBauble`), or, when it carries none,
     BaublePickpocketChancePct (50) of the time a new one, its tier from
     the richer pickpocket weights (`baubles.PickPocketTier`), named during the
     pause (`baubles.Generate` at the attempt, `SourcePickpocket`, `Victim`
     the mark's authored name, never for anyone's companion or former
     companion, whose name a player may have chosen: `pocketBaubleAllowed`,
     `EverCharmed`). A naming not back when the pause ends is waited
     for up to BaublePickpocketGraceSecs, then given up (from the
     fallback corpus). It is minted pocket-sized (`baubles.MaxWeightFor`),
     marked
     stolen (`markPocketStolen`; so is a bauble the random item happens to
     be, unless a player gave it to this mob: `baubles.Record.GivenTo`), and named in the one success line with the rest. A bauble
     named for a lost chance goes into the mark's pocket (`intoPocket`),
     for the next attempt.
   - Failure (`caughtByMob`): "X catches you in the act!", the room sees it,
     then `thiefCaught` (revealed, then `theftCrime` in the act: a sleeper
     wakes, the crime with every faction witness in the room; then the attack,
     `markAttacksThief`, which spares a thief who is dead or downed).
     Away, `theftCrime` runs in the theft's room with the mark its only witness
     (`theftWitnesses`), judged by `pocketAttempt.markSaw`, its sight of the
     theft room taken at the attempt (`markSight`, judged as
     `crimes.WitnessesInRoom` judges a witness), so a thief who carried the
     only light off before the reveal is still named, and a mark asleep at
     the attempt saw nothing and names nobody (owner ruling 2026-09-29); no
     external witness. A mark that saw clearly learns who robbed it
     (`knowledge.RecordCrimeWitnessed`, which sets `HasMet`); only the
     last-seen room and round are skipped (`knowledge.RecordMet` is not
     called). Bystanders learn nothing.
   - Every pause is tracked (`pendingPockets`); copyover and shutdown call
     `FlushPocketAttempts` under the lock before saving, which reveals each
     at once. Tests resolve in line (`runPocketAttempt`, `pocketThief`,
     `pocketBaubleRoll` are variables; `bauble_testinit_test.go`).

2. **Player pickpocket** (`opts.TargetUserId` set):
   - Rolls `actor Dexterity + Skullduggery` vs `player Perception +
     Skullduggery` (note: Perception, not Dex).
   - If win: picks a random item from player inventory.
   - **Detection roll (extra):** If the steal succeeds, rolls `actor
     Dexterity + Skullduggery` vs `player Perception + Skullduggery` again
     to determine if the player **notices**. If player notices, they receive
     "You notice someone trying to pickpocket you!" message. Theft still
     succeeds either way.
   - **Messaging:** Actor always gets silent feedback. Player gets the
     detection message only if the second roll fails.

3. **Container rob** (`opts.RoomContainerId` set):
   - No opposed roll. Opens the container and removes an item.
   - A locked container is refused before its contents are looked at
     (`stealFromContainer`: Reason `locked`, "The <container> is locked."), the
     gate `get`, `put` and `look` apply. Nothing is spent or armed.
   - Always succeeds if the container is unlocked and has items.
   - Returns item ID.

**Progression:** Triggers `actor.OnStatUse("dexterity")` and
`actor.OnSkillUse("skullduggery")`.

**Cooldown:** One key, `skullduggery:steal` (`skullduggeryCooldownKey`),
shared with Plant, lasting `StealCooldown` real seconds (60 shipped, 15
rounds at `RoundSeconds: 4`). Steal only CHECKS it (`CooldownReady`); it is
armed by the attempt itself. `newTheftAttempt` builds the thief's side once
(`theftAttempt`: rank, score, cooldown period; the score's base is
`Character.HideBaseScore()`, Dexterity + Skullduggery x SkillWeight, or the
shroud's score while Empathic Shroud hides the thief, #444, owner
2026-10-09; rank stays the Skullduggery rank that gates the attempt) and
each path reads the score
through `theftAttempt.score()` immediately before its contest, which arms the
cooldown as it hands the score over. So every refusal (no target, target
gone, a companion, an immune mob, rank below `StealMinRank`, a locked or empty
container, too heavy to lift) leaves the cooldown unarmed, and no contest runs without
arming it. Before 2026-09-30 it was armed ahead of every refusal, so a fresh
character (rank 1) was refused on the first try and then locked out.

**Result struct:** `StealResult` (`Succeeded`, `Detected`, `StoleGold`,
`StoleItemId`, `StoleItemName`, `DefenderName`, `OnCooldown`, `Reason`,
`Pending`); read `steal.go` for the field comments.

### Plant

**Function:** `Plant(actor, opts) PlantResult`

Slips an item from the actor's backpack onto a target mob or into a room
container.

**Two paths:**

1. **Plant on mob** (`opts.TargetMobId` set):
   - Rolls `actor Dexterity + Skullduggery` vs `mob Dexterity +
     Skullduggery`.
   - If win: removes item from actor backpack, adds to mob inventory.
   - If fail: item stays with actor, plant fails.
   - **Messaging:** Actor gets success/failure feedback. Mob (if aware) may
     receive a discovery message on next interaction (not immediate).

2. **Plant in container** (`opts.RoomContainerId` set):
   - No opposed roll. Removes item from actor backpack, adds to container
     inventory.
   - A locked container is refused (`plantInContainer`: Reason `locked`, "The
     <container> is locked."), the gate `put` applies and `stealFromContainer`
     shares.
   - Always succeeds if the container exists and is unlocked.

**Item lookup:** `opts.ItemTag` is a space-separated noun (e.g., "copper
coin"). The function searches actor backpack for a matching item by display
name / simple name.

**Progression:** Triggers `actor.OnStatUse("dexterity")` and
`actor.OnSkillUse("skullduggery")`.

**Cooldown:** Steal's (`skullduggery:steal`, `StealCooldown` real seconds),
checked up front and armed only by the attempt, through the same
`theftAttempt.score()`: a missing target or container spends nothing. An
unwatched container plant is an uncontested attempt and does arm it.

**Result struct:** `PlantResult` (`Succeeded`, `Detected`, `PlantedItemId`,
`DefenderName`, `OnCooldown`, `Reason`); read `plant.go` for the field
comments.

### Defuse

**Function:** `Defuse(actor, opts) DefuseResult`

**Rank gate:** Skullduggery rank `DefuseMinRank` (3) or more; the touch
deck's Open level reads the same constant (plan 3a-2 B22), and
`FindDisarmKit(char) (items.Item, bool)`, defuse's own kit test, as its Defuse
gate.

Disarms a trap on a room container or exit. Optionally consumes a disarm kit
from the actor's backpack if `opts.UseKit` is true.

**Two paths:**

1. **Container trap** (`opts.ContainerId` set):
   - Finds the container, rolls opposed check: `actor Dexterity +
     Skullduggery` vs `container.TrapDifficulty`.
   - If win: removes the trap (sets `TrapId = 0`). Container is now safe.
   - If fail: actor takes damage (trap detonates). `actor.ApplyHealthChange(-damage)`.

2. **Exit trap** (`opts.ExitName` and `opts.Direction` set):
   - Finds the exit, rolls opposed check: same formula as containers.
   - On success: trap removed.
   - On fail: actor takes damage.

**Disarm kit consumption:** If `opts.UseKit` is true, the function searches
the actor's backpack for an item tagged "disarm kit" and consumes it on
success only. If no kit found, the action proceeds without it.

**Progression:** Triggers `actor.OnStatUse("dexterity")` and
`actor.OnSkillUse("skullduggery")`.

**Cooldown:** No cooldown (can defuse multiple traps per turn).

**Result struct:**
```go
type DefuseResult struct {
	Success          bool
	Message          string
	TrapDetonated    bool  // true if failed and trap triggered
	DamageDealt      int
}
```

### Scan

**Function:** `Scan(actor, opts) ScanResult`

Sweeps the rooms one step away for occupants (`scan.go`).

**Mechanics:**
- **No sight here (owner ruling 2026-11-26, #781):** a scanner whose own
  room `ResolveLook(actor, "")` reads as `LookTooDark` or `LookBlind` scans
  nothing and names no exit, as look names none: a player reads
  `NoSightLine`, a mob gets no sightings. Infravision is sight here, so a
  heat-sensing scanner in an unlit room still senses through (O6).
- **Adjacent rooms:** one `ScanSighting` per exit in `room.Exits` the
  scanner knows (`Room.ExitKnownTo`: a secret exit once found) whose room
  loads.
- **Locked exits (#427, owner ruling 2026-10-07):** a locked door blocks
  scan as it blocks look, by sight and by heat. The sighting stays, with
  `Locked` true and `Mobs` / `Players` empty, so a mob caller (the
  `try_scan` btree action) gets nobody behind it.
- **Structured result (#251):** follows the scanner's sight.
  `scanReach(viewer, here, next)` is the one reach rule: the scanner's
  `ParticipantSight` in the next room when they see out of this one
  (`SeesThroughExit`), shapes by heat when only `SensesHeatThroughExit`
  reaches, else `SightNone`. At anything but `SightNone`, `Mobs` and
  `Players` are `listedOccupants` (the roster's rule: no hidden creature the
  scanner does not `Perceives`, no stale listing). A shape counts, so a scout
  mob acts on a figure (lighting 5d ruling D8); names stay in the struct and
  the player text hides them below clear sight.
- **UserActor behavior:** prints `You scan the surrounding area...` then
  one line per exit, rendered from the structured sighting at the same
  `scanReach` (see the look section above): names with faces,
  `messaging.UnseenFigure` per creature with shapes or heat, `too dark to
  make anything out` with neither. A locked exit reads `north: the exit is
  locked` when light or heat would reach through it, and too dark
  otherwise, as `ResolveLook` answers.
- **Layout (plan 3b-3):** `scanEntryText` lays out each exit's line as units
  (the direction, `(Room Title):`, each name with its comma, the prose's
  words) packed by `messaging.PackUnits` at indent 2, continuing at 4, to
  `users.RedrawnFormWidth` of the scanner's wrap width: the drawn 80
  redesign (a line of names ran past 80), 42 or 30. A line that fits is the
  line master drew. The names are passed as `PackUnits` names, so a legacy
  player name wider than the line runs past it whole (ruling 8) instead of
  breaking at the edge. `scan_screen_test.go` holds it to the drawings
  (`testdata/drawings_3b3/`).
- **MobActor behavior:** silent (`SendText` is a no-op).
- **Hostile-only mode:** `opts.HostileOnly` is not applied by `Scan`; the
  caller filters.

**Progression:** No stat/skill use triggered.

**Cooldown:** No cooldown.

**Result struct:**
```go
type ScanSighting struct {
	ExitName  string
	RoomId    int
	RoomTitle string
	Locked    bool // locked exit: Mobs and Players stay empty
	Mobs      []ScanEntity
	Players   []ScanEntity
}

type ScanResult struct {
	Sightings []ScanSighting
}
```

### Search

**Function:** `Search(actor, opts) SearchResult`

Three-tier discovery system: exits, stashed/hidden objects, and nouns.

**Mechanics:**
- **Tier 1 (Exits):** Lists all room exits (always succeeds for UserActor).
- **Tier 2 (Stashed items):** Searches containers and ground for hidden items.
- **Tier 3 (Hidden entities):** Detects hidden mobs/players in the room.
  Promoted to `ctx.SoftTarget` if hostile.
- **Ignores non-hostile Tier-3 hits:** If a hidden entity is not hostile,
  it is not set as SoftTarget.
- **UserActor behavior:** Renders progressive search feedback (what tiers
  were discovered, what was found).
- **MobActor behavior:** Silent; just seeds SoftTarget if hostile found.

**Messaging:** UserActor receives discovery feedback per tier. MobActor silent.

**Ending hiding:** a player's find ends each found creature's hiding for
everyone (`revealSpotted`), the way a spotted occupant's hiding ends on room
entry in `usercommands/go.go`. A player hider is told, by name only if they can
see the searcher. A mob's find ends nothing (slice F).

**Progression:** No stat/skill use triggered.

**Cooldown:** Claims the shared special-move cooldown (`ClaimSpecialMove`,
  `Balance.SpecialMoveCooldown`), players and mobs alike (#375 phase 3a).

**Baubles (`search_bauble.go`, docs/baubles Phases 3, 4 and 5b).** After every
contested tier, a PLAYER's search takes a bauble roll (`baubles.RollFind`): a
chance set by the room's biome (`BaubleBiomeChancePct`: buildings 5%, streets
2 to 2.5%, wilderness 0.25%) and raised by the searcher's search skill
(`BaubleSkillFactor`, up to `BaubleSkillMaxBonus`), rationed to
`BaubleRollsPerWindow` rolls per room per `BaubleWindowMinutes` of real time.
Both bauble rolls pass `SightPenalty: 1 - messaging.SightMult(char, room)`; the
sight guard in `internal/guards` watches `baubles.RollFind` and `actions.searchBaubleRoll`. A
find is NOT handed over on the spot: the player is told they are working
something loose, `SearchResult.
BaubleFound` is set, and `StartBaubleFind` hands a `BaubleDelivery` to a
goroutine. That goroutine names it with `baubles.Generate` (the model, or the
fallback corpus) WITHOUT the mud lock, waits out the rest of
`BaubleRevealSeconds`, then takes `util.LockMud()` once to `Mint` and deliver
(`deliver`): if the room it was found in is a household NOW (`HouseholdResident`:
indoors, a resident about), or the find was rolled as a household's
(`BaubleDelivery.Household`, asked at the search by `householdFind`, which
gives it the richer household tier weights through
`baubles.FindOpts.Household`; it stays the household's even if they have
stepped out by the delivery, so a richer find always has to be stolen), it
stays there, on the feature searched
(`BaubleDelivery.Spot`, "on the bookshelf"), owned by the household
(`items.Item.LeaveBaubleAt`, `baubles.MarkHousehold`); otherwise into the pack,
at the finder's feet if they cannot carry it, or onto the floor where it was
found if they logged off meanwhile. Anything left lying carries its spot and
the time (`baubleNow`) and vanishes after `BaubleUntakenHours` (rooms'
untaken sweep). Where it goes is settled BEFORE it is minted: a finder
offline, from a room that can no longer be loaded, gets nothing minted, so
no catalog record exists for a find that is nowhere.

Every delivery is tracked from start to finish (`pendingFind`,
`PendingBaubleDeliveries`): `startBaubleDelivery` tracks it before its
goroutine exists, so a copyover in the same pass of the game loop still
finds it. `FlushBaubleDeliveries`, called under the mud
lock by `triggerCopyover` (copyover.go) and the shutdown path (world.go)
before rooms and players are saved, finishes each one still on its way:
named if its naming came back, otherwise the corpus fallback it would have
been (`baubles.FallbackFor`). It cancels the naming, and the goroutine,
which needs the lock the flush holds, finds it delivered (`claim`) and
stands down. So a player told
"Something glints..." never loses the find to a copyover. Rules:

- Mobs never roll. Instance/ephemeral rooms, banks, storage and character
  rooms never roll (`baubleRoomAllowed`); excluded zones are the baubles
  package's check.
- The roll never sets `rolledAgainstSomething`, so offering a roll does not
  make a room a progression candidate, and a roll that finds nothing awards
  nothing.
- A FIND trains search (owner ruling, Phase 5b): `awardSearch` pays the one
  award as a win when `BaubleFound` is set, even in a room with no contest,
  and a find alongside lost contests makes the award a win. `BaubleFound` is
  in `FoundAnything()` (no "You find nothing of interest." after a find) but
  not in `foundByContest()`, which only reports the contested tiers.
- In this package's tests the default roll never finds
  (`bauble_testinit_test.go`); bauble tests stub it.
- A spent window, an excluded room and a failed roll are silent and identical.
- The minimum wait applies to corpus and generic finds too, so the timing
  never tells a player whether the model named their find.
- `BaubleRequest` copies AUTHORED room text only (title, description, noun
  keys), never signs or anything a player typed.
- `searchBaubleRoll`, `startBaubleDelivery`, `findBaubleRecipient` and
  `findBaubleRoom` are variables so tests run delivery in line.
- `BaublePlace(room)` is the room as the catalog records it. `StartBaubleFind`
  is also what the admin `bauble spawn` command uses. `bauble_admin.go` holds
  `BaubleRequestForRecord` (the request that would name a record now, for
  `bauble prompt` and `bauble regen`) and `RegenerateBauble` (model call off
  the lock, `baubles.ApplyRegenerated` under it, the admin told either way;
  `runBaubleJob` and `tellBaubleAdmin` are variables for tests).
  `BaubleRequestForRecord` omits a `PlayerKey` record's name. The find
  lines (`BaubleDelivery.deliver`) and the pickpocket success line
  (`takeFromMob`) name a bauble as their one reader sees it
  (`items.Item.DisplayNameFor`), so a finder reads their own finder-only
  bauble; everywhere else it is "Trinket".

**Targeted search (`search_feature.go`).** `SearchOptions.Feature` is what a
player typed after `search`. Empty searches the room as above. Otherwise,
BEFORE the cooldown, `FindSearchFeature` resolves it (leading articles and prepositions dropped, so
`search under the table` works) through look's own resolver,
`rooms.Room.FindLookNoun` (3n): a room noun or a hidden noun THIS character
has discovered named in full, then a word of a room noun (aliases and
plurals included), then a found hidden noun by part; then a container they
can see. So `search X` reaches what `look X` reaches. The plain search walks
the hidden nouns in `Room.HiddenNounKeys` order (the old `sortedHiddenNouns`
is gone) and checks a find with `Room.HiddenNounKnownTo`. No match sets `SearchResult.FeatureNotFound` and the
search runs as a plain room search, as `search <anything>` always did. A
searcher whose sight here is `messaging.SightNone` (lighting plan 5c, the
test `look` refuses on) names no feature at all: what they typed is treated
exactly as a miss, so the reply cannot confirm the feature exists. At shapes
a feature is still named, as `look <noun>` still describes one. A match is a FULL
room search ("You search the X and snoop around for a bit..."): every
contested tier runs exactly as for a plain `search`, so a quest that expects
`search shelf` (or any room noun) to turn up its hidden item still works. Only
the bauble roll differs: the feature's own roll (`searchFeatureForBauble`),
never from the room's window. The hourly limit is for BAUBLES only: a feature
whose bauble roll was taken in the last `BaubleFeatureWindowMinutes` (60,
`baubles.FeatureSearchable`, claimed by `baubles.ClaimFeatureSearch`) is still
searched in full, and the room's ordinary roll is offered instead
(`SearchResult.FeatureSearched` records that). Nothing is refused, so the
limit never locks a player out of a quest item. On a find the request names the feature
(`GenRequest.Container`), carries its authored description
(`ContainerDescription`), and `SearchFeature.Spot()` ("on the bookshelf",
"beside the chest" for a container) is where it lies if left in the room.
Every search line names a noun or hidden noun by `rooms.NounWithThe` (the
one "the" rule, owner 2026-12-08): `SearchFeature.Named()` and `NamedLit()`
for the feature ("on Elgar's grave", "is searching the old well"), and
`rooms.NounWithTheLit` in the plain search's find and spot lines; a
container keeps "the " and its name.
Rules:

- Anti-oracle: an undiscovered hidden noun or container never matches, so it
  gets the same reply as a word that means nothing; a miss and an excluded
  room both read "You find nothing of interest.". That a feature was searched
  in the last hour is never said: the reply is the same either way.
- Progression: as for a room search (`awardSearch`).
- Players only; a mob's `Feature` is ignored and it searches the room.
- `SearchResult.Feature` is the room's canonical name for what was searched.
  `SearchFeature.WindowName()` (lower case) is the window key, so a noun and
  a container of the same name share one window, and an alias shares its
  noun's. `RoomSearchFeatures(room)` lists every feature, hidden ones
  included, for the admin `bauble window` view.

**Search split and cooldown (`search.go`, #375 phase 3a).** `Search` claims
the shared special-move cooldown (`ClaimSpecialMove`) for players and mobs
alike, after the feature is resolved and before any roll; a refused claim
sets `SearchResult.OnCooldown`. The body is two functions over one roll
helper (`searchRoll`): `searchWholeRoom` rolls every hidden candidate at
`Balance.SearchRoomHiddenDifficulty` (hidden nouns and quest search spots,
the harder, less sure road), and `searchFeatureSecrets` rolls only the
secrets tucked into the named feature (`HiddenNoun.On`) at the easier
`Balance.SearchFeatureHiddenDifficulty`. `SearchResult.QuestFeaturesFound`
lists the quest search spots a whole-room search turned up. After the roll,
`usercommands/skill.search.go` raises `search_at` for the feature typed.

**Quest gates on movement (`quest_gate.go`, #588).** `QuestGateRefuses(user,
room, destRoom)` notifies the engine's `room_gate` trigger and reports
whether it handled (refused) the step; it runs the trigger's actions, so it
is for a real step. `QuestGateBlocks` asks the same question without running
anything (the engine's `WouldFire` dry run). Flee uses `QuestGateBlocks` as
the `keep` of `Room.GetRandomExitWhere`, so a fleeing player never picks an
exit a quest has closed; with no ungated exit the flee fails like an
all-locked room. A fleeing mob holds no tokens, so `RoomGateGuards` closes any
room a gate guards to its flee, whatever the gate's conditions.

**Buying limit (`buy_limit.go`, owner ruling 2026-11-04).** One character may buy at
most `Balance.BloomDealerWafersPerDay` Bloom Wafers within a rolling
`Balance.BloomDealerWindowHours` real hours, from any seller. Both purchase paths ask
`refuseIfBuyLimited` before anything moves; `postSuccessBookkeeping` records each unit
as one saved `Character.Timers` entry (`recordLimitedBuy`). The rule reads the item, so
a second dealer would not double it, and the seller says the refusal. A companion's
purchase counts against its owner's window (`buyLimitCharacter`). `BuyLimitNote` is
the line `list` adds for a viewer at the limit, because the list keeps showing stock.

**Stolen baubles after the theft (`stolen_bauble.go`, docs/baubles Phase 6c).**
Selling is `sell_bauble.go`'s (above); storage (`usercommands/storage.go`,
`storageRefusesStolen`) and the auction house (`modules/auctions`,
`auctionRefusesStolen`) refuse a hot bauble. This file is the owner's side:

- `RecognizeStolenBaubles(roomId, userId, mobInstanceId)`, called by the
  `RoomChange` listener (`hooks/RoomChange_StolenBaubleRecognition.go`): a
  player's move looks at that player's hot baubles; a mob's move lets that
  mob look. `isBaubleOwner`: the mob template it was lifted from
  (`StolenFromMob`; so any instance of that template), or for a household's
  bauble taken unwatched a `householdMember` whose `HomeRoomId` is that
  house, at home. The owner must be awake, alive and nobody's companion
  (`canRecognize`) and still in the room, and must make out shapes
  (`messaging.CanSeeShapes`: not blind, not in the dark); seeing only
  shapes, it recognises the bauble but names nobody ("a figure", the
  witnessing tiers). Only the thief
  (`StolenByUserId`) is ever accused, so nobody can be framed and the
  recognition cannot be spent on a friend.
  `stolenRecognitionRoll` pits `stealVictimScore` (the owner's own sight
  ramp included) against `carrierScore` (`Character.HideBaseScore()`:
  Dexterity + skullduggery × SkillWeight, or the shroud's score while
  Empathic Shroud hides the carrier; plus the hidden bonus). Recognised: `MarkRecognized`, the owner
  says so, then `thiefCaught` (the `stolenCaught` seam): the crime, its
  reputation and bounty, the attack. Once per theft
  (`Record.RecognizedSinceTheft`).
- `StolenBaubleGiven(giver, m, itm)`, from `usercommands/give.go` after a
  transfer to a mob: a stolen bauble given to its owner is a return and
  cools (`MarkReturned`). Given by its thief, each of the owner's factions
  (`ownerFactions`) credits `returnShare`: the catch
  (`-CrimeRepDeltaTheft`) split into `BaubleReturnsPerCatch` parts with the
  remainder spread so that every that-many returns total exactly one catch
  (5 in thirds pays 1, 2, 2). Only reputation actually lost is earned back:
  a faction credits no more than `BaubleReturnsPerCatch` returns per open
  theft crime it holds naming the thief as the identified perpetrator
  (`identifiedTheftCatches`, the crimes log, unresolved only: a sentence
  served resolves them and restores reputation, and stale ones are
  forgotten), so a thief never caught gains nothing and stealing to return
  cannot farm reputation. Only returns credited since the oldest open catch
  count against that cap (`ReturnCredits(..., since)`, rounds compared), so
  returns made before a catch are not charged to it. A bauble earns credit
  once ever. Any other bauble a player gives a mob is marked a gift
  (`baubles.MarkGiven`).
- Seams: `stolenNow`, `recognitionRoll`, `stolenCarriers`, `stolenCaught`,
  `returnRepBump`, `ownerFactions`, `theftCatches`.

The owner's "points at" line and the household "caught trying to pocket" line
(`steal.go`) go through `SendTextVisualHidingNames` with the player's name.

**Household baubles (`household_bauble.go`).** A find in a household is left
in the room and belongs to it (`items.Item.BaubleHousehold` = the room id).
`isResident`: a person (the player species, a shopkeeper or a faction
member), awake, able to see, not `AutoAggro`, not anyone's companion.
`householdResidents` requires the room's biome to be `Indoor`.

Taking one is `steal`, never `get` (`usercommands/get.go` refuses, and `get
all` skips it, so a pickup can never start a crime by accident):
`Steal(actor, StealOptions{HouseholdItem: itm})` runs the ordinary steal
checks (`Balance.StealMinRank`, the steal cooldown, the attacker score) and then
`stealHouseholdBauble`:

- Not this room's household's: refused.
- Too heavy: refused ("overloaded"), no crime.
- `stealObserverPass`, the container theft's observer contest (shared with
  `stealFromContainer`, and the combat contest-site allowlist's entry for
  both): the most watchful player or mob in the room (`stealVictimScore`,
  the thief's party excluded) contests the thief's score; no one there, no
  contest.
  Skullduggery is awarded, won or lost.
- Unseen: taken; marked stolen (`baubles.MarkStolen`).
- Spotted by one of the household: `householdCaught` = `thiefCaught`
  (steal.go, shared with `stealFromMob`): revealed, a sleeper wakes, a crime
  against the resident's factions (rep, bounty, witnesses' knowledge), and it
  attacks unless it is a non-combatant or player-attack-immune. The bauble
  stays.
- Spotted by someone else: revealed, no crime against the household.

`findHouseholdResidents`, `householdCaught`, `householdMember` and
`baubleNow` are variables for tests.

**Selling (`sell.go`, `sell_bauble.go`).** Both record the sale's progression
through one helper, `saleProgression(seller, mob)`, the single seam the
progression guard allows for a sale.

**Result struct:**
```go
type SearchResult struct {
	Success         bool
	HiddenHostile   bool  // true if hidden entity promoted to SoftTarget
	Message         string
}
```

---

## Sit Action (#637)

`sit.go`, shared by players and mobs. Sitting is the `position.Sitting`
state, not a condition and not an emote (the old `sit` emote alias is gone,
and a guard in `actions_test.go` keeps `sit` and `rest` out of
`EmoteAliases`).

- `Sit(actor) bool` moves Standing to Sitting (`TriggerSitCommand`). It
  refuses, in order: asleep (`SitRefuseAsleep`, "You're asleep. Type 'wake'
  to wake up."; sit never wakes a sleeper, owner ruling 2026-10-19, and the
  player dispatcher's cancel-on-action wake skips sit through
  `usercommands.keepsSleep` so a player can reach this line), busy
  (`refusal.WhileBusy(actor, "sit")`, casting, crafting or salvaging, for
  players and mobs alike), already sitting
  (`SitRefuseSitting`), in combat (`refusal.WhileFighting(actor, "sit")`),
  grappled (`SitRefuseGrappled`), any other non-standing state
  (`SitRefuseOnTheFloor`). A mob's refusal is silent (its `SendText` does
  nothing). Lines: "You sit down." / "X sits down.".
- `StandFromSitting(actor) bool` stands a sitter for free
  (`TriggerStandCommand`), "You stand up." / "X stands up."; false and silent
  for anyone not sitting. Called by both `stand` commands before their
  knockdown path, by `wake <player>`, and, through `standWokenMob`, which
  `sit.go`'s `init` registers (`mobs.SetWokenSitterStander`), by
  `mobs.StandWokenSitter` for every woken seated mob: `mobs.OnSleeperWoken`,
  the schedule's morning wake and the prune pass (plan 3b-1b Task 10
  addendum B).
- `Shout` sends a player shouter's own "You shout" line itself, before it
  wakes the room, so a woken mob's stand line reads after it. A room move (walking included) stands a sitter silently
  in the rooms choke points instead (`Character.StandForMove`).
- `NarrateCombatRise(actor)` is "You leap to your feet!" / "X leaps up!",
  called by the hooks Position observer when combat stands a sitter
  (`Character.RiseForCombat`).
- A sitter's cast is not safe: `position.PositionDisruptionDmgEquiv(Sitting)`
  reads `Balance.CastDisruptionSitting` (default 9), so each fold round rolls
  concentration like any other non-standing position (owner ruling E9,
  2026-12-05; this replaces the #637 build choice that a sitter casts
  undisturbed).

The actor gets its own line; the observer line goes through `SendSeen`, so it
is sight-gated, hides the name from a reader who cannot see the actor, and is
not sent at all for a hidden actor (#274, owner R3). A hidden player who sits
or stands also gets `HiddenPostureNote` ("No one sees it; you are hidden.");
the combat leap sends no note.

## Menu follow pull (`menu_follow.go`, #375 phase 0)

`BreakOffMenuToFollow(follower *users.UserRecord, leader *characters.Character,
leaderUserId int, room *rooms.Room)` closes the follower's game menu or
non-modal prompt (`UserRecord.CloseMenuForFollow`) because a leader is pulling
them away, and does nothing when nothing was open. Call it before queuing the
follower's step. It then speaks the three `menu.FollowLines`: to the follower,
to the leader (when a player), and to the room left behind. Each reader sees
it through the sight rules: names are hidden with `messaging.HideNames` per
`room.DepartureSight` for the follower and the leader, and the room line goes
out with `room.SendTextVisualToSnapshot(room.DepartureSnapshot(leader), ...)`,
so every reader is judged with the leader's own carried light counted (a mover
is seen by their own light on the way out). Callers: `internal/follow`
(`follow.FollowUser` for `follow <name>`, and `stepFollower` for party and
`follow` steps).

## Sleep Action (chunk 3.3)

### Sleep

**Function:** `Sleep(actor, opts) SleepResult`

Applies condition 15 (Sleeping) to the actor. Combat-gated: fails if the
actor is currently in combat (`Aggro != nil`). Idempotent: if the
actor already has the Sleeping condition, returns `SleepResult.AlreadyAsleep
= true` with no additional condition applied.

- **From your feet (owner 2026-12-14):** a standing actor sits first through
  `Sit` (sit's own line and room line), then falls asleep; a sitter or an
  actor on the floor sleeps where it is. Standing and busy (`IsActing`),
  sleep is refused with `refusal.WhileBusy(actor, "sleep")`.
- **Success:** Actor receives condition 15; returns `SleepResult.Success = true`.
- **Failure (combat, or standing and busy):** Returns `Success = false` with messaging.
- **Messaging:** UserActor receives a "You lie down and close your eyes."
  message; the room sees "<Actor> lies down to sleep." MobActor messaging
  goes to the room only.
- **Progression:** No stat/skill progression triggered.
- **Cooldown:** None.

**Menu interrupt (#375 phase 0):** `Sleep` adds condition 15 directly, which
bypasses `hooks.ApplyConditions`, so for a player actor it calls
`UserRecord.CheckMenuInterrupts()` itself after the add. An open game menu
closes with "as you fall asleep".

Entry points that call `Sleep`:
- `usercommands/sleep.go` — player `sleep` command
- `mobcommands/sleep.go` — mob `sleep` command
- `hooks/NewRound_IdleMobs_schedule.go` — schedule executor for
  `activity: sleeping` segments

**Result struct:**
```go
type SleepResult struct {
    Success       bool
    AlreadyAsleep bool
    Message       string
}
```

---

## Foraging & Salvage Actions (chunk 2.9)

### Forage

**Function:** `Forage(actor, opts) ForageResult`

Single forage attempt in the current room's biome. Gated by zone gathering
enablement, biome availability, and shared cooldown.

**Mechanics:**
- **Zone gathering gate (CE-M1 / CE-M3):** Reads `rooms.GetZoneConfig(room.Zone)`.
  Requires `zc != nil && zc.Gathering != nil && zc.Gathering.Enabled && zc.Gathering.MaxTier > 0`;
  otherwise sends the player refusal and returns `Reason: "zone gathering disabled"`
  BEFORE consuming the `"forage"` cooldown.
- **Biome check:** `ForageableBiome(room)` returns `false` when
  `zc == nil || zc.Gathering == nil || !zc.Gathering.Enabled || zc.Gathering.MaxTier <= 0`,
  and otherwise checks `forager.ForageBiomeDifficulty(biome, zc.Gathering.AllowInterior)`;
  the touch deck's Forage button reads the same function (plan 3a-2 B19).
  Returns `Reason: "wrong biome"` otherwise.
- **Cooldown:** Shares the `forage` key (6 rounds).
- **Zone-configured pool:** Projects `buildZoneGatherInput`
  (`forager.ZoneGatherInput` from `ZoneGatheringConfig` including `AllowInterior`,
  `forager.ProjectCatalogSpecs(items.GetAllItemSpecsMap())`, and balance weights
  `GatherTierRarityBase`, `GatherSharedMaterialWeight`,
  `GatherSpecificMaterialWeight`) plus `Weather` uniformly for both
  players and NPCs.
- **Item discovery:** On success, creates the rolled item, stamps CE-3
  `MaterialQuality` when `MaterialTier > 0`, and acquires it via
  `acquire.AcquireOrDrop`.
- **Progression:** Calls `actor.AwardResolved(coreResult.Found, char.CandidateFor(string(skills.Search)))`
  once per resolved roll.

**Result struct:**
```go
type ForageResult struct {
	Found        bool
	ItemId       int
	ItemName     string
	Reason       string
	OnCooldown   bool
	RollHappened bool
}
```

### Salvage

**Function:** `Salvage(actor, opts) SalvageResult`

Single-tick salvage attempt (`salvage.go`). Modes: `opts.TargetCorpse` targets
a corpse in the room; `opts.TargetItemUuid` targets a carried item across
`Items`, `PotionItems`, and `ComponentItems`.

**Mechanics:**
- **Corpse mode** (`opts.TargetCorpse`): Scans room for an eligible mob corpse
  (`TargetCorpseSerial` or `TargetCorpseMobId` + `TargetCorpseRoundCreated`, or
  first eligible for mobs). Rolls returns via `rollCorpseSalvageFn`
  (`crafting.RollSalvageReturnsWithMargins`), removes the corpse, awards
  `skills.Salvage` once via `actor.AwardResolved`, and stores recovered
  materials with margin-derived `MaterialQuality` via `storeCorpseRecovered`.
- **Item mode** (`opts.TargetItemUuid`):
  1. `IsQuestGiven()` guard runs first: destroys quest gear with 0 recovery,
     no roll, and no skill award.
  2. `opts.SpoiledPotion` runs next: yields enchanting reagents via
     `crafting.EnchantSalvageYield` (including for spoiled staged potions).
  3. Staged crafted items (`crafting.IsSalvageableCraftedItem(targetItem)`)
     run `salvageCraftedItemFn` (`crafting.SalvageCraftedItem`) at
     `crafting.SalvageDifficultyForItem(targetItem)`, removing `targetItem`
     from `Items`/`PotionItems`/`ComponentItems`, calling
     `actor.AwardResolved(len(recoveredItems) > 0, ...)`, delivering each
     recovered item via `acquire.AcquireOrDrop(..., acquire.AcquireSalvage)`,
     recording `result.MaterialIds`, and narrating via `formatRecoveredNames`.
  4. Legacy `CraftedData == nil` items fall through to recipe reverse lookup
     (`crafting.RollSalvageReturns`) or `spec.SalvageReturns`
     (`crafting.RollSalvageReturnsFromSpec`).

**Result struct:**
```go
type SalvageResult struct {
	Succeeded    bool
	MaterialIds  []int
	Reason       string
	RollHappened bool
}
```

### Shadow

**Function:** `Shadow(actor, opts) ShadowResult`

Follow a quarry while hidden. Player and mob actors, player and mob quarries,
all by the same rules (player/mob parity slice 6).

- **Gates:** the actor must be hidden (`Character.IsHidden`), not in combat,
  name a target, and be off the shadow cooldown (`Balance.ShadowCooldown`
  rounds; the Go default is 0, which a cooldown rounds to one round, and
  `config.yaml` ships 5). A player quarry with Followers off that has ever
  sensed the actor refuses it, before the cooldown is spent.
- **Start:** stores the quarry (read back with `ShadowTargetOf`), sends the
  start line, runs `ShadowSenseRoll` (`Detected` reports it) and queues
  `ShadowingConditionId` (condition 87, 25 rounds). The shadow starts either
  way, unless a player quarry with Followers off senses it: that is decided
  before the condition is queued, because `Actor.AddCondition` only queues and
  the condition would land on a shadow already ended.
- **The sensed record:** a player quarry that wins a sense roll remembers the
  shadower: player ids in its MiscData (saved for good), mob instance ids in
  memory (`sensedMobs`, dropped by `ForgetSensedShadower` at the mob's death
  or when read after it is gone). `ShadowSensedBy(target, shadower)` reads it.
  Seeing a revealed shadower does not count.
- **Followers off:** `ShakeOffSensed(shadower, quarry)` ends one sensed live
  shadow through `EndShadow`; `ShakeOffSensedShadowers(quarry)` does it for
  everyone in the record. The follow engine calls them at `set followers off`,
  on each walk under it and on arrival. The quarry reads nothing.
- **Following:** the follow engine (`internal/follow/shadow.go`) moves the
  shadower after its quarry when the quarry walks out through an exit and runs
  the arrival check. This package owns no follow logic.
- **`ShadowSenseRoll(shadower, target Actor, room *rooms.Room) bool`** is the
  one shadow contest: the target's `CalcDetectionScore` (as attacker) against
  the shadower's `CalcSneakScoreVsObserver` times its `SightMult`, through
  `shadowSenseContest` (`combat.RunContest`; a test forces it with
  `SetShadowSenseContestForTest`), in `room`'s light. It awards the shadower's
  Skullduggery on both outcomes (a win when unsensed), sends a player target
  "You sense someone following close behind you." when it senses the
  shadower, shows a mob target nothing, reveals no one, and returns whether
  the target sensed. Run at the start of a shadow and on each arrival.
- **`ShadowTargetOf(c) (userId, mobInstanceId int)`** reads the quarry. The
  two misc-data keys behind it are unexported constants, and nothing outside
  this package names them (`shadow_follow_guard_test.go`).
- **`ClearShadow(c)`** drops the quarry and condition 87 with no cooldown and
  no line of its own: the stale-state guard and the mob-death cleanup.
- **`DropShadow(c) bool`** is `ClearShadow` with condition 87 discarded
  (`Character.DiscardCondition`) rather than expired, so its end line never
  prints: the logoff cleanup, which tells the shadower the quarry has
  retired instead (#275), and `EndShadow`.
- **`EndShadow(actor, reason)`** is `DropShadow` plus the cooldown plus
  `reason` to the actor, the only line it reads (#1063): `shadow stop`, the
  spotted end, lost sight and the shake-off.
- `RemoveCondition` (`ClearShadow`) only expires condition 87; it is pruned,
  and a player reads its end line, at the next turn.

**Result struct:**
```go
type ShadowResult struct {
	Succeeded  bool   // target id was stored and shadow tracking began
	Detected   bool   // target won the initial sense roll
	TargetName string // display name of the target
	OnCooldown bool   // attempt was blocked by shadow cooldown
	Reason     string // when Succeeded==false and !OnCooldown, why
}
```

### Track

**Function:** `Track(actor, opts) TrackResult`

Trail-read (passive sniffing) or active tracking on a resolved target.

**Mechanics:**
- **Trail-sniff (no-arg):** `opts.TargetNoun` empty; reads the room's trail
  data (bloodstain, scent, tracks left by previous passage). Returns success
  if a trail exists; failure if none.
- **Active track (target noun):** `opts.TargetNoun` or target from Event/Aggro;
  enters tracking mode on the target. On success (adjacent trail/recent
  sighting), applies condition 86 (Track status) and misc-data pair
  (`tracking-<userId>` or `tracking-<mobId>` with arrival timestamp).
  Seeds `ctx.SoftTarget` for downstream scout actions.
- **UserActor behavior:** Renders trail-sniff results or tracking status.
- **MobActor behavior:** Silent; just applies condition/misc-data and seeds
  SoftTarget.

**Messaging:** UserActor receives trail feedback or tracking status. MobActor
silent.

**Secret exits (#781, owner ruling 17):** the exit a trail leaves by
(`findExitedTrack`, read by the trail scan's exit column and the named
track's direction) is looked for only among the exits the tracker knows,
`Room.PermanentExitsKnownTo(tracker)`: a secret exit the tracker found carries
the trail, one it has not loses it. NPC trackers (`mobcommands` `track`, the
scout behaviour's `Track`) answer to the same rule by what they found.

`ResolveCharacter(userId, mobInstanceId)` is the character behind a user id
or else a mob instance id (nil when gone): the active track's quarry, and a
shot's target for the ruling 15 arrival line (`FireResult`).

**Progression:** No stat/skill use triggered (scout actions planned as
  skill-less in Phase 1).

**Cooldown:** Track keeps its own use of the `search` key (typically 2
rounds). `search` itself no longer uses that key: since #375 phase 3a it
claims the shared special-move cooldown (`ClaimSpecialMove`), so it and
bash, trip, kick and spells block one another.

**Result struct:**
```go
type TrackResult struct {
	Success        bool
	TrailFound     bool  // true if trail exists (sniff) or track active (active)
	TargetName     string
	Message        string
}
```

---

## Sell Action (chunk 5.4)

### Sell

**Function:** `Sell(seller Actor, opts SellOptions) SellResult`

Shared seller entry point for players and mobs. Resolves the first willing
merchant in the seller's room, then sells matching items.

**Two sell models — important distinction:**

1. **SALE (gold transfer) via `actions.Sell`**: The merchant evaluates the
   item via `EvaluateBuyRules` / `GetSellPrice`, returns an offer price, and
   the item transfers to the shop's stock. For **player** sellers the merchant's
   gold pool is drawn down by the sale price (`shopInv.Gold -= sellValue` or
   `mob.Character.Gold -= sellValue`), and a merchant-broke gate prevents
   sales the merchant can't afford. For **mob** sellers the seller is credited
   (`char.Gold += sellValue`) but **shop gold is not touched** — mob sales
   mint gold without bankrupting the shop (gated on `seller.IsPlayer()`).

2. **SUPPLY HANDOFF (free, no gold) via `forager.SellToVendor` and
   `forager.BackfillVendorFromChests`**: Forager delivery and chest backfill
   transfer items directly into vendor stock with no price computation and no
   gold movement. These are supply-side operations, not market transactions.

**SellAllSellable mode** (`opts.SellAllSellable = true`): Mob inventory-sweep.
Iterates every item in the seller's backpack that is not a quest token, not a
crafting material, and has `Value > 0`; calls `sellOneToMerchant` for each.
Used by the goal planner's wealth-gold sell step.

**Options struct:**
```go
type SellOptions struct {
    ItemName        string // ignored when SellAllSellable
    Quantity        int    // 1, N, or UnlimitedSell (math.MaxInt)
    SellAllSellable bool   // mob inventory-sweep mode
    MerchantName    string // optional target; "" = first willing merchant
}
```

**Result struct:**
```go
type SellResult struct {
    Sold         int
    TotalGold    int
    Reason       SellStopReason
    LastItemName string
    Mixed        bool // the items sold were not all the same thing; do not pluralise LastItemName
}
```

`SellStopReason` values: `SellStopSoldAll` (normal), `SellStopNoItem`,
`SellStopNoMerchant`, `SellStopMerchantBroke` (player path only),
`SellStopRejected`, `SellStopNoSight` (lighting plan 5b, see below).

**Messaging:** Player sellers receive "You don't have that item." and merchant
speech lines synchronously (not via the mob's async command queue — see
`merchantSay` in `sell.go`). Mob sellers receive no feedback text.

**One quote (`sell_quote.go`, 2026-10-17).** `QuoteSale(char, room, mob,
shopInv, item, playerSale) SaleQuote` is the one price a merchant puts on an
item: `sellOneToMerchant` pays it, and the `offer` and `appraise` commands
say it, so offer never quotes what sell refuses (offer used to price through
`mobs.GetSellPrice` while sell asked `shops.EvaluateBuyRules`). It covers
quest items (`Tell`, a seller-only line), baubles (`baubleOfferFor` plus the
purse check), non-affixed custom specs, affixed loot, the living-economy
shop (`EvaluateBuyRules`, then the barter bonus; a nil `char` skips the
bonus) and the legacy `GetSellPrice`, then for a player the merchant's
purse. A refusal's `Say` says why in player words: `shops.BuyOffer.Refused`
maps to "That has no value to a trader. No shop will buy it." (no
`vendor_categories`), "I don't deal in that sort of thing. Another trader
might buy it." (wrong `craft_support`), the overstock, spoiled-potion and
can't-afford lines (`buyRefusalLine`). `Broke` marks the gold refusals,
which stop a sale as `SellStopMerchantBroke`. `SaleMerchant(room, item,
playerSale)` is `resolveMerchant` falling back to `firstMerchantInRoom`: the
merchant sell deals with, which offer also answers for.

**Progression:** Triggers `seller.OnSkillUse("bartering")` and
`mob.Character.OnStatUse("charisma")` on each successful sale.

Entry points that call `Sell`:
- `usercommands/sell.go` — player `sell` command
- `mobcommands/sell.go` — mob `sell` command
- `internal/planners/` — goal planner's wealth-gold save-up sell step

**Baubles (`sell_bauble.go`, docs/baubles Phase 2).** A bauble is item 900 plus
a catalog id, so it cannot go through the ItemId-keyed pricing and stocking
above. `sellOneToMerchant` hands it to `sellBaubleToMerchant`, and
`resolveMerchant` probes it with `baubleOfferFor`:

- Price: `BaublePrice(catalog value)` = value × `ShopBuyRatio`, rounded up,
  at least 1. No scarcity curve, no barter bonus (the affixed-loot spread).
- Who buys: living-economy shops whose `CraftSupport` is listed in
  `Balance.BaubleBuyerCraftSupports` (default `general`, `jewelcrafting`;
  `baubleShopBuys`), and every legacy merchant.
  Living-economy shops also keep their `ShopGoldReserveRatio` reserve.
- Refusals are spoken: unknown record, wrong kind of shop, can't afford,
  and (Phase 6c) a hot stolen bauble at an honest merchant (`baubleSayHot`,
  which hints at a fence).
- Stolen goods (Phase 6c): `IsFence(mob)` is a mob in one of
  `Balance.BaubleFenceGroups` (default `fence`; the roster is in the plan,
  Phase 6c, and `TestEveryTownHasAFenceNearby` checks every town has one in
  or near it, that every fence is a non-combatant shopkeeper, and that
  Torvan Cresk, whom quest 14 has players fight, is not one). `IsFence`
  delegates to `mobs.Mob.IsFence`. A fence whose shop exists only for the
  trade carries no `craft_support`, so `EvaluateBuyRules` refuses it any
  ordinary loot and its gold is kept for baubles
  (`TestStolenBauble_AFenceShopRefusesOrdinaryLootButBuysBaubles`). A
  fence is a merchant like any other and pays from its shop's gold
  (`baubleMerchantGold`: the living-economy shop's, or a legacy merchant's
  purse). A fence buys every bauble, paying `FencePrice` (value ×
  `BaubleFenceBuyPct`, 60%, rounded up) for any stolen one not given back
  since (`Record.StolenGoods`), hot or cold, and the honest `BaublePrice`
  for the rest. An honest merchant refuses one hot WHERE IT TRADES
  (`baubles.Record.HotIn(zone, now)`: stolen within `BaubleStolenHeatHours`,
  in the same heat area, the zone or its `BaubleHeatAreas` group; read
  through the `baubleNowForSale` clock; a shop that buys no trinkets says so
  first) and buys it anywhere else, or once cooled, at the honest price.
  `baubleOfferFor(item, shopInv, fence, zone)`: the sale room's zone (the
  room `QuoteSale` is given, for sell, offer and appraise alike), or
  `merchantZone(mob)` for `BaubleOfferFrom`; `resolveMerchant(room, probe,
  playerSale)` sends a bauble to the best offer in the room that the
  merchant can pay (`bestBaubleMerchant`; a merchant's gold constrains only
  a player's sale), and `sellNamed` picks the buyer again for each bauble.
- The shelf (slice D): a player's sale of an average or rare, non-retired
  bauble (`baubles.Record.Shelvable`, the rule shared with the auction win
  path in `modules/auctions`) to a living-economy shop puts it on the shop's
  secondhand shelf (`AffixedStock`) at its catalog value, held out of sight
  until `baubles.ShelfHoldUntil` while it is hot. A mob's sale, a legacy
  merchant, a cheap or a retired bauble still leaves the world. Every sale
  marks the record sold (`baubles.MarkSold`) and saves a living shop. A shop
  holding `ShopAffixedStockCap` hot baubles refuses another shelvable hot
  one (`baubleSayBackroomFull`, an interest refusal, so the next merchant is
  tried). `buy` (`tryPurchaseFromInventory`) offers the shelf in
  `ListedIndexes` order, never a held entry, selects by position
  (`util.FindMatchIndexIn`, so `buy 2.trinket` takes the second), names a
  bauble in the buyer's own view (`NameFor`, `DisplayNameFor` on the
  buyer's line), trims the listed cap lazily, rolls back with
  `RestoreAffixedStock`, and calls `baubles.MarkBought` on a buyback.
- `inventoryCatalog(buyer, shopInv, now)` builds the rows a living-economy
  shop sells (stock, then the shelf in list order) with their match names;
  `tryPurchaseFromInventory` selects from it by position. The shelf cap is
  read once, in `shelfCap()`.
- **`BuyChoices(buyer, shopMob, shopUser) []BuyChoice`** (`buy.go`, plan 3a-2
  B12) names what a merchant sells for the touch deck, from the catalogue Buy
  matches: `inventoryCatalog` on a copy of the shelf trimmed to its cap as
  Buy trims it (`shelfChoiceNames`), or `buildLegacyCatalog(...).allNames()`
  for a legacy shop or merchant player. It changes nothing (no restock, no
  trim of the living shop). A second row of one name gets `Request`
  `2.name` and `Label` `name #2` (`choicesNamed`); names are compared as
  Buy's match compares them (`util.NormalizeForMatch`), so `Healers Root`
  after `Healer's Root` is a twin.
- `BaubleOfferFrom(item, mob)` is the same offer for one merchant, without
  the purse check; `offer` and `appraise` say `QuoteSale` instead, which
  adds it. `mobs.GetSellPrice` returns 0 for any bauble.
- `sellNamed` names each sale by the item actually sold (not the probe), and
  sets `SellResult.Mixed` when they differ, so `sell all bauble` reports
  "3 items" rather than pluralising one bauble's name.

**See also:** `internal/forager/vendor_sell.go` (`forager.SellToVendor`) and
`internal/forager/chest_backfill.go` (`forager.BackfillVendorFromChests`) for
the free supply-handoff paths — these are NOT routed through `actions.Sell`.

### Shop sight gate (lighting plan 5b, `shop_sight.go`)

`list`, `buy` and `sell` all need full sight to deal: below the faces band
(`messaging.LightBand`) a customer can't make out the goods.

- **`ShopSightRefusal(c *characters.Character, room *rooms.Room) bool`**,
  true when `messaging.LightBand(c, room) < messaging.BandFaces`. A nil room
  reads as no refusal (callers have already handled "no room" their own way).
  Mirrors `ShopClosedForSleep` beside it in `sleeping_target.go`: `Buy` and
  `Sell` check it only once a merchant is confirmed present in the room
  (`SellStopNoSight` / `BuyReasonNoSight`), so "there's no merchant here"
  still wins over a sight refusal, and a nil-Mob `MobActor` test fixture
  (no merchant path) never calls `GetCharacter()` unguarded. The player
  verbs keep the same order: `usercommands.List` checks it right after its
  own sleep gate and only when **`MerchantHere(room, selfUserId) bool`**
  (a merchant mob, or a merchant player other than self) is true;
  `Appraise` and `Offer` check it after their own "no merchant mob here"
  refusal. So an empty dim room answers with the verb's no-merchant line,
  never a sight refusal that hints at an unseen merchant (2026-10-17
  pre-deploy playtest).
- **`ShopSightRefusalText`**, the one line every refusing verb prints:
  "You can't make out the goods well enough to deal."
- **Content keeps every shop above the gate at night** (merchants slice,
  2026-09-30). Street and stall keepers wear an Oil Lantern (40038) in the
  `light` equipment slot; shops inside buildings authored with an outdoor
  biome carry room overrides `skylight: 0.15`, `lamp: 50`. The guard in `internal/guards`,
  `shop_night_trade_guard_test.go`, spawns every real shop keeper alone in
  each room that spawns it and asserts `ShopSightRefusal` is false for a
  bare `characters.Character` at every sunless hour of three sample days
  while the keeper's schedule has it awake in that room. A new shop in a
  dark room fails it. An equipped light also shines while its keeper
  sleeps, which is harmless to trade because `ShopClosedForSleep` refuses
  first.
- **`barterDiscount(char *characters.Character, room *rooms.Room, maxFrac float64) float64`**,
  the ONE place the bartering discount is computed: skill-derived, capped at
  `maxFrac` (skill 50 reaches the cap), times `messaging.SightMult(char, room)`.
  A dazzled haggler (bright band, still full sight) bargains worse than a
  comfortable one; a nil room reads as comfortable (mult 1.0), matching
  `SightMult`'s own nil-room reading. Replaces three previously hand-rolled,
  slightly inconsistent discount computations in `buy.go` and `sell.go`.
  `maxFrac` is always the shipped knob, never a Go literal:
  `configs.GetBalanceConfig().BarterMaxDiscount` for a buyer's price cut
  (`tryPurchaseFromInventory` in `buy.go`), `.BarterMaxBonus` for a seller's
  price bump (`sellOneToMerchant` in `sell.go`); the two differ because buy
  and sell name different knobs, so the caller reads its own before calling in.

A mob actor gets no refusal text: `MobActor.SendText` is already a no-op, so
the gate calls `SendText` unconditionally guarded on `buyer.IsPlayer()` for
readability, matching every other refusal in `buy.go`/`sell.go`. Both refusal
sends use `messaging.CategorySystem`, matching `ShopClosedForSleep`'s own
refusal category and the neighbouring "Visit a merchant" lines.

---

## Counter tier (U6b Task 10)

`combat_counter.go` wires the counter tier on this package's exits:

- `counterSkillMoveExit(actor, defender, move, shape combatvocab.Attack, sameRoom)` fires
  `combat.ExecuteCounter` at every `ExecuteSkillMove` consumer's
  defensive-crit exit (bash/gore/hamstring/kick/maul/pounce/rake/throttle/
  trip/drain, plus `ExecuteFire` with `sameRoom = !crossRoom` —
  the cross-room shot is the one single-target attack that cannot be
  countered). It refuses results
  carrying `SkillMoveResult.IsCounter`, so a counter never earns a counter.
- `executeCounterTaunt(counterer, target)` is the defy carve-out: a defy CRIT
  counter-TAUNTS instead of counter-swinging. Its dispatch is the exported
  `FireCounterTaunt`, shared by taunt's exit here (`counterTauntExit`) and the
  spell exit in `internal/hooks` (a defied charm), because `internal/combat`
  cannot import this package.
  It bypasses the special-move cooldown, U8 admission cost, and all aggro
  mutation (owner decisions 2026-08-19), reuses only the contest + damage
  shape of taunt resolution, and never inspects its own contest's
  `DefensiveCrit`. `TauntResult.Counter` carries its outcome.
  `TauntResult.Silenced` is true when `char.SpeechState()` is
  `characters.Silenced`: the taunt (and a howl) is refused before anything is
  paid, and callers print their own refusal (M6 slice 3). `CommandIsReady`'s
  taunt case mirrors that gate. `TauntResult.WithWordlessDamageText()`
  re-renders `DmgDesc`/`DmgDescToTarget` from the wordless band table; the mob
  `howl` uses it so a howl names no speech whatever the species.

Counter-swings route through the seam, so the ORIGINAL attacker defends them
and is charged + progressed for it (the countered-party economy).

Narration is rendered by `internal/combat` from the pool of the defence that
won (`items.CounterPoolFor`; the defy answer from `counter-defy` via
`combat.BuildCounterTauntMessages`, or `counter-defy-wordless` for a
speechless counterer). `FireCounterTaunt` refuses a silenced counterer
before the contest, so nothing is paid or defended (M6 slice 3). SEQUENCING:
`counterSkillMoveExit` does
NOT dispatch — messages render in call order and the wrappers narrate after
`ExecuteX` returns, so the `CounterResult` rides up on each action's result
struct (`Counter` field on Bash/Drain/Fire/Gore/Hamstring/Kick/Maul/Pounce/
Rake/Throttle/Trip results) and the command
wrapper calls the exported `DispatchCounterMessages(actor, res)` AFTER its
own outcome text. The defy counter-taunt still dispatches immediately, from
the exported `FireCounterTaunt` (shared by `counterTauntExit` and the
`internal/hooks` spell exit for a defied charm; Task 10's review accepted the
taunt path's ordering).

## Available Actions Summary

| Action | Package | Actor→Target | Returns | Messaging | Cooldown |
|--------|---------|---|---|---|---|
| Consider | actions | self vs target | ConsiderResult | player only | shared (player) |
| Defuse | actions | self vs trap | DefuseResult | varies | none |
| Quaff | actions | self | DrinkResult | both | none |
| Forage | actions | self vs biome | ForageResult | varies | shared |
| Plant | actions | self vs mob/container | PlantResult | varies | shared |
| Salvage | actions | self vs corpse/item | SalvageResult | varies | none |
| Scan | actions | self → adjacent | ScanResult | user only | none |
| Search | actions | self vs room | SearchResult | user only | shared |
| Shadow | actions | self→target | ShadowResult | varies | ShadowCooldown (start, stop, spotted) |
| Sneak | actions | self vs room | SneakResult | silent | shared |
| Steal | actions | self vs mob/player/container | StealResult | varies | shared |
| ExecuteFire | actions | self vs target (same/adjacent room) | FireResult | both | shared (special-move), waited for and claimed by EVERY shot (#265) |
| BeginFlee | actions | self (command half) | FleeBegin | wrapper renders | none |
| ResolveFlee | actions | self vs blocker (round half) | FleeOutcome | wrapper renders | none |
| Sell | actions | self vs merchant | SellResult | player only | none |
| Sleep | actions | self | SleepResult | varies | none |
| Track | actions | self vs trail/target | TrackResult | user only | shared |

---

## Options Structs

All chunk 2.7+ actions expose `<Verb>Options` structs for caller-side target
structuring:

```go
type DefuseOptions struct {
	ContainerId int    // container with trap
	Direction   string // cardinal (north/south/east/west)
	ExitName    string // friendly exit name
	UseKit      bool   // whether to consume disarm kit
	// ContainerId checked first; if 0, uses Direction+ExitName
}

type PlantOptions struct {
	ItemTag           string // noun phrase from command
	TargetMobId       int    // mob to plant on
	RoomContainerId   int    // container to plant in
	// Only one of the two should be set; TargetMobId checked first
}

type ScanOptions struct {
	HostileOnly bool // a hint for the caller; Scan itself does not filter by it
}

type SearchOptions struct {
	Feature       string   // `search <feature>`; empty searches the room (search_feature.go)
	QuestFeatures []string // quest search spots a plain search may uncover
	QuestStep     bool     // a `command: search` quest trigger will fire: skip "You find nothing of interest."
}

type ShadowOptions struct {
	TargetMobInstanceId int // mob to shadow
	TargetUserId        int // player to shadow
	// Exactly one should be set; the mob id is checked first
}

// Sneak has NO options struct. Its entry point is Sneak(actor Actor)
// SneakResult: it targets self against every observer in the room, so there is
// nothing to configure.

type StealOptions struct {
	TargetMobId       int    // mob to pickpocket
	TargetUserId      string // player to pickpocket
	RoomContainerId   int    // container to rob
	// Only one of the three should be set; first non-zero wins
}

type TrackOptions struct {
	TargetNoun string // optional target noun for active track
	// Empty = trail-sniff; non-empty = active track on resolved target
}
```

---

## `ActorRefOf` (messaging M6 slice 1)

`ActorRefOf(a Actor) state.ActorRef` names an actor for harm attribution (a
player by user id, a mob by instance id, nobody for nil). The combat moves'
bleeds (drain, the drain area, hamstring, maul, rake, throttle) pass it to
`Character.AddConditionMagnitudeBy` as the record's caster, so a bleed that
kills credits the attacker (#240).

## Spell phase lines and perception (messaging M6 slice 4)

`NarrateSpellPhase` (`spell_phase_lines.go`) sends a caster's own lines for
the cast start, each fold round and the magic line, for every caster (player
cast, mob cast, mob aid, the fold-round loops, both resolvers). The caster
reads `*_actor`; at cast start a player target other than the caster reads
`cast_actee`, for a `TargetSingle` spell only; the room reads `*_observer` or
a random line of the generic pool (`spells.CastRoomLine`), by sight only. A
hidden caster's lines skip the players who do not perceive them, and at cast
start those players hear one `cast_started_unseen` line. A room line that
names a hidden player target (`{actee}`) reads "something" in its place to
each player who does not perceive that target (`UnseenBy`, #504), as a
hidden mob target reads. The guard
`spell_phase_narration_guard_test.go` (internal/guards) keeps every other site from sending
these lines itself.

`NarrateCraftPhase` (`craft_phase_lines.go`, M6 row 7) is its sibling for
crafts: one sender for `crafting.PhaseStart`, `PhaseSuccess` and
`PhaseFailure`, for a player or a mob crafter, sending ROOM lines only (the
crafter's own lines stay with the sites). Each player but the crafter reads
one line, by band: full sight reads the skill's seen line with the output
item named; shapes reads the same variant with the crafter's tagged and plain
names hidden and the item as "something"; no sight (dark, blinded, asleep)
reads the skill's heard line, `start_heard` at start and `finish_heard` at
success and failure alike; a reader who does not perceive a hidden crafter
(`UnseenBy`) reads the heard line whatever their sight. Each reader is sent
exactly once. Every line rides `messaging.CategoryCraftSeen` (so does the room's
corpse-salvage line in `salvage.go`), for a player or
a mob crafter, so it wraps at the reader's width (owner ruling C, 2026-10-13;
before, a player crafter's lines rode the non-wrapping `CategoryEmote`).
`craft_phase_wrap_test.go` pins it with a long crafter name and a
34-character item name. Lines come from `crafting-messages.yaml` (see
`internal/crafting/context.md`). The guard `craft_phase_narration_guard_test.go` (internal/guards)
keeps every other site from sending craft room lines itself.

`MobDisplayName`, `MobSeenName`, `MobHiddenFrom`, `PlayersNotPerceiving` and
`UnseenBy` (`perception.go`) are the one answer to who perceives a character
and what a reader calls a mob; the lowercase helpers in `hooks`
(`mobDisplayName`, `mobSeenName`, `conditionLineUnseenBy`,
`playersNotPerceiving`) are thin wrappers over them.

## Caller Integration

**User commands** (`internal/usercommands/`): Parse CLI args into
`<Verb>Options`, call the action function, process the result struct.

**Mob commands** (`internal/mobcommands/`): Build options from command args
or script context, call the action function.

**Behavior trees** (`internal/behaviortree/`): BTree action primitives
(`try_sneak`, `try_steal`, etc.) populate options from `EvalContext.Event`
and `mob.Character.Aggro` context, call the action function, return
Success/Failure based on the result.

---

## Cooldown System

Skullduggery actions (Sneak, Steal, Plant) share a single cooldown key
(`"skullduggery"`). Config: `SkullduggeryActionCooldown` (default 10 rounds).

- Tracked in `Character.Cooldowns` map (string → int remaining rounds).
- Cooldowns decrement each round via combat hooks.
- Expired cooldowns are cleaned up lazily when checked.

`"special-move"` is ONE shared timer across every special move
(`SpecialMoveCooldown`, 4 rounds shipped). **Claim it through
`ClaimSpecialMove` and read it through `SpecialMoveReady`
(`special_move_cooldown.go`), never by hand.** The tag used to be typed at 56
call sites in five idioms, and they had already drifted: one path ran a
hardcoded `"1 rounds"` against everyone else's configured value, and nothing
could see it. The `cooldowns` command shows it as `SpecialMoveCooldownLabel`
("special moves"); the record does not know which move claimed it (#620).

`ExecuteFire` **waits for and claims it on every shot**, ordinary, cross-room
or ambush (owner ruling 2026-10-19, #265: bows were always meant to fire on the
shared cooldown, players and mobs alike). So a shooter fires at most once per
`SpecialMoveCooldown` rounds, and a shot shares that timer with bash, kick,
casting and the rest. The ask (`SpecialMoveReady`) comes before the
auto-chamber and before admission, so a shot refused for the timer
(`FireResult.OnCooldown`) spends no stamina, no arrow and no round; the claim
(`ClaimSpecialMove`) comes after admission and the stale-weapon re-check, the
order bash and trip use. `TestFireAdmissionOrdering` pins both sites. The
player `fire`/`shoot` command answers `OnCooldown` with
`refusal.CooldownAfterCost(user, "shoot", cost)`; the mob command is silent.
Chambering (`chamberNextRound`, the retired `reload`) neither asks nor claims:
the shot's one claim covers the whole fire-and-chamber action.
`CommandIsReady` and `specialMoveVerbs` carry `fire` and its alias `shoot`, so
a caller that asks first (behaviour-tree `command_best_of`, the AI companion,
gmcp CharOp) hears not-ready while the timer runs (`ActionDeferred`), and
not-ready with no ranged weapon, or an empty one with nothing to chamber
(`findAmmoBundle`, the lookup `chamberNextRound` draws from). Target, sight
and range ride on the words after the verb and stay with `ExecuteFire`.

The ambush is gated like any shot. In practice the opener rarely meets a
running timer: `sneak` refuses in combat, so a hidden shooter's first shot
normally opens an engagement after the timer cleared, and the shot reveals the
shooter, so an engagement still yields one opener.

Melee is DIFFERENT and deliberately so: `EngageAggroType` still gates its opener
on the timer, because melee has no per-swing claim to collide with.

`FireResult.Revealed` is the companion flag: a surprise shot gives the shooter's
position away, which `IsSneaking` (a snapshot taken before any reveal) does not
tell you. `FireResult.Chambered` carries the auto-reload's outcome, and its
`NoAmmo` / `BundleEmptied` flags are how running dry reaches the player.

---

## Dependencies

- `internal/characters` — Character stats, conditions, inventory, cooldowns
- `internal/combat`: power calculations (Consider), and contest resolution.
  The stealth, theft, trap and detection contests in `sneak.go`, `shadow.go`,
  `steal.go`, `plant.go` and `defuse.go` resolve through
  `combat.RunContest(attackScore, []contest.Entry{{Score: defenseScore}})`
  (U4 routed them to a wrapper, U6 collapsed every wrapper into this one entry
  point). For OPPOSED contests, do not reach `internal/contest` directly; this
  package goes through `internal/combat`.

  **Sight ramp on score-only rolls (lighting plan 5b).** Every hand-built
  score here pays `messaging.SightMult` on the party who needs to SEE, once
  per roll per party. `CalcDetectionScore(c, room messaging.RoomVisibility)`
  applies it for the OBSERVER (pass the observer's room; nil is unity; the
  hider's side already folds light in through `CalcSneakScoreVsObserver`,
  which takes the room as a `messaging.RoomVisibility`, usually a hoisted
  `messaging.FixedLight`, and counts it lit for an observer whose
  `messaging.LightBand` is not `BandDark`; lighting plan 5c replaced the old
  `roomLit || nightvision flag` test), so
  every detection caller (sneak, go, search's `spotsHider`, track's opposed
  contest, the steal/plant/shadow notice rolls) gets it by construction.
  `stealVictimScore(c, room)` does the same for the theft and plant
  victims and container bystanders: noticing is the victim's roll, so the
  victim pays their own eyes inside the helper.
  Actor-side sites multiply where the score is computed: the thief's and
  planter's attack score (once in `Steal`/`Plant`, feeding all three
  sub-paths), the shadower's sneak score, the defuser's score, the searcher's
  static-tier score in `Search`, the tracker's `searchScore` in `Track` (fed
  to `resolveTrailDetail`, which stays pure), the forager's
  `ForageAttempt.SearchScore` (`ForageCore` stays pure), the salvager's
  `score` in `Salvage`, and the caster's `hold` in `ExecuteThrottle`'s cast
  interrupt. Voice contests never call it.

  **The one exception, added by U10b-1b Phase A: STATIC-DIFFICULTY checks call
  `contest.AgainstDifficulty` directly**, because there is no `internal/combat`
  wrapper for them and deliberately never will be — `combat.RunContest`'s doc
  comment reserves itself for opposed contests and says static-difficulty rolls
  stay unfloored ("Do not route them here to 'unify' them"). `search.go`'s four
  non-stealth tiers take that path, as do `track.go`'s three trail-read bands
  (`resolveTrailDetail`, a NESTED ladder so a finer band cannot be won without
  the coarser one).

  The OPPOSED checks in the same two files go to `combat.RunContest` instead,
  because they have a real opponent and take `ContestFloor`: `search.go`'s two
  hidden-entity checks (`spotsHider`, U10b-1b Phase C — reconciled onto the form
  `usercommands/go.go` already used) and `track.go`'s named-target contest,
  where the quarry defends with its own sneak score. (A separate case, `surprise_attack.go`, had no hit
  resolution at all — not a flat threshold but an unconditional auto-hit with
  no defender term anywhere. U10d deleted it outright rather than giving it a
  contest: the opening strike of the ordinary combat round is the surprise
  now, and `EngageAggroType` in `combat_attack.go` is all that remains here.)
- `internal/users` — Player character management
- `internal/mobs` — NPC management
- `internal/rooms` — Room context, containers, exits
- `internal/items` — Item specs, damage calculations
- `internal/baubles`: Bauble catalog records, for pricing and marking sales (`sell_bauble.go`)
- `internal/conditions` — Condition system (Hidden condition for Sneak/Shadow)
- `internal/skills` — Skill progression and names
- `internal/follow`: `shadow.go` moves a shadower after its quarry (Shadow sets the state it reads)

---

## The touch deck's combat reads (#779, plan 3c)

- `player_moves.go`: `PlayerMove{Verb, Label, Aim}`, `MoveAim` (`MoveAimNone`,
  `MoveAimFoe`, `MoveAimNamed`, `MoveAimItem`: how a move is aimed),
  `PlayerMoves` (every player special move in the deck's listing order, no
  Rhetoric verb) and `PlayerMoveFor(verb)`. `MoveAvailable(actor, verb)` is
  the availability half of a gate (body, species, a ranged weapon with
  something to shoot, a throwable carried, a mutation owned, a voice for
  taunt), never combat, target, cooldown or busy. `CommandIsReady` now reads
  the same per-verb checks, so the two cannot disagree. `CarriedThrowables`
  lists what throw can take, through `items.ItemSpec.IsThrowable`.
- `hostility.go`: `HostileTo(mob, user)`, whether a mob is hostile to a
  player (already fighting them, or the rule `mobcommands.lookfortrouble`
  used inline and now calls).
- `healing_potion.go`: `IsHealingPotion` and `FirstHealingPotion` (the first
  one carried in quaff's search order, skipping a potion a worn ambient
  bandolier already sustains, as quaff refuses it). The planner and the
  companion do not call them (K10).

## Files

The package is one file per action, plus a small shared core. Naming is the
map: `combat_*.go` is a combat special, `mutation_*.go` a mutation active, and
the rest are ordinary verbs.

| Group | Files |
|-------|-------|
| Actor abstraction | `actor.go`, `actor_user.go`, `actor_mob.go`, `actor_ref.go` (`ActorRefOf`) |
| Readiness gates | `action_readiness.go`, `command_readiness.go` |
| Targeting | `target_resolution.go`, `target_helpers.go`, `melee_target.go`, `sleeping_target.go` |
| Shared helpers | `combat_helpers.go`, `skill_helpers.go`, `mutation_helpers.go`, `aggression.go`, `bleed.go` (`bleedPerRound`) |
| Combat specials | `combat_attack.go`, `combat_bash.go`, `combat_counter.go`, `combat_drain.go`, `combat_fire.go`, `combat_gore.go`, `combat_grapple.go`, `combat_hamstring.go`, `combat_kick.go`, `combat_maul.go`, `combat_pounce.go`, `combat_rake.go`, `combat_rally.go`, `combat_reload.go`, `combat_smother.go`, `choke_interrupt.go`, `combat_taunt.go`, `combat_throttle.go`, `combat_trip.go`, `combat_warcry.go` |
| Casting | `cast.go`, `cast_interrupt.go`, `cast_admission.go`, `cast_raise_corpse.go` (the raise corpse gate), `cast_area.go` (harmful area targets) |
| Flee | `flee.go`, `relocate_mob.go` |
| Touch deck reads | `player_moves.go`, `hostility.go`, `healing_potion.go` (see "The touch deck's combat reads") |
| Mutation actives | `mutation_cocoon.go`, `mutation_venom_coat.go` |
| Mutation grants | `mutation_earn.go` (`EarnMutation`: one earned mutation event for a player, deepen or acquire through `CanGain`; progress is spent and graph drift fades only on a grant, and a deepening that finds nothing falls to acquiring; the combat round tick and the `earnmutation` admin command both call it, #680; `emitMutationMilestone` tells the gossip system about a new acquisition. `drink.go`'s `emitSilentMutationGained` queues a `Gained` with `Silent` set for Bloom and Phial grants. Not an active despite the prefix) |
| Room roster | `roster.go` (`RenderRoster`: the "Also here:" line from `descriptions/who`, wrapped to the reader's width because neither of its categories is pipeline-wrapped; `look` and a search's find both send it; `RenderGround` does the same for the "On the Ground:" list from `descriptions/ontheground`, and a guard test keeps every ground send on it) |
| Stealth / perception | `sneak.go`, `shadow.go`, `search.go`, `search_bauble.go` (roll and delayed delivery), `search_feature.go` (`search <feature>`), `scan.go`, `track.go`, `steal.go`, `steal_pocket.go` (a player's pickpocket pause and bauble) |
| Items & economy | `get.go` (`GetItemFromFloor` refuses a household's bauble (`BaubleBelongsTo`) with `ErrHouseholdBauble`, the item found and nothing moved, for every taker: a player's `get`, a mob's, a companion's, a scavenger's (owner ruling 2026-09-29); its gates sit in one early-return block), `drop.go`, `give.go`, `transfer.go`, `buy.go`, `sell.go`, `sell_quote.go` (`QuoteSale`, `SaleMerchant`: the one quote sell, offer and appraise share), `sell_bauble.go`, `stolen_bauble.go` (heat, recognition, returns), `remove_equip.go`, `shop_sight.go`, `drink.go`, `food.go` |
| Trades | `craft.go`, `refine.go`, `salvage.go`, `forage.go`, `plant.go`, `defuse.go` |
| Movement & state | `go.go`, `sleep.go`, `sit.go` (sit / rest and standing from a seat, #637), `consider.go`, `map_visit.go` (`MarkRoomMappedIfSeen`: puts a room on the fog-of-war map by its template id only when the character makes anything out there; a room walked in the dark stays off until seen, #252 ruling R5; returns true only when the room was newly mapped; `usercommands.Go` and gmcp's `SightBandChanged` handler call it) |
| Social | `say.go`, `emote.go`, `emote_aliases.go` |
| Divergences | `divergences.go`: deliberate departures from upstream behaviour, and the command parity allowlists: `AuditCommandParity` logs every command only players or only mobs have that is not allowlisted with its reason, and returns those gaps; `internal/guards/command_parity_guard_test.go` holds the real registries (modules included) to exactly one, `throw`, kept as the reminder that a mob throw is owed (owner 2026-11-07) |

**The actor seam is the point of this package.** `actions.Actor` lets one
implementation serve both players and mobs, which is what keeps user and mob
commands in parity instead of drifting apart.

## Fixtures (lighting 5e)

`TakeFloorItem` refuses a fixture (`items.Item.IsFixture`) with `ErrFixture`
right after `ErrTooDark`, for every taker: a player's `get`, a mob's, a
companion's, a scavenger's. `steal`'s floor branch only ever takes a
household bauble, and the player command names a fixture as fixed in place
before it gets there, but only to one who can see the floor
(`TooDarkToGet`). `TargetAsleep` is also the predicate the item condition
`holder_asleep` reads (owner ruling R2).

## Gathering quality & refining (`forage.go`, `salvage.go`, `refine.go`, CE-3)

- `Forage` (`forage.go`) stamps `MaterialQuality` via
  `crafting.RollMaterialQuality(crafting.NormalizeContestMargin(coreResult.ContestResult), items.QualityStandard, false)`
  on found items with `MaterialTier > 0` before rendering `DisplayName()` and
  acquiring; `MaterialTier == 0` items stay `QualityStandard`.
- `salvageCorpse` (`salvage.go`) calls `crafting.RollSalvageReturnsWithMargins`
  and mints/stores corpse returns through `storeCorpseRecovered`, stamping
  `MaterialQuality` from each unit's resolved contest margin when
  `MaterialTier > 0`. Shared `storeRecovered` (used by `salvageItem`) stays
  quality-agnostic so item salvage always yields `QualityStandard`.
- `Refine`, `ListRefinableMaterials`, `RefineDifficulty`, and
  `CarriedMaterialPools` (`refine.go`) refine one unit of carried raw material
  (`RefinesTo > 0`) at any crafting station (`StationSatisfied`, including
  Walking Chrysalis) under clear sight (`TooDarkToCraft`).
