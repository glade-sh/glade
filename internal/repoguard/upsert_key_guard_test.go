package repoguard

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// The loops over stored records that compare a field by value and are no search for the
// record of a key. Which record a key means is decided in internal/dml/upsert_key.go.
var keySearchExempt = map[string]string{}

// The comparisons of two field values of any type. A comparison with a fixed text or an Id
// (storageStringValueEquals, storageIDValueEquals) is no search for a key.
var comparesFieldValues = regexp.MustCompile(`^(storageValuesEqual|FieldValuesEqual|ValuesEqual)`)

// TestOneMatcherForUpsertKeys fails on a new loop over stored records that compares field
// values on its own: call dml.UpsertKey instead.
func TestOneMatcherForUpsertKeys(t *testing.T) {
	found := map[string]bool{}
	for _, dir := range []string{"dml", "vm", "server"} {
		files, err := filepath.Glob(filepath.Join("..", dir, "*.go"))
		if err != nil || len(files) == 0 {
			t.Fatalf("no files in %s: %v", dir, err)
		}
		for _, path := range files {
			if strings.HasSuffix(path, "_test.go") || strings.HasSuffix(path, "/dml/upsert_key.go") {
				continue
			}
			file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			for _, decl := range file.Decls {
				function, ok := decl.(*ast.FuncDecl)
				if !ok || function.Body == nil {
					continue
				}
				ast.Inspect(function.Body, func(node ast.Node) bool {
					loop, ok := node.(*ast.RangeStmt)
					if !ok {
						return true
					}
					over, ok := loop.X.(*ast.SelectorExpr)
					if ok && over.Sel.Name == "Records" && comparesValues(loop.Body) {
						found[dir+"."+function.Name.Name] = true
					}
					return true
				})
			}
		}
	}
	for name := range found {
		if keySearchExempt[name] == "" {
			t.Errorf("%s looks for a record by a field value on its own; use dml.UpsertKey", name)
		}
	}
	for name := range keySearchExempt {
		if !found[name] {
			t.Errorf("%s has no such loop any more; take it off the list", name)
		}
	}
}

func comparesValues(body ast.Node) bool {
	return slices.ContainsFunc(calledNames(body), comparesFieldValues.MatchString)
}

func calledNames(body ast.Node) []string {
	var names []string
	ast.Inspect(body, func(node ast.Node) bool {
		if call, ok := node.(*ast.CallExpr); ok {
			switch function := call.Fun.(type) {
			case *ast.Ident:
				names = append(names, function.Name)
			case *ast.SelectorExpr:
				names = append(names, function.Sel.Name)
			}
		}
		return true
	})
	return names
}
