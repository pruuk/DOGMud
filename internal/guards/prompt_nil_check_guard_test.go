package guards

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

// Plan 3c O1, K24: StartPrompt returns nil in a fight, so every caller tests
// the prompt for nil on the very next statement and returns; a missed test
// panics on the prompt's first use. This parses every non-test file under
// internal and modules.
func TestEveryStartPromptCallChecksForNil(t *testing.T) {
	calls, problems := 0, []string{}
	err := walkGoSources([]string{"internal", "modules"}, func(rel string, file *ast.File) {
		n, p := promptNilCheckProblems(rel, file)
		calls += n
		problems = append(problems, p...)
	}, func(path string, err error) {
		t.Errorf("%s does not parse, so the prompt nil check guard cannot read it: %v", path, err)
	})
	if err != nil {
		t.Fatalf("%v (test must run from the repo root)", err)
	}
	if calls < 21 {
		t.Fatalf("found %d StartPrompt calls, master had 21: the walk is broken, not the code", calls)
	}
	for _, p := range problems {
		t.Error(p)
	}
}

// The guard must be able to fail: a call with no nil test (a), one inside a
// switch case (c), one tested but not returned (d), one assigned to a
// field (e), one in an if's init (f) and one inside an expression (g) are
// each found; b, tested and returned, is not.
func TestPromptNilCheckProblems_CanFail(t *testing.T) {
	src := `package p
func a(u U) (bool, error) {
	p, _ := u.StartPrompt("x", "")
	p.NonModal = true
	return true, nil
}
func b(u U) (bool, error) {
	p, _ := u.StartPrompt("x", "")
	if p == nil {
		return true, nil
	}
	return true, nil
}
func c(u U, k int) {
	switch k {
	case 1:
		p, _ := u.StartPrompt("x", "")
		p.Ask("q", nil)
	}
}
func d(u U) {
	p, _ := u.StartPrompt("x", "")
	if p == nil {
		u.Say("no")
	}
	p.Ask("q", nil)
}
func e(u U, s *S) {
	s.p, _ = u.StartPrompt("x", "")
	if s.p == nil {
		return
	}
}
func f(u U) {
	if p, _ := u.StartPrompt("x", ""); p == nil {
		return
	}
}
func g(u U) {
	use(u.StartPrompt("x", ""))
}`
	file, err := parser.ParseFile(token.NewFileSet(), "p.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	calls, problems := promptNilCheckProblems("p.go", file)
	if calls != 7 || len(problems) != 6 {
		t.Fatalf("calls %d, problems %v: want 7 calls and a, c, d, e, f, g flagged", calls, problems)
	}
}

// promptNilCheckProblems counts file's StartPrompt calls and names each one
// that is not the whole right side of an assignment to a plain name in a
// statement list (a block or a case), followed by `if <name> == nil { ...;
// return }`. A call anywhere else (an if's init, inside an expression, a
// field on the left) cannot be held to the nil test, so it is flagged too.
func promptNilCheckProblems(rel string, file *ast.File) (calls int, problems []string) {
	placed := map[*ast.CallExpr]bool{}
	check := func(list []ast.Stmt) {
		for i, st := range list {
			call, name, ok := startPromptTarget(st)
			if !ok {
				continue
			}
			placed[call] = true
			if i+1 >= len(list) || !isNilCheckOf(list[i+1], name) {
				problems = append(problems, fmt.Sprintf(
					"%s: %s from StartPrompt is not tested for nil and returned on the next statement (plan 3c O1: refused in a fight)", rel, name))
			}
		}
	}
	ast.Inspect(file, func(n ast.Node) bool {
		switch s := n.(type) {
		case *ast.BlockStmt:
			check(s.List)
		case *ast.CaseClause:
			check(s.Body)
		case *ast.CommClause:
			check(s.Body)
		}
		return true
	})
	ast.Inspect(file, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || !isStartPromptCall(call) {
			return true
		}
		calls++
		if !placed[call] {
			problems = append(problems, fmt.Sprintf(
				"%s (token.Pos %d): a StartPrompt call that is not assigned to a name on its own line, so its nil test cannot be checked (plan 3c O1)", rel, call.Pos()))
		}
		return true
	})
	return calls, problems
}

// isStartPromptCall reports whether call is a method call named StartPrompt.
func isStartPromptCall(call *ast.CallExpr) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	return ok && sel.Sel.Name == "StartPrompt"
}

// startPromptTarget is the StartPrompt call st assigns, and the plain name
// its prompt is assigned to; ok false for any other statement, and for an
// assignment whose first left side is not a plain name (a field, an index).
func startPromptTarget(st ast.Stmt) (*ast.CallExpr, string, bool) {
	as, ok := st.(*ast.AssignStmt)
	if !ok || len(as.Rhs) != 1 || len(as.Lhs) == 0 {
		return nil, "", false
	}
	call, ok := as.Rhs[0].(*ast.CallExpr)
	if !ok || !isStartPromptCall(call) {
		return nil, "", false
	}
	id, ok := as.Lhs[0].(*ast.Ident)
	if !ok {
		return nil, "", false
	}
	return call, id.Name, true
}

// isNilCheckOf reports whether st is `if name == nil { ...; return ... }`.
func isNilCheckOf(st ast.Stmt, name string) bool {
	ifs, ok := st.(*ast.IfStmt)
	if !ok || ifs.Init != nil || len(ifs.Body.List) == 0 {
		return false
	}
	bin, ok := ifs.Cond.(*ast.BinaryExpr)
	if !ok || bin.Op != token.EQL {
		return false
	}
	x, xok := bin.X.(*ast.Ident)
	y, yok := bin.Y.(*ast.Ident)
	if !xok || !yok || x.Name != name || y.Name != "nil" {
		return false
	}
	_, returns := ifs.Body.List[len(ifs.Body.List)-1].(*ast.ReturnStmt)
	return returns
}
