package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// NATIVE request-info-parent internal/apextest/testdata/conformance/historical_lookup_debug/request-info-parent/org.tsv:6 saved 68.0
// Only the plain saved route assigned null. Keep local schema, class
// instances and automation on their existing field resolution paths.
func TestSavedReferenceInputScope(t *testing.T) {
	const object, name = "DevopsRequestInfo", "ParentRequestInfoId"
	for _, route := range []string{"plain", "configured", "complete", "namesake", "trigger", "flow", "async", "older"} {
		t.Run(route, func(t *testing.T) {
			fields := map[string]storage.Field{}
			if route == "configured" {
				fields[name] = storage.Field{APIName: name, Type: storage.FieldString}
			}
			machine, row := newSavedRecordWithDefaults(t, object, fields)
			api := "68.0"
			if route == "older" {
				api = "62.0"
			}
			if err := machine.RegisterClass(Class{Name: machine.currentClass, APIVersion: api, IsTest: true}); err != nil {
				t.Fatal(err)
			}
			machine.currentMethod.APIVersion = api
			machine.callStack = []callFrame{{APIVersion: api}}
			machine.testExecutionEntry = &testExecutionEntry{className: machine.currentClass}
			state := machine.Org.Objects[object]
			switch route {
			case "complete":
				state.Definition.CompleteFieldSnapshot = true
			case "namesake":
				row.classInstance = true
			case "trigger":
				if err := machine.RegisterTrigger(Trigger{Name: "Assign", Object: object, Timing: triggerTimingBefore, Operation: "insert"}); err != nil {
					t.Fatal(err)
				}
			case "flow":
				state.Definition.FlowRules = []storage.FlowRule{{}}
			case "async":
				machine.testContext.Draining = true
			}
			machine.Org.Objects[object] = state
			put := func(value Value) error {
				_, handled, err := machine.callSObjectMember(row, "put", []Value{String(name), value})
				if !handled {
					t.Fatal("put not dispatched")
				}
				return err
			}
			switch route {
			case "namesake", "configured":
				row.Fields[name] = String("local")
			case "plain":
				if err := put(Null); err != nil {
					t.Fatal(err)
				}
				// No row reads a null input back dynamically (R7).
				if _, _, err := machine.callSObjectMember(row, "get", []Value{String(name)}); err == nil {
					t.Fatal("uncaptured dynamic read of a null input admitted")
				}
				machine.setExplicitSObjectFieldValue(&row, name, String("local"))
			default:
				if err := put(Null); err == nil {
					t.Fatal("supplemental input admitted outside the saved route")
				}
				return
			}
			if got, _, err := machine.callSObjectMember(row, "get", []Value{String(name)}); err != nil || got.Text != "local" {
				t.Fatalf("local field read: %v, %v", got, err)
			}
		})
	}
}
