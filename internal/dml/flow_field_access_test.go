package dml

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A frame record may only contain a reference into the interview heap.
// Check selectors, including indexed expressions and writes, in both adapters.
func TestFlowFieldAccess(t *testing.T) {
	// Counts are per selector, so a new read in a mixed function fails too.
	allowed := map[string]int{
		"readField record.Fields": 1, "writeField record.Fields": 3, "mergeRecords right.Fields": 1,
		"flowFrameFormulaRecordWithCurrentRecord record.Fields": 6,
		"flowFrameFormulaRecordWithCurrentRecord source.Fields": 1,
		"flowFrameCapturedFormulaRecord record.Fields":          3,
		"flowFrameFormulaRecordFields source.Fields":            1, "flowFrameFormulaRecordOwner source.GetField": 1,
		"evaluateFlowFrameBranch source.GetField": 1,
		"recordBatchUpdateFields update.Fields":   1,
		"flowPathValue output.record.Fields":      1,
		"applyFlowFieldUpdate record.Fields":      3, "applyFlowRecordLookupStep records[index].Fields": 3,
		// The private record of a formula gets the calculated fields that the interview lacks.
		"flowFilterFormula values.Fields":             1,
		"applyFlowTransformStep record.Fields":        1,
		"flowSObjectVariableFieldValue record.Fields": 1, "flowRecordUpdateInputIsNull record.Fields": 1,
		"flowTypedUserID output.definition.Fields": 1, "flowInterviewRecordOutput result.Fields": 3,
		"flowRecordUpdateRecord out.Fields": 1, "executeFlowRecordUpdate record.Fields": 1, "executeFlowRecordUpdate out.Fields": 2,
		"flowActionInputObject item.Fields": 1, "invokeFlowActionBatch returned.Coll.GetList()[i].Fields": 2,
		"flowActionRecordCollection record.Fields": 1,
		// EmptyInput has set a reference into the heap aside before it counts the fields.
		"EmptyInput record.Fields": 1,
		// The record is the private one of a formula, which flowFrameFormulaRecordWithCurrentRecord
		// has just filled with copies and without the records of Apex.
		"flowFormulaIDs record.Fields": 2,
	}
	for _, dir := range []string{".", "../vm"} {
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range entries {
			name := entry.Name()
			if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
				continue
			}
			path := filepath.Join(dir, name)
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			source := string(data)
			if !strings.Contains(source, "flowFrame") && !strings.Contains(source, "FlowActionContext") && !strings.Contains(source, "FlowActionRequest") && !strings.Contains(source, "flowActionRecordCollection") {
				continue
			}
			files := token.NewFileSet()
			file, err := parser.ParseFile(files, path, data, 0)
			if err != nil {
				t.Fatal(err)
			}
			for _, decl := range file.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok || fn.Body == nil {
					continue
				}
				head := source[fn.Pos()-1 : fn.Body.Pos()-1]
				if !strings.Contains(head, "flowFrame") && !strings.Contains(head, "FlowActionContext") && !strings.Contains(head, "FlowActionRequest") && fn.Name.Name != "flowActionRecordCollection" {
					continue
				}
				ast.Inspect(fn.Body, func(node ast.Node) bool {
					sel, ok := node.(*ast.SelectorExpr)
					if !ok {
						return true
					}
					switch sel.Sel.Name {
					case "Fields", "GetField", "ParentRelationships", "Children":
						receiver := source[sel.X.Pos()-1 : sel.X.End()-1]
						if strings.HasSuffix(receiver, "Definition") || receiver == "definition" || receiver == "standard" {
							return true
						}
						key := fn.Name.Name + " " + receiver + "." + sel.Sel.Name
						if allowed[key] > 0 {
							allowed[key]--
							return true
						}
						t.Errorf("%s: %s uses %s.%s directly", files.Position(sel.Pos()), fn.Name, receiver, sel.Sel)
					}
					return true
				})
			}
		}
	}
}
