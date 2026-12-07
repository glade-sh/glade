package vm

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/sobject"
	"github.com/glade-sh/glade/internal/storage"
)

const projectLookupFixture = "testdata/conformance/json_standard_child_type/custom_lookup"

func projectLookupContact(t *testing.T) storage.ObjectDefinition {
	t.Helper()
	field := filepath.Join(projectLookupFixture, "force-app/main/default/objects/Contact/fields/AlternateAccount__c.field-meta.xml")
	metadata, err := schema.LoadProject(project.Project{FieldFiles: []string{field}})
	if err != nil {
		t.Fatal(err)
	}
	contact := sobject.ToObjectDefinition(sobject.BuildDescribeRegistry(metadata).Objects["Contact"])
	if contact.Fields["AlternateAccount__c"].ChildRelationshipName != "Notes__r" {
		t.Fatal("deployed lookup did not declare Account.Notes__r")
	}
	return contact
}

func TestJSONChildRelationshipProjectLookupNativeConformance(t *testing.T) {
	contact := projectLookupContact(t)
	newOrg := func() storage.OrgState {
		org := shapedLazyOrg([]string{"EinsteinVisits"})
		org.Objects["Contact"] = storage.ObjectState{Definition: contact.Clone()}
		storage.EnsureStandardObject(&org, "Contact")
		return org
	}
	complete := newOrg()
	storage.MaterializeStandardObjectSpread(&complete)

	raw, err := os.ReadFile(filepath.Join(projectLookupFixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	rows := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(rows) != 29 || rows[0] != "api\troute\tparent\trelationship\tserialized_child" {
		t.Fatal("incomplete project lookup capture")
	}
	for _, row := range rows[1:] {
		cols := strings.Split(row, "\t")
		if len(cols) != 5 {
			t.Fatalf("invalid observation %q", row)
		}
		api, route, parent, alias, want := cols[0], cols[1], cols[2], cols[3], cols[4]
		for _, state := range []string{"lazy", "complete"} {
			t.Run(strings.Join([]string{api, route, alias, state}, "/"), func(t *testing.T) {
				org := &complete
				if state == "lazy" {
					lazy := newOrg()
					org = &lazy
				}
				org.APIVersion = api
				machine := candidatePlanMachine(org)
				program, err := CompileAnonymousWithOptions(fmt.Sprintf(`SObject row = (SObject)JSON.deserialize('{"%[1]s":{"totalSize":1,"done":true,"records":[{}]}}', %[2]s.class);
Map<String,Object> fields = (Map<String,Object>)JSON.deserializeUntyped(JSON.serialize(row));
Map<String,Object> envelope = (Map<String,Object>)fields.get('%[1]s');
List<Object> records = (List<Object>)envelope.get('records');
Map<String,Object> record = (Map<String,Object>)records[0];
Map<String,Object> attrs = (Map<String,Object>)record.get('attributes');
System.assertEquals('%[3]s', attrs.get('type'));`, alias, parent, want), CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				switch route {
				case "anonymous":
					_, err = machine.Execute(program)
				case "istest":
					machine.EnableTestContext()
					_, err = machine.ExecuteTestInClass(program, "ChildTypeProbeTest")
				default:
					t.Fatalf("unknown capture route %q", route)
				}
				if err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}
