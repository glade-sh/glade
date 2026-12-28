package vm

import (
	"errors"
	"strings"
	"testing"
)

func TestRound5ChildLookupDynamicOpportunityFault(t *testing.T) {
	// R5G3-31. A filter or a sibling leaves the ordinary lookup unqueried.
	// The exact alias faults only when that child relationship returns a row.
	for _, route := range []string{"anonymous", "istest"} {
		for _, tc := range []struct {
			name, childFields, childWhere, sibling, checks string
			fault                                          bool
		}{
			{name: "empty", childFields: "Id", childWhere: " WHERE Name = null", checks: "System.assertEquals(0, rows[0].Opportunities.size());"},
			{name: "exactempty", childFields: "Id, toLabel(StageName) AccountId", childWhere: " WHERE Name = null", sibling: ", (SELECT Id FROM Contacts)", checks: "System.assertEquals(0, rows[0].Opportunities.size()); System.assertEquals(1, rows[0].Contacts.size());"},
			{name: "filtered", childFields: "Id", childWhere: " WHERE Name != null"},
			{name: "sibling", childFields: "Id", sibling: ", (SELECT Id FROM Contacts)"},
			{name: "exactfiltered", childFields: "Id, toLabel(StageName) AccountId", childWhere: " WHERE Name != null", fault: true},
			{name: "exactsibling", childFields: "Id, toLabel(StageName) AccountId", sibling: ", (SELECT Id FROM Contacts)", fault: true},
		} {
			t.Run(route+"/"+tc.name, func(t *testing.T) {
				query := "SELECT Id, (SELECT " + tc.childFields + " FROM Opportunities" + tc.childWhere + ")" + tc.sibling + " FROM Account WHERE Id=:parentId WITH USER_MODE"
				body := "List<Account> rows = Database.query('" + query + "');"
				if tc.fault {
					body = "try {" + body + "} catch (Exception e) { System.assert(false, 'The platform fault must escape Apex'); }"
				} else if tc.checks != "" {
					body += tc.checks
				} else {
					body += `
try {
	Id unused = rows[0].Opportunities[0].AccountId;
	System.assert(false, 'Expected the lookup to be unqueried');
} catch (SObjectException e) {
	System.assert(e.getMessage().contains('Opportunity.AccountId'));
}
`
				}
				assertChildLookupProbeResult(t, runChildLookupProbe(t, "61.0", route, body), tc.fault)
			})
		}
	}
}

func TestRound5ChildLookupInlineContactFault(t *testing.T) {
	// R5G3-35. Filters and reversed columns still fault with a matching
	// Contact. Empty root results and empty child lists succeed.
	for _, api := range []string{"60.0", "61.0", "62.0", "67.0", "68.0"} {
		for _, route := range []string{"anonymous", "istest"} {
			for _, tc := range []struct {
				name, fields, childWhere, rootWhere, checks string
				fault                                       bool
			}{
				{name: "rootempty", fields: "Id, toLabel(LeadSource) AccountId", rootWhere: "Name = null", checks: "System.assertEquals(0, rows.size());"},
				{name: "childempty", fields: "Id, toLabel(LeadSource) AccountId", childWhere: " WHERE LastName = null", rootWhere: "Id=:parentId", checks: "System.assertEquals(1, rows.size()); System.assertEquals(0, rows[0].Contacts.size());"},
				{name: "filtered", fields: "Id, toLabel(LeadSource) AccountId", childWhere: " WHERE LastName != null", rootWhere: "Id=:parentId", fault: true},
				{name: "reversed", fields: "toLabel(LeadSource) AccountId, Id", rootWhere: "Id=:parentId", fault: true},
			} {
				t.Run(route+"/"+api+"/"+tc.name, func(t *testing.T) {
					body := "List<Account> rows = [SELECT Id, (SELECT " + tc.fields + " FROM Contacts" + tc.childWhere + ") FROM Account WHERE " + tc.rootWhere + " WITH USER_MODE];"
					if tc.fault {
						body = "try {" + body + "} catch (Exception e) { System.assert(false, 'The platform fault must escape Apex'); }"
					}
					assertChildLookupProbeResult(t, runChildLookupProbe(t, api, route, body+tc.checks), tc.fault)
				})
			}
		}
	}
}

func TestChildLookupNullLabelDoesNotFault(t *testing.T) {
	// int6-probes rv-pfr5g7-14, opportunity-Type: the Opportunity has no Type.
	// A populated label in any returned row still faults.
	const query = `
List<Account> rows = [SELECT Id, (SELECT Id, toLabel(Type) AccountId FROM Opportunities) FROM Account WHERE Id=:parentId WITH USER_MODE];
System.assertEquals(parentId, rows[0].Opportunities[0].AccountId);
`
	const second = "insert new Opportunity(Name='Second', Type='New Customer', StageName='Prospecting', CloseDate=Date.today(), AccountId=parentId);"
	for _, api := range []string{"60.0", "61.0", "62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			assertChildLookupProbeResult(t, runChildLookupProbe(t, api, "anonymous", query), false)
			assertChildLookupProbeResult(t, runChildLookupProbe(t, api, "anonymous", second+query), true)
		})
	}
}

func assertChildLookupProbeResult(t *testing.T, err error, wantFault bool) {
	t.Helper()
	if !wantFault {
		if err != nil {
			t.Fatal(err)
		}
		return
	}
	var fault *RuntimeError
	if !errors.As(err, &fault) || !fault.PlatformFault || !strings.Contains(fault.ExceptionMessage(), "Internal Salesforce Error") {
		t.Fatalf("expected uncatchable platform fault, got %v", err)
	}
}
