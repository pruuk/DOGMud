package guards

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/mudlog"
	"github.com/GoMudEngine/GoMud/internal/species"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// O24 (owner, 2026-12-04): with Break off gone (O16), Attack's moves level in
// a fight lists only special attacks and Cancel, and the deck assumes it is
// never empty there (usercommands' attackScan.hasMoves answers true in any
// fight without asking). That holds only while every playable species has a
// special attack its bare body can do. This guard reads each Selectable
// species through the real availability check, actions.MoveAvailable, on a
// character with no gear, no mutations and nothing carried, so a gear-gated
// move (fire, throw, a shield's bash) never counts.
func TestPlayableSpecies_EachBodyHasASpecialAttack(t *testing.T) {
	mudlog.SetupLogger(nil, `LOW`, ``, false)
	configs.SetConfigForTest(t, configs.GetConfig())
	if err := configs.ReloadConfigForTest(t); err != nil {
		t.Fatalf("ReloadConfig: %v", err)
	}
	t.Cleanup(species.SeedSpeciesForTest(nil))
	species.LoadDataFiles()

	playable := 0
	for _, sp := range species.GetAllSpecies() {
		if !sp.Selectable {
			continue
		}
		playable++
		c := &characters.Character{SpeciesId: sp.SpeciesId}
		actor := actions.NewUserActor(&users.UserRecord{Character: c})
		has := false
		for _, m := range actions.PlayerMoves {
			if actions.MoveAvailable(actor, m.Verb) {
				has = true
				break
			}
		}
		if !has {
			t.Errorf("species %s (%d): O24: a playable species with no special attack would leave Attack's list empty in a fight",
				sp.Name, sp.SpeciesId)
		}
	}
	if playable == 0 {
		t.Fatal("no Selectable species loaded: the guard checked nothing")
	}
}
