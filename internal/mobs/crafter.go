package mobs

import (
	"time"

	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/crafting"
	"github.com/GoMudEngine/GoMud/internal/gametime"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/itemvalue"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mudlog"
	"github.com/GoMudEngine/GoMud/internal/shops"
	"github.com/GoMudEngine/GoMud/internal/skills"
	"github.com/GoMudEngine/GoMud/internal/util"
)

// saveShopFn is the shop-persistence hook used by executeCraft and the
// salvage path. Tests override this variable to avoid disk I/O while
// still asserting that persistence is called after a craft or salvage.
var saveShopFn = func(zone string, mobId int, roomId int) error {
	return shops.SaveShop(zone, mobId, roomId)
}

// CraftResult describes the outcome of a crafter mob's tick, so the calling
// hook can emit room messages and world events without import cycles.
type CraftResult struct {
	Success      bool
	RecipeName   string
	RecipeId     string // the crafted recipe's id; empty for salvage and restock-only results
	OutputItemId int
	SkillMinimum int
	MobName      string
	Zone         string
	Salvaged     bool // true when the action was a salvage rather than a craft
	Restocked    bool // true when the supply cart delivered materials this tick
}

// RegisterMobShop seeds a ShopInventory for a mob that has a legacy shop or
// crafter materials. It merges:
//   - legacy Character.Shop items (each gets RestockQty=5, MaxStock=20)
//   - CrafterRestockMaterials (RestockQty=3, MaxStock=10)
//   - CrafterRecipeIds → KnownRecipes
//
// If neither shop items nor crafter materials are present, it does nothing.
// The mob's starting gold from the YAML is respected; a floor of 500 is
// applied so merchants always have meaningful purchasing power.
func RegisterMobShop(mob *Mob) {
	hasSaleItems := len(mob.Character.Shop) > 0
	hasCrafter := mob.Crafter && (len(mob.CrafterRestockMaterials) > 0 || len(mob.CrafterRecipeIds) > 0)

	if !hasSaleItems && !hasCrafter {
		return
	}

	// Seed gold from the mob's YAML (mob.Character.Gold). Apply a 500g
	// floor so any merchant has meaningful purchasing power even if a
	// content edit accidentally drops it to zero. Per spec section 3
	// (per-vendor audit), specialists set 1000g and generals set 5000g
	// in their YAMLs — this is what flows through to StartingGold.
	startingGold := max(mob.Character.Gold, 500)

	template := shops.ShopInventory{
		Gold:         startingGold,
		StartingGold: startingGold,
		KnownRecipes: append([]string{}, mob.CrafterRecipeIds...),
	}

	seen := map[int]bool{}

	// Helper: derive MaxStock from rarity tier × mob multiplier; fall
	// back to the legacy constant when the item has no rarity_tier.
	maxStock := func(itemId, fallback int) int {
		if got := shops.EffectiveMaxStock(itemId, mob.StockMultiplier); got > 0 {
			return got
		}
		return fallback
	}

	// Seed from legacy shop items (unlimited stock → restocked each cycle).
	for _, si := range mob.Character.Shop {
		if si.ItemId <= 0 || seen[si.ItemId] {
			continue
		}
		seen[si.ItemId] = true
		template.Stock = append(template.Stock, shops.StockEntry{
			ItemId:     si.ItemId,
			RestockQty: 5,
			MaxStock:   maxStock(si.ItemId, 20),
		})
	}

	// Seed crafter restock materials (ingredients the supply cart delivers).
	for _, itemId := range mob.CrafterRestockMaterials {
		if itemId <= 0 || seen[itemId] {
			continue
		}
		seen[itemId] = true
		template.Stock = append(template.Stock, shops.StockEntry{
			ItemId:     itemId,
			RestockQty: 3,
			MaxStock:   maxStock(itemId, 10),
		})
	}

	template.CraftSupport = mob.ShopCraftSupport
	shops.RegisterShop(mob.Zone, int(mob.MobId), mob.HomeRoomId, template)
}

