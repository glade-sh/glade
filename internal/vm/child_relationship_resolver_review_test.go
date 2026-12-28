package vm

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func strictAccountJSONMiss(t *testing.T, machine *VM) {
	t.Helper()
	program, err := CompileAnonymous(`Boolean caught = false;
try { JSON.deserializeStrict('{"F22UnknownField":1}', Account.class); }
catch (JSONException expected) { caught = true; }
System.assert(caught);`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
	if !machine.Org.LazyStandardSpreadEnabled() {
		t.Fatal("unrelated miss completed the catalog")
	}
}

// Read attributes.type from the serialized child record. The resolver may
// accept an alias whose spelling differs from the serialized envelope key.
func serializedRelationshipChild(t *testing.T, machine *VM, parent, alias string) string {
	t.Helper()
	program, err := CompileAnonymous(fmt.Sprintf(`SObject row = (SObject)JSON.deserialize('{"%s":{"totalSize":1,"done":true,"records":[{}]}}', %s.class);
System.debug(JSON.serialize(row));`, alias, parent))
	if err != nil {
		t.Fatal(err)
	}
	result, err := machine.Execute(program)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Debug) != 1 {
		t.Fatalf("expected one serialized row, got %v", result.Debug)
	}
	var fields map[string]struct {
		Records []struct {
			Attributes struct{ Type string }
		}
	}
	if err := json.Unmarshal([]byte(result.Debug[0]), &fields); err != nil {
		t.Fatal(err)
	}
	for _, field := range fields {
		if len(field.Records) == 1 {
			return field.Records[0].Attributes.Type
		}
	}
	t.Fatalf("missing child record in %s", result.Debug[0])
	return ""
}

// Member typing still uses derived aliases even when JSON rejects their spelling.
func assertChildRelationshipType(t *testing.T, machine *VM, parent, alias, child string) {
	t.Helper()
	if got, ok := machine.jsonSObjectChildRelationshipType(parent, alias); !ok || got != "List<"+child+">" {
		t.Fatalf("%s.%s resolved to %q, %v, want List<%s>", parent, alias, got, ok, child)
	}
}

func TestJSONChildRelationshipUnrelatedMissPreservesCompleteWinner(t *testing.T) {
	features := []string{"EinsteinVisits"}
	complete := completeShapedOrg(features)
	control := candidatePlanMachine(&complete)
	for _, tc := range []struct{ alias, preload, want string }{
		// Salesforce gives ContentNote's audit and owner lookups no child
		// name, so the winner of this alias is the content link's child.
		{"Notes", "Note", "AttachedContentNote"},
		{"Notes", "AttachedContentNote", "AttachedContentNote"},
		{"Calendars", "Calendar", "CalendarView"},
	} {
		t.Run(tc.alias+"/"+tc.preload, func(t *testing.T) {
			assertChildRelationshipType(t, control, "User", tc.alias, tc.want)
			org := shapedLazyOrg(features)
			storage.EnsureStandardObject(&org, "User")
			storage.EnsureStandardObject(&org, tc.preload)
			machine := candidatePlanMachine(&org)
			strictAccountJSONMiss(t, machine)
			assertChildRelationshipType(t, machine, "User", tc.alias, tc.want)
		})
	}
}

func TestJSONChildRelationshipAliasSelectsDeclaredChild(t *testing.T) {
	features := []string{"EinsteinVisits"}
	complete := completeShapedOrg(features)
	complete.Namespace = "pkg"
	machine := candidatePlanMachine(&complete)
	for _, alias := range []string{"Notes", "Notes__r", "pkg__Notes"} {
		t.Run("Account/"+alias, func(t *testing.T) {
			if got := serializedRelationshipChild(t, machine, "Account", alias); got != "Note" {
				t.Fatalf("Account.%s serialized %q, want Note", alias, got)
			}
		})
	}
	for _, alias := range []string{"Histories", "Histories__r"} {
		t.Run("User/"+alias, func(t *testing.T) {
			org := shapedLazyOrg(features)
			storage.EnsureStandardObject(&org, "User")
			storage.EnsureStandardObject(&org, "ProdtAttrScopeHistory")
			lazy := candidatePlanMachine(&org)
			strictAccountJSONMiss(t, lazy)
			assertChildRelationshipType(t, lazy, "User", alias, "UserHistory")
		})
	}
}

func TestJSONChildRelationshipProjectLookupOnStandardChild(t *testing.T) {
	org := completeShapedOrg([]string{"EinsteinVisits"})
	contact := org.Objects["Contact"]
	contact.Definition = contact.Definition.Clone()
	lookup := projectLookupContact(t)
	contact.Definition.Fields["AlternateAccount__c"] = lookup.Fields["AlternateAccount__c"]
	contact.Definition.Relations = append(contact.Definition.Relations, lookup.Relations...)
	org.Objects["Contact"] = contact
	machine := candidatePlanMachine(&org)
	for _, tc := range []struct{ alias, child string }{{"Notes", "Note"}, {"Notes__r", "Contact"}} {
		if got := serializedRelationshipChild(t, machine, "Account", tc.alias); got != tc.child {
			t.Errorf("Account.%s serialized %q, want %q", tc.alias, got, tc.child)
		}
	}
}

func TestJSONChildRelationshipProjectLookupOnCatalogPackageObject(t *testing.T) {
	const child = "FSL__Time_Dependency__c"
	const relationship = "TimeDependencies__r"
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "Account")
	org.Objects[child] = candidatePlanChild(child, "Account", relationship, 0)

	if got := serializedRelationshipChild(t, candidatePlanMachine(&org), "Account", relationship); got != child {
		t.Fatalf("Account.%s serialized %q, want %q", relationship, got, child)
	}
}

func TestJSONChildRelationshipRetainsInstalledKeySpelling(t *testing.T) {
	org := completeShapedOrg([]string{"EinsteinVisits"})
	org.Objects["note"] = org.Objects["Note"]
	delete(org.Objects, "Note")
	machine := candidatePlanMachine(&org)
	if got := serializedRelationshipChild(t, machine, "Account", "Notes"); !strings.EqualFold(got, "Note") {
		t.Fatalf("Account.Notes serialized %q, want the installed Note object", got)
	}
	if got, ok := machine.jsonSObjectChildRelationshipType("Account", "Notes"); !ok || got != "List<note>" {
		t.Fatalf("Account.Notes resolved to %q, %v, want List<note>", got, ok)
	}
}
