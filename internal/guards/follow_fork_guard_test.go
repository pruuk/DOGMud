package guards

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// Follow unification (spec 4.3): one engine, internal/follow, steps everyone
// who moves because someone else did. These fail if a follow path forks out
// of it again. Each pattern's probe proves it can match.

// The deleted names stay deleted. The GMCP party module's own method named
// onPartyChange (a listener for PartyUpdated, unrelated to follow) is the one
// live symbol that shares a deleted name. F2b deleted the companion transport
// (TransportCompanions, CompanionTransportCallback, SetCompanionTransport,
// companionTransport). The scan reads comment-free production code under
// internal/ and modules/, and main.go separately.
func TestFollowFork_DeletedNamesStayDeleted(t *testing.T) {
	const gmcpParty = "modules/gmcp/gmcp.Party.go"
	pattern := regexp.MustCompile(`\bmovingWithParty\b|\bonPartyChange\b|\bloseSightOf\b|\bFollowLostLine\b|\bFollowModule\b|\bPartyFollowLostLine\b|\bTransportCompanions\b|\bCompanionTransportCallback\b|\bSetCompanionTransport\b|\bcompanionTransport\b|\bfollowOnFoot\b|\bmobCompanionFollow\b|["` + "`" + `]companion-follow["` + "`" + `]|\bFollowOnFoot\b|\bFollowDelayMin\b|\bFollowDelayMax\b|\bfollowPending\b|\bfollowSince\b|\bpullMobPartyThrough\b|\bMovePackFollowers\b|\bpackFollowerStep\b`)
	for _, probe := range []string{"func movingWithParty(", "hooks.TransportCompanions(", "hooks.CompanionTransportCallback", "rooms.SetCompanionTransport(", "var companionTransport",
		"func (m *AICompanionModule) followOnFoot(", "func mobCompanionFollow(", "`companion-follow`", `"companion-follow"`,
		"FollowOnFoot bool", "asFloat(get(`FollowDelayMin`), 0.15)", "FollowDelayMax float64", "c.followPending = false", "followSince uint64",
		"pullMobPartyThrough(mob, from, exitName)", "mobs.MovePackFollowers(mob, ", "func packFollowerStep("} {
		if !pattern.MatchString(probe) {
			t.Fatalf("probe: the pattern cannot match %q", probe)
		}
	}
	shadowGuardWalk(t, func(rel, code string) {
		for _, m := range pattern.FindAllString(code, -1) {
			if rel == gmcpParty && m == "onPartyChange" {
				continue
			}
			t.Errorf("%s names %s, deleted by follow unification (F1a, F2b, F2c, F4)", rel, m)
		}
	})
	// main.go wired the transport, and the walk above does not reach it.
	mainCode, err := shadowGuardCode("main.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range pattern.FindAllString(mainCode, -1) {
		t.Errorf("main.go names %s, deleted by follow unification (F1a, F2b, F2c, F4)", m)
	}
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

// Every command internal/follow issues comes from two functions: dispatchStep,
// the one step (spec 1.3 step 8), and aimRoute, the one route (spec 1.5),
// whose only command is mobs.PathtoCommand(...). A bare exit or any other
// command in aimRoute fails, as does a command anywhere else.
func TestFollowFork_OneDispatchFunction(t *testing.T) {
	// commandFaults returns, per function, each command call that breaks the
	// rule, and the functions that issue any command at all.
	commandFaults := func(files []*ast.File) (faults []string, issuers map[string]bool) {
		issuers = map[string]bool{}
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
					name := fd.Name.Name
					issuers[name] = true
					switch name {
					case "dispatchStep":
					case "aimRoute":
						if !isPathtoCommandCall(call) {
							faults = append(faults, name+" issues a command that is not mobs.PathtoCommand(...)")
						}
					default:
						faults = append(faults, name+" issues a command; only dispatchStep and aimRoute may")
					}
					return true
				})
			}
		}
		return faults, issuers
	}
	probe := func(src string) []string {
		f, err := parser.ParseFile(token.NewFileSet(), "x.go", "package p\n"+src, 0)
		if err != nil {
			t.Fatal(err)
		}
		faults, _ := commandFaults([]*ast.File{f})
		return faults
	}
	if got := probe(`func aimRoute() { m.Command(exitName) }`); len(got) != 1 {
		t.Fatalf("probe: a bare exit command in aimRoute is not flagged: %v", got)
	}
	if got := probe(`func aimRoute() { m.Command(fmt.Sprintf("pathto %d", r)) }`); len(got) != 1 {
		t.Fatalf("probe: a hand-built pathto in aimRoute is not flagged: %v", got)
	}
	if got := probe(`func rogue() { m.Command(mobs.PathtoCommand(true, id)) }`); len(got) != 1 {
		t.Fatalf("probe: a route command outside aimRoute is not flagged: %v", got)
	}
	if got := probe(`func aimRoute() { m.Command(mobs.PathtoCommand(true, id)) }`); len(got) != 0 {
		t.Fatalf("probe: aimRoute's route is flagged: %v", got)
	}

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
	faults, issuers := commandFaults(files)
	for _, fault := range faults {
		t.Errorf("internal/follow: %s", fault)
	}
	for _, fn := range []string{"dispatchStep", "aimRoute"} {
		if !issuers[fn] {
			t.Errorf("internal/follow %s issues no command: the walk sees nothing there, so this proves nothing", fn)
		}
	}
}

