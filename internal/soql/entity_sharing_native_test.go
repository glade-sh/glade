package soql

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"reflect"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

func TestEntitySharingModelNativeRowsAndWarmState(t *testing.T) {
	f, err := os.Open("../apextest/testdata/conformance/entity_sharing_models/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 39 {
		t.Fatalf("native rows=%d, want 38", len(rows)-1)
	}
	for _, row := range rows[1:] {
		row := row
		t.Run(row[0]+"/"+row[1], func(t *testing.T) {
			var want map[string]string
			if err := json.Unmarshal([]byte(row[3]), &want); err != nil {
				t.Fatal(err)
			}
			org := storage.NewOrgState()
			for name, sharing := range want {
				storage.EnsureStandardObject(&org, name)
				state := org.Objects[name]
				state.Definition.APIName = name
				state.Definition.SharingModel = sharing
				org.Objects[name] = state
			}
			check := func(state storage.OrgState, name, expected string) {
				t.Helper()
				result, err := ParseAndExecute(state, "SELECT QualifiedApiName, InternalSharingModel FROM EntityDefinition WHERE QualifiedApiName = '"+name+"'")
				if err != nil {
					t.Fatal(err)
				}
				if len(result.Records) != 1 {
					t.Fatalf("%s: records=%d", name, len(result.Records))
				}
				if got := result.Records[0].Fields["InternalSharingModel"].String; got != expected {
					t.Errorf("%s: Glade=%q native=%q", name, got, expected)
				}
			}
			for name, sharing := range want {
				check(org, name, sharing)
			}
			view := VirtualSchemaView(org)
			changed := view.Objects["OwnedPrivate__c"]
			changed.Definition.SharingModel = want["OwnedPublic__c"]
			view.Objects["OwnedPrivate__c"] = changed
			check(view, "OwnedPrivate__c", want["OwnedPublic__c"])
			// The cache must notice a change even when trimming would hide it.
			view = VirtualSchemaView(view)
			spaced := view.Objects["OwnedPrivate__c"]
			spaced.Definition.SharingModel = " " + want["OwnedPublic__c"] + " "
			view.Objects["OwnedPrivate__c"] = spaced
			check(view, "OwnedPrivate__c", "")
			cleared := view.Objects["OwnedPrivate__c"]
			cleared.Definition.SharingModel = ""
			view.Objects["OwnedPrivate__c"] = cleared
			check(view, "OwnedPrivate__c", "")
		})
	}
}

// Explicitly supplied EntityDefinition records retain their own values; only
// fields synthesized by the virtual view follow later definition changes.
func TestEntitySharingProjectionPreservesExplicitRecords(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "Account")
	account := org.Objects["Account"]
	account.Definition.SharingModel = "ReadWrite"
	org.Objects["Account"] = account
	storage.EnsureStandardObject(&org, "EntityDefinition")
	entities := org.Objects["EntityDefinition"]
	if entities.Records == nil {
		entities.Records = map[storage.ID]storage.Record{}
	}
	entities.Records[storage.ID("Account")] = storage.Record{ID: storage.ID("Account"), Object: "EntityDefinition", Fields: map[string]storage.Value{
		"QualifiedApiName": storage.StringValue("Account"), "InternalSharingModel": storage.StringValue("Private"),
	}}
	org.Objects["EntityDefinition"] = entities
	view := VirtualSchemaView(org)
	if got := view.Objects["EntityDefinition"].Records[storage.ID("Account")].Fields["InternalSharingModel"].String; got != "Private" {
		t.Fatalf("explicit field changed to %q", got)
	}
}

func TestEntityExternalSharingDefaultRefreshesWarmView(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "Case")
	caseState := org.Objects["Case"]
	caseState.Definition.SharingModel = "ReadWriteTransfer"
	org.Objects["Case"] = caseState

	view := VirtualSchemaView(org)
	fields := view.Objects["EntityDefinition"].Records[storage.ID("Case")].Fields
	if got := fields["ExternalSharingModel"].String; got != "Private" {
		t.Fatalf("external sharing model = %q, want Private", got)
	}

	caseState.Definition.ExternalSharingModel = "Read"
	view.Objects["Case"] = caseState
	refreshed := VirtualSchemaView(view)
	fields = refreshed.Objects["EntityDefinition"].Records[storage.ID("Case")].Fields
	if _, exists := fields["ExternalSharingModel"]; exists {
		t.Fatal("generated external sharing default survived explicit external metadata")
	}
	if got := fields["InternalSharingModel"].String; got != "ReadWriteTransfer" {
		t.Fatalf("internal sharing model = %q, want ReadWriteTransfer", got)
	}
	if got := view.Objects["EntityDefinition"].Records[storage.ID("Case")].Fields["ExternalSharingModel"].String; got != "Private" {
		t.Fatalf("refresh mutated the prior view to %q", got)
	}
}

func TestEntitySharingDefaultsRefreshWhenScratchShapeChanges(t *testing.T) {
	org := storage.NewOrgState()
	for _, name := range []string{"Case", "Lead"} {
		storage.EnsureStandardObject(&org, name)
	}
	check := func(view storage.OrgState, wantInternal, wantExternal string) {
		t.Helper()
		for _, name := range []string{"Case", "Lead"} {
			fields := view.Objects["EntityDefinition"].Records[storage.ID(name)].Fields
			if gotInternal, gotExternal := fields["InternalSharingModel"].String, fields["ExternalSharingModel"].String; gotInternal != wantInternal || gotExternal != wantExternal {
				t.Errorf("%s sharing models = %q/%q, want %q/%q", name, gotInternal, gotExternal, wantInternal, wantExternal)
			}
		}
	}
	view := VirtualSchemaView(org)
	check(view, "", "")

	view.Features = []string{project.StandardFieldEditionDeveloper, "Communities", "NetworksEnabled"}
	view = VirtualSchemaView(view)
	check(view, "ReadWriteTransfer", "Private")

	view.Features = []string{project.StandardFieldEditionDeveloper}
	check(VirtualSchemaView(view), "", "")
}

