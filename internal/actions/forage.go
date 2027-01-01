package actions

import (
	"fmt"

	"github.com/GoMudEngine/GoMud/internal/acquire"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/crafting"
	"github.com/GoMudEngine/GoMud/internal/forager"
	"github.com/GoMudEngine/GoMud/internal/gametime"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mutations"
	"github.com/GoMudEngine/GoMud/internal/refusal"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/skills"
)

// forageCoreFn is the pure forage roller used by Forage, defaulting to
// forager.ForageCore so unit tests may substitute a deterministic seam.
var forageCoreFn = forager.ForageCore

// foragedSearchScore applies the Chrysifier forage-yield multiplier (Provident
// Hands) to the base search score — a keener eye turns up more from the land.
func foragedSearchScore(char *characters.Character) float64 {
	return CalcSearchScore(char) * (1.0 + mutations.GetForageYieldMult(char.Mutations))
}

// ForageOptions parameterizes a forage attempt.
// Empty v1 — biome derives from actor.GetRoom().GetBiome().
type ForageOptions struct{}

// ForageResult is the structured outcome.
type ForageResult struct {
	Found        bool
	ItemId       int
	ItemName     string
	Reason       string
	OnCooldown   bool
	RollHappened bool
}

// Forage runs a Perception+Search forage attempt scoped to the
// actor's current room biome. Cooldown key "forage" shared with
// the player path (6 rounds). UserActor emits the existing
// "you crouch low..." actor-direct message + room broadcast.
// MobActor's actor-direct SendText is a no-op (silent), but the
// room broadcast emits regardless (chunk 3.8) so players can
// observe forager NPCs working in their territory.
func Forage(actor Actor, opts ForageOptions) ForageResult {
	result := ForageResult{}

	char := actor.GetCharacter()
	room := actor.GetRoom()
	if char == nil || room == nil {
		result.Reason = "no character or room"
		return result
	}

	zc := rooms.GetZoneConfig(room.Zone)
	if zc != nil && zc.Gathering != nil && !zc.Gathering.Enabled {
		if actor.IsPlayer() {
			actor.SendText(messaging.CategoryRefusal,
				`There is nothing here worth foraging.`)
		}
		result.Reason = "zone gathering disabled"
		return result
	}

	biome := room.GetBiome()
	if !ForageableBiome(room) {
		if actor.IsPlayer() {
			actor.SendText(messaging.CategoryRefusal,
				`There is nothing here worth foraging. Try an outdoor area.`)
		}
		result.Reason = "wrong biome"
		return result
	}

	if !char.TryCooldown("forage", "6 rounds") {
		result.OnCooldown = true
		if actor.IsPlayer() {
			refusal.Cooldown(actor, "forage again")
		}
		return result
	}

	searchScore := foragedSearchScore(char)

	// Actor-direct message: player-only ("you crouch low" reads from
	// the actor's perspective; mobs have no perspective to address).
	if actor.IsPlayer() {
		actor.SendText(messaging.CategorySystem,
			`You crouch low and begin searching the ground carefully...`)
	}
	// Room broadcast: emits for both player and mob actors. Chunk 3.8
	// made this visible for mob foragers (Tova/Halix/Kessa) so players
	// observing their territory can see them working. Username vs
	// mobname ANSI tag picked per actor type.
	nameTag := "mobname"
	if actor.IsPlayer() {
		nameTag = "username"
	}
	room.SendTextVisual(messaging.CategoryMobEmote,
		fmt.Sprintf(`<ansi fg="%s">%s</ansi> is searching the ground for something.`,
			nameTag, char.Name),
		actor.GetUserId(),
	)

	attempt := forager.ForageAttempt{
		Biome: biome.BiomeId,
		// sight ramp (plan 5b): the forager needs to see. Applied here so
		// ForageCore stays pure; the NPC forager path comes through here too.
		SearchScore: searchScore * messaging.SightMult(char, room),
		AtNight:     gametime.IsNight(),
	}
	if zc != nil && zc.Gathering != nil {
		// Zone-configured gathering (CE-M1): applies uniformly to both players
		// and NPC foragers; safety is governed by the zone's max_tier and
		// t6_allowlist rather than a separate NPC cap.
		attempt.ZoneGather = buildZoneGatherInput(zc.Gathering)
		attempt.Zone = room.Zone
		attempt.Weather = currentWeatherType(room.Zone)
	} else {
		// Legacy zone fallback (until CE-M3 populates all 48 zones):
		// Zone + weather overlay is PLAYER-forage ONLY so zone/storm-gated
		// ultra-rare reagents do not leak into vendor stock via NPC foragers.
		// DropOnlyFilter still enforces drop_only: true on legacy rolls.
		if actor.IsPlayer() {
			attempt.Zone = room.Zone
			attempt.Weather = currentWeatherType(room.Zone)
		}
		attempt.DropOnlyFilter = func(id int) bool {
			sp := items.GetItemSpec(id)
			return sp != nil && sp.DropOnly
		}
	}

	coreResult := forageCoreFn(attempt)

	result.RollHappened = true

	// U10b-1 Task 15. Awarded HERE, on the resolved forage, rather than inside
	// the success path further down where it used to sit.
	//
	// This site is a GAIN, unlike its siblings in this phase: forage was
	// SUCCESS-ONLY, so a forager who turned up nothing trained nothing at all.
	// A fruitless forage is a resolved contest and now pays
	// ProgressionFailureFraction.
	//
	// Placed after RollHappened deliberately: every early exit above -- wrong
	// biome, cooldown -- returns before this line, so a forage that never
	// rolled still awards nothing. That marker is the honest "a contest
	// resolved" signal, the same role rolledAgainstSomething plays in Search.
	//
	// won is coreResult.Found, NOT "an item reached the backpack". The
	// crumbles-in-your-hands branch below is a found item that failed to
	// construct -- a data problem, not a contest the forager lost.
	actor.AwardResolved(coreResult.Found, char.CandidateFor(string(skills.Search)))

	if !coreResult.Found {
		if actor.IsPlayer() {
			actor.SendText(messaging.CategorySystem,
				`You find nothing of use this time.`)
		}
		return result
	}

	newItem := items.New(coreResult.ItemId)
	if !newItem.IsValid() {
		if actor.IsPlayer() {
			actor.SendText(messaging.CategorySystem,
				`You find something, but it crumbles in your hands.`)
		}
		result.Reason = "item invalid"
		return result
	}

	if newItem.GetSpec().MaterialTier > 0 {
		newItem.MaterialQuality = crafting.RollMaterialQuality(
			crafting.NormalizeContestMargin(coreResult.ContestResult),
			items.QualityStandard,
			false,
		)
	}

	if actor.IsPlayer() {
		actor.SendText(messaging.CategorySystem,
			fmt.Sprintf(`You find %s<ansi fg="itemname">%s</ansi>.`, items.ArticleFor(newItem.ItemId, newItem.DisplayName()), items.MidSentenceName(newItem.DisplayName())))
	}
	// After the find, so a find too heavy to carry reads in order (#696).
	acquire.AcquireOrDrop(char, actor.GetUserId(), actor.GetMobInstanceId(), newItem, acquire.AcquireForage)

	result.Found = true
	result.ItemId = coreResult.ItemId
	result.ItemName = newItem.DisplayName()
	return result
}

