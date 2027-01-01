# Gathering, Regional Ecology & Trade Guide — Gaius / Thera

*Worldbuilding canon and authoring reference for DOGMud's 48-zone gathering
system (CE-M1..CE-M3, `#1149`–`#1151`), grounded in **What the Moons Keep**
v1.1.*

---

## 1. The Three Material Forces of Gaius

Every raw material a player or autonomous NPC gathers on Thera comes from one
of three overlapping physical forces shaped by ten millennia of colony history.
When deciding what grows, weathers, or washes up in a zone, start by asking
which of these three forces dominates the ground underfoot.

### 1.1 Natural Gaian Ecology (T1–T4)
Beneath the mutations and the myths, Gaius is a cool-temperate world orbiting a
G/K dwarf star with a 27.5-degree axial tilt, short intense summers, harsh
winters, and three close orbiting colony ships ("the moons") that leave true
darkness rare. Across the Windward Marches, ordinary geology, timber, soil,
and waterways supply the backbone of daily craft:

- **Lowland valleys, farmsteads, and trade roads (T1–T2):** Flax, hemp,
  gleaned grain, rough timber, alder sapwood, oak bark, healer's root, wild
  grapes, river watercress, bog iron, surface iron/copper/silver veins, coal
  dust, sandstone and gritstone whetstones, and common hides.
  *Representative zones:* `amber_valley`, `ashwick`, `east_road_to_greenford`,
  `south_road`, `river_road`, `thornwall_outskirts`, `marches_spur_road`,
  `north_road`, `north_road_north`, `greywater_flats`, `kilnreach_works`,
  `kingsbarrow_vale`, `dustwalk_road`, `watchers_crossing`.
- **Distinct regional basins (T3):** Deeper geology and mature microclimates
  that give settlements their trade reputations — volcanic basalt-iron and
  basalt whetstones in `pothole_coulee`, lake-iron nodules and freshwater clams
  in `stillwater`, drowned-hunter hide and marsh willow bark in
  `stillwater_marsh`, gold ore and river spice at `the_confluence`, ironbark,
  silk cocoons, and wild truffles in `the_fernway`, and obsidian/raw gems in
  `thornwall_city` and `labyrinth_of_low_tunnels`.
- **Dangerous highland passes and deep wilderness (T4):** High-elevation ore
  seams, old-growth timber, and apex predators — mithril, cobalt-steel,
  garnet honing stones, drakehide, sapphires, and frost-berries along
  `cascade_pass_road`; old-growth yew, black ebony, veilbloom, dire-beast cuts,
  and nocturnal moonweave/moonpetal in `the_fernway_south`.

### 1.2 Deep Chrysalis Saturation & Fold Bleed (T3–T6)
The Chrysalis is native to Gaius — carried in soil, air, and water, rewriting
living tissue in response to survival, environment, and belief. Where the
organism concentrates in deep caverns, stagnant under-city runoff, or
reality-frayed pockets of the Fold, ordinary flora, fauna, and minerals mutate
into high-tier crafting stock:

- **Subterranean & urban runoff saturation (T3–T4):** `labyrinth_of_low_tunnels`
  (chrysalis shards, shadowcap mushrooms) and `new_plymouth_sewers` (shadow
  pelts, shadowsilk strands, volatile chrysalis essence, nocturnal ghost
  orchids).
- **Fold-warped & apex-saturated wilds (T5–T6):**
  - `instance_planar_oasis` (T5): Orichalcum ore, starwood boughs, chrysalis
    nectar fruit, first-bloom nectar, still-glass rosettes, jade, and rubies.
  - `ironwind_steppe` (T6): Wind-scoured frontier where apex beasts yield
    apex-beast hides, heart cuts, mockingbird amber, and the steppe's signature
    T6 material (`gale-sinew-steppe`).
  - `the_foldweave` (T6): Deepest Chrysalis/Fold convergence on Thera —
    chrysalis-alloy ore, scab-chitin plate, chrysalis-silk strands,
    chrysalis-heart geodes, chorus shards, ironwood thorn-hearts, and the
    zone's exclusive T6 weave (`folded-space-silk`).

### 1.3 Ten-Thousand-Year-Old Crash Debris & Buried Hulls (T5–T6 Old-Tech)
Ten millennia ago, the colony mission's fourth ship — the lander — tore open in
the eastern highlands, leaving nearly a mile of dark, light-absorbing,
Chrysalis-resistant hull spine jutting through the ridge past Irongate. After
Cynane leaves her father's disc seated in the southeastern recess (the novel's
handoff into DOGMud), dormant relays and lower quarantine holds wake across the
wreckage.

Because the lander's hull never drifted across the continent, **old-tech T5
materials are strictly localized by geography**:

