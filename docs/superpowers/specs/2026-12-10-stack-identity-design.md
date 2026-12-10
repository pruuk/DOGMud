# One stacking rule that keeps each copy's identity (PRIVATE)

**Status:** approved by the owner 2026-12-10 ("spec is approved also"). PRIVATE: exploit-class, live on master. This file lives
only on the local branch `private/storage-stack-identity` and goes to the security-advisory private
fork, never to the public repo or a public issue.

**Owner's words (2026-12-10):** "I'd prefer we create a single stacking rule, using a single
helper/package. We have some items that legitimately stack just fine and others that we probably
shouldn't stack (most crafted items, insanced dungeon loot that gets additional modifiers)." Asked
which crafted copies share a row, the owner chose **A**: "Exact twins only: same item, same maker,
same skill, and for things that age, made in the same round." Design approved ("lgtm"), with the
question "Did we check the codebase for any other areas that might have implemented this
elsewhere?" (answered in F12 and section 3).

## The problem

`users.Storage` keeps one copy and a count per slot and merges a deposit into a slot when
`items.SameStack` says they match. `SameStack` ignores who made a copy, their skill and when it was
made, so every copy taken out is a clone of the first one put in:

- **Own-components bypass.** Deposit one component you crafted, then copies someone else crafted;
  they all come out with your name and pass `crafting.CheckOwnComponents` (9 recipes set
  `require_own_components: true`).
- **Potion refresh.** Deposit a fresh, high-skill potion first, then old or weak ones; they all come
  out fresh and high-skill.
- **Shared ids.** Every copy taken out of one slot shares the slot's item id (`UUID`) until the next
  login. Loss only: removing one twin can remove the other (reload, below).

## Facts verified against source (master `8822b7abe`, 2026-12-10)

| # | Fact | Where |
|---|------|-------|
| F1 | `SameStack` compares `ItemId`, `Bauble`, `Uses`, `Preserved`, `QuestGiven`, `EnchantType`, `EnchantTier`, `bottleStep(BottleMultiplier)` and the `Spec` pointer; nothing else | `internal/items/stacking.go:33-80` |
| F2 | `StackKey` writes the same fields as a dotted string, `Spec` as a salted pointer hash; the panel's stack key, a deck item button's key and the pile ref (`PileRef`) read it | `stacking.go:146-170` |
| F3 | `Stacks` is the one grouping: `inventory`, the panel (`gmcp.Char.go:1033 stackItems`), the deck item lists (`touch_items.go`), quest helpers (`questengine`, `questloop`, `gmcp.Quest.go`) and storage all call `Stacks`, `SameStack` or `StackKey` | grep `items\.SameStack\|items\.Stacks(\|items\.StackKey\|\.Key()` |
| F4 | `Item` has 30 fields; `UUID` is `yaml:"-"` and `tempDataStore` is unexported and unsaved; every other field is saved | `internal/items/items.go:42-73` |
| F5 | Only stackable kinds merge in storage: components, food, drink, potion, grenade, ammo, botanical (`ItemSpec.IsStackable`); any other item gets its own slot and is removed by `UUID` (`Item.Equals`) | `stacking.go:222-232`, `internal/users/storage.go:94-146` |
| F6 | Affixed instance loot carries its own `Spec` (`affixgen.go:193`), so it never stacks today; crafted gear is not a stackable kind, so it never merges in storage | `internal/items/affixgen.go:193-194` |
| F7 | Crafting stamps `CraftSkill`, `MakerName` (when `ShouldStampMakerName`) and, on the timed path, `CraftedRound` | `internal/actions/craft.go:234-240`, `internal/hooks/NewRound_UserRoundTick.go:621-631` |
| F8 | Aging reads `CraftedRound` only when the spec ages (`spec.Aging.HasAging()`) | `internal/items/aging.go:69-82` |
| F9 | `storageRemoveQuiet` acquires the slot's copy (same `UUID`) first, then `ItemStorage.RemoveItem` (stackable: first `SameStack` slot); taking out and the craft pull (`craft.go:265-273`, `PlanStoragePull` over `GetItems`, which repeats the slot item `Count` times) both use it | `internal/usercommands/storage.go:454-460`, `internal/users/storage.go:39-49` |
| F10 | An auction lot of `count` units hands the winner `a.ItemData` `count` times, one `UUID` | `modules/auctions/auctions.go:960-972` |
| F11 | Reload removes an emptied bundle with `char.RemoveItem(char.Items[bundleIdx])`, which matches by `ItemId`+`UUID` from the END of the list, so with twins it can remove the other copy | `internal/actions/combat_reload.go:137-141`, `internal/characters/inventory.go:284-296` |
| F12 | A second grouping: `look`'s floor list keys by `ItemId`, `EnchantType`, `EnchantTier`, `Bauble` (no `Uses`, no quest copy split) | `internal/usercommands/look.go:853-886` |
| F13 | The web client groups tiles by the server's `stack` key (name and uses only for an old server) | `webclient-pure.html:1645-1656` |
| F14 | A shop melts a sold non-affixed item into a count by item id (crafted identity lost on resale): out of scope here, recorded on issue #533 | `internal/actions/sell.go:363-376` |
| F15 | `buy.go:628` already gives a shelved copy a fresh id with `items.NewItemUUID()` | `internal/actions/buy.go:628` |
| F16 | Storage capacity and the monthly fee count slots (`SlotCount`) | `internal/usercommands/storage.go:99-186`, `internal/hooks/StorageFee_MonthlyCharge.go:42-131`, `auctions.go:1192` |

