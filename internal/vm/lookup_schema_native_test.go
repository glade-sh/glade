package vm

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/testutil"
)

// The lookup probes describe each field before creating the parent records.
// A later DML failure still carries the field's reference targets.
func TestLookupSchemaNativeConformance(t *testing.T) {
	org := storage.NewOrgState()
	org.Features = []string{project.StandardFieldEditionDeveloper, "LiveAgent", "LiveAgentEnabled", "LiveMessage", "LiveMessageEnabled"}
	machine := New(nil)
	machine.SetOrg(&org)
	machine.EnableTestContext()
	machine.currentClass = "NullCore"
	for _, family := range []string{"rule", "service", "staff", "staff_retry"} {
		path := filepath.Join("../apextest/testdata/conformance", "nulls_order_"+family+"_lookup", "org.tsv")
		rows := testutil.ReadCaptureTSV(t, path)
		for _, row := range rows[1:] {
			api, object, field := row[0], row[1], row[2]
			t.Run(strings.Join([]string{family, api, object, field}, "/"), func(t *testing.T) {
				var observation struct {
					ReferenceTo []string
					Skip        string
				}
				if err := json.Unmarshal([]byte(row[3]), &observation); err != nil {
					t.Fatal(err)
				}
				machine.ResetLimits()
				storage.EnsureStandardObject(&org, object)
				machine.currentMethod = Method{ClassName: machine.currentClass, APIVersion: api, SourceContextBound: true}
				if observation.Skip == "" {
					if _, _, err := machine.callSObjectMember(Object(object), "put", []Value{String(field), Null}); err != nil {
						t.Errorf("native probe set the lookup to null: %v", err)
					}
					if _, err := machine.call("Database.query", []Value{String("SELECT Id FROM " + object + " ORDER BY " + field + " NULLS LAST")}, nil, &Result{}); err != nil {
						t.Errorf("native ORDER BY succeeded: %v", err)
					}
				}
				fields := fieldMapGet(t, machine, fieldMapWrapper(t, machine, object))
				_, present := fields.Coll.GetMap()[mapKey(String(strings.ToLower(field)))]
				if want := observation.ReferenceTo != nil; present != want {
					t.Fatalf("lookup present = %t, native %t", present, want)
				}
				if !present {
					if observation.Skip != "EXC Attempt to de-reference a null object" {
						t.Fatalf("unrecognized describe outcome: %q", observation.Skip)
					}
					return
				}
				describe, err := machine.describeFieldValue(object, field)
				if err != nil {
					t.Fatal(err)
				}
				var targets []string
				for _, target := range describe.Fields["referenceTo"].Coll.GetList() {
					targets = append(targets, target.Fields["object"].Text)
				}
				if !slices.Equal(targets, observation.ReferenceTo) {
					t.Errorf("referenceTo = %v, native %v", targets, observation.ReferenceTo)
				}
				const invalid = "EXC System.SObjectException: Invalid field "
				if strings.HasPrefix(observation.Skip, invalid) {
					name, owner, ok := strings.Cut(strings.TrimPrefix(observation.Skip, invalid), " for ")
					if !ok {
						t.Fatalf("unrecognized field error %q", observation.Skip)
					}
					_, _, err := machine.callSObjectMember(Object(owner), "put", []Value{String(name), Null})
					if got := nativeSchemaException(t, err); got != strings.TrimPrefix(observation.Skip, "EXC ") {
						t.Errorf("dynamic write = %q, native %q", got, observation.Skip)
					}
				}
			})
		}
	}
}