// PrewarmShopForSpawnPlacement pre-registers a shop in the cache for
// a (mob template, room) placement WITHOUT spawning the actual mob.
// Used at boot to seed the economy/health dashboard with every shop
// the world knows about, including ones in zones no player has
// visited yet.
//
// Builds a synthetic *Mob with the template's shop config but the
// supplied roomId, then delegates to RegisterMobShop. The synthetic
// mob is discarded after RegisterShop runs — only the cache entry
// persists. Idempotent: RegisterShop short-circuits on a cache hit
// (and its existing CraftSupport auto-migration handles the case
// where a real mob spawn later registers with the same key).
func PrewarmShopForSpawnPlacement(template *Mob, roomId int) {
	if template == nil || roomId <= 0 {
		return
	}
	synthetic := Mob{
		MobId:                   template.MobId,
		Zone:                    template.Zone,
		HomeRoomId:              roomId,
		Crafter:                 template.Crafter,
		CrafterRestockMaterials: template.CrafterRestockMaterials,
		CrafterRecipeIds:        template.CrafterRecipeIds,
		ShopCraftSupport:        template.ShopCraftSupport,
		StockMultiplier:         template.StockMultiplier,
	}
	synthetic.Character.Shop = template.Character.Shop
	synthetic.Character.Gold = template.Character.Gold
	RegisterMobShop(&synthetic)
}

// TickMobShopRestock fires per-tier restock cycles based on each
// rarity tier's configured cadence. A shop with stock entries across
// multiple tiers sees fast cycles for commons (tier 50) and slow
// cycles for rares (tier 10), matching the per-tier cadence config.
//
// Returns true if any tier fired this tick.
func TickMobShopRestock(mob *Mob) bool {
	if mob.Crafter {
		return false // crafters use TickMobCraft path
	}
	shopInv := shops.GetShopInventory(mob.Zone, int(mob.MobId), mob.HomeRoomId)
	if shopInv == nil {
		return false
	}
	if shopInv.LastRestockByTier == nil {
		shopInv.LastRestockByTier = map[int]uint64{}
	}

	b := configs.GetBalanceConfig()
	roundCount := util.GetRoundCount()
	// Integer division: RoundsPerDay is typically not divisible by 24
	// (e.g., 900/24=37, truncating from 37.5). The sub-round-per-hour
	// drift is negligible (<2% cadence error even at tier-10).
	roundsPerHour := uint64(configs.GetTimingConfig().RoundsPerDay) / 24

	anyFired := false
	for _, tier := range []int{50, 40, 30, 20, 10} {
		hours := shops.RestockCadenceHours(b, tier)
		if hours <= 0 {
			continue
		}
		cadence := uint64(hours) * roundsPerHour
		last := shopInv.LastRestockByTier[tier]
		if last == 0 {
			shopInv.LastRestockByTier[tier] = roundCount
			continue
		}
		if roundCount-last < cadence {
			continue
		}
		shopInv.LastRestockByTier[tier] = roundCount
		if shopInv.RestockTier(tier) {
			anyFired = true
		}
	}
	return anyFired
}