// buildZoneGatherInput projects a zone's ZoneGatheringConfig, the item catalog
// snapshot, and live balance weights into a pure forager.ZoneGatherInput so
// internal/forager remains free of global singleton reads and rooms imports.
func buildZoneGatherInput(zc *rooms.ZoneGatheringConfig) *forager.ZoneGatherInput {
	allSpecs := items.GetAllItemSpecsMap()
	catalog := make([]forager.GatherCandidateSpec, 0, len(allSpecs)/4)
	for _, sp := range allSpecs {
		if sp == nil || sp.MaterialTier < 1 || sp.DropOnly {
			continue
		}
		catalog = append(catalog, forager.GatherCandidateSpec{
			ItemId:             sp.ItemId,
			ComponentTag:       sp.ComponentTag,
			MaterialTier:       sp.MaterialTier,
			MaterialCategories: sp.MaterialCategories,
			DropOnly:           sp.DropOnly,
			GatherCondition:    sp.GatherCondition,
		})
	}
	bal := configs.GetBalanceConfig()
	return &forager.ZoneGatherInput{
		Config: forager.ZoneGatherConfig{
			Enabled:     zc.Enabled,
			MaxTier:     zc.MaxTier,
			Categories:  zc.Categories,
			Leans:       zc.Leans,
			NightLeans:  zc.NightLeans,
			StormLeans:  zc.StormLeans,
			T6Allowlist: zc.T6Allowlist,
		},
		Catalog:        catalog,
		RarityBase:     float64(bal.GatherTierRarityBase),
		SharedWeight:   float64(bal.GatherSharedMaterialWeight),
		SpecificWeight: float64(bal.GatherSpecificMaterialWeight),
	}
}

// currentWeatherType returns the weather module's reported weather type for
// a zone ("storm", "clear", etc.), or "" when the weather module isn't
// installed, the export has an unexpected signature, or the zone is
// unrecognized. All three degrade paths return "" so the caller safely
// treats the zone as calm.
func currentWeatherType(zone string) string {
	f, ok := GetExportedFunction("GetWeather")
	if !ok {
		return ""
	}
	getW, ok := f.(func(string) map[string]any)
	if !ok {
		return ""
	}
	wx := getW(zone)
	if wx == nil {
		return ""
	}
	wtype, _ := wx["type"].(string)
	return wtype
}

// ForageableBiome reports whether room's biome and zone gathering config
// permit foraging: the one statement of forage's eligibility rule, read by
// Forage and by the touch deck's Forage button (plan 3a-2 decision B19).
func ForageableBiome(room *rooms.Room) bool {
	if room == nil {
		return false
	}
	if zc := rooms.GetZoneConfig(room.Zone); zc != nil && zc.Gathering != nil && !zc.Gathering.Enabled {
		return false
	}
	_, ok := forager.ForageDifficulty[room.GetBiome().BiomeId]
	return ok
}
