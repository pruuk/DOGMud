package aicompanion

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/rooms"
)

// D16: the companion names a corpse by rooms.Corpse.ShorthandId, as the touch
// buttons do. Two corpses of one mob made in the same round share MobId,
// UserId and RoundCreated, which the old module key could not tell apart.
func TestCompanionLoot_TwoSameRoundTwinsAreToldApart(t *testing.T) {
	owner, _, room, her := harmWorld(t, configs.PVPDisabled)
	enabled := module.cfg.Enabled
	module.cfg.Enabled = true
	t.Cleanup(func() { module.cfg.Enabled = enabled })
	her.Character.Charm(owner.UserId, -1, ``)

	twin := rooms.Corpse{MobId: 12, RoundCreated: 5, Loot: rooms.Container{Gold: 7}}
	twin.Character.Name = "Deadric"
	room.Corpses = nil
	room.AddCorpse(twin)
	room.AddCorpse(twin)

	sc := buildScene(her, owner, &Profile{}, &Mind{}, 0)
	var refs, keys []string
	for _, th := range sc.Things {
		if th.Kind == `corpse` {
			refs = append(refs, th.CorpseRef)
			keys = append(keys, th.Key)
		}
	}
	if len(refs) != 2 || refs[0] == refs[1] || keys[0] == keys[1] {
		t.Fatalf("the scene must tell the twins apart; refs %q keys %q", refs, keys)
	}
	if refs[1] != room.Corpses[1].ShorthandId() {
		t.Fatalf("the scene's ref %q is not the corpse's id form %q", refs[1], room.Corpses[1].ShorthandId())
	}

	if _, err := mobCompanionLoot(refs[1], her, room); err != nil {
		t.Fatal(err)
	}
	if room.Corpses[0].Loot.Gold != 7 {
		t.Errorf("the first twin was looted (gold %d); the ref named the second", room.Corpses[0].Loot.Gold)
	}
	if room.Corpses[1].Loot.Gold != 0 {
		t.Errorf("the second twin kept its gold (%d)", room.Corpses[1].Loot.Gold)
	}
}

// A ref that is not an id form names nothing: the module never falls back to
// a name search.
func TestCompanionLoot_ANonIdRefLootsNothing(t *testing.T) {
	owner, _, room, her := harmWorld(t, configs.PVPDisabled)
	enabled := module.cfg.Enabled
	module.cfg.Enabled = true
	t.Cleanup(func() { module.cfg.Enabled = enabled })
	her.Character.Charm(owner.UserId, -1, ``)

	c := rooms.Corpse{MobId: 12, RoundCreated: 5, Loot: rooms.Container{Gold: 7}}
	c.Character.Name = "Deadric"
	room.Corpses = nil
	room.AddCorpse(c)
	for _, ref := range []string{`deadric`, `corpse`, `12:0:5`, ``} {
		if _, err := mobCompanionLoot(ref, her, room); err != nil {
			t.Fatal(err)
		}
	}
	if room.Corpses[0].Loot.Gold != 7 {
		t.Fatal("a ref that is not an id form looted the corpse")
	}
}
