package guards

import (
	"bytes"
	"go/parser"
	"go/printer"
	"go/token"
	"io/fs"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/util"
)

// Parity slice 6 made one listener the only place a shadower follows its
// quarry (since follow plan F3a, the follow engine's internal/follow/shadow.go
// and step function, which replaced hooks.RoomChangeShadowFollow), and put the shadow's state behind
// shared bodies in internal/actions (ShadowTargetOf, ClearShadow, EndShadow,
// ShadowSenseRoll, ShadowingConditionId). Before that there were two follow
// sites, a loop in usercommands/go.go and a mob-only hook, each reading the
// misc-data keys and condition 87 itself, each with its own copy of the end
// logic, and neither moved a mob shadower. These tests fail if that forks
// again.

// shadowGuardCode is path's Go source with every comment removed (parsed
// without ParseComments and printed back), so a comment naming a key, a
// condition id or a deleted function neither fails nor satisfies a check.
func shadowGuardCode(path string) (string, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := printer.Fprint(&buf, fset, f); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// shadowGuardWalk calls fn with the comment-free code of every production Go
// file under internal/ and modules/, and fails the test when it parsed fewer
// than 50 (a walk that sees nothing proves nothing).
func shadowGuardWalk(t *testing.T, fn func(rel, code string)) {
	t.Helper()
	parsed := 0
	for _, root := range []string{"internal", "modules"} {
		err := util.WalkDirTolerant(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			code, perr := shadowGuardCode(path)
			if perr != nil {
				// A syntax error is the compiler's to report, and another
				// test may create and remove a scratch file mid-walk.
				return nil
			}
			parsed++
			fn(filepath.ToSlash(path), code)
			return nil
		})
		if err != nil {
			t.Fatalf("walk %s: %v", root, err)
		}
	}
	if parsed < 50 {
		t.Fatalf("parsed only %d files; the walk is not seeing the tree, so a pass proves nothing", parsed)
	}
}

// The two misc-data keys are read and written only in internal/actions. On
// master before this slice five files outside it named them.
func TestShadowKeysLiveInActions(t *testing.T) {
	pattern := regexp.MustCompile(`shadow-(target-(user|mob)|sensed-users)`)
	seen := false
	shadowGuardWalk(t, func(rel, code string) {
		if !pattern.MatchString(code) {
			return
		}
		if strings.HasPrefix(rel, "internal/actions/") {
			seen = true
			return
		}
		t.Errorf("%s names a shadow misc-data key; use actions.ShadowTargetOf, ClearShadow or EndShadow", rel)
	})
	if !seen {
		t.Fatal("no shadow key found in internal/actions: the pattern cannot match, so this guard proves nothing")
	}
}

// Condition 87 is named by literal only in internal/actions/shadow.go, as
// actions.ShadowingConditionId. On master before this slice go.go, the
// skullduggery command and a hooks const each carried the literal.
func TestShadowConditionIsNamedOnce(t *testing.T) {
	pattern := regexp.MustCompile(`Condition\(87\b|=\s*87\b`)
	seen := false
	shadowGuardWalk(t, func(rel, code string) {
		if !pattern.MatchString(code) {
			return
		}
		if rel == "internal/actions/shadow.go" {
			seen = true
			return
		}
		t.Errorf("%s names condition 87 by literal; use actions.ShadowingConditionId", rel)
	})
	if !seen {
		t.Fatal("no condition 87 literal found in internal/actions/shadow.go: the pattern cannot match")
	}
}

// A shadow follow is ShadowTargetOf and a queued Command in one file. The
// follow engine's shadow.go is the one site that reads a shadow target (once,
// in shadowTarget) and it queues no command of its own: a shadower's step goes
// through the engine's dispatchStep, the one step every kind uses. Any other
// production file that reads a shadow target and queues a command is a fork.
// Every command internal/follow issues is pinned to dispatchStep and startTrack
// by TestFollowFork_OneDispatchFunction in follow_fork_guard_test.go.
func TestOneShadowFollowSite(t *testing.T) {
	const site = "internal/follow/shadow.go"
	target := regexp.MustCompile(`ShadowTargetOf\(`)
	command := regexp.MustCompile(`\.Command(Flagged)?\(`) // a player step is CommandFlagged (dispatchStep in internal/follow/step.go)
	seen := false
	shadowGuardWalk(t, func(rel, code string) {
		if rel == site {
			seen = true
			if n := len(target.FindAllString(code, -1)); n != 1 {
				t.Errorf("%s calls ShadowTargetOf %d times, want 1 (shadowTarget)", site, n)
			}
			if command.MatchString(code) {
				t.Errorf("%s queues a command; a shadower's step goes through dispatchStep", site)
			}
			return
		}
		if target.MatchString(code) && command.MatchString(code) {
			t.Errorf("%s reads a shadow target and queues a command; shadow following lives in the follow engine", rel)
		}
	})
	if !seen {
		t.Fatalf("%s is gone: the engine's shadow file must exist", site)
	}
	if !target.MatchString("actions.ShadowTargetOf(c)") || !command.MatchString("m.Command(exitName)") || !command.MatchString("u.CommandFlagged(exitName, flags)") {
		t.Fatal("probe: the patterns cannot match")
	}
}

