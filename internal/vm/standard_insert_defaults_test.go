package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

func TestSavedStandardInsertDefaultPreservesConfiguredValue(t *testing.T) {
	const object = "ReturnOrderLineItem"
	const field = "QuantityReturned"
	for _, tc := range []struct {
		name string
		raw  string
		want Value
	}{
		{"fallback", "", Decimal(0)},
		{"configured", "2", Decimal(2)},
		{"configuredZero", "0", Decimal(0)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			machine, record := newSavedRecordWithDefaults(t, object, map[string]storage.Field{field: {
				APIName: field, Type: storage.FieldDecimal, DefaultValue: tc.raw,
				Createable: storage.BoolFlag(true), Updateable: storage.BoolFlag(true),
			}})
			if got := record.Fields[field]; !got.Equal(tc.want) {
				t.Fatalf("newSObject returned %s, want %s", got.String(), tc.want.String())
			}
			for _, route := range []string{"insert", "update", "runAsUpdate"} {
				if route == "runAsUpdate" {
					machine.testContext.RunAsDepth++
				}
				if route != "insert" {
					setExplicitSObjectField(&record, "Id", platformScalar("Id", "0RR000000000001"))
				}
				stored, err := machine.convertSObjectRecord(&record, true)
				if err != nil {
					t.Fatal(err)
				}
				value, present := stored.GetField(field)
				if present != (tc.raw != "") || present && !vmValueFromStorage(value).Equal(tc.want) {
					t.Errorf("DML conversion for %s returned %v, present=%t", route, value, present)
				}
			}
			setExplicitSObjectField(&record, field, tc.want)
			stored, err := machine.convertSObjectRecord(&record, true)
			if err != nil {
				t.Fatal(err)
			}
			if value, present := stored.GetField(field); !present || !vmValueFromStorage(value).Equal(tc.want) {
				t.Errorf("DML conversion lost explicit assignment of %s", tc.want.String())
			}
		})
	}
}

func TestSavedStandardInsertDefaultAccessUsesSource(t *testing.T) {
	const object = "Product2"
	const field = "IsArchived"
	for _, configured := range []bool{false, true} {
		fields := map[string]storage.Field{}
		if configured {
			fields[field] = storage.Field{APIName: field, Type: storage.FieldBoolean, DefaultValue: "false"}
		}
		machine, record := newSavedRecordWithDefaults(t, object, fields)
		if got := record.Fields[field]; got.Kind != ValueBool || got.Bool {
			t.Fatalf("newSObject returned %v, want false", got)
		}
		denied, err := machine.userModeDMLRecordAccess("insert", record, "isCreateable", "isCreateable", "", false)
		if err != nil {
			t.Fatal(err)
		}
		if configured && len(denied) != 0 || !configured && (len(denied) != 1 || denied[0] != field) {
			t.Errorf("configured=%t, denied=%v", configured, denied)
		}
	}
}

func newSavedRecordWithDefaults(t *testing.T, object string, fields map[string]storage.Field) (*VM, Value) {
	t.Helper()
	org := storage.NewOrgState()
	org.Objects[object] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: object, Fields: fields}}
	storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape})
	machine := New(nil)
	machine.SetOrg(&org)
	machine.EnableTestContext()
	user, profile := Object("User"), Object("Profile")
	profile.Fields["Name"] = String("System Administrator")
	user.Fields["Profile"] = profile
	machine.testContext.CurrentUser = user
	machine.currentClass = "DefaultProbe"
	machine.currentMethod = Method{ClassName: machine.currentClass, APIVersion: "62.0", SourceContextBound: true}
	record, handled, err := machine.callValueMember("", sObjectTypeToken(object), "newSObject", []Value{Null, Bool(true)}, &Result{})
	if !handled || err != nil {
		t.Fatalf("newSObject handled=%t, err=%v", handled, err)
	}
	return machine, record
}

// Reading a field map must not add storage to the SObject or change
// which defaults the system-mode conversion will omit.
func TestReadDefaultPreservesHeapAndSource(t *testing.T) {
	record := Object("PayGroup")
	markLoadedSObjectDefault(&record, "IsDefault")
	markLoadedSObjectDefaultSource(&record, "PayFrequency", String(capturedInsertDefaultSource))
	before := approxValueSize(record)
	materializeInsertDefaults(record, "")
	if after := approxValueSize(record); after != before {
		t.Fatalf("reading defaults changed the record size from %d to %d", before, after)
	}
	if !isImplicitCapturedInsertDefault(record, "PayFrequency") || isImplicitCapturedInsertDefault(record, "IsDefault") {
		t.Fatal("reading loaded fields changed their source")
	}
}
