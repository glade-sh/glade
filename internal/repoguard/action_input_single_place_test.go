package repoguard

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// actionInputPlaces are the functions that pass a value on to a parameter of an
// @InvocableMethod. Each of them converts it through flowActionInput or
// invocableActionInput in internal/vm/flow_action_inputs.go.
var actionInputPlaces = map[string]string{
	"invokeFlowActionBatch":  "flowActionItems",
	"invokeCustomApexAction": "invocableActionInput",
}

// TestActionInputsHaveOnePlace fails when another function of internal/vm resolves
// an @InvocableMethod and builds its argument: a second conversion of the inputs
// gave methods with List<Id> an object instead of the Id (0.5.5).
func TestActionInputsHaveOnePlace(t *testing.T) {
	files, err := filepath.Glob("../vm/*.go")
	if err != nil || len(files) == 0 {
		t.Fatal("no files of internal/vm", err)
	}
	seen := 0
	for _, path := range files {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		source, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(source), "resolveFlowInvocableMethod(") {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, source, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, declaration := range file.Decls {
			function, ok := declaration.(*ast.FuncDecl)
			if !ok || function.Name.Name == "resolveFlowInvocableMethod" {
				continue
			}
			called := make(map[string]bool)
			ast.Inspect(function, func(node ast.Node) bool {
				if call, ok := node.(*ast.CallExpr); ok {
					if selector, ok := call.Fun.(*ast.SelectorExpr); ok {
						called[selector.Sel.Name] = true
					}
				}
				return true
			})
			if !called["resolveFlowInvocableMethod"] || !called["callMethod"] {
				continue
			}
			seen++
			if place, known := actionInputPlaces[function.Name.Name]; !known || !called[place] {
				t.Errorf("%s: %s calls an @InvocableMethod without the one conversion of its inputs in flow_action_inputs.go", path, function.Name.Name)
			}
		}
	}
	if seen != len(actionInputPlaces) {
		t.Errorf("%d of %d places that call an @InvocableMethod", seen, len(actionInputPlaces))
	}
}
