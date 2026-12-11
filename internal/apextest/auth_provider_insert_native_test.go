package apextest

import "testing"

func TestAuthProviderInsertNativeConformance(t *testing.T) {
	// The capture in nulls_order_standard_lookups/org.tsv:470 issues insert
	// on a List<SObject>. The typed constructor operand is a compile error
	// (g2p_insert_neighbors/org.tsv:450), before the runtime refusal.
	const className = "AuthProviderInsertProbe"
	classes := map[string]string{className: `@IsTest private class AuthProviderInsertProbe {
		@IsTest static void probe() {
			List<SObject> records = new List<SObject>{
				new AuthProvider(ExecutionUserId = UserInfo.getUserId())
			};
			insert records;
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