// shadowTargetReaders is every production file that may read a shadow target.
// TestOneShadowFollowSite only sees a follow written in one file; a lookup in
// one hooks file handing off to a dispatch in another would slip past it. So
// a new reader anywhere fails here and must be reviewed before it is added.
var shadowTargetReaders = map[string]string{
	"internal/actions/shadow.go":                         "the shared bodies",
	"internal/hooks/MobDeath_TrackingCleanup.go":         "clears shadows on a dead quarry (ClearShadow)",
	"internal/hooks/PlayerDespawn_TrackingCleanup.go":    "clears shadows on a departed quarry (ClearShadow)",
	"internal/usercommands/skill.skullduggery.shadow.go": "shadow stop (EndShadow)",
	// Follow unification (spec V31): the follow engine lists a hidden live
	// shadower as kind shadow and steps it with every other kind.
	"internal/follow/shadow.go": "the engine's one shadow read (kind shadow, the stale clear, the arrival check)",
}

func TestShadowTargetReadersArePinned(t *testing.T) {
	pattern := regexp.MustCompile(`ShadowTargetOf\(`)
	seen := map[string]bool{}
	shadowGuardWalk(t, func(rel, code string) {
		if !pattern.MatchString(code) {
			return
		}
		if _, ok := shadowTargetReaders[rel]; !ok {
			t.Errorf("%s reads a shadow target; shadow following lives in the follow engine (internal/follow/shadow.go) alone. If this reader is not a follow, add it to shadowTargetReaders with its reason", rel)
			return
		}
		seen[rel] = true
	})
	for rel, why := range shadowTargetReaders {
		if !seen[rel] {
			t.Errorf("shadowTargetReaders lists %s (%s) but it no longer reads a shadow target; remove it", rel, why)
		}
	}
}

// The forked follow and end logic this slice deleted stays deleted.
func TestDeletedShadowForksStayDeleted(t *testing.T) {
	pattern := regexp.MustCompile(`\bshadowIsTargetingUser\b|\bshadowDetectionRoll\b|\binlineShadowEnd\b|\bendShadow\(|\bMobRoomChangeShadowFollow\b|\bgetShadowTargetUserId\b|\bRoomChangeShadowFollow\b|\bshadowFollowPass\b|\bshadowArrivalPass\b`)
	shadowGuardWalk(t, func(rel, code string) {
		if loc := pattern.FindStringIndex(code); loc != nil {
			t.Errorf("%s names %q, deleted by parity slice 6 (and, for RoomChangeShadowFollow, shadowFollowPass and shadowArrivalPass, by follow plan F3a); use the shared bodies in internal/actions and the follow engine", rel, code[loc[0]:loc[1]])
		}
	})
	// Proof the pattern can match: its own alternatives, as they were spelled
	// on master before this slice.
	for _, probe := range []string{"shadowIsTargetingUser(u, 1)", "shadowDetectionRoll(a, b, r)", "inlineShadowEnd(u, s)", "endShadow(u, s)", "MobRoomChangeShadowFollow)", "getShadowTargetUserId(u)", "RoomChangeShadowFollow)", "shadowFollowPass(evt)", "shadowArrivalPass(evt)"} {
		if !pattern.MatchString(probe) {
			t.Fatalf("the deleted-name pattern does not match %q: it cannot see what it guards", probe)
		}
	}
	if pattern.MatchString("actions.EndShadow(actor, reason)") {
		t.Fatal("the deleted-name pattern matches the shared EndShadow; it would fail every caller")
	}
}
