package sema

import (
	"strings"
	"testing"
)

// NATIVE FieldDeclaredAmount, FieldDoublePostAuthorization testdata/receiver_calls/org.tsv saved 50,62,67,68
// NATIVE ../apextest/testdata/conformance/g2p_payment_adapter_neighbors/org.tsv:192-229,268-305 anonymous and saved 50-68
func TestPaymentFieldInitializerVersions(t *testing.T) {
	for _, tc := range []struct{ name, args, params, added string }{
		{"AuthorizationReversalRequest", "amount, 'ref'", "Double, String", "51.0"},
		{"PostAuthorizationRequest", "amount", "Double", "54.0"},
	} {
		for _, api := range []string{"50.0", "51.0", "53.0", "54.0", "68.0"} {
			t.Run(tc.name+"/"+api, func(t *testing.T) {
				name := "commercepayments." + tc.name
				source := "public class RequestHolder { static Double amount; static Object request = new " + name + "(" + tc.args + "); }"
				result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"RequestHolder.cls": source}, api)
				if api >= tc.added {
					if result.HasErrors() {
						t.Errorf("expected success, got %+v", result.Diagnostics)
					}
					return
				}
				want := "Method not added until version " + tc.added + ": void " + name + ".<init>(" + tc.params + ")"
				if len(result.Diagnostics) != 1 || result.Diagnostics[0].NativeMessage != want || result.Diagnostics[0].Range == nil || result.Diagnostics[0].Range.Start.Offset != strings.Index(source, "new ") {
					t.Fatalf("want %q at new, got %+v", want, result.Diagnostics)
				}
			})
		}
	}
}