// TickMobShopBaselineRestock gives a non-crafter vendor in a caravan-served
// zone the baseline common-tier (50/40) self-refill that crafters already get
// via TickMobCraft. Cadence-gated on the tier-50 restock cadence (keyed in
// LastRestockByTier[50]); tops up only RestockQty>0 tier-50/40 items via
// RestockBaselineTiers -- rare goods (tier 30/20/10) stay caravan-gated. No-op
// for crafters (they use the TickMobCraft path) and for mobs without a shop.
// Returns true if any stock was added.
func TickMobShopBaselineRestock(mob *Mob) bool {
	if mob.Crafter {
		return false
	}
	shopInv := shops.GetShopInventory(mob.Zone, int(mob.MobId), mob.HomeRoomId)
	if shopInv == nil {
		return false
	}
	if shopInv.LastRestockByTier == nil {
		shopInv.LastRestockByTier = map[int]uint64{}
	}
	b := configs.GetBalanceConfig()
	roundCount := util.GetRoundCount()
	roundsPerHour := uint64(configs.GetTimingConfig().RoundsPerDay) / 24
	hours := shops.RestockCadenceHours(b, 50)
	if hours <= 0 {
		return false
	}
	cadence := uint64(hours) * roundsPerHour
	if cadence == 0 {
		// RoundsPerDay too coarse to represent a 1-hour cadence (e.g. default
		// RoundsPerDay=20 gives roundsPerHour=0). Skip baseline restock rather
		// than treating every tick as "past cadence".
		return false
	}
	last := shopInv.LastRestockByTier[50]
	if last == 0 {
		shopInv.LastRestockByTier[50] = roundCount
		return false
	}
	if roundCount-last < cadence {
		return false
	}
	shopInv.LastRestockByTier[50] = roundCount
	return shopInv.RestockBaselineTiers()
}