// isPathtoCommandCall: call's one argument is a call of mobs.PathtoCommand.
func isPathtoCommandCall(call *ast.CallExpr) bool {
	if len(call.Args) != 1 {
		return false
	}
	inner, ok := call.Args[0].(*ast.CallExpr)
	if !ok {
		return false
	}
	sel, ok := inner.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "PathtoCommand" {
		return false
	}
	pkg, ok := sel.X.(*ast.Ident)
	return ok && pkg.Name == "mobs"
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

// A charmed or companion loop outside internal/follow does not move a
// follower (spec 4.3). In a function whose source names FindCharmed,
// .Companions or IsCharmed, every range body is read (so an aliased slice or
// GetMobs(FindAll) filtered by IsCharmed counts). It is flagged when it calls
// RelocateMobTo or RelocateMob, calls RemoveMob with AddMob or AddMobBy, or
// issues Command/CommandFlagged with a first argument that is not a literal
// and does not start with a verb on charmedLoopVerbs (a fmt.Sprintf's format,
// or the literal a concatenation begins with). Each hit that is not following
// is on this list with its reason; an entry that matches nothing fails the
// test.
var charmedLoopAllowed = map[string]string{
	"internal/hooks/companion_follow.go|PushCompanionsToRoom": "the Hull Sweeper's sweep, not following; F2c starts its catch-up",
}

// charmedLoopVerbs are the first words of the built commands today's
// in-scope loops issue, each read at its site. None moves the mob.
var charmedLoopVerbs = map[string]string{
	"attack": "assist and enforcement loops: CompanionAssist, handleCharmedMobAssist, CompanionAutoTarget, RunGuardEnforcement, Attack",
	"wear":   "Gearup: a mob puts on gear it carries",
	"drop":   "Gearup: a mob drops the gear it replaced",
	"aid":    "LookForAid: a mob aids a downed player",
	"say":    "Go's arrival greeting: a greeter in the room speaks",
}

// charmedLoopScope: the names that put a function's range loops in scope.
var charmedLoopScope = regexp.MustCompile(`FindCharmed|\.Companions\b|\bIsCharmed\(`)

// charmedLoopHits returns the name of each function in src that holds a
// flagged loop.
func charmedLoopHits(t *testing.T, src string) []string {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "x.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	text := func(n ast.Node) string {
		return src[fset.Position(n.Pos()).Offset:fset.Position(n.End()).Offset]
	}
	// allowedBuilt: a command built by fmt.Sprintf, or by concatenation,
	// whose literal start begins with a verb on charmedLoopVerbs. "go %s",
	// a bare "%s" and an exit in a variable are not.
	allowedBuilt := func(arg ast.Expr) bool {
		var start ast.Expr
		switch a := arg.(type) {
		case *ast.CallExpr:
			if !strings.HasSuffix(text(a.Fun), "Sprintf") || len(a.Args) == 0 {
				return false
			}
			start = a.Args[0]
		case *ast.BinaryExpr:
			for a.Op == token.ADD {
				left, ok := a.X.(*ast.BinaryExpr)
				if !ok {
					break
				}
				a = left
			}
			start = a.X
		default:
			return false
		}
		lit, ok := start.(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return false
		}
		format, err := strconv.Unquote(lit.Value)
		if err != nil {
			return false
		}
		words := strings.Fields(format)
		if len(words) == 0 {
			return false
		}
		_, ok = charmedLoopVerbs[words[0]]
		return ok
	}
	var hits []string
	for _, d := range f.Decls {
		fd, ok := d.(*ast.FuncDecl)
		if !ok || fd.Body == nil || !charmedLoopScope.MatchString(text(fd)) {
			continue
		}
		flagged := false
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			rs, ok := n.(*ast.RangeStmt)
			if !ok {
				return true
			}
			names := map[string]bool{}
			ast.Inspect(rs.Body, func(m ast.Node) bool {
				call, ok := m.(*ast.CallExpr)
				if !ok {
					return true
				}
				var name string
				switch fun := call.Fun.(type) {
				case *ast.SelectorExpr:
					name = fun.Sel.Name
				case *ast.Ident:
					name = fun.Name
				}
				names[name] = true
				if (name == "Command" || name == "CommandFlagged") && len(call.Args) > 0 {
					switch arg := call.Args[0].(type) {
					case *ast.BasicLit:
					default:
						if !allowedBuilt(arg) {
							flagged = true
						}
					}
				}
				return true
			})
			if names["RelocateMobTo"] || names["RelocateMob"] || (names["RemoveMob"] && (names["AddMob"] || names["AddMobBy"])) {
				flagged = true
			}
			return true
		})
		if flagged {
			hits = append(hits, fd.Name.Name)
		}
	}
	return hits
}

