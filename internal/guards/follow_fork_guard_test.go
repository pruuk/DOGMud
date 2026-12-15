package guards

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Follow unification (spec 4.3): one engine, internal/follow, steps everyone
// who moves because someone else did. These fail if a follow path forks out
// of it again. Each pattern's probe proves it can match.

// The deleted names stay deleted. The GMCP party module's own method named
// onPartyChange (a listener for PartyUpdated, unrelated to follow) is the one
// live symbol that shares a deleted name.
func TestFollowFork_DeletedNamesStayDeleted(t *testing.T) {
	const gmcpParty = "modules/gmcp/gmcp.Party.go"
	pattern := regexp.MustCompile(`\bmovingWithParty\b|\bonPartyChange\b|\bloseSightOf\b|\bFollowLostLine\b|\bFollowModule\b|\bPartyFollowLostLine\b`)
	if !pattern.MatchString("func movingWithParty(") {
		t.Fatal("probe: the pattern cannot match")
	}
	shadowGuardWalk(t, func(rel, code string) {
		for _, m := range pattern.FindAllString(code, -1) {
			if rel == gmcpParty && m == "onPartyChange" {
				continue
			}
			t.Errorf("%s names %s, deleted by follow unification F1a", rel, m)
		}
	})
}

// Only internal/follow sends a follow step.
func TestFollowFork_OnlyTheEngineSendsAFollowStep(t *testing.T) {
	// A send builds the flag (assignment, |=, | or an argument); a read
	// (flags.Has(events.CmdFollowStep)) is not preceded by one of those.
	// dispatchStep builds its flags in a variable, so the call itself is not
	// the place to match.
	pattern := regexp.MustCompile(`(:=|\|=|=|\||,|:)\s*events\.Cmd(Follow|Party)Step\b`)
	for _, probe := range []string{
		`flags := events.CmdFollowStep`,
		`flags |= events.CmdPartyStep`,
		`u.CommandFlagged(exitName, events.CmdFollowStep)`,
		`events.Input{UserId: 1, Flags: events.CmdFollowStep}`,
	} {
		if !pattern.MatchString(probe) {
			t.Fatalf("probe: the pattern cannot match %q", probe)
		}
	}
	if pattern.MatchString(`flags.Has(events.CmdFollowStep)`) {
		t.Fatal("probe: the pattern matches a read of the flag")
	}
	seen := false
	shadowGuardWalk(t, func(rel, code string) {
		if !pattern.MatchString(code) {
			return
		}
		if strings.HasPrefix(rel, "internal/follow/") {
			seen = true
			return
		}
		t.Errorf("%s sends a follow step; only internal/follow's dispatchStep does", rel)
	})
	if !seen {
		t.Fatal("internal/follow sends no follow step: the engine is gone or the pattern is stale")
	}
}

// Every command internal/follow issues comes from one function, dispatchStep.
func TestFollowFork_OneDispatchFunction(t *testing.T) {
	fset := token.NewFileSet()
	paths, err := filepath.Glob("internal/follow/*.go")
	if err != nil {
		t.Fatal(err)
	}
	var files []*ast.File
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		f, perr := parser.ParseFile(fset, path, nil, 0)
		if perr != nil {
			t.Fatal(perr)
		}
		files = append(files, f)
	}
	calls := 0
	{
		for _, f := range files {
			for _, d := range f.Decls {
				fd, ok := d.(*ast.FuncDecl)
				if !ok || fd.Body == nil {
					continue
				}
				ast.Inspect(fd.Body, func(n ast.Node) bool {
					call, ok := n.(*ast.CallExpr)
					if !ok {
						return true
					}
					sel, ok := call.Fun.(*ast.SelectorExpr)
					if !ok || (sel.Sel.Name != "Command" && sel.Sel.Name != "CommandFlagged") {
						return true
					}
					calls++
					if fd.Name.Name != "dispatchStep" {
						t.Errorf("internal/follow %s issues a command; only dispatchStep may", fd.Name.Name)
					}
					return true
				})
			}
		}
	}
	if calls == 0 {
		t.Fatal("internal/follow issues no command: the walk sees nothing, so this proves nothing")
	}
}