- **`crash_site_interior` (T5, `allow_interior: true`):** The sole full-spectrum
  old-tech salvage ground. All seven old-tech T5 materials lean heavily here
  (`5.0x`): `titanium-ore`, `raw-reactor-glass`, `raw-carbon-composite`,
  `ballistic-polymer-hide`, `aramid-filament`, `raw-coldlight-crystal`, and
  `cryo-ration-concentrate`, alongside `diamond-dust-hone` (`3.0x`).
- **`eastern_highlands` (T6, surface crash ridge):** Ten thousand years of
  frost heave, landslides, and storms weather sparse hull fragments onto the
  outer ridge. Only the three durable surface-exposed old-tech materials may
  appear here at low weights (`titanium-ore: 0.5`, `raw-reactor-glass: 0.4`,
  `raw-coldlight-crystal: 0.4`), alongside native alpine T5–T6 finds
  (`adamantium-ore`, `rough-diamond`, `diamond-dust-hone`,
  `stormfront-residue` during storms, and the ridge's T6 allowlisted
  `grey-relic`). The four sealed-hull interior materials
  (`raw-carbon-composite`, `ballistic-polymer-hide`, `aramid-filament`,
  `cryo-ration-concentrate`) are explicitly excluded (`0`).
- **Every other enabled zone on Thera:** All seven old-tech T5 tags are
  excluded (`0`) in any T5–T6 zone outside the crash ridge (`instance_planar_oasis`,
  `ironwind_steppe`, `the_foldweave`), and naturally unreachable in T1–T4
  zones. This isolation is enforced permanently by `TestZoneGatheringWorldGuard`.

---

## 2. T1–T6 Zone Tiering Rubric

Gathering is governed by `zone-config.yaml` (`gathering:` block), validated at
boot and shared identically by players and autonomous NPC foragers.

### 2.1 How `max_tier` and the Geometric Rarity Ladder Work
- **Skill does not cap tier; geography does.** DOGMud has no player skill cap.
  A gatherer's `Search` skill (paired with Perception via `CalcSearchScore`)
  drives roll success against biome difficulty (`ForageBiomeDifficulty`) and
  quality grade (`poor` / `standard` / `fine`).
  The zone's `max_tier` determines which material tiers physically exist in
  that territory (`1..max_tier`).
- **3x Geometric Tier Ladder (`GatherTierRarityBase`, default `3.0`):**
  Across active tiers `1..max_tier`, tier `t` receives weight
  `GatherTierRarityBase^(max_tier - t)` (`1 : 3 : 9 : 27 : 81 : 243` across
  T6..T1). Higher-tier zones still yield common local stock on most rolls,
  while top-tier finds feel genuinely rare and worth hauling home.
- **Shared vs. discipline-specific base weights:** Multi-discipline categories
  (`raw_ore`, `raw_wood`, `raw_hide`, `raw_gem`, `raw_essence`) carry a higher
  base weight than single-discipline categories (`whetstone`, `raw_stone`,
  `fuel`, `raw_fiber`, `raw_herb`, `raw_reagent`, `raw_produce`, `raw_meat`,
  `spice`, `raw_parchment`), configured via balance knobs so broad crafter
  demand stays fed without starving specialist disciplines.
- **Boss-exclusive items (`drop_only: true`):** Capstone cores and encounter
  trophies marked `drop_only: true` are filtered out inside
  `BuildZoneGatherPool` regardless of tier, category, or allowlist.

### 2.2 Assigning `max_tier` to a Zone

| Band | `max_tier` | Danger, Distance & Story Role | Shipped Count (48 Zones) |
|---|---:|---|---:|
| **Disabled** | `enabled: false` | Safe city districts, ferries, jails, tutorial/meta rooms, and arena/test hubs. Hides the touch-deck Forage button cleanly. | 17 |
| **Starter** | `1` | Low-danger valleys, hamlet skirts, farm roads, and trashheaps close to spawn. Guarantees T1 baseline mats (`iron-ore`, `raw-hide`, `raw-flax`, `rough-timber`) stay reachable early. | 7 |
| **Early-Mid** | `2` | Connecting roads, marshes, kilns, barrows, and outer crossings between settlements. Introduces regional flavor without lethal mobs. | 9 |
| **Regional** | `3` | Signature economic basins and mid-tier dungeons (`pothole_coulee`, `stillwater`, `stillwater_marsh`, `the_confluence`, `the_fernway`, `thornwall_city`, `labyrinth_of_low_tunnels`). | 7 |
| **Dangerous Rare** | `4` | High-risk passes, deep old-growth, and hazardous under-city sewers (`cascade_pass_road`, `the_fernway_south`, `new_plymouth_sewers`). | 3 |
| **Endgame** | `5` | Lethal, story-pivotal endgame grounds (`crash_site_interior`, `instance_planar_oasis`). | 2 |
| **Apex** | `6` | The continent's most dangerous frontier/anomaly zones (`eastern_highlands`, `ironwind_steppe`, `the_foldweave`). Each declares an explicit `t6_allowlist` so T6 materials stay unique to their home zone. | 3 |

