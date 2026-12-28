package server

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestToolingExecuteAnonymousExactChildAliasNativeConformance(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "Account")
	storage.EnsureStandardObject(&org, "Contact")
	storage.EnsureStandardObject(&org, "Opportunity")
	handler := New(&org)

	const setup = `
Account parent = new Account(Name='Parent');
insert parent;
insert new Contact(LastName='Child', LeadSource='Web', AccountId=parent.Id);
`
	const query = `
Account row = [SELECT Id, (SELECT Id, toLabel(LeadSource) AccountId FROM Contacts)
               FROM Account WHERE Id = :parent.Id WITH USER_MODE];
System.assertEquals(1, row.Contacts.size());
`
	const opportunitySetup = `
Account parent = new Account(Name='Parent');
insert parent;
insert new Opportunity(Name='Child', AccountId=parent.Id, StageName='Prospecting', CloseDate=Date.today());
Id parentId = parent.Id;
`
	const opportunity = `
Account found = Database.query('SELECT Id,(SELECT Id, toLabel(StageName) AccountId FROM Opportunities) FROM Account WHERE Id=:parentId WITH USER_MODE');
`
	assertFault := func(t *testing.T, version, source string) {
		t.Helper()
		params := url.Values{"anonymousBody": {source}}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/data/v"+version+"/tooling/executeAnonymous?"+params.Encode(), nil))
		assertSalesforceError(t, rec, http.StatusInternalServerError, "UNKNOWN_EXCEPTION", "An unexpected error occurred")
	}
	// The exact-case-user-mode anonymous rows in subquery-parent-population/exact-child-alias/org.tsv
	// record UNKNOWN_EXCEPTION at each API. Check the HTTP status and transaction rollback too.
	for major := 50; major <= 68; major++ {
		version := fmt.Sprintf("%d.0", major)
		t.Run("Contact/"+version+"/select-only", func(t *testing.T) {
			assertFault(t, version, setup+query)
		})
		t.Run("Contact/"+version+"/apex-catch", func(t *testing.T) {
			assertFault(t, version, setup+"try {"+query+"} catch (Exception e) { System.assert(false, 'Reached Apex catch'); }")
		})
	}
	t.Run("Opportunity/61.0", func(t *testing.T) {
		assertFault(t, "61.0", opportunitySetup+opportunity+"System.assert(false, 'Query returned');")
	})
	t.Run("Opportunity/61.0/apex-catch", func(t *testing.T) {
		assertFault(t, "61.0", opportunitySetup+"try {"+opportunity+"} catch (Exception e) { System.assert(false, 'Reached Apex catch'); }")
	})

	if len(org.Objects["Account"].Records) != 0 || len(org.Objects["Contact"].Records) != 0 || len(org.Objects["Opportunity"].Records) != 0 {
		t.Fatal("failed anonymous transactions committed probe records")
	}
}

// NATIVE subquery-parent-population/{exact-child-alias,mixed-child-alias}/org.tsv
// The fault occurs on a populated child list and an exact lookup alias.
func TestToolingChildLabelLookupCollision(t *testing.T) {
	for _, api := range []string{"62.0", "67.0", "68.0"} {
		for _, tc := range []struct{ child, fields, relationship, label, mode string }{
			{"Contact", "LastName='Child',LeadSource='Web'", "Contacts", "LeadSource", ""},
			{"Opportunity", "Name='Child',StageName='Prospecting',CloseDate=Date.today()", "Opportunities", "StageName", " WITH USER_MODE"},
			{"Case", "Subject='Child',Status='New',Origin='Web'", "Cases", "Status", " WITH USER_MODE"},
		} {
			t.Run(api+"/"+tc.child, func(t *testing.T) {
				for _, alias := range []string{"AccountId", "accountid", "OtherLabel"} {
					org := storage.NewOrgState()
					storage.EnsureStandardObject(&org, "Account")
					storage.EnsureStandardObject(&org, tc.child)
					handler := New(&org)
					body := fmt.Sprintf(`Account p=new Account(Name='Parent'); insert p;
      insert new %s(AccountId=p.Id,%s);
      Account row=[SELECT Id,(SELECT Id,toLabel(%s) %s FROM %s) FROM Account WHERE Id=:p.Id%s];`, tc.child, tc.fields, tc.label, alias, tc.relationship, tc.mode)
					rec := httptest.NewRecorder()
					handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/data/v"+api+"/tooling/executeAnonymous?"+url.Values{"anonymousBody": {body}}.Encode(), nil))
					if alias == "AccountId" {
						assertSalesforceError(t, rec, http.StatusInternalServerError, "UNKNOWN_EXCEPTION", "An unexpected error occurred")
						if len(org.Objects["Account"].Records) != 0 {
							t.Fatal("fault committed parent")
						}
					} else if rec.Code != 200 || len(org.Objects["Account"].Records) != 1 {
						t.Errorf("%s control: HTTP %d %s", alias, rec.Code, rec.Body)
					}
				}
			})
		}
	}
}