// TickMobCraft fires on every crafter mob idle tick. Per-tier
// restock cadences gate actual stock additions (commons hourly,
// rares every 5 days), but recipe evaluation and salvage logic
// run on every tick so the crafter can react to depletion quickly.
// Returns a CraftResult summarizing what (if anything) the crafter
// did on this tick. Returns nil when the mob is not a crafter, the
// crafting feature is disabled, or the mob is in combat.
//
// room is the crafter's room, threaded to the craft roll for the crafter's
// sight ramp (lighting plan 5b, messaging.SightMult). mobs cannot import
// rooms or combat, so the caller converts: pass nil (unity) when the room did
// not load, never a typed-nil *rooms.Room.
func TickMobCraft(mob *Mob, room messaging.RoomVisibility) *CraftResult {
	if !mob.Crafter {
		return nil
	}
	b := configs.GetBalanceConfig()
	if !bool(b.CrafterEnabled) {
		return nil
	}
	if mob.Character.IsInCombat() {
		return nil
	}

	// Chunk 3.2: schedule activity gate. If the mob has a schedule, crafting
	// only fires when the current segment has activity: craft. Mobs without
	// a schedule_id are unaffected.
	if mob.ScheduleId != "" {
		if s := GetSchedule(mob.ScheduleId); s != nil {
			seg := s.CurrentSegment(gametime.GetDate().Hour24)
			if seg == nil || seg.Activity != "craft" {
				return nil
			}
		}
	}

	roundCount := util.GetRoundCount()
	// Integer division: RoundsPerDay is typically not divisible by 24
	// (e.g., 900/24=37, truncating from 37.5). The sub-round-per-hour
	// drift is negligible (<2% cadence error even at tier-10).
	roundsPerHour := uint64(configs.GetTimingConfig().RoundsPerDay) / 24

	// ── ShopInventory path ─────────────────────────────────────────────────
	shopInv := shops.GetShopInventory(mob.Zone, int(mob.MobId), mob.HomeRoomId)

	if shopInv != nil {
		if shopInv.LastRestockByTier == nil {
			shopInv.LastRestockByTier = map[int]uint64{}
		}

		caravanServed := b.IsCaravanServedZone(mob.Zone)
		restocked := false
		for _, tier := range []int{50, 40, 30, 20, 10} {
			hours := shops.RestockCadenceHours(b, tier)
			if hours <= 0 {
				continue
			}
			cadence := uint64(hours) * roundsPerHour
			last := shopInv.LastRestockByTier[tier]
			if last == 0 {
				shopInv.LastRestockByTier[tier] = roundCount
				continue
			}
			if roundCount-last < cadence {
				continue
			}
			shopInv.LastRestockByTier[tier] = roundCount
			if caravanServed {
				if tier == 50 || tier == 40 {
					// Caravan-served zones: common tiers (50/40) still refill via
					// the ticker as a baseline. Rarer tiers (30/20/10) depend on
					// caravan/forager deliveries — the ticker advances their
					// timestamp above to prevent drift if zone-status changes,
					// but does not add stock here.
					if shopInv.RestockTier(tier) {
						restocked = true
					}
				}
				// Intentional no-op for tiers 30/20/10 in caravan-served zones.
			} else {
				if shopInv.RestockTier(tier) {
					restocked = true
				}
			}
		}

		cfg := shops.PricingConfigFromBalance()
		// Per-ingredient reserve: the crafter will not consume an ingredient
		// if doing so would drop its stock below MaxStock×reservePct (floor 1).
		// This keeps at least 25% (by default) of each ingredient available
		// for players to buy rather than draining the shop to a single unit.
		reservePct := float64(b.CrafterIngredientReservePct)

		// Build full recipe list: mob's known recipes + shop's known recipes
		recipeIds := mergeRecipeIds(mob.CrafterRecipeIds, shopInv.KnownRecipes)

		// Helper to tag restock on any result.
		tagRestock := func(r *CraftResult) *CraftResult {
			if r != nil {
				r.Restocked = restocked
			}
			return r
		}

		// ── Priority 1: Self-gear upgrade ──────────────────────────────────
		if selfRecipe := pickSelfGearRecipe(mob, recipeIds, shopInv, reservePct); selfRecipe != nil {
			return tagRestock(executeCraftWithReserve(mob, selfRecipe, shopInv, room, shops.ReservePercent, reservePct))
		}

		// ── Priority 2: Profitable craft ──────────────────────────────────
		craftDecision := shops.EvaluateCraftOptionsForCrafter(recipeIds, shopInv, cfg, reservePct, mob.Character.Name)
		if craftDecision != nil {
			recipe := crafting.GetRecipe(craftDecision.RecipeId)
			if recipe != nil {
				return tagRestock(executeCraftWithReserve(mob, recipe, shopInv, room, shops.ReservePercent, reservePct))
			}
		}

		// ── Priority 3: Profitable salvage ────────────────────────────────
		salvageDecision := shops.EvaluateSalvageOptions(shopInv, cfg)
		if salvageDecision != nil {
			shopInv.RemoveStockAtRound(salvageDecision.ItemId, 1, util.GetRoundCount())
			spec := items.GetItemSpec(salvageDecision.ItemId)
			if spec != nil {
				for _, ret := range spec.SalvageReturns {
					matSpec := items.FindSpecByComponentTag(ret.ItemTag)
					if matSpec != nil {
						shopInv.AddStockAtRound(matSpec.ItemId, ret.Quantity, util.GetRoundCount())
					}
				}
			}
			if err := saveShopFn(mob.Zone, int(mob.MobId), mob.HomeRoomId); err != nil {
				mudlog.Warn("TickMobCraft salvage save", "mob", mob.Character.Name, "error", err)
			}
			return &CraftResult{
				Success:      true,
				OutputItemId: salvageDecision.ItemId,
				MobName:      mob.Character.Name,
				Zone:         mob.Character.Zone,
				Salvaged:     true,
				Restocked:    restocked,
			}
		}

		// No craft or salvage this tick, but restock may have happened.
		if restocked {
			return &CraftResult{
				Restocked: true,
				MobName:   mob.Character.Name,
				Zone:      mob.Character.Zone,
			}
		}
		return nil
	}

	// ── Legacy path (no ShopInventory) ────────────────────────────────────
	// Restock materials into backpack — suppressed for caravan-served zones.
	if !b.IsCaravanServedZone(mob.Zone) {
		for _, itemId := range mob.CrafterRestockMaterials {
			itm := items.New(itemId)
			// A new restock the crafter cannot carry is simply not made.
			if itm.ItemId > 0 && !mob.Character.StoreItem(itm) {
				break
			}
		}
	}

	// Pick a recipe and attempt it immediately
	recipe := pickEligibleRecipe(mob)
	if recipe == nil {
		return nil
	}

	return executeCraftLegacy(mob, recipe, room)
}

