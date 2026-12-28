package apextest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/typesys"
)

// Native trigger constructor/index/get/loop receivers and a singleton query
// selecting only Id keep attribution separate from a query's selected fields.
func TestSchemaReferenceGateTriggerAndSingletonReceiverRoutes(t *testing.T) {
	var data struct {
		Receivers []struct{ API, Trigger, Singleton string }
	}
	raw, err := os.ReadFile("../sema/testdata/schema_relationship_gate/cases.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &data); err != nil {
		t.Fatal(err)
	}
	if len(data.Receivers) != 2 {
		t.Fatalf("native receiver APIs=%d", len(data.Receivers))
	}
	for _, c := range data.Receivers {
		routes := map[string]string{"query_singleton": c.Singleton}
		for name, body := range map[string]string{"constructor": "Object a=new Contact().Account;", "indexed": "Object b=Trigger.new[0].Account;", "loop": "for(Contact c:Trigger.new){Object d=c.Account;}", "get": "Object e=Trigger.new.get(0).Account;"} {
			routes["trigger_"+name] = strings.SplitN(c.Trigger, "{", 2)[0] + "{" + body + "}"
		}
		for route, source := range routes {
			t.Run(c.API+"/"+route, func(t *testing.T) {
				root := t.TempDir()
				file := filepath.Join(root, "Probe.cls")
				if strings.HasPrefix(route, "trigger_") {
					file = filepath.Join(root, "Probe.trigger")
				}
				writeFile(t, file, source)
				index := typesys.Build(project.Project{Root: root, SourceAPIVersion: c.API, ApexFiles: []string{file}}, schemaRelationshipGateMetadata("Account"))
				units := newCompileGateUnits(index)
				// Warm the shared expression model before parallel readers.
				if !compileGateReferencesSchemaObject(file, source, units, "Account") {
					t.Fatal("initial relationship receiver lost Account ownership")
				}
				for _, repeat := range []string{"warm_repeat", "shared_parallel_a", "shared_parallel_b"} {
					t.Run(repeat, func(t *testing.T) {
						t.Parallel()
						if !compileGateReferencesSchemaObject(file, source, units, "Account") {
							t.Fatal("typed relationship receiver lost Account ownership")
						}
					})
				}
			})
		}
	}
}

// A declaration must not change which invalid objects block the trigger.
func TestTriggerTypeSchemaReferences(t *testing.T) {
	for _, tc := range []struct {
		name, body, target string
		want               bool
	}{
		{"target", "", "Contact", true},
		{"type", "List<Account> items;", "Account", true},
		{"qualified", "Schema.Account item;", "Account", true},
		{"constructor", "Object x = new Account();", "Account", true},
		{"field", "Object x = Account.Name;", "Account", true},
		{"qualifiedField", "Object x = Schema.Account.Name;", "Account", true},
		{"token", "Object x = Schema.SObjectType.Account.fields.Name;", "Account", true},
		{"from", "Object x = [SELECT Id FROM Account];", "Account", true},
		{"returning", "Object x = [FIND 'abc' RETURNING Account(Id)];", "Account", true},
		{"bind", "Object x = [SELECT Id FROM Contact WHERE Id = :Account.Id];", "Account", true},
		{"parent", "Object x = [SELECT Account.Name FROM Contact];", "Account", true},
		{"child", "Object x = [SELECT (SELECT Id FROM Parcels__r) FROM Account];", "Parcel__c", true},
		{"singleton", "Object x = [SELECT Id FROM Contact LIMIT 1].Account;", "Account", true},
		{"new", "Object x = Trigger.new[0].Account;", "Account", true},
		{"old", "Object x = Trigger.old.get(0).Account;", "Account", true},
		{"newMap", "Object x = Trigger.newMap.get(null).Account;", "Account", true},
		{"oldMap", "Object x = Trigger.oldMap.get(null).Account;", "Account", true},
		{"loop", "for (Contact c : Trigger.new) { Object x = c.Account; }", "Account", true},
		{"constructed", "Object x = new Contact().Account;", "Account", true},
		{"method", "Object read(Contact c) { return c.Account; }", "Account", true},
		{"chain", "Object x = Trigger.new[0].Account.Owner;", "User", true},
		{"text", "String x = 'Account'; /* Account */", "Account", false},
		{"dynamic", "Object x = Type.forName('Account');", "Account", false},
		{"shadow", "String Account = 'a'; Integer n = Account.length();", "Account", false},
		{"unrelated", "Object x = Trigger.new[0].AccountId;", "Account", false},
	} {
		for form, decl := range map[string]string{"plain": "", "member": "class Helper {}"} {
			t.Run(tc.name+"/"+form, func(t *testing.T) {
				root := t.TempDir()
				file := filepath.Join(root, "Probe.trigger")
				source := "trigger Probe on Contact (before update) { " + tc.body + " " + decl + " }"
				writeFile(t, file, source)
				index := typesys.Build(project.Project{Root: root, SourceAPIVersion: "68.0", ApexFiles: []string{file}}, schemaRelationshipGateMetadata(tc.target))
				if got := compileGateReferencesSchemaObject(file, source, newCompileGateUnits(index), tc.target); got != tc.want {
					t.Errorf("%s referenced=%t want=%t in %s", tc.target, got, tc.want, source)
				}
			})
		}
	}
}