// internal/follow never moves a mob itself (spec 4.3).
func TestFollowFork_TheEngineNeverPlacesAMob(t *testing.T) {
	pattern := regexp.MustCompile(`\.(RemoveMob|AddMob|AddMobBy)\(`)
	if !pattern.MatchString(`room.AddMobBy(1, c)`) {
		t.Fatal("probe: the pattern cannot match")
	}
	shadowGuardWalk(t, func(rel, code string) {
		if strings.HasPrefix(rel, "internal/follow/") && pattern.MatchString(code) {
			t.Errorf("%s places a mob; the engine steps mobs through dispatchStep only", rel)
		}
	})
}

// CauseWalk and CauseFlee are named only where a walk or a flee happens.
var causeSites = map[string]string{
	"internal/events/eventtypes.go":               "the definition",
	"internal/usercommands/go.go":                 "a player's walk",
	"internal/mobcommands/go.go":                  "a mob's walk",
	"internal/hooks/NewRound_DoCombat_helpers.go": "the player and mob flee",
	"internal/follow/step.go":                     "the step rule reads CauseWalk",
}

func TestFollowFork_CausesAreNamedOnlyAtTheirSites(t *testing.T) {
	pattern := regexp.MustCompile(`\bCause(Walk|Flee)\b`)
	seen := map[string]bool{}
	shadowGuardWalk(t, func(rel, code string) {
		if !pattern.MatchString(code) {
			return
		}
		if _, ok := causeSites[rel]; !ok {
			t.Errorf("%s names CauseWalk or CauseFlee; only a walk or a flee may (spec 1.3 step 1). Every other move is CauseOther", rel)
			return
		}
		seen[rel] = true
	})
	for rel, why := range causeSites {
		if !seen[rel] {
			t.Errorf("causeSites lists %s (%s) but it names no cause; remove it", rel, why)
		}
	}
}

// The mover's own refusals (a fight, the quest-sequence lock, NoMovement)
// live in actions.PlayerMoveBlock, which Go and the catch-up both ask (spec
// 1.5a). Go's mob loops legitimately test mob.Character.IsInCombat(), so the
// pattern names the user's own check.
func TestFollowFork_MoverRefusalsLiveInOnePredicate(t *testing.T) {
	const predicate = "internal/actions/move_block.go"
	lockRead := regexp.MustCompile(`GetTempData\(\s*[` + "`" + `"]questSequenceLock[` + "`" + `"]\s*\)`)
	if !lockRead.MatchString("user.GetTempData(`questSequenceLock`)") {
		t.Fatal("probe: the lock-read pattern cannot match")
	}
	seen := false
	shadowGuardWalk(t, func(rel, code string) {
		if !lockRead.MatchString(code) {
			return
		}
		if rel == predicate {
			seen = true
			return
		}
		t.Errorf("%s reads questSequenceLock; only %s may (spec 1.5a)", rel, predicate)
	})
	if !seen {
		t.Fatalf("%s no longer reads questSequenceLock: the predicate is gone or the pattern is stale", predicate)
	}

	goOwn := regexp.MustCompile(`\buser\.Character\.IsInCombat\(\)|\bconditions\.NoMovement\b`)
	for _, probe := range []string{`if user.Character.IsInCombat() {`, `c.HasConditionFlag(conditions.NoMovement)`} {
		if !goOwn.MatchString(probe) {
			t.Fatalf("probe: the go.go pattern cannot match %q", probe)
		}
	}
	code, err := shadowGuardCode("internal/usercommands/go.go")
	if err != nil {
		t.Fatal(err)
	}
	if m := goOwn.FindString(code); m != "" {
		t.Errorf("internal/usercommands/go.go tests %s itself; ask actions.PlayerMoveBlock", m)
	}
}

// hooks.RegisterListeners registers the engine (spec 1.1).
func TestFollowFork_HooksRegistersTheEngine(t *testing.T) {
	code, err := shadowGuardCode("internal/hooks/hooks.go")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(code, "follow.RegisterListeners()") {
		t.Error("internal/hooks/hooks.go no longer calls follow.RegisterListeners()")
	}
}