// mergeRecipeIds combines two slices of recipe IDs, deduplicating them.
func mergeRecipeIds(a, b []string) []string {
	seen := make(map[string]struct{}, len(a)+len(b))
	result := make([]string, 0, len(a)+len(b))
	for _, id := range a {
		if _, ok := seen[id]; !ok {
			seen[id] = struct{}{}
			result = append(result, id)
		}
	}
	for _, id := range b {
		if _, ok := seen[id]; !ok {
			seen[id] = struct{}{}
			result = append(result, id)
		}
	}
	return result
}

// pickSelfGearRecipe finds a recipe whose output is an equipment upgrade for
// the mob. Returns nil if no upgrade recipe is craftable with current stock.
// reservePct is the per-ingredient reserve fraction; see HasMaterialsWithReservePct.
func pickSelfGearRecipe(mob *Mob, recipeIds []string, shopInv *shops.ShopInventory, reservePct float64) *crafting.RecipeSpec {
	for _, recipeId := range recipeIds {
		recipe := crafting.GetRecipe(recipeId)
		if recipe == nil || recipe.Output.ItemId <= 0 {
			continue
		}
		if crafting.IsEnchantingRecipe(recipe) {
			continue
		}

		// Upgrade check via the consolidated itemvalue primitive.
		// The new API handles slot-conflict math (e.g., 2H weapons
		// displacing both Weapon and Offhand) internally.
		profile := itemvalue.ProfileFor(mob.Archetype, mob.BehaviorArchetype)
		candidate := items.New(recipe.Output.ItemId)
		if !itemvalue.IsUpgrade(&mob.Character, profile, candidate) {
			continue
		}

		// Skip if shop output is already at MaxStock. Without this, mobs
		// with self-gear-able recipes spam-craft forever — the 2026-05-06
		// routing fix sends crafted self-gear to the shop instead of the
		// mob's body, so IsUpgrade keeps returning true (the mob never
		// actually equips). Stock caps silently in AddStockAtRound; the
		// craft message still fires, ingredients are still consumed, but
		// nothing visible appears. Mirrors EvaluateCraftOptions:160.
		affixedCount := 0
		for _, a := range shopInv.AffixedStock {
			if a.Item.ItemId == recipe.Output.ItemId {
				affixedCount++
			}
		}
		if entry := shopInv.GetStock(recipe.Output.ItemId); entry != nil && entry.Current+affixedCount >= entry.MaxStock {
			continue
		}
		if recipe.Stage != crafting.StageLegacy {
			if capLimit := int(configs.GetBalanceConfig().ShopAffixedStockCap); capLimit > 0 && affixedCount >= capLimit {
				continue
			}
		}

		// Check materials are available (respecting reservePct and RequireOwnComponents)
		if !shops.HasMaterialsWithReservePctForCrafter(recipe, shopInv, reservePct, mob.Character.Name) {
			continue
		}

		return recipe
	}
	return nil
}

// executeCraft performs a craft attempt using ShopInventory with zero stock
// reserve (used by direct unit tests that drain a 2-unit stock to 0). Production
// ticks call executeCraftWithReserve with shops.ReservePercent so deduction
// matches the HasMaterialsWithReservePctForCrafter / EvaluateCraftOptionsForCrafter
// gate in lockstep.
func executeCraft(mob *Mob, recipe *crafting.RecipeSpec, shopInv *shops.ShopInventory, room messaging.RoomVisibility) *CraftResult {
	return executeCraftWithReserve(mob, recipe, shopInv, room, shops.ReserveFixed, 0)
}