func TestFollowFork_NoCharmedOrCompanionLoopMovesAFollower(t *testing.T) {
	probe := func(body string) []string {
		return charmedLoopHits(t, "package p\nfunc f() {\n"+body+"\n}\n")
	}
	if got := probe(`for _, mob := range room.GetMobs(rooms.FindCharmed) { mob.Command(exitName) }`); len(got) != 1 {
		t.Fatal("probe: a charmed loop commanding a variable exit is not flagged")
	}
	if got := probe(`for _, mob := range room.GetMobs(rooms.FindCharmed) { mob.Command("emote waves") }`); len(got) != 0 {
		t.Fatal("probe: a charmed loop with a literal command is flagged")
	}
	if got := probe(`for _, id := range user.Character.Companions { actions.RelocateMobTo(m, r) }`); len(got) != 1 {
		t.Fatal("probe: a companion loop calling RelocateMobTo is not flagged")
	}
	if got := probe(`for _, id := range user.Character.Companions { a.RemoveMob(id); b.AddMob(id) }`); len(got) != 1 {
		t.Fatal("probe: a companion loop doing RemoveMob and AddMob is not flagged")
	}
	for _, p := range []struct{ why, body string }{
		{"a Sprintf-built go", `for _, mob := range room.GetMobs(rooms.FindCharmed) { mob.Command(fmt.Sprintf("go %s", exitName)) }`},
		{"a bare Sprintf exit", `for _, mob := range room.GetMobs(rooms.FindCharmed) { mob.Command(fmt.Sprintf("%s", exitName)) }`},
		{"an aliased charmed slice", "ids := room.GetMobs(rooms.FindCharmed)\nfor _, id := range ids { mobs.GetInstance(id).Command(exitName) }"},
		{"a FindAll loop filtered by IsCharmed", `for _, id := range room.GetMobs(rooms.FindAll) { m := mobs.GetInstance(id); if m.Character.IsCharmed(uid) { m.Command(exitName) } }`},
		{"a RelocateMob call", `for _, id := range room.GetMobs(rooms.FindCharmed) { actions.RelocateMob(m, from, exitName, dest, false, cause) }`},
		{"RemoveMob with AddMobBy", `for _, c := range u.Character.Companions { a.RemoveMob(c.InstanceId); b.AddMobBy(c.InstanceId, cause) }`},
	} {
		if got := probe(p.body); len(got) != 1 {
			t.Fatalf("probe: %s is not flagged", p.why)
		}
	}
	if got := probe(`for _, mob := range room.GetMobs(rooms.FindCharmed) { mob.Command(fmt.Sprintf("attack %s", name)) }`); len(got) != 0 {
		t.Fatal("probe: the allow-listed attack form is flagged")
	}
	if got := probe(`for _, id := range room.GetMobs(rooms.FindCharmed) { m.Command("say " + text) }`); len(got) != 0 {
		t.Fatal("probe: the allow-listed say concatenation is flagged")
	}
	if got := probe(`for _, id := range room.GetMobs(rooms.FindCharmed) { m.Command("go " + exitName) }`); len(got) != 1 {
		t.Fatal("probe: a go concatenation is not flagged")
	}
	if got := probe(`for _, id := range room.GetMobs(rooms.FindAll) { m.Command(exitName) }`); len(got) != 0 {
		t.Fatal("probe: a loop in a function that names no charm is flagged")
	}
	seen := map[string]bool{}
	shadowGuardWalk(t, func(rel, code string) {
		if strings.HasPrefix(rel, "internal/follow/") {
			return
		}
		for _, fn := range charmedLoopHits(t, code) {
			key := rel + "|" + fn
			if _, ok := charmedLoopAllowed[key]; !ok {
				t.Errorf("%s has a charmed or companion loop that moves a follower; the engine does that (spec 4.3). Not following? Add %q to charmedLoopAllowed with its reason", key, key)
				continue
			}
			seen[key] = true
		}
	})
	for key, why := range charmedLoopAllowed {
		if !seen[key] {
			t.Errorf("charmedLoopAllowed lists %s (%s) but it holds no such loop; remove it", key, why)
		}
	}
}

