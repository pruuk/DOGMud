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
| F17 | A player auction lists one item (`StartAuction(matchItem)`); only a lot seized from an unpaid storage slot holds several units (`SeizedLot.Count`) | `modules/auctions/auctions.go:511`, `:528-537` |
| F18 | `LastUsedRound` is written on use (`inventory.go:335`, `:432`); `StashedBy` only by `stash` and cleared by the stasher's `get`; nothing in Go assigns `DropChance` (read by `ShouldDrop`, `items.go:119`) | grep `DropChance *=\|StashedBy *=\|LastUsedRound *=` |
| F19 | `SetAdjective` turns a nil `Adjectives` into `[]string{}` even when removing one, so an untouched copy (nil) and an added-then-removed copy (empty) differ until a save and load | `internal/items/items.go:140-157` |
| F20 | `AgingAt` treats `CraftedRound == 0` as never aging, and whether a spec ages is read from its live aging thresholds | `internal/items/aging.go:25-27`, `:69-82` |
| F21 | `storageRemoveQuiet` acquires first and ignores `RemoveItem`'s result | `internal/usercommands/storage.go:454-460` |

## Design

### 1. One identity, one rule

`internal/items` gains one function that states a copy's stacking identity, and `SameStack` and
`StackKey` both derive from it, so the two can never disagree (today they are two hand-kept lists;
F1, F2).

**How it works.** The identity function walks `Item`'s fields by reflection and encodes each one,
skipping only the fields in one ignore set, each with its reason in the code. There is no second
list of compared fields to drift (review A-001): a field added later (the crafting rework's
materials, mods, generated description) is compared by default.

**The ignore set:**

| Field | Why it never splits a stack |
|---|---|
| `UUID` | The one thing a stack abstracts over |
| `tempDataStore` | Unsaved scratch |
| `CraftedRound`, except on food, drink and potions | Owner A: "for things that age, made in the same round". Decided by the item's kind, not its live aging thresholds, so a later `aging:` on a food cannot reopen the refresh on slots merged before it (F20; review A-005). Crafted ingots and arrows from one maker at one skill keep stacking |
| `Loaded` | Ranged weapons only, never a stacking kind; comparing it would split a loaded bow from an unloaded one on the panel, a change the owner did not rule on (review A-007) |
| `DropChance` | Read only when a mob dies holding the item; nothing assigns it (F18) |
| `StashedBy` | Set only while the item lies stashed, cleared when the stasher takes it (F18) |
| `DetuneMigrated` | A one-time migration marker |
| `BaubleSpot`, `BaubleHousehold`, `BaubleLeftAt` | Placement of a found bauble, cleared once anyone carries it (`items.go:69-71`) |

Everything else is compared: `MakerName`, `CraftSkill`, `Adjectives`, `EnchantUses`,
`EnchantBaseline`, `Affixed`, `Uncursed`, `Enchantments`, `ReservePool`, `Blob` and `LastUsedRound`
join the fields compared today. `Spec` stays compared by identity, as now (a copy with its own stats
never stacks). `LastUsedRound` is compared like `Uses`: both change when a copy is used, and merging
them would hand one copy's cooldown to the others.

**Normal forms** (review A-002, A-004): an empty and a nil slice encode the same (F19); slices keep
their order and encode each element length-prefixed, so `["a b"]` and `["a","b"]` differ; pointer
fields other than `Spec` (`EnchantBaseline`) encode by value.

**The key.** `SameStack(a, b)` is identity equality; `StackKey` is an opaque fixed-length lowercase
hex digest of the identity plus the spoiled flag (the pile ref survives a typed line, F2). `Stacks`
computes each item's identity once per call, not once per comparison.

### 2. Storage

- **Format unchanged:** one copy and a count. A slot now holds only exact twins, so the copy it
  hands out is right.
- **A copy that leaves a group gets a fresh id** through one helper in `internal/items` beside
  `NewItemUUID` (review A-012), called by storage, auction delivery and `buy.go:628` (F15).
- **Taking out is one storage method, atomic** (review A-009, F21): it removes the unit from its
  slot and returns the copy to hand out (a fresh id when the slot still holds more; the slot's own
  item when it was the last). `storageRemoveQuiet` (taking out, the craft pull, F9) gives that copy
  to the player and puts it back in storage if they cannot carry it.
- **Auctions:** a player lists one item (F17); a seized lot's units after the first get fresh ids
  (F10).
- **Reload** removes the bundle at the index it used (F11).
- **Slots merged before the fix** stay as they are (review A-006): their lost names and rounds are
  stored nowhere, and the owner accepted the window until deploy.

### 3. The floor list

`look`'s floor list groups with `items.Stacks` (F12), so the floor, the pack, the panel, the deck
and storage share one rule. What changes on the floor (review A-003): a quest copy and a bought
copy, part-used and full copies, different makers or brews, and affixed loot each get their own
line. Today two different affixed swords on the floor ("keen" and "heavy") show as one line with
the first one's name and "(x2)"; after this they show as two lines, each with its own name. Two
affixed swords that share a prefix show as two lines with the same name, as the inventory panel
already shows them as two tiles. Each floor line keeps the row's marks (`Stack.Marks`: turned,
quest gear) after the name, as `inventory` does. Owner 2026-12-10, shown these changes: "yes, the
floor list should get the same rule."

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

- **Field by field** (review A-001, A-004): for every field of `Item`, two twin copies with only
  that field changed are not `SameStack` and have different `StackKey`s, unless the field is in
  the ignore set, where they are `SameStack` with equal keys. For every pair,
  `SameStack(a, b) == (StackKey(a) == StackKey(b))`. The table covers `CraftedRound` on a potion
  and on an ingot, equal-valued but distinct `EnchantBaseline` pointers, and the two `Adjectives`
  splits above.
- Normal form: a copy given an adjective and then had it removed stacks with one never given any.
- Own components: deposit your component then someone else's; take both out; only yours passes
  `CheckOwnComponents`.
- Potions: deposit a fresh one then an old one; each comes out with its own `CraftedRound` and
  `CraftSkill`.
- Food that does not age today, crafted in different rounds, does not share a slot.
- Ingots: same maker and skill, different rounds, stack in one slot.
- Ids: every copy taken from one slot, by `storage` and by the craft pull, has its own `UUID`, and
  the slot's count falls by one each time; a seized lot of 3 delivers 3 ids; a take-out the player
  cannot carry leaves storage as it was.
- Reload: two bundles built in the test with the same `ItemId` and `UUID`, `Uses` 1 and 5; after
  the reload that empties the first, one bundle remains and it has `Uses` 5. Run once against the
  unfixed code to see it fail (review A-008).
- Floor: a quest copy and a bought copy lie on two lines.
- Existing `Stacks`, `StackKey`, pile ref, panel and deck tests pass unchanged except where a key's
  text was pinned.

## Decisions taken without asking

| Decision | Why | If wrong |
|---|---|---|
| Compare every saved field except a short ignore set, rather than adding only maker, skill and round | A narrow list is how this bug happened; a new field is compared by default | Name fields to ignore; each goes in the ignore set with a reason |
| `CraftedRound` is compared on food, drink and potions by kind, not by whether the spec ages now | Owner A's "things that age" read so a later aging change cannot reopen the refresh (review A-005) | Read the live aging thresholds instead |
| `Loaded`, `DropChance`, `StashedBy`, `DetuneMigrated` and the bauble placement fields are ignored | None tells two copies apart in play; `Loaded` would split bows on the panel, which the owner did not rule on | Compare them |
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
