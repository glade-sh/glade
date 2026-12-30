package repoguard

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The functions of internal/dml that store a record with values of a user, a workflow or
// a flow. Each asks checkStoredValues, itself or through checkAutomationValues.
var checkedRecordWriters = []string{"applyWorkflowFieldUpdates", "insertOneWithInput", "insertPlatformRecord", "storeFlowFieldUpdates", "updateOneWithInput"}

// The other functions there that write into the store. They write values that Glade makes
// itself (an owner, a share, a total, a deleted mark, a copy of a checked value), or put
// back a record that was stored before.
var platformRecordWriters = []string{
	"ApplyAssignmentRules", "EmptyRecycleBin", "Merge", "RecordOrchestrationStart", "UndoSummaryUpdate",
	"afterInsertContentDistribution", "afterInsertContentVersion", "afterInsertPersonAccount", "afterInsertUser",
	"deleteRecord", "dropDeletedDetail", "emptySummaries", "ensureUserProfilePermissionSetAssignment",
	"insertPortalSetupRecord", "insertReversePartner", "linkEmailMessageRecipient", "markLatestContentVersion",
	"moveContractOrders", "pauseFlowInterview", "projectCapturedGroupUserPermissions", "putAutomationRecord",
	"putLookupChange", "reconcileCaseCriteriaShares", "reconcilePrivateOwnerShares", "refreshActivityAccountsFor",
	"releaseRemovedGroupMembers",
	"reparentLookups", "restoreCascadeDeletedRelations", "setLock", "setPermissionSetGroupStatus",
	"storeSummaryParent", "syncLatestContentVersionPrivacy", "syncPersonAccountCustomFields", "syncPersonContact",
	"undelete", "updateContentVersionDerivedFields",
}

// The parts of the check, and who may call them. The two functions beside the check ask
// about a value that is not stored.
var storedValueCheckCallers = map[string][]string{
	"applyStringLengthRules":     {"GivenValueFailure", "checkStoredValues", "hasForeignPricebookWorkOrderLine"},
	"validateCapturedPicklist":   {"checkStoredValues"},
	"validateFieldsForOperation": {"checkStoredValues"},
}

// TestEveryRecordWriterChecksItsValues fails when internal/dml gets another place that
// stores records without the one check of their values, or a second copy of that check.
func TestEveryRecordWriterChecksItsValues(t *testing.T) {
	paths, err := filepath.Glob("../dml/*.go")
	if err != nil || len(paths) == 0 {
		t.Fatalf("no sources: %v", err)
	}
	calls := map[string][]string{}
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		source, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		text := string(source)
		if !strings.Contains(text, "PutRecord(") && !strings.Contains(text, "putAutomationRecord(") && !strings.Contains(text, "applyStringLengthRules(") &&
			!strings.Contains(text, "validateFieldsForOperation(") && !strings.Contains(text, "validateCapturedPicklist(") {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, source, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		for _, declaration := range file.Decls {
			function, ok := declaration.(*ast.FuncDecl)
			if !ok || function.Body == nil {
				continue
			}
			ast.Inspect(function.Body, func(node ast.Node) bool {
				if call, ok := node.(*ast.CallExpr); ok {
					if method, ok := call.Fun.(*ast.SelectorExpr); ok {
						calls[function.Name.Name] = append(calls[function.Name.Name], method.Sel.Name)
					}
				}
				return true
			})
		}
	}
	for name, called := range calls {
		if slices.Contains(called, "PutRecord") || slices.Contains(called, "putAutomationRecord") {
			checks := slices.Contains(called, "checkStoredValues") || slices.Contains(called, "checkAutomationValues")
			switch listed := slices.Contains(checkedRecordWriters, name); {
			case listed && !checks:
				t.Errorf("dml.%s stores a record and does not ask checkStoredValues", name)
			case !listed && !slices.Contains(platformRecordWriters, name):
				t.Errorf("dml.%s is a new place that stores records: call checkStoredValues and add it to checkedRecordWriters, or name it in platformRecordWriters if it writes only values of the platform", name)
			}
		}
		for part, allowed := range storedValueCheckCallers {
			if slices.Contains(called, part) && !slices.Contains(allowed, name) {
				t.Errorf("dml.%s calls %s: ask checkStoredValues instead", name, part)
			}
		}
	}
	for _, name := range slices.Concat(checkedRecordWriters, platformRecordWriters) {
		if !slices.Contains(calls[name], "PutRecord") && !slices.Contains(calls[name], "putAutomationRecord") {
			t.Errorf("dml.%s no longer stores a record: remove it from the list", name)
		}
	}
}