// executeCraftWithReserve performs a craft attempt using ShopInventory for
// material tracking via the unified shops.ResolveRecipeIngredients +
// shops.ConsumeShopIngredients path. On success, the output is added directly
// to shopInv stock (Stock for legacy recipes, AffixedStock for staged recipes).
// room is the crafter's room for the sight ramp; nil is unity.
func executeCraftWithReserve(mob *Mob, recipe *crafting.RecipeSpec, shopInv *shops.ShopInventory, room messaging.RoomVisibility, mode shops.ReserveMode, reserveVal float64) *CraftResult {
	round := util.GetRoundCount()
	cfg := shops.PricingConfigFromBalance()

	emptyResult := &CraftResult{
		RecipeName:   recipe.Name,
		RecipeId:     recipe.RecipeId,
		OutputItemId: recipe.Output.ItemId,
		SkillMinimum: recipe.SkillMinimum,
		MobName:      mob.Character.Name,
		Zone:         mob.Character.Zone,
	}

	// Resolve and atomically consume ingredients through the single unified
	// shop resolver (supports ItemTag, MaterialCategory, Stock reserves,
	// AffixedStock components with live CraftedData, and RequireOwnComponents).
	picks, ok := shops.ResolveRecipeIngredients(recipe, shopInv, cfg, mode, reserveVal, mob.Character.Name)
	if !ok {
		mudlog.Warn("executeCraft ResolveRecipeIngredients failed", "mob", mob.Character.Name, "recipe", recipe.RecipeId)
		return emptyResult
	}
	planned := make([]items.Item, len(picks))
	for i, p := range picks {
		planned[i] = p.Item
	}
	if err := crafting.ValidateConsumedUniqueMaterials(planned); err != nil {
		mudlog.Warn("executeCraft Unique material guard", "mob", mob.Character.Name, "recipe", recipe.RecipeId, "error", err)
		return emptyResult
	}
	consumed, ok := shops.ConsumeShopIngredients(shopInv, picks, round)
	if !ok {
		mudlog.Warn("executeCraft ConsumeShopIngredients failed", "mob", mob.Character.Name, "recipe", recipe.RecipeId)
		return emptyResult
	}

	skillLevel := mob.Character.GetSkillLevel(skills.SkillTag(recipe.Skill))

	// U10b-1b: the craft contest, priced on the materials ACTUALLY DEDUCTED.
	//
	// This used to pass the neutral 1.0 tier, because the only resolution
	// available was the map-order one and feeding that into difficulty would
	// have made a shop's odds swing unobservably. Now that stock resolution is
	// deterministic, the shop is priced the same way a player is — otherwise the
	// same recipe would have different odds depending on who crafted it.
	craftScore := crafting.CraftScore(
		float64(mob.Character.GetStatValue(crafting.CraftPrimaryStat(recipe))), skillLevel)
	// sight ramp (plan 5b): the crafter needs to see.
	craftScore *= messaging.SightMult(&mob.Character, room)
	craftDiff := crafting.CraftDifficulty(
		recipe.SkillMinimum, crafting.DearestMaterialTier(consumed))

	result := &CraftResult{
		RecipeName:   recipe.Name,
		RecipeId:     recipe.RecipeId,
		OutputItemId: recipe.Output.ItemId,
		SkillMinimum: recipe.SkillMinimum,
		MobName:      mob.Character.Name,
		Zone:         mob.Character.Zone,
	}

	// U10b-1 Task 17: awarded above the branch, so a FAILED mob craft trains at
	// ProgressionFailureFraction instead of nothing. Ingredients are consumed
	// either way (see the persistence note below), so a failure already cost
	// the crafter something and taught them nothing.
	//
	// U10b-3 REMOVED the difficulty bonus from every craft site, this one
	// included, so the paragraph that used to stand here is now history worth
	// keeping short: U10b-1 had just ADDED the bonus to this path to match its
	// siblings, and U10b-3 removed it from all six a slice later. The net effect
	// on shopkeeper crafters is that they end where they started, and the
	// interim rate change never reached players.
	//
	// Recipe skill_minimum now does its work in DISCOVERY -- it gates which
	// recipes a crafter can learn and shades which one a discovery roll draws --
	// rather than making hard recipes train faster to make.
	contestRes := crafting.RunCraftContest(craftScore, craftDiff)
	salvageScore := crafting.CraftScore(
		float64(mob.Character.GetStatValue(skills.GetSkillPrimaryStat(string(skills.Salvage)))),
		mob.Character.GetSkillLevel(skills.Salvage)) * messaging.SightMult(&mob.Character, room)
	compRes, err := crafting.CompleteCraft(crafting.CraftCompletionRequest{
		Recipe:        recipe,
		CraftSkill:    mob.Character.CraftQualityLevel(skillLevel),
		MakerName:     mob.Character.Name,
		CraftedRound:  round,
		ConsumedItems: consumed,
		ContestResult: contestRes,
		HasContest:    true,
		SalvageScore:  salvageScore,
		SalvageDiff:   craftDiff,
	})
	if err != nil {
		mudlog.Warn("executeCraft CompleteCraft", "mob", mob.Character.Name, "recipe", recipe.RecipeId, "error", err)
		return result
	}

	mob.Character.AwardResolved(0, compRes.Succeeded, mob.Character.CandidateFor(recipe.Skill))

	capLimit := int(configs.GetBalanceConfig().ShopAffixedStockCap)
	if compRes.Succeeded {
		result.Success = true
		if recipe.Stage == crafting.StageLegacy {
			for _, out := range compRes.Outputs {
				if out.ItemId > 0 {
					shopInv.AddStockAtRound(out.ItemId, 1, round)
				}
			}
		} else {
			now := shops.ShelfNow()
			for _, out := range compRes.Outputs {
				if out.ItemId > 0 {
					shopInv.AddAffixedStock(out, out.EffectiveValue(), capLimit, time.Time{}, now)
				}
			}
		}
	} else if len(compRes.Salvaged) > 0 {
		now := shops.ShelfNow()
		for _, salv := range compRes.Salvaged {
			if salv.ItemId <= 0 {
				continue
			}
			if salv.CraftedData != nil || salv.Affixed {
				shopInv.AddAffixedStock(salv, salv.EffectiveValue(), capLimit, time.Time{}, now)
			} else {
				shopInv.AddStockAtRound(salv.ItemId, 1, round)
			}
		}
	}

	// Persist shop state after any craft attempt (success or failure both
	// consume ingredients; failing to save loses that consumption and any
	// output that was added this tick).
	if shopInv != nil {
		if err := saveShopFn(mob.Zone, int(mob.MobId), mob.HomeRoomId); err != nil {
			mudlog.Warn("executeCraft save", "mob", mob.Character.Name, "error", err)
		}
	}

	return result
}