func TestEntitySharingDefaultsFollowProjectShape(t *testing.T) {
	org := storage.NewOrgState()
	models := map[string]string{"Account": "ReadWrite", "Case": "ReadWriteTransfer", "Order": "ReadWrite", "User": "Read"}
	for name := range models {
		storage.EnsureStandardObject(&org, name)
	}
	for _, shape := range []string{project.UnspecifiedStandardFieldShape, project.PlainDeveloperObjectShape} {
		org.Features = []string{shape}
		org = VirtualSchemaView(org)
		entities := org.Objects["EntityDefinition"]
		for name, want := range models {
			if got := entities.Records[storage.ID(name)].Fields["InternalSharingModel"].String; got != want {
				t.Errorf("%s %s = %q, want %q", shape, name, got, want)
			}
		}
		org.Features = []string{project.StandardFieldEditionEnterprise}
		org = VirtualSchemaView(org)
		for name := range models {
			if _, present := org.Objects["EntityDefinition"].Records[storage.ID(name)].Fields["InternalSharingModel"]; present {
				t.Errorf("%s default survived change to a different edition", name)
			}
		}
	}

	org.Features = []string{project.UnspecifiedStandardFieldShape}
	account := org.Objects["Account"]
	account.Definition.SharingModel = "Private"
	org.Objects["Account"] = account
	view := VirtualSchemaView(org)
	if got := view.Objects["EntityDefinition"].Records["Account"].Fields["InternalSharingModel"].String; got != "Private" {
		t.Errorf("declared Account model = %q, want Private", got)
	}
}

// SOSL adds private rows to the returned state. Compare its records and sharing
// metadata with the original six-table view at each boundary.
func TestVirtualEntityDefinitionStateMatchesFullView(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "Account")
	storage.EnsureStandardObject(&org, "EntityDefinition")
	state := org.Objects["EntityDefinition"]
	id := storage.ID("explicit-row")
	state.PutRecord(id, storage.Record{ID: id, Object: "EntityDefinition", Fields: map[string]storage.Value{
		"QualifiedApiName": storage.StringValue("ExplicitEntity"),
		"Label":            storage.StringValue("Explicit label"),
	}})
	org.Objects["EntityDefinition"] = state
	warm := VirtualSchemaView(org)
	changed := warm.Clone()
	account := changed.Objects["Account"]
	account.Definition.SharingModel = "Private"
	changed.Objects["Account"] = account
	storage.EnsureStandardObject(&changed, "Case")
	for _, tc := range []struct {
		name string
		org  storage.OrgState
	}{{"empty", storage.NewOrgState()}, {"explicit", org}, {"hydrated", warm}, {"changed", changed}} {
		t.Run(tc.name, func(t *testing.T) {
			want, exists := VirtualSchemaView(tc.org).Objects["EntityDefinition"]
			before := tc.org.Clone()
			view := VirtualEntityDefinitionView(tc.org)
			for _, table := range virtualSchemaObjectNames {
				writes := view[table].RecordsVersion() - before.Objects[table].RecordsVersion()
				wantWrites := table == "EntityDefinition" && tc.name != "hydrated"
				if (writes > 0) != wantWrites {
					t.Errorf("%s hydration wrote %d rows, want writes %t", table, writes, wantWrites)
				}
			}
			got, ok := view["EntityDefinition"]
			if ok != exists || !reflect.DeepEqual(got.Records, want.Records) || !reflect.DeepEqual(got.Definition.Metadata, want.Definition.Metadata) {
				t.Fatal("EntityDefinition records or sharing metadata differ from the full view")
			}
			if row, exists := got.Records[id]; exists {
				row.Fields["Label"] = storage.StringValue("Updated private row")
				if tc.org.Objects["EntityDefinition"].Records[id].Fields["Label"].String != "Explicit label" {
					t.Fatal("updating a projected row changed the caller's org")
				}
			}
		})
	}
}

// A search on EntityDefinition reads the other objects and writes none of
// them, so its view must not copy their records.
func TestVirtualEntityDefinitionViewSharesOrdinaryRecords(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "Account")
	account := org.Objects["Account"]
	account.PutRecord("001000000000001", storage.Record{ID: "001000000000001", Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("Kept")}})
	org.Objects["Account"] = account
	view := VirtualEntityDefinitionView(org)
	if _, ok := view["EntityDefinition"].Records["Account"]; !ok {
		t.Fatal("the view has no row for Account")
	}
	if _, ok := org.Objects["EntityDefinition"]; ok {
		t.Error("the view added EntityDefinition to the caller's org")
	}
	if viewed := view["Account"]; reflect.ValueOf(viewed.Records).Pointer() != reflect.ValueOf(org.Objects["Account"].Records).Pointer() || !viewed.RecordsShared {
		t.Error("the view copied the Account records")
	}
}

func BenchmarkVirtualEntityDefinitionView(b *testing.B) {
	org := storage.NewOrgState()
	for _, edge := range storage.StandardChildRelationships() {
		storage.EnsureStandardObject(&org, edge.Child)
	}
	b.ReportAllocs()
	for b.Loop() {
		VirtualEntityDefinitionView(org)
	}
}
