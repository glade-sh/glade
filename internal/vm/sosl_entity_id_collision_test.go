package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

func TestSOSLEntityDefinitionResultIDsAvoidExplicitIDs(t *testing.T) {
	for _, tc := range []struct {
		name, term, id, assertions string
		quotes                     bool
	}{
		{"positional ID", "Account*", "4ie000000000000", `
			System.assertEquals(2, rows.size());
			System.assertEquals('Account', rows[0].get('QualifiedApiName'));
			System.assertEquals('4ie000000000002AAA', String.valueOf(rows[0].Id));
			System.assertEquals('AccountExtension', rows[1].get('QualifiedApiName'));
			System.assertEquals(Id.valueOf('4ie000000000000'), rows[1].Id);`, false},
		{"catalog ID", "Account Extension", "Account", `
			System.assertEquals(1, rows.size());
			System.assertEquals('AccountExtension', rows[0].get('QualifiedApiName'));
			System.assertEquals('Account', String.valueOf(rows[0].Id));`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			org := storage.NewOrgState()
			if tc.quotes {
				storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper, "Quotes"})
			}
			storage.EnsureStandardObject(&org, "Account")
			storage.EnsureStandardObject(&org, "EntityDefinition")
			entities := org.Objects["EntityDefinition"]
			id := storage.ID(tc.id)
			entities.PutRecord(id, storage.Record{
				ID: id, Object: "EntityDefinition", Fields: map[string]storage.Value{
					"QualifiedApiName": storage.StringValue("AccountExtension"),
					"Label":            storage.StringValue("Account Extension"),
				},
			})
			org.Objects["EntityDefinition"] = entities
			machine := New(nil)
			machine.SetOrg(&org)

			const returning = " RETURNING EntityDefinition(Id, QualifiedApiName WHERE QualifiedApiName IN ('Account', 'AccountExtension'))"
			assertEntityDefinitionSearchRoutes(t, machine, tc.term, returning, tc.assertions)
		})
	}
}

func assertEntityDefinitionSearchRoutes(t *testing.T, machine *VM, term, returning, assertions string) {
	t.Helper()
	search := apexStringLiteral("FIND {" + term + "}" + returning)
	for _, route := range []struct{ name, source string }{
		{"Search.query", "List<SObject> rows = Search.query(" + search + ")[0];"},
		{"Search.find", "List<SObject> rows = new List<SObject>(); for (Search.SearchResult hit : Search.find(" + search + ").get('EntityDefinition')) rows.add(hit.getSObject());"},
		{"inline", "List<SObject> rows = [FIND '" + term + "'" + returning + "][0];"},
	} {
		t.Run(route.name, func(t *testing.T) {
			program, err := CompileAnonymousWithOptions(route.source+assertions, CompileOptions{APIVersion: "67.0"})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}