// executeCraftLegacy performs a craft attempt using the mob's backpack for
// ingredient tracking. Used when no ShopInventory is registered. room is the
// crafter's room for the sight ramp; nil is unity.
func executeCraftLegacy(mob *Mob, recipe *crafting.RecipeSpec, room messaging.RoomVisibility) *CraftResult {
	skillLevel := mob.Character.GetSkillLevel(skills.SkillTag(recipe.Skill))

	result := &CraftResult{
		RecipeName:   recipe.Name,
		RecipeId:     recipe.RecipeId,
		OutputItemId: recipe.Output.ItemId,
		SkillMinimum: recipe.SkillMinimum,
		MobName:      mob.Character.Name,
		Zone:         mob.Character.Zone,
	}

	// U10b-1b: unlike the shop path above, this one consumes from a real
	// backpack, so SelectIngredients can name the concrete items and difficulty
	// rides on the materials actually spent. Selected BEFORE consumption, from
	// the same pool and traversal, so the two cannot disagree.
	backpack := mob.Character.GetAllBackpackItems()
	consumed := crafting.SelectIngredients(backpack, []items.Item{}, recipe)
	craftScore := crafting.CraftScore(
		float64(mob.Character.GetStatValue(crafting.CraftPrimaryStat(recipe))), skillLevel)
	// sight ramp (plan 5b): the crafter needs to see.
	craftScore *= messaging.SightMult(&mob.Character, room)
	craftDiff := crafting.CraftDifficulty(
		recipe.SkillMinimum, crafting.DearestMaterialTier(consumed))

	// Consume ingredients regardless of success
	remaining, _ := crafting.ConsumeIngredients(backpack, []items.Item{}, recipe)
	mob.Character.Items = remaining

	// U10b-1 Task 17: above the branch, win or lose. See the note in
	// executeCraft above for where the recipe-difficulty bonus went (U10b-3
	// moved it to discovery). Ingredients are consumed regardless of success
	// (just above), so a failed craft already cost the crafter materials.
	contestRes := crafting.RunCraftContest(craftScore, craftDiff)
	salvageScore := crafting.CraftScore(
		float64(mob.Character.GetStatValue(skills.GetSkillPrimaryStat(string(skills.Salvage)))),
		mob.Character.GetSkillLevel(skills.Salvage)) * messaging.SightMult(&mob.Character, room)
	compRes, err := crafting.CompleteCraft(crafting.CraftCompletionRequest{
		Recipe:        recipe,
		CraftSkill:    mob.Character.CraftQualityLevel(skillLevel),
		MakerName:     mob.Character.Name,
		CraftedRound:  util.GetRoundCount(),
		ConsumedItems: consumed,
		ContestResult: contestRes,
		HasContest:    true,
		SalvageScore:  salvageScore,
		SalvageDiff:   craftDiff,
	})
	if err != nil {
		mudlog.Warn("executeCraftLegacy CompleteCraft", "mob", mob.Character.Name, "recipe", recipe.RecipeId, "error", err)
		return result
	}

	mob.Character.AwardResolved(0, compRes.Succeeded, mob.Character.CandidateFor(recipe.Skill))

	if compRes.Succeeded {
		result.Success = true
		for _, out := range compRes.Outputs {
			if out.ItemId > 0 {
				mob.Character.Shop.StockItem(out.ItemId)
			}
		}
	} else {
		for _, salv := range compRes.Salvaged {
			if salv.ItemId > 0 {
				if !mob.Character.StoreItem(salv) {
					mudlog.Warn("executeCraftLegacy salvage store refused", "mob", mob.Character.Name, "itemId", salv.ItemId)
				}
			}
		}
	}

	return result
}

// pickEligibleRecipe finds a random recipe the mob can attempt (legacy path).
func pickEligibleRecipe(mob *Mob) *crafting.RecipeSpec {
	backpack := mob.Character.GetAllBackpackItems()
	var eligible []*crafting.RecipeSpec

	for _, recipeId := range mob.CrafterRecipeIds {
		recipe := crafting.GetRecipe(recipeId)
		if recipe == nil {
			continue
		}
		// Must match the mob's craft skill
		if recipe.Skill != mob.CrafterSkill {
			continue
		}
		// Skill minimum check
		skillLevel := mob.Character.GetSkillLevel(skills.SkillTag(recipe.Skill))
		if skillLevel < recipe.SkillMinimum {
			continue
		}
		// Ingredient check (mobs don't have a component bag)
		ok, _ := crafting.HasIngredients(backpack, []items.Item{}, recipe)
		if !ok {
			continue
		}
		eligible = append(eligible, recipe)
	}

	if len(eligible) == 0 {
		return nil
	}
	return eligible[util.Rand(len(eligible))]
}
