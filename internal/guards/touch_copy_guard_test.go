package guards

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/util"
	"gopkg.in/yaml.v3"
)

// TestTouchCopy_AllTagsValidAcrossRepo validates every <touch>/<typed> tag in
// templates, world YAML scalar strings (per node so cross-entry pairing cannot
// hide an unclosed tag), and non-test Go string literals (#1040).
func TestTouchCopy_AllTagsValidAcrossRepo(t *testing.T) {
	root := repoRoot(t)

	// 1. Templates (help and non-help).
	tplRoot := filepath.Join(root, `_datafiles`, `world`, `dogmud`, `templates`)
	err := util.WalkDirTolerant(tplRoot, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		raw, rerr := os.ReadFile(p)
		if rerr != nil {
			return rerr
		}
		if verr := messaging.ValidateTouchVariantTags(string(raw)); verr != nil {
			rel, _ := filepath.Rel(root, p)
			t.Errorf("%s: invalid touch-copy tags: %v", filepath.ToSlash(rel), verr)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk templates: %v", err)
	}

	// 2. World YAML files (per scalar string node).
	yamlTargets := []string{
		filepath.Join(root, `_datafiles`, `world`, `dogmud`, `tips.yaml`),
		filepath.Join(root, `_datafiles`, `world`, `dogmud`, `dialogue`),
		filepath.Join(root, `_datafiles`, `world`, `dogmud`, `items`),
		filepath.Join(root, `_datafiles`, `world`, `dogmud`, `rooms`),
		filepath.Join(root, `_datafiles`, `world`, `dogmud`, `quests`),
	}
	var walkYAML func(rel string, n *yaml.Node)
	walkYAML = func(rel string, n *yaml.Node) {
		if n == nil {
			return
		}
		if n.Kind == yaml.ScalarNode && (n.Tag == "" || n.Tag == "!!str") {
			if verr := messaging.ValidateTouchVariantTags(n.Value); verr != nil {
				t.Errorf("%s:%d: invalid touch-copy tags: %v", rel, n.Line, verr)
			}
		}
		for _, c := range n.Content {
			walkYAML(rel, c)
		}
	}
	for _, target := range yamlTargets {
		info, serr := os.Stat(target)
		if serr != nil {
			continue
		}
		checkFile := func(p string) {
			raw, rerr := os.ReadFile(p)
			if rerr != nil {
				t.Errorf("read %s: %v", p, rerr)
				return
			}
			if !strings.Contains(string(raw), "touch>") && !strings.Contains(string(raw), "typed>") {
				return
			}
			var doc yaml.Node
			if uerr := yaml.Unmarshal(raw, &doc); uerr != nil {
				t.Errorf("%s: yaml parse: %v", p, uerr)
				return
			}
			rel, _ := filepath.Rel(root, p)
			walkYAML(filepath.ToSlash(rel), &doc)
		}
		if !info.IsDir() {
			checkFile(target)
			continue
		}
		_ = util.WalkDirTolerant(target, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(p, ".yaml") {
				return err
			}
			checkFile(p)
			return nil
		})
	}

	// 3. Non-test Go string literals (excluding touch_copy.go's tag constants).
	fset := token.NewFileSet()
	for _, dir := range []string{`internal`, `modules`} {
		_ = util.WalkDirTolerant(filepath.Join(root, dir), func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(p, `.go`) || strings.HasSuffix(p, `_test.go`) {
				return err
			}
			rel, _ := filepath.Rel(root, p)
			relSlash := filepath.ToSlash(rel)
			if relSlash == `internal/messaging/touch_copy.go` {
				return nil
			}
			f, perr := parser.ParseFile(fset, p, nil, 0)
			if perr != nil {
				return nil
			}
			ast.Inspect(f, func(n ast.Node) bool {
				lit, ok := n.(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					return true
				}
				val, uerr := strconv.Unquote(lit.Value)
				if uerr != nil {
					return true
				}
				if verr := messaging.ValidateTouchVariantTags(val); verr != nil {
					pos := fset.Position(lit.Pos())
					t.Errorf("%s:%d: invalid touch-copy tags in string literal: %v", relSlash, pos.Line, verr)
				}
				return true
			})
			return nil
		})
	}
}

// TestTouchCopy_AllRenderInputsWireTouchDeck enforces that every production
// messaging.RenderInput composite literal under internal/ and modules/ sets
// TouchDeck explicitly (#1040).
func TestTouchCopy_AllRenderInputsWireTouchDeck(t *testing.T) {
	root := repoRoot(t)
	fset := token.NewFileSet()
	checked := 0
	for _, dir := range []string{`internal`, `modules`} {
		_ = util.WalkDirTolerant(filepath.Join(root, dir), func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(p, `.go`) || strings.HasSuffix(p, `_test.go`) {
				return err
			}
			f, perr := parser.ParseFile(fset, p, nil, 0)
			if perr != nil {
				return nil
			}
			rel, _ := filepath.Rel(root, p)
			relSlash := filepath.ToSlash(rel)
			ast.Inspect(f, func(n ast.Node) bool {
				cl, ok := n.(*ast.CompositeLit)
				if !ok {
					return true
				}
				isRenderInput := false
				switch typ := cl.Type.(type) {
				case *ast.SelectorExpr:
					if id, ok := typ.X.(*ast.Ident); ok && id.Name == `messaging` && typ.Sel.Name == `RenderInput` {
						isRenderInput = true
					}
				case *ast.Ident:
					if typ.Name == `RenderInput` && strings.HasPrefix(relSlash, `internal/messaging/`) {
						isRenderInput = true
					}
				}
				if !isRenderInput {
					return true
				}
				checked++
				hasTouchDeck := false
				for _, elt := range cl.Elts {
					if kv, ok := elt.(*ast.KeyValueExpr); ok {
						if k, ok := kv.Key.(*ast.Ident); ok && k.Name == `TouchDeck` {
							hasTouchDeck = true
						}
					}
				}
				if !hasTouchDeck {
					pos := fset.Position(cl.Pos())
					t.Errorf("%s:%d: messaging.RenderInput literal must set TouchDeck", relSlash, pos.Line)
				}
				return true
			})
			return nil
		})
	}
	if checked < 6 {
		t.Fatalf("expected at least 6 production RenderInput literals, found %d", checked)
	}
}