## Design

### 1. One identity, one rule

`internal/items` gains one function that states a copy's stacking identity, and `SameStack` and
`StackKey` both derive from it, so the two can never disagree (today they are two hand-kept lists;
F1, F2).

**What it compares:** every saved field of `Item` (F4), except:

- `UUID`: the one thing a stack abstracts over;
- `tempDataStore`: unsaved scratch;
- `CraftedRound` when the item's spec does not age (F8): crafted ingots or arrows from the same
  maker at the same skill keep stacking; potions and food from different rounds do not (owner A).

So `MakerName`, `CraftSkill`, `Adjectives`, `EnchantUses`, `EnchantBaseline` (by value), `Affixed`,
`Uncursed`, `Enchantments`, `ReservePool`, `Blob`, `LastUsedRound`, `Loaded`, `DropChance`,
`StashedBy`, `DetuneMigrated` and the bauble-placement fields join the ones compared today. `Spec`
stays compared by identity, as now (a copy with its own stats never stacks).

**The guard.** A test walks `Item`'s fields by reflection and fails unless each one is named in the
compared list or the ignored list with its reason. A field added later (the crafting rework's
materials, mods, generated description) fails it until someone decides.

**The key.** `StackKey` becomes an opaque fixed-length hex digest of the identity plus the spoiled
flag (it still holds only lowercase hex, so the pile ref survives a typed line, F2). `Stacks`
computes each item's identity once per call, not once per comparison.

### 2. Storage

- **Format unchanged:** one copy and a count. A slot now holds only exact twins, so the copy it
  hands out is right.
- **Each copy taken out of a slot that still holds more gets a fresh id** (`items.NewItemUUID`,
  F15). One storage method owns this; `storageRemoveQuiet` (taking out, the craft pull) uses it (F9).
- **Auctions:** each unit of a lot after the first gets a fresh id (F10).
- **Reload** removes the bundle at the index it used (F11).

### 3. The floor list

`look`'s floor list groups with `items.Stacks` (F12), so the floor, the pack, the panel, the deck
and storage share one rule. A quest copy and a bought copy on the floor become two lines.

### What players see

- Crafted potions and food from different brews sit on separate rows in the pack, the panel, the
  deck and storage, and take separate storage slots (so they count toward the fee separately, F16).
- Crafted components or ammo from different makers, or one maker at different skill, are separate
  rows.
- What is in storage now stays as it is: a merged slot's lost names cannot be recovered.
- Patch note (neutral, no exploit detail): "Crafted goods now keep who made them, and potions and
  food keep their own age, in storage and in your pack. Batches made at different times or by
  different crafters are listed apart."

## Tests

- The field guard (section 1), shown able to fail by adding a field to a test copy of the list.
- Own components: deposit your component then someone else's; take both out; only yours passes
  `CheckOwnComponents`.
- Potions: deposit a fresh one then an old one; each comes out with its own `CraftedRound` and
  `CraftSkill`.
- Ingots: same maker and skill, different rounds, stack in one slot.
- Ids: two copies taken from one slot have different `UUID`s; an auction lot of 3 delivers 3 ids.
- Reload: with twins in the pack, the emptied bundle is the one removed.
- Floor: a quest copy and a bought copy lie on two lines.
- Existing `Stacks`, `StackKey`, pile ref, panel and deck tests pass unchanged except where a key's
  text was pinned.

## Decisions taken without asking

| Decision | Why | If wrong |
|---|---|---|
| Compare every saved field except three, rather than adding only maker, skill and round | A narrow list is how this bug happened; the guard makes the default safe for the crafting rework | Name fields to ignore; each goes in the ignored list with a reason |
| `SameStack` and `StackKey` derive from one identity; the key becomes a digest | Two hand-kept lists can drift; a digest keeps the pile ref's character set | Keep the readable dotted key and extend it field by field |
| Fresh ids for units taken out of a slot; the slot keeps its own | Mirrors `buy.go:628`; ids are unsaved, so nothing on disk changes | Fresh id for every unit |
| No repair of slots already merged | The lost names and rounds are not stored anywhere | None possible |
| The floor list joins the one rule | Owner asked for one rule everywhere; found by the sweep (F12) | Leave `look` alone |
| Shops melting crafted goods stays out | Loss only, and how shops treat crafted goods is the rework's question (#533) | Fold it in here |

## Shipping

Built on a GitHub security-advisory private fork, as on 2026-11-18; one plan, roughly 5 tasks
(identity and guard; storage, auction, reload; floor list; docs and checks; hands-on). Hands-on:
brew two potions some time apart, store both, take both out, and see two rows that age apart.

## Deploy

Owner 2026-12-10: "we'll just have to wait on deploy until the touch arc is done. This is
concerning, but our playerbse is small and infrequent atm, so we'll live with the live defect until
we can deploy." The fix merges when built and ships with the touch arc's deploy.