// internal/follow calls dispatchStep from the party step function and the
// catch-up only (spec 4.3: kinds party and charmed share one step function).
func TestFollowFork_OneStepPath(t *testing.T) {
	callers := func(src string) map[string]bool {
		f, err := parser.ParseFile(token.NewFileSet(), "x.go", src, 0)
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]bool{}
		for _, d := range f.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Body == nil || fd.Name.Name == "dispatchStep" {
				continue
			}
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				if call, ok := n.(*ast.CallExpr); ok {
					if id, ok := call.Fun.(*ast.Ident); ok && id.Name == "dispatchStep" {
						out[fd.Name.Name] = true
					}
				}
				return true
			})
		}
		return out
	}
	if got := callers("package p\nfunc rogue() { dispatchStep(f, s, false) }"); !got["rogue"] {
		t.Fatal("probe: a dispatchStep call is not seen")
	}
	paths, err := filepath.Glob("internal/follow/*.go")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		code, cerr := shadowGuardCode(path)
		if cerr != nil {
			t.Fatal(cerr)
		}
		for fn := range callers(code) {
			if fn != "stepFollower" && fn != "tryCatchUp" {
				t.Errorf("%s: %s calls dispatchStep; only stepFollower and tryCatchUp may", path, fn)
			}
			seen[fn] = true
		}
	}
	for _, fn := range []string{"stepFollower", "tryCatchUp"} {
		if !seen[fn] {
			t.Errorf("%s no longer calls dispatchStep: the step path moved or the walk is stale", fn)
		}
	}
}

// Companions' one carry and one catch-up start (spec 4.3): in internal/follow,
// actions.RelocateMobTo is called only from carryCompanions, actions.RunOffTo
// only from rejoinCompanion, and the tracks map is written (an indexed
// assignment) only in startTrack and deleted from only in endTrack.
func TestFollowFork_OneCarryAndOneCatchUpStart(t *testing.T) {
	// owners maps each pattern to the one function that may hold it.
	owners := map[string]string{
		"actions.RelocateMobTo": "carryCompanions",
		"actions.RunOffTo":      "rejoinCompanion",
		"tracks[...] = ":        "startTrack",
		"delete(tracks, ...)":   "endTrack",
	}
	// uses returns, per pattern, the functions in src that hold it.
	uses := func(src string) map[string]map[string]bool {
		f, err := parser.ParseFile(token.NewFileSet(), "x.go", src, 0)
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]map[string]bool{}
		add := func(pattern, fn string) {
			if out[pattern] == nil {
				out[pattern] = map[string]bool{}
			}
			out[pattern][fn] = true
		}
		for _, d := range f.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Body == nil {
				continue
			}
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				switch x := n.(type) {
				case *ast.CallExpr:
					switch fun := x.Fun.(type) {
					case *ast.SelectorExpr:
						if pkg, ok := fun.X.(*ast.Ident); ok && pkg.Name == "actions" &&
							(fun.Sel.Name == "RelocateMobTo" || fun.Sel.Name == "RunOffTo") {
							add("actions."+fun.Sel.Name, fd.Name.Name)
						}
					case *ast.Ident:
						if fun.Name == "delete" && len(x.Args) > 0 {
							if id, ok := x.Args[0].(*ast.Ident); ok && id.Name == "tracks" {
								add("delete(tracks, ...)", fd.Name.Name)
							}
						}
					}
				case *ast.AssignStmt:
					for _, lhs := range x.Lhs {
						if ix, ok := lhs.(*ast.IndexExpr); ok {
							if id, ok := ix.X.(*ast.Ident); ok && id.Name == "tracks" {
								add("tracks[...] = ", fd.Name.Name)
							}
						}
					}
				}
				return true
			})
		}
		return out
	}
	for _, p := range []struct{ pattern, src string }{
		{"actions.RelocateMobTo", "package p\nfunc rogue() { actions.RelocateMobTo(m, dest) }"},
		{"actions.RunOffTo", "package p\nfunc rogue() { actions.RunOffTo(m, to) }"},
		{"tracks[...] = ", "package p\nfunc rogue() { tracks[w] = track{} }"},
		{"delete(tracks, ...)", "package p\nfunc rogue() { delete(tracks, w) }"},
	} {
		if !uses(p.src)[p.pattern]["rogue"] {
			t.Fatalf("probe: %s in a stray function is not seen", p.pattern)
		}
	}
	if got := uses("package p\nfunc rogue() { _, ok := tracks[w]; _ = ok; x := actions.Other(m) }"); len(got) != 0 {
		t.Fatalf("probe: a read of tracks or another actions call is flagged: %v", got)
	}

	paths, err := filepath.Glob("internal/follow/*.go")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		code, cerr := shadowGuardCode(path)
		if cerr != nil {
			t.Fatal(cerr)
		}
		for pattern, fns := range uses(code) {
			for fn := range fns {
				if fn != owners[pattern] {
					t.Errorf("%s: %s holds %s; only %s may (spec 4.3)", path, fn, pattern, owners[pattern])
					continue
				}
				seen[pattern] = true
			}
		}
	}
	for pattern, fn := range owners {
		if !seen[pattern] {
			t.Errorf("%s no longer holds %s: the function moved or the walk is stale", fn, pattern)
		}
	}
}

