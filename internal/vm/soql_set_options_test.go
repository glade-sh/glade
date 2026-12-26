package vm

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestSOQLSetOptionsKeepsBaseOutsideCapturedShapes(t *testing.T) {
	build := func(fields map[string]Value) Value {
		options := Object(queryOptionsType)
		for _, name := range queryOptionsFields {
			options.Fields[name] = Null
		}
		for name, value := range fields {
			options.Fields[name] = value
		}
		return options
	}
	cases := []struct {
		name    string
		query   string
		options Value
		ok      bool
	}{
		{"dataspace default", "SELECT Id FROM Account LIMIT 1 SET OPTIONS :opt", build(map[string]Value{"dataspace": String("default")}), true},
		{"honor true", "SELECT Id FROM Account LIMIT 1 SET OPTIONS :opt", build(map[string]Value{"honorEmptyStrings": Bool(true)}), true},
		{"empty options", "SELECT Id FROM Account LIMIT 1 SET OPTIONS :opt", build(nil), true},
		{"explicit namespace", "SELECT Id FROM Account LIMIT 1 SET OPTIONS :opt", build(map[string]Value{"explicitNamespace": String("ns")}), false},
		{"other dataspace", "SELECT Id FROM Account LIMIT 1 SET OPTIONS :opt", build(map[string]Value{"dataspace": String("other")}), false},
		{"honor false", "SELECT Id FROM Account LIMIT 1 SET OPTIONS :opt", build(map[string]Value{"honorEmptyStrings": Bool(false)}), false},
		{"other object", "SELECT Id FROM Contact LIMIT 1 SET OPTIONS :opt", build(nil), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			vm := &VM{}
			got, err := vm.applySOQLSetOptions(tc.query, func(string) (Value, error) { return tc.options, nil }, "")
			if tc.ok {
				if err != nil || strings.Contains(strings.ToUpper(got), "SET OPTIONS") {
					t.Fatalf("got %q, %v; want the clause removed", got, err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), "SET OPTIONS") {
				t.Fatalf("got %q, %v; want the unsupported error", got, err)
			}
		})
	}
}

// Only the captured managed queryWithBinds duplicate-field shape may bypass
// the unsupported option fallback; neighboring routes retain their behavior.
func TestDuplicateFieldSetOptionsCapturedRoute(t *testing.T) {
	org := storage.NewOrgState()
	org.Objects["pkg__Thing__c"] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: "pkg__Thing__c", Fields: map[string]storage.Field{
		"pkg__Pick__c":  {APIName: "pkg__Pick__c"},
		"pkg__Other__c": {APIName: "pkg__Other__c"},
	}}}
	machine := New(nil)
	machine.SetOrg(&org)
	machine.testContext = &TestContext{}
	machine.currentMethod = Method{APIVersion: "68.0", SourceContextBound: true, Namespace: "pkg"}
	options := Object(queryOptionsType)
	options.Fields["explicitNamespace"] = Bool(false)
	binds := Map()
	binds.Coll.GetMap()[mapKey(String("opts"))] = options
	system := Object("AccessLevel")
	system.Text = "SYSTEM_MODE"
	query := "SELECT Pick__c, pkg__Pick__c FROM Thing__c SET OPTIONS :opts"
	if got := machine.capturedDuplicateFieldSetOptionsQuery(query, binds, system); got != "SELECT Pick__c, pkg__Pick__c FROM Thing__c" {
		t.Fatalf("captured route: %q", got)
	}
	cases := []struct {
		name, query, api, mode string
		inTest, explicit       bool
	}{
		{"different field", "SELECT Pick__c, pkg__Other__c FROM Thing__c SET OPTIONS :opts", "68.0", "SYSTEM_MODE", true, false},
		{"filter", "SELECT Pick__c, pkg__Pick__c FROM Thing__c WHERE Pick__c = 'a' SET OPTIONS :opts", "68.0", "SYSTEM_MODE", true, false},
		{"older version", query, "67.0", "SYSTEM_MODE", true, false},
		{"user mode", query, "68.0", "USER_MODE", true, false},
		{"anonymous", query, "68.0", "SYSTEM_MODE", false, false},
		{"explicit true", query, "68.0", "SYSTEM_MODE", true, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			machine.currentMethod.APIVersion = tc.api
			machine.testContext = nil
			if tc.inTest {
				machine.testContext = &TestContext{}
			}
			options.Fields["explicitNamespace"] = Bool(tc.explicit)
			level := system
			level.Text = tc.mode
			if got := machine.capturedDuplicateFieldSetOptionsQuery(tc.query, binds, level); got != tc.query {
				t.Fatalf("uncaptured shape changed: %q", got)
			}
		})
	}
}

func TestSOQLSetOptionsBindRouteDoesNotLeakIntoStub(t *testing.T) {
	const api = "68.0"
	provider, err := CompileAnonymousWithOptions(`
Database.QueryOptions opts = Database.QueryOptions.builder().withExplicitNamespace(true).build();
try {
    Database.query('SELECT Id FROM Account LIMIT 1 SET OPTIONS :opts');
} catch (QueryException e) {
    System.assert(e.getMessage().contains('SET OPTIONS key explicitNamespace'));
    return Test.createStubQueryRows(targetType, new List<Map<String, Object>>{
        new Map<String, Object>{'Id' => '003000000000123'}
    });
}
System.assert(false, 'The stub callback inherited the outer query route');
return new List<SObject>();
`, CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	program, err := CompileAnonymousWithOptions(`
Test.createSoqlStub(Contact.SObjectType, new Provider());
List<Contact> rows = Database.queryWithBinds('SELECT Id FROM Contact WHERE LastName = :name',
    new Map<String, Object>{'name' => 'Probe'}, AccessLevel.SYSTEM_MODE);
System.assertEquals(1, rows.size());
`, CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	org := testDataOrg()
	machine.SetOrg(&org)
	machine.EnableTestContext()
	if err := machine.RegisterClass(Class{
		Name:       "Provider",
		Interfaces: []string{"SoqlStubProvider"},
		Methods: map[string]Method{
			"handleSoqlQuery": {
				Name:       "Provider.handleSoqlQuery",
				ClassName:  "Provider",
				APIVersion: api,
				ReturnType: "List<SObject>",
				Params: []Param{
					{Name: "targetType", Type: "Schema.SObjectType"},
					{Name: "query", Type: "String"},
					{Name: "binds", Type: "Map<String,Object>"},
				},
				Program: provider,
			},
		},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}
