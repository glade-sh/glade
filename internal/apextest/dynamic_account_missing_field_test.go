package apextest

import (
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func TestDynamicAccountMissingNamespacedField(t *testing.T) {
	// Native Apex tests report the same missing column at APIs 50 through 68.
	const message = "No such column 'nsq__Key__c' on entity 'Account'. If you are attempting to use a custom field, be sure to append the '__c' after the custom field name. Please reference your WSDL or the describe call for the appropriate names."
	const source = `@IsTest private class DynamicAccountTest {
		@IsTest static void probe() {
			String field = 'nsq__Key__c';
			List<SObject> rows = Database.query('SELECT ' + field + ' FROM Account LIMIT 1');
		}
	}`
	for _, api := range []string{"50.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			index := nativeBoundaryIndexWithClassAPIs(t, api, map[string]string{"DynamicAccountTest": source}, nil, nil,
				nativeBoundaryMetadata{scratchDefinition: `{"edition":"Developer"}`})
			run := Run(index, Options{SelectedClasses: []string{"DynamicAccountTest"}, NoDiskCache: true})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("expected one test method, got %+v", run.Summary())
			}
			got := run.Suites[0].Cases[0]
			if got.MethodName != "probe" || got.Status != testreport.StatusFail || got.Problem == nil ||
				got.Problem.Type != "System.QueryException" || got.Problem.Message != message {
				t.Fatalf("method=%s status=%s problem=%+v", got.MethodName, got.Status, got.Problem)
			}
		})
	}
}
