package crafting

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

// TestPackageBoundaryImportGuard verifies that internal/crafting stays a pure
// domain package and never imports higher-level packages (actions, characters,
// itemvalue, mobs, rooms, shops, users, or hooks).
func TestPackageBoundaryImportGuard(t *testing.T) {
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed; cannot locate internal/crafting directory")
	}
	dir := filepath.Dir(thisFile)

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("reading %s: %v", dir, err)
	}

	forbidden := []string{
		"/internal/actions",
		"/internal/characters",
		"/internal/itemvalue",
		"/internal/mobs",
		"/internal/rooms",
		"/internal/shops",
		"/internal/users",
		"/internal/hooks",
	}

	fset := token.NewFileSet()
	checked := 0
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		checked++
		fullPath := filepath.Join(dir, name)
		parsed, err := parser.ParseFile(fset, fullPath, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatalf("parsing %s: %v", name, err)
		}
		for _, imp := range parsed.Imports {
			importPath, err := strconv.Unquote(imp.Path.Value)
			if err != nil {
				t.Fatalf("unquoting import %s in %s: %v", imp.Path.Value, name, err)
			}
			for _, bad := range forbidden {
				if importPath == "github.com/GoMudEngine/GoMud"+bad || strings.HasSuffix(importPath, bad) {
					t.Errorf("%s imports forbidden package %q; internal/crafting must not depend on %s", name, importPath, bad)
				}
			}
		}
	}

	if checked == 0 {
		t.Fatal("package boundary guard checked 0 files; scan is broken")
	}
}