// RelocateMobTo is a move with no cause and no placement by another's hand.
func TestFollowFork_RelocateMobToNamesNoCauseAndNoAddMobBy(t *testing.T) {
	pattern := regexp.MustCompile(`\bCause[A-Z]\w*|\bAddMobBy\b`)
	if !pattern.MatchString("events.CauseWalk") || !pattern.MatchString("r.AddMobBy(") {
		t.Fatal("probe: the pattern cannot match")
	}
	fset := token.NewFileSet()
	const path = "internal/actions/relocate_mob_to.go"
	src, err := shadowGuardCode(path)
	if err != nil {
		t.Fatal(err)
	}
	f, err := parser.ParseFile(fset, path, src, 0)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, d := range f.Decls {
		fd, ok := d.(*ast.FuncDecl)
		if !ok || fd.Name.Name != "RelocateMobTo" {
			continue
		}
		found = true
		body := src[fset.Position(fd.Body.Pos()).Offset:fset.Position(fd.Body.End()).Offset]
		if m := pattern.FindString(body); m != "" {
			t.Errorf("RelocateMobTo names %s; it moves with no cause and places nobody by another's hand", m)
		}
	}
	if !found {
		t.Fatal("RelocateMobTo is gone from " + path)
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

// Followers off (spec 1.3 step 4, 4.3): FollowersOff is read only by
// characters.FollowersAreOff and written only by `set followers`. Every
// consumer asks the predicate.
func TestFollowFork_FollowersOffHasOneReaderAndOneWriter(t *testing.T) {
	field := regexp.MustCompile(`\.FollowersOff\b`)
	for _, probe := range []string{"c.FollowersOff", "user.Character.FollowersOff = !want"} {
		if !field.MatchString(probe) {
			t.Fatalf("probe: the field pattern cannot match %q", probe)
		}
	}
	if field.MatchString("FollowersOff     bool") {
		t.Fatal("probe: the field pattern matches the struct field's declaration")
	}
	allowed := map[string]bool{
		"internal/characters/followers.go": true,
		"internal/usercommands/set.go":     true,
	}
	seen := map[string]bool{}
	shadowGuardWalk(t, func(rel, code string) {
		if !field.MatchString(code) {
			return
		}
		if allowed[rel] {
			seen[rel] = true
			return
		}
		t.Errorf("%s touches FollowersOff; ask FollowersAreOff (the set command alone writes it)", rel)
	})
	for rel := range allowed {
		if !seen[rel] {
			t.Errorf("%s no longer touches FollowersOff: the pin is stale", rel)
		}
	}
}

// followersGateConsumers: the engine functions that ask the Followers gate
// (spec 1.3 step 4, 1.5a): the walk step, the one-room catch-up's keep and
// the `follow` refusals. tryCatchUp asks too: an unsensed shadower's record
// outlives off, and a revealed shadower may be a party member, whom off holds.
var followersGateConsumers = []string{"keepCatchUp", "tryCatchUp", "stepAfter", "FollowUser", "FollowMob"}

// followersCompanionFuncs: companion code outside track.go that asks neither
// the gate nor the predicate. A flee takes every companion in the room,
// Followers off or on (spec 1.6; owner, 2026-12-16).
var followersCompanionFuncs = []string{"fleeFollowers"}

// followersNamedCompanionFaults: each named function must be declared in
// files and ask neither the gate nor the predicate.
func followersNamedCompanionFaults(files []*ast.File, names []string) []string {
	gate, pred, decls := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, f := range files {
		g, p, d := followersGateCalls(f)
		for k := range g {
			gate[k] = true
		}
		for k := range p {
			pred[k] = true
		}
		for k := range d {
			decls[k] = true
		}
	}
	var faults []string
	for _, name := range names {
		switch {
		case !decls[name]:
			faults = append(faults, name+" is gone from internal/follow: the companion code moved or the pin is stale")
		case gate[name]:
			faults = append(faults, name+" calls followersOff(...)")
		case pred[name]:
			faults = append(faults, name+" calls .FollowersAreOff()")
		}
	}
	return faults
}

// followersGateCalls returns, per function in f, whether its body calls the
// gate followersOff(...) and whether it calls .FollowersAreOff().
func followersGateCalls(f *ast.File) (gate, pred map[string]bool, decls map[string]bool) {
	gate, pred, decls = map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, d := range f.Decls {
		fd, ok := d.(*ast.FuncDecl)
		if !ok || fd.Body == nil {
			continue
		}
		name := fd.Name.Name
		decls[name] = true
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			switch fun := call.Fun.(type) {
			case *ast.Ident:
				if fun.Name == "followersOff" {
					gate[name] = true
				}
			case *ast.SelectorExpr:
				if fun.Sel.Name == "FollowersAreOff" {
					pred[name] = true
				}
			}
			return true
		})
	}
	return gate, pred, decls
}

