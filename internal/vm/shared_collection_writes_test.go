package vm_test

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var collectionParts = map[string]bool{
	"List": true, "Set": true, "Map": true, "MapKeys": true, "MapOrder": true,
	"setInsertionHashes": true, "primitiveSetState": true, "mapKeySetHashes": true,
}

// writesToCollections finds the places that write to a field of a Coll they did
// not make themselves: x.Coll.List = y, and c.List = y after c := x.Coll.
func writesToCollections(set *token.FileSet, file *ast.File) []string {
	var found []string
	for _, decl := range file.Decls {
		held := map[string]bool{}
		fromValue := func(e ast.Expr) bool {
			if call, ok := e.(*ast.CallExpr); ok {
				sel, ok := call.Fun.(*ast.SelectorExpr)
				return ok && (sel.Sel.Name == "root" || sel.Sel.Name == "sharedObject")
			}
			sel, ok := e.(*ast.SelectorExpr)
			return ok && sel.Sel.Name == "Coll"
		}
		part := func(e ast.Expr) bool {
			sel, ok := ast.Unparen(e).(*ast.SelectorExpr)
			if !ok || !collectionParts[sel.Sel.Name] {
				return false
			}
			base := ast.Unparen(sel.X)
			id, isName := base.(*ast.Ident)
			return fromValue(base) || isName && held[id.Name]
		}
		ast.Inspect(decl, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.AssignStmt:
				for i, left := range n.Lhs {
					if part(left) {
						found = append(found, set.Position(left.Pos()).String())
					}
					if id, ok := left.(*ast.Ident); ok && len(n.Lhs) == len(n.Rhs) {
						held[id.Name] = fromValue(ast.Unparen(n.Rhs[i]))
					}
				}
			case *ast.UnaryExpr:
				if n.Op == token.AND && part(n.X) {
					found = append(found, set.Position(n.Pos()).String())
				}
			}
			return true
		})
	}
	return found
}

func TestOnlySettersWriteTheContentOfACollection(t *testing.T) {
	read := 0
	for _, root := range []string{filepath.Join("..", "..", "internal"), filepath.Join("..", "..", "cmd")} {
		err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() && entry.Name() == "testdata" {
				return filepath.SkipDir
			}
			if entry.IsDir() || !strings.HasSuffix(path, ".go") || entry.Name() == "shared_collection.go" {
				return nil
			}
			source, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			if !bytes.Contains(source, []byte("Coll")) {
				return nil
			}
			read++
			set := token.NewFileSet()
			file, err := parser.ParseFile(set, path, source, parser.SkipObjectResolution)
			if err != nil {
				return err
			}
			for _, place := range writesToCollections(set, file) {
				t.Errorf("%s writes to a collection that other copies of the value hold; use a setter of vm.Value", place)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if read < 100 {
		t.Fatalf("looked at %d files only", read)
	}
}

func TestWritesToCollectionsAreFound(t *testing.T) {
	const source = `package p
func f(v *Value, items []Value) {
	v.Coll.List = items
	v.Coll.Map, other = nil, nil
	c := v.Coll
	c.MapOrder = nil
	keep := &c.Set
	fresh := Coll{}
	fresh.List = items
	v.Coll.GetList()[0] = items[0]
	v.SetList(items)
	info.List = items
}`
	set := token.NewFileSet()
	file, err := parser.ParseFile(set, "p.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	if got := writesToCollections(set, file); len(got) != 4 {
		t.Fatalf("found %d writes, want the 4 in lines 3, 4, 6 and 7: %v", len(got), got)
	}
}
