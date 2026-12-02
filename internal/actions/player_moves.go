package actions

import (
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/combat"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/mutations"
	"github.com/GoMudEngine/GoMud/internal/species"
)

// MoveAim says how a player special move picks what it acts on (plan 3c,
// K3), so the touch deck knows what line a move's button sends.
type MoveAim uint8

const (
	// MoveAimFoe is a melee move: in a fight the bare verb keeps the combat
	// target; out of one it needs a target named (melee_target.go).
	MoveAimFoe MoveAim = iota
	// MoveAimNamed is fire: it always names its target, even in a fight.
	MoveAimNamed
	// MoveAimItem is throw: it names a throwable it carries, never a target.
	MoveAimItem
	// MoveAimNone is a move on the mover alone: venom-coat, cocoon.
	MoveAimNone
)

// PlayerMove is one player special move the touch deck can offer: the verb
// it sends, its button word, and how it aims.
type PlayerMove struct {
	Verb  string
	Label string
	Aim   MoveAim
}

// PlayerMoves is every player special move, in the order the touch deck
// lists them (plan 3c, K3): Touch.CombatMoveOrder's shipped order with throw
// before the two mutations. Rhetoric (taunt, rally, warcry) is not here; it
// lives under Cast (D13). stomp, knee and tailsweep are not here either:
// Kick and Trip run them when the fight calls for it (K4). Each Label fits
// the deck's two lines of six characters; the client hyphenates a longer
// word. Read-only after init.
var PlayerMoves = []PlayerMove{
	{Verb: `fire`, Label: `Fire`, Aim: MoveAimNamed},
	{Verb: `bash`, Label: `Bash`, Aim: MoveAimFoe},
	{Verb: `trip`, Label: `Trip`, Aim: MoveAimFoe},
	{Verb: `kick`, Label: `Kick`, Aim: MoveAimFoe},
	{Verb: `grapple`, Label: `Grapple`, Aim: MoveAimFoe},
	{Verb: `pounce`, Label: `Pounce`, Aim: MoveAimFoe},
	{Verb: `maul`, Label: `Maul`, Aim: MoveAimFoe},
	{Verb: `rake`, Label: `Rake`, Aim: MoveAimFoe},
	{Verb: `gore`, Label: `Gore`, Aim: MoveAimFoe},
	{Verb: `throttle`, Label: `Throttle`, Aim: MoveAimFoe},
	{Verb: `drain`, Label: `Drain`, Aim: MoveAimFoe},
	{Verb: `throw`, Label: `Throw`, Aim: MoveAimItem},
	{Verb: `venom-coat`, Label: `Venom coat`, Aim: MoveAimNone},
	{Verb: `cocoon`, Label: `Cocoon`, Aim: MoveAimNone},
}

// PlayerMoveFor returns the PlayerMoves entry for verb, and whether there is
// one.
func PlayerMoveFor(verb string) (PlayerMove, bool) {
	for _, m := range PlayerMoves {
		if m.Verb == verb {
			return m, true
		}
	}
	return PlayerMove{}, false
}

// MoveAvailable reports whether actor can do the move verb at all: the
// availability half of its gate (plan 3c, K5), the part no wait fixes. That
// is the body, the species, a ranged weapon with something to shoot, a
// throwable carried, a mutation owned, and for taunt a voice that is not
// silenced. It never reads combat, the target, the shared special-move
// cooldown or whether the character is busy; CommandIsReady adds those, and
// calls the same per-verb checks, so the two cannot disagree on a gate.
// A verb with no check (rally, warcry, anything unknown) is false.
func MoveAvailable(actor Actor, verb string) bool {
	if actor == nil {
		return false
	}
	char := actor.GetCharacter()
	if char == nil {
		return false
	}
	available, ok := moveAvailability[verb]
	return ok && available(actor, char)
}