// followersConsumerFaults: each named function must be declared in files and
// call the gate.
func followersConsumerFaults(files []*ast.File, names []string) []string {
	gate, decls := map[string]bool{}, map[string]bool{}
	for _, f := range files {
		g, _, d := followersGateCalls(f)
		for k := range g {
			gate[k] = true
		}
		for k := range d {
			decls[k] = true
		}
	}
	var faults []string
	for _, name := range names {
		switch {
		case !decls[name]:
			faults = append(faults, name+" is gone from internal/follow: the consumer moved or the pin is stale")
		case !gate[name]:
			faults = append(faults, name+" does not ask followersOff(...); every consumer asks the gate")
		}
	}
	return faults
}

// followersCompanionFaults: no function in f (the companion code) asks the
// gate or the predicate.
func followersCompanionFaults(f *ast.File) []string {
	gate, pred, _ := followersGateCalls(f)
	var faults []string
	for name := range gate {
		faults = append(faults, name+" calls followersOff(...)")
	}
	for name := range pred {
		faults = append(faults, name+" calls .FollowersAreOff()")
	}
	return faults
}

// Every Followers consumer asks the one gate, the gate asks the one
// predicate, and no companion code asks either: Followers off never holds a
// companion (owner, 2026-12-16, plan review: "B"). The companion code is
// internal/follow/track.go (startTrack, carryCompanions, RejoinCompanions,
// sweepTracks, trackAwayCompanions, SweptAway and the rest) and
// fleeFollowers in kinds.go.
func TestFollowFork_FollowersOffHasOneGateAndNoCompanionAsksIt(t *testing.T) {
	parse := func(src string) *ast.File {
		f, err := parser.ParseFile(token.NewFileSet(), "x.go", "package p\n"+src, 0)
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	if got := followersConsumerFaults([]*ast.File{parse(`func startTrack() {}`)}, []string{"startTrack"}); len(got) != 1 {
		t.Fatalf("probe: a consumer that does not ask the gate is not flagged: %v", got)
	}
	if got := followersConsumerFaults([]*ast.File{parse(`func keepCatchUp() { if followersOff(w) { return } }`)}, []string{"keepCatchUp"}); len(got) != 0 {
		t.Fatalf("probe: a consumer that asks the gate is flagged: %v", got)
	}
	if got := followersCompanionFaults(parse(`func carryCompanions() { followersOff(w) }`)); len(got) != 1 {
		t.Fatalf("probe: companion code asking the gate is not flagged: %v", got)
	}
	if got := followersCompanionFaults(parse(`func carryCompanions() { _ = u.Character.FollowersAreOff() }`)); len(got) != 1 {
		t.Fatalf("probe: companion code asking the predicate is not flagged: %v", got)
	}
	if got := followersCompanionFaults(parse(`func carryCompanions() { carry(w) }`)); len(got) != 0 {
		t.Fatalf("probe: companion code that asks neither is flagged: %v", got)
	}
	if got := followersNamedCompanionFaults([]*ast.File{parse(`func fleeFollowers() { if followersOff(m) { return } }`)}, []string{"fleeFollowers"}); len(got) != 1 {
		t.Fatalf("probe: fleeFollowers asking the gate is not flagged: %v", got)
	}
	if got := followersNamedCompanionFaults([]*ast.File{parse(`func fleeFollowers() { _ = u.Character.FollowersAreOff() }`)}, []string{"fleeFollowers"}); len(got) != 1 {
		t.Fatalf("probe: fleeFollowers asking the predicate is not flagged: %v", got)
	}
	if got := followersNamedCompanionFaults([]*ast.File{parse(`func fleeFollowers() { step(m) }`)}, []string{"fleeFollowers"}); len(got) != 0 {
		t.Fatalf("probe: fleeFollowers that asks neither is flagged: %v", got)
	}
	if got := followersNamedCompanionFaults([]*ast.File{parse(`func other() {}`)}, []string{"fleeFollowers"}); len(got) != 1 {
		t.Fatalf("probe: a missing fleeFollowers is not flagged: %v", got)
	}

	paths, err := filepath.Glob("internal/follow/*.go")
	if err != nil {
		t.Fatal(err)
	}
	var files []*ast.File
	var track *ast.File
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		code, cerr := shadowGuardCode(path)
		if cerr != nil {
			t.Fatal(cerr)
		}
		f, perr := parser.ParseFile(token.NewFileSet(), path, code, 0)
		if perr != nil {
			t.Fatal(perr)
		}
		files = append(files, f)
		if filepath.Base(path) == "track.go" {
			track = f
		}
	}
	for _, fault := range followersConsumerFaults(files, followersGateConsumers) {
		t.Errorf("internal/follow: %s", fault)
	}
	predInGate := false
	for _, f := range files {
		_, pred, _ := followersGateCalls(f)
		if pred["followersOff"] {
			predInGate = true
		}
	}
	if !predInGate {
		t.Error("internal/follow: followersOff no longer calls .FollowersAreOff(); the gate asks the one predicate")
	}
	if track == nil {
		t.Fatal("internal/follow/track.go is gone: the companion code moved, so this proves nothing")
	}
	_, _, trackDecls := followersGateCalls(track)
	for _, fn := range []string{"startTrack", "carryCompanions", "RejoinCompanions", "sweepTracks", "trackAwayCompanions", "SweptAway"} {
		if !trackDecls[fn] {
			t.Errorf("internal/follow/track.go no longer declares %s: the companion code moved or the pin is stale", fn)
		}
	}
	for _, fault := range followersCompanionFaults(track) {
		t.Errorf("internal/follow/track.go: %s; Followers off never holds a companion (owner, 2026-12-16)", fault)
	}
	for _, fault := range followersNamedCompanionFaults(files, followersCompanionFuncs) {
		t.Errorf("internal/follow: %s; Followers off never holds a companion (owner, 2026-12-16)", fault)
	}
}

