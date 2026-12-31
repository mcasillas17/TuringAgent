package health

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

// TestEachHealthComponentHasOneOwningPackage enforces F19's single-writer rule
// across the orchestrator codebase: every fixed ComponentID may be claimed in
// at most one Go package, and that package must match its declared Owner.
func TestEachHealthComponentHasOneOwningPackage(t *testing.T) {
	internalRoot, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	constToComponent := map[string]ComponentID{
		"ComponentDatabase":    ComponentDatabase,
		"ComponentWorker":      ComponentWorker,
		"ComponentLocalEngine": ComponentLocalEngine,
		"ComponentMCPFiles":    ComponentMCPFiles,
		"ComponentMCPSystem":   ComponentMCPSystem,
		"ComponentScheduler":   ComponentScheduler,
		"ComponentMaintenance": ComponentMaintenance,
		"ComponentBlindRelay":  ComponentBlindRelay,
	}

	fset := token.NewFileSet()
	claims := make(map[ComponentID]map[string]string)

	err = filepath.WalkDir(internalRoot, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		file, parseErr := parser.ParseFile(fset, path, nil, 0)
		if parseErr != nil {
			return parseErr
		}
		pkgName := file.Name.Name
		rel, _ := filepath.Rel(internalRoot, path)
		pkgDir := filepath.Dir(rel)
		ast.Inspect(file, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != "Claim" || len(call.Args) < 2 {
				return true
			}
			var compName string
			switch arg := call.Args[0].(type) {
			case *ast.SelectorExpr:
				compName = arg.Sel.Name
			case *ast.Ident:
				compName = arg.Name
			}
			compID, known := constToComponent[compName]
			if !known {
				// Dynamic watch claims must use WatchComponentID; any other
				// indirect Claim call in production code would bypass static
				// ownership verification.
				if callExpr, isCall := call.Args[0].(*ast.CallExpr); isCall {
					if fnSel, isSel := callExpr.Fun.(*ast.SelectorExpr); isSel && fnSel.Sel.Name == "WatchComponentID" {
						return true
					}
				}
				t.Errorf("%s: Claim called with non-constant component id %q (must use a fixed health.Component* constant)", rel, compName)
				return true
			}
			if claims[compID] == nil {
				claims[compID] = make(map[string]string)
			}
			claims[compID][pkgDir] = pkgName
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	for compID, wantOwner := range canonicalOwners {
		owners := claims[compID]
		if len(owners) == 0 {
			t.Errorf("component %q has no owning package claiming it (expected %q)", compID, wantOwner)
			continue
		}
		if len(owners) > 1 {
			t.Errorf("component %q claimed by multiple packages: %v", compID, owners)
		}
		for dir, pkg := range owners {
			if Owner(pkg) != wantOwner {
				t.Errorf("component %q claimed in %s (package %q), want owner package %q", compID, dir, pkg, wantOwner)
			}
		}
	}
}
