package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Native rows: ../dml/testdata/locale_sid_key/cross-version/org.tsv. A
// transaction retains its first described source view (warm 62-68 and 68-62
// rows). A new transaction describes its own source view (single-source rows).
func TestUserLocaleDescribeCacheIsTransactionScoped(t *testing.T) {
	org := storage.NewOrgState()
	machine := New(nil)
	machine.SetOrg(&org)
	machine.currentMethod = Method{ClassName: "UserLocaleProbe", SourceContextBound: true}
	describe := func(api, field string, want int) {
		t.Helper()
		machine.currentMethod.APIVersion = api
		desc, err := machine.describeFieldValue("User", field)
		if err != nil {
			t.Fatal(err)
		}
		if got := len(desc.Fields["picklistValues"].Coll.GetList()); got != want {
			t.Errorf("API %s, %s returned %d entries, want %d", api, field, got, want)
		}
	}
	// Warm both the canonical name and alias in one transaction.
	describe("62.0", "LocaleSidKey", 246)
	describe("68.0", "localesidkey", 246)
	describe("68.0", "LocaleSidKey", 246)
	// The drain resets statics before each callback transaction.
	if err := machine.ResetStatics(); err != nil {
		t.Fatal(err)
	}
	describe("68.0", "LocaleSidKey", 282)
	describe("62.0", "localesidkey", 282)
	if err := machine.ResetStatics(); err != nil {
		t.Fatal(err)
	}
	// An earlier transaction's cached view must not answer for this source API.
	describe("62.0", "localesidkey", 246)
	describe("67.0", "LocaleSidKey", 246)
}

func TestUserLocaleDescribeCacheAcrossExecutions(t *testing.T) {
	org := storage.NewOrgState()
	machine := New(nil)
	machine.SetOrg(&org)
	for _, tc := range []struct {
		api    string
		userID storage.ID
		want   int64
	}{
		{"62.0", "005000000000001AAA", 246},
		{"68.0", "005000000000002AAA", 282},
		{"62.0", "005000000000001AAA", 246},
	} {
		machine.SetCurrentUser(storage.Record{ID: tc.userID, Object: "User"})
		program, err := CompileAnonymousWithOptions(
			"Integer observed = User.LocaleSidKey.getDescribe().getPicklistValues().size();",
			CompileOptions{APIVersion: tc.api},
		)
		if err != nil {
			t.Fatal(err)
		}
		result, err := machine.Execute(program)
		if err != nil {
			t.Fatal(err)
		}
		if got := result.Vars["observed"].Int; got != tc.want {
			t.Errorf("API %s returned %d entries, want %d", tc.api, got, tc.want)
		}
	}
}