// partyEngineAllowed: functions outside internal/parties that call .Leave(,
// .AcceptInvite( or assign .LeaderUserId on something that is not a party,
// each with its reason. An entry that matches nothing fails the test.
var partyEngineAllowed = map[string]string{
	"internal/guilds/registry.go|TransferLeader": "a guild's leader (g is a *guilds.Guild), not a party's; a guild does not walk together",
}

// partyEngineSites: the party join and leader change sites today (V67). Each
// must be seen, so a walk that finds none proves nothing.
var partyEngineSites = []string{
	"internal/usercommands/party.go|cmdPartyAccept",
	"internal/usercommands/party.go|cmdPartyLeave",
	"internal/usercommands/party.go|cmdPartyKick",
	"internal/usercommands/party.go|cmdPartyPromote",
	"internal/hooks/PlayerDespawn_HandleLeave.go|HandleLeave",
}

// partyEngineFaults returns, for each function in src that joins a party
// (.AcceptInvite() or may change its leader (.Leave(, or an assignment to
// .LeaderUserId), the function's name and whether it calls the engine
// (follow.PartyJoined, follow.PartyLeaderChanged) as it must.
func partyEngineFaults(t *testing.T, src string) (hits map[string]string) {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), "x.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	hits = map[string]string{}
	for _, d := range f.Decls {
		fd, ok := d.(*ast.FuncDecl)
		if !ok || fd.Body == nil {
			continue
		}
		var joins, changes, calledJoined, calledChanged bool
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.CallExpr:
				sel, ok := x.Fun.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				switch sel.Sel.Name {
				case "AcceptInvite":
					joins = true
				case "Leave":
					changes = true
				}
				if pkg, ok := sel.X.(*ast.Ident); ok && pkg.Name == "follow" {
					switch sel.Sel.Name {
					case "PartyJoined":
						calledJoined = true
					case "PartyLeaderChanged":
						calledChanged = true
					}
				}
			case *ast.AssignStmt:
				for _, lhs := range x.Lhs {
					if sel, ok := lhs.(*ast.SelectorExpr); ok && sel.Sel.Name == "LeaderUserId" {
						changes = true
					}
				}
			}
			return true
		})
		if !joins && !changes {
			continue
		}
		var fault []string
		if joins && !calledJoined {
			fault = append(fault, "joins a party (.AcceptInvite) without follow.PartyJoined")
		}
		if changes && !calledChanged {
			fault = append(fault, "may change a party's leader (.Leave or .LeaderUserId =) without follow.PartyLeaderChanged")
		}
		hits[fd.Name.Name] = strings.Join(fault, "; ")
	}
	return hits
}

