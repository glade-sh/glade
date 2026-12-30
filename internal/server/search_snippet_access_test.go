package server

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

// A custom object has no snippet in any mode, so none shows a field that the
// user may not read.
// NATIVE internal/apextest/testdata/conformance/search_snippets/org.tsv anonymous, saved 50.0, 62.0, 67.0, 68.0
func TestSearchOfACustomObjectHasNoSnippet(t *testing.T) {
	limited, _ := limitedSearch(t)
	limited.s.Org.Objects["Entry__c"].Records[limited.visible].Fields["Secret__c"] = storage.StringValue("Sample of a secret")
	for _, tc := range []struct{ api, saved, access string }{
		{"62.0", "", ", AccessLevel.USER_MODE"}, {"50.0", "49.0", ", AccessLevel.USER_MODE"}, {"62.0", "", ""}, {"68.0", "", ""},
	} {
		program, err := vm.CompileAnonymousWithOptions(`
Search.SearchResult found = Search.find('FIND {Sample} RETURNING Entry__c(Id WHERE Name = \'Visible\') WITH SNIPPET'`+tc.access+`).get('Entry__c')[0];
System.debug(JSON.serialize(new List<String>{found.getSnippet(), found.getSnippet('Secret__c'), found.getSnippet('Visible__c'), found.getSnippet('Gone__c')}));`,
			vm.CompileOptions{APIVersion: tc.api})
		if err != nil {
			t.Fatal(err)
		}
		org := *limited.s.Org
		machine := vm.New(nil)
		machine.SetOrg(&org)
		machine.SetCurrentUser(org.Objects["User"].Records[limited.actor])
		machine.AnonymousSavedAPIVersion = tc.saved
		result, err := machine.Execute(program)
		if err != nil {
			t.Fatal(err)
		}
		if len(result.Debug) != 1 || result.Debug[0] != "[null,null,null,null]" {
			t.Errorf("%v: %q", tc, result.Debug)
		}
	}
}

// The JSON of a found row shows no stored field that the schema does not know.
func TestSearchRowLeavesOutUnknownFields(t *testing.T) {
	limited, _ := limitedSearch(t)
	limited.s.Org.Objects["Entry__c"].Records[limited.visible].Fields["Gone__c"] = storage.StringValue("RemovedText")
	for _, tc := range []struct {
		name, saved, access string
		shown               bool
	}{
		{"user mode", "", ", AccessLevel.USER_MODE", false},
		{"user mode, saved at 50", "50.0", ", AccessLevel.USER_MODE", false},
		// Without a row below API 50 the answer of 0.5.4 stays.
		{"user mode, saved at 49", "49.0", ", AccessLevel.USER_MODE", true},
		{"system mode", "", "", true},
	} {
		program, err := vm.CompileAnonymousWithOptions(`System.debug(JSON.serialize(Search.query('FIND {Sample} RETURNING Entry__c(Id, Visible__c WHERE Name = \'Visible\')'`+tc.access+`)[0][0]));`, vm.CompileOptions{APIVersion: "62.0"})
		if err != nil {
			t.Fatal(err)
		}
		org := *limited.s.Org
		machine := vm.New(nil)
		machine.SetOrg(&org)
		machine.SetCurrentUser(org.Objects["User"].Records[limited.actor])
		machine.AnonymousSavedAPIVersion = tc.saved
		result, err := machine.Execute(program)
		if err != nil {
			t.Errorf("%s: %v", tc.name, err)
			continue
		}
		if row := result.Debug[0]; strings.Contains(row, "RemovedText") != tc.shown || !strings.Contains(row, "Sample") {
			t.Errorf("%s: %s", tc.name, row)
		}
	}
}