**Rule of thumb:** Never bump a safe road to T4+ just to make a rare mat
convenient. If a crafter in New Plymouth wants mithril or titanium, they should
either brave `cascade_pass_road` / `crash_site_interior` themselves or trade
with someone who did.

---

## 3. Regional Identity & Lean Authoring Rules

Every enabled zone should have a clear answer to one question: **"What do
travelers and caravans come here to gather?"**

### 3.1 Signature Leans (`2.0x`–`5.0x`)
- Pick **2 to 6 signature material tags** that match the zone's geology,
  ecology, and questline:
  - **`2.0x`–`2.5x`**: Secondary local specialties (e.g., `wild-grapes: 2.0` on
    `east_road_to_greenford`, `saffron-threads: 2.0` in `stillwater`).
  - **`3.0x`–`3.5x`**: Headline regional exports that define the zone's identity
    (e.g., `basalt-iron: 3.5` in `pothole_coulee`, `lake-iron-nodule: 3.5` in
    `stillwater`, `ironbark: 3.0` in `the_fernway`, `mithril-ore: 3.0`
    on `cascade_pass_road`).
  - **`4.0x`–`5.0x`**: Iconic endgame concentrations where the setting itself
    is built around the material (e.g., `5.0x` old-tech leans in
    `crash_site_interior`; `4.0x` Chrysalis leans in `the_foldweave`;
    `adamantium-ore: 4.0` on `eastern_highlands`).
- Do not lean every tag in a category. If everything is `3.0x`, nothing stands
  out.

### 3.2 Ecological Exclusions (`0`)
- Setting `leans[tag]: 0` removes that material from the zone's pool even if
  its tier and category match.
- Use `0` to prevent world-breaking leaks:
  - Exclude all 7 old-tech T5 tags from non-crash T5–T6 zones.
  - Exclude sealed-hull interior old-tech tags from `eastern_highlands`.
  - Exclude biome-inappropriate specialty items if a broad category would
    otherwise pull them in.

### 3.3 Nocturnal & Storm Phenomena (`night_leans` / `storm_leans`)
- Items with `gather_condition: night` or `gather_condition: storm` only enter
  the pool when the matching world state is active.
- Use `night_leans` and `storm_leans` to spotlight atmospheric rare finds:
  - `new_plymouth_sewers`: `night_leans: {ghost-orchid: 3.0}`
  - `the_fernway_south`: `night_leans: {moonweave-fiber: 3.0, moonpetal: 2.5}`
  - `eastern_highlands`: `storm_leans: {stormfront-residue: 4.0}`
- Note: `night_leans` and `storm_leans` override base `leans[tag]` when active;
  if both night and storm are active on the same tag, `BuildZoneGatherPool`
  multiplies `nightMult * stormMult`.

### 3.4 Interior Gathering (`allow_interior: true`)
- By default, `"interior"` rooms are **not** forageable — players should never
  forage timber or ore off a tavern floor or inside a New Plymouth townhouse.
- Set `allow_interior: true` **strictly** for ruined, cavernous, or wreckage
  interiors where the entire zone's exploration loop takes place indoors (such
  as `crash_site_interior`, where 31/31 rooms use the `interior` biome). Never
  enable `allow_interior` on city districts or inhabited buildings.
- All other enabled zones must have at least one room whose biome is in
  `forager.ForageDifficulty` (`farmland`, `forest`, `land`, `swamp`, `shore`,
  `water`, `cave`, `mountains`, `cliffs`, `plains`, `dense_forest`, `river`,
  `sewer`, `spiderweb`, `ether`).

### 3.5 Strict T6 Allowlists (`t6_allowlist`)
- `t6_allowlist` is only valid when `max_tier == 6`, and T6 materials never
  appear unless explicitly listed by tag.
- Keep each T6 material tied to a single thematic home (`grey-relic` on
  `eastern_highlands`, `gale-sinew-steppe` on `ironwind_steppe`,
  `folded-space-silk` in `the_foldweave`) so apex expeditions stay distinct.

---

## 4. Trade, Autonomous Gatherers & Caravan Expansion Blueprint (`CE-M4`, `#1156`)

Regional gathering turns Thera's map into a real economic geography rather than
a flat list of crafting menus.

### 4.1 How Regional Scarcity Drives Travel & Trade
- **Hub vs. Hinterland:** Major crafting hubs (New Plymouth's districts,
  Greenford, Hartcharn) disable gathering (`enabled: false`). Crafters in town
  rely on raw materials hauled in from surrounding roads, ferries, and frontier
  basins.