// Every party join and leader change outside internal/parties calls the
// engine (spec section 2 "Joins and new leaders"; Plan CAR A-011), so a
// member whose walking changed reads the line. It checks only that the call
// exists in the same function, not that the old leader id was read before
// Leave: the behaviour tests (TestFollowersOff_PartyLinesAtALeaderChange and
// TestFollowersOff_ALeaderLogoutSendsThePartyLine) cover that order.
func TestFollowFork_PartyJoinsAndLeaderChangesCallTheEngine(t *testing.T) {
	for _, p := range []struct{ why, body string }{
		{"a leader assignment with no call", `p.LeaderUserId = 2`},
		{"an accept with no call", `p.AcceptInvite(1)`},
		{"a leave with no call", `p.Leave(1)`},
		{"an accept with only the leader call", `p.AcceptInvite(1); follow.PartyLeaderChanged(p, 1)`},
	} {
		if got := partyEngineFaults(t, "package p\nfunc f() {\n"+p.body+"\n}\n"); got["f"] == "" {
			t.Fatalf("probe: %s is not flagged: %v", p.why, got)
		}
	}
	for _, p := range []struct{ why, body string }{
		{"a leave with its call", `p.Leave(1); follow.PartyLeaderChanged(p, 1)`},
		{"an accept with its call", `if p.AcceptInvite(1) { follow.PartyJoined(p, 1) }`},
		{"a read of the leader", `x := p.LeaderUserId; _ = x`},
	} {
		if got := partyEngineFaults(t, "package p\nfunc f() {\n"+p.body+"\n}\n"); got["f"] != "" {
			t.Fatalf("probe: %s is flagged: %v", p.why, got)
		}
	}

	seen := map[string]bool{}
	shadowGuardWalk(t, func(rel, code string) {
		if strings.HasPrefix(rel, "internal/parties/") {
			return
		}
		for fn, fault := range partyEngineFaults(t, code) {
			key := rel + "|" + fn
			seen[key] = true
			if fault == "" {
				continue
			}
			if _, ok := partyEngineAllowed[key]; ok {
				continue
			}
			t.Errorf("%s %s. Not a party? Add %q to partyEngineAllowed with its reason", key, fault, key)
		}
	})
	for key, why := range partyEngineAllowed {
		if !seen[key] {
			t.Errorf("partyEngineAllowed lists %s (%s) but it holds no such call; remove it", key, why)
		}
	}
	for _, key := range partyEngineSites {
		if !seen[key] {
			t.Errorf("%s no longer joins a party or changes its leader: the site moved or the walk is stale", key)
		}
	}
}