// moveAvailability maps each verb MoveAvailable answers to its check. It
// holds every verb CommandIsReady gates except rally and warcry (their only
// gates are state), plus throw, venom-coat and cocoon, which CommandIsReady
// does not know.
var moveAvailability = map[string]func(Actor, *characters.Character) bool{
	`taunt`:      tauntAvailable,
	`trip`:       tripAvailable,
	`bash`:       bashAvailable,
	`grapple`:    grappleAvailable,
	`kick`:       kickAvailable,
	`rake`:       func(_ Actor, c *characters.Character) bool { return handlessBeastMoveAvailable(c, `rake`) },
	`maul`:       func(_ Actor, c *characters.Character) bool { return handlessBeastMoveAvailable(c, `maul`) },
	`throttle`:   func(_ Actor, c *characters.Character) bool { return handlessBeastMoveAvailable(c, `throttle`) },
	`gore`:       func(_ Actor, c *characters.Character) bool { return handlessBeastMoveAvailable(c, `gore`) },
	`smother`:    func(_ Actor, c *characters.Character) bool { return handlessBeastMoveAvailable(c, `smother`) },
	`pounce`:     pounceAvailable,
	`hamstring`:  hamstringAvailable,
	`drain`:      drainAvailable,
	`fire`:       fireAvailable,
	`shoot`:      fireAvailable,
	`throw`:      throwAvailable,
	`venom-coat`: func(_ Actor, c *characters.Character) bool { return mutations.HasMutation(c.Mutations, `venom-coat`) },
	`cocoon`:     func(_ Actor, c *characters.Character) bool { return mutations.HasMutation(c.Mutations, `cocoon`) },
}

// tauntAvailable: a silenced taunter is refused by ExecuteTaunt (M6 slice 3).
func tauntAvailable(_ Actor, char *characters.Character) bool {
	return char.SpeechState() != characters.Silenced
}

// tripAvailable: a trip needs legs.
func tripAvailable(_ Actor, char *characters.Character) bool {
	return char.HasBodyPart("legs")
}

// kickAvailable: a kick needs legs.
func kickAvailable(_ Actor, char *characters.Character) bool {
	return char.HasBodyPart("legs")
}

// grappleAvailable: a grapple needs arms.
func grappleAvailable(_ Actor, char *characters.Character) bool {
	return char.HasBodyPart("arms")
}

// bashAvailable: a bash needs a shield and arms, unless the species bashes
// by nature (species.NaturalBash), which needs neither.
func bashAvailable(_ Actor, char *characters.Character) bool {
	naturalBash := false
	if sp := species.GetSpecies(char.SpeciesId); sp != nil {
		naturalBash = sp.NaturalBash
	}
	return naturalBash || (char.HasShield() && char.HasBodyPart("arms"))
}

// handlessBeastMoveAvailable is rake, maul, throttle, gore and smother: the
// species lists the move (combat.SpeciesHasBeastMove) and has no hands.
func handlessBeastMoveAvailable(char *characters.Character, move string) bool {
	return !char.HasBodyPart("hands") && combat.SpeciesHasBeastMove(char, move)
}

// pounceAvailable: a listed, handless species with legs.
func pounceAvailable(_ Actor, char *characters.Character) bool {
	return !char.HasBodyPart("hands") && char.HasBodyPart("legs") && combat.SpeciesHasBeastMove(char, "pounce")
}

// hamstringAvailable: a listed, handless species with legs.
func hamstringAvailable(_ Actor, char *characters.Character) bool {
	return char.HasBodyPart("legs") && !char.HasBodyPart("hands") && combat.SpeciesHasBeastMove(char, "hamstring")
}

// drainAvailable: the species lists drain; hands do not matter.
func drainAvailable(_ Actor, char *characters.Character) bool {
	return combat.SpeciesHasBeastMove(char, "drain")
}

// fireAvailable: a ranged weapon equipped (findRangedWeaponSlot) that is
// loaded or has a matching ammo bundle to chamber (findAmmoBundle), the two
// refusals ExecuteFire gives before any target is named (NoWeapon,
// NotLoaded). Ammo counts as availability: no wait fixes an empty quiver.
func fireAvailable(actor Actor, char *characters.Character) bool {
	weapon := findRangedWeaponSlot(actor)
	if weapon == nil {
		return false
	}
	return weapon.Loaded || findAmmoBundle(char, weapon.GetSpec().AmmoTag) >= 0
}

// throwAvailable: the character carries something throw takes.
func throwAvailable(_ Actor, char *characters.Character) bool {
	return len(CarriedThrowables(char)) > 0
}

// CarriedThrowables lists the throwables char carries in throw's own search
// order: the backpack, then the bandolier (usercommands.findThrowItem). The
// test is items.ItemSpec.IsThrowable, the one statement of it.
func CarriedThrowables(char *characters.Character) []items.Item {
	var out []items.Item
	for _, pool := range [][]items.Item{char.Items, char.PotionItems} {
		for _, it := range pool {
			if it.GetSpec().IsThrowable() {
				out = append(out, it)
			}
		}
	}
	return out
}