- **Natural Trade Corridors:**
  - *Pothole Coulee / Kilnreach* -> basalt-iron, basalt whetstones, coal dust,
    tin-copper ore, obsidian -> smithies in Thornwall and New Plymouth.
  - *Stillwater / Stillwater Marsh* -> lake-iron, freshwater clams, saffron,
    marsh willow bark, drowned-hunter hide -> river barges and north-road
    caravans into New Plymouth.
  - *The Fernway & Fernway South* -> ironbark, silk cocoons, wild truffles,
    old-growth yew, black ebony, moonweave -> tailors, bowyers, and cooks
    across the Marches.
  - *Cascade Pass & Eastern Highlands* -> mithril, cobalt-steel, frost-berries,
    adamantium, diamonds, stormfront residue -> high-risk highland runs and
    expedition resale.
  - *Crash Site Interior & The Foldweave* -> old-tech alloys/polymers and
    mutated Chrysalis materials -> endgame group hauls and auction-house trade.

### 4.2 Autonomous NPC Gatherers (Current Live Wiring)
Existing autonomous foragers — **Tova** (`stillwater_marsh`), **Halix**
(`ironwind_steppe`), and **Kessa** (`the_fernway_south`) — run through the same
`actions.Forage` -> `forager.ForageCore` pipeline as players. They inherit each
zone's `zone-config.yaml` `gathering:` rules automatically. Tova and Halix
deliver gathered stock to local town vendors via `forager.SellToVendor`, while
Kessa hands her hauls off to the North Road caravan at her meeting point
(`MeetingRoom: 4038`). All three overflow surplus into sanctuary lockboxes that
feed cross-zone vendor gaps via `forager.BackfillVendorFromChests`.

### 4.3 `CE-M4` (`#1156`) Expansion Blueprint
Future living-world expansion tracked in issue `#1156` builds directly on the
48-zone gathering distribution:
1. **New Regional NPC Gatherers (T2–T3 Basins):** Add autonomous gatherers
   beyond Tova/Halix/Kessa to cover key resource basins that currently rely
   solely on player harvesting — e.g. a Pothole Coulee / Kilnreach miner
   (basalt-iron, whetstones, coal), a Cascade Pass / North Road prospector
   (silver, mithril, garnet stones), and a Confluence / River Road harvester
   (gold panning, river spice, clams).
2. **Caravan & Barge Material Circulation:** Connect regional lockboxes and
   supply buckets to travelling caravan and river-barge routes so New Plymouth
   and Greenford shops reflect real hinterland supply (and shortages when
   routes are disrupted).
3. **Rare-Find World Rumors:** Propagate notable T4+ gathering finds (such as
   stormfront residue on the highlands, moonweave in the deep Fernway, or
   old-tech salvage pulled from the hull) into town criers and tavern rumor
   hooks so players learn where rare materials come from through in-world play
   rather than out-of-game wikis.

---

## 5. Authoring Checklist for New Zones

Whenever you create a new zone (following `docs/worldbuilding/ZONE_EXPANSION.md`)
or rework an existing zone's ecology, complete every step below:

1. **Decide gathering eligibility:**
   - Safe city district, ferry, jail, or meta/arena zone? Set `gathering: { enabled: false }`.
   - Playable wilderness, road, cavern, sewer, or ruin? Set `enabled: true` and
     pick `max_tier` (`1`–`6`) using the Section 2.2 rubric.
2. **Verify biome compatibility:**
   - Confirm at least one room in the zone uses a biome accepted by
     `forager.ForageBiomeDifficulty(biome, allowInterior)`.
   - Only set `allow_interior: true` for ruined/wreckage interiors (never
     inhabited buildings).
3. **Select categories & regional identity:**
   - Choose `categories` that fit the zone's geography and quests.
   - Add 2–6 signature `leans` (`2.0`–`5.0`).
   - Add `night_leans` / `storm_leans` if the zone features nocturnal or storm
     materials.
   - Explicitly set `0` leans to exclude ecologically inappropriate materials
     (mandatory for all 7 old-tech T5 tags in any non-crash T5–T6 zone).
   - If `max_tier == 6`, declare a focused `t6_allowlist` (and verify no
     `drop_only` item is listed).
4. **Run boot & world-guard verification:**
   - Confirm `rooms.ValidateZoneGatheringAgainstCatalog` passes with zero
     errors (validates category names, lean tag spelling, `t6_allowlist`
     existence, and `drop_only` exclusion at boot).
   - Run `go test ./internal/guards/... -run TestZoneGatheringWorldGuard` to
     verify 100% zone coverage, T1–T6 gatherable reachability via
     `forager.ReachableItemsForZone`, old-tech isolation, biome sanity, and
     quest-forage parity.
5. **Update living-economy hooks (if applicable):**
   - If the new zone introduces a major T2–T3 resource basin, note any planned
     NPC gatherer, caravan route, or rumor hook against `#1156` (`CE-M4`).
