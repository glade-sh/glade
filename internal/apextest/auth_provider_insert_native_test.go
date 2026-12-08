package apextest

import "testing"

func TestAuthProviderInsertNativeConformance(t *testing.T) {
	// nulls_order_standard_lookups/org.tsv records the API 67 TypeException
	// when attempting to insert AuthProvider with ExecutionUserId populated.
	const className = "AuthProviderInsertProbe"
	classes := map[string]string{className: `@IsTest private class AuthProviderInsertProbe {
		@IsTest static void probe() {
			SObject provider = new AuthProvider(ExecutionUserId = UserInfo.getUserId());
			insert provider;
		}
	}`}
	_, problem := runTier2SavedProbe(t, "67.0", classes, className, "probe")
	if problem == nil || problem.Type != "System.TypeException" || problem.ResultMessage() != "DML not allowed on AuthProvider" {
		t.Fatalf("AuthProvider insert = %+v, native System.TypeException: DML not allowed on AuthProvider", problem)
	}
}

func TestAuthProviderMixedPartialInsertNativeConformance(t *testing.T) {
	runInnerTypeNativeConformance(t, "auth_provider_partial_insert", "GladeMixedAuthProbe", "62.0")
}
