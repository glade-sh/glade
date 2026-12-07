package sema

import (
	"strings"
	"testing"
)

// Salesforce Object Reference dates PermissionsViewAllFields to API 63.0.
// case289_followups/static-named.tsv captures the token and query at the boundary.
func TestObjectPermissionsFieldIntroducedAtAPI63(t *testing.T) {
	for _, api := range []string{"50.0", "55.0", "56.0", "62.0", "63.0"} {
		for _, tc := range []struct{ name, body, code string }{
			{"token", "Schema.SObjectField f=ObjectPermissions.PermissionsViewAllFields;", "GLADESEMA019"},
			{"query", "List<ObjectPermissions> r=[SELECT Id, PermissionsViewAllFields FROM ObjectPermissions];", "GLADESEMA_QUERY_FIELD"},
		} {
			t.Run(api+"/"+tc.name, func(t *testing.T) {
				source := "public class Probe { public void run() { " + tc.body + " } }"
				result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": source}, api)
				if api == "63.0" {
					if result.HasErrors() {
						t.Fatalf("field rejected at API 63.0: %v", result.Diagnostics)
					}
					return
				}
				for _, d := range result.Diagnostics {
					if d.Code == tc.code && strings.Contains(d.Message+" "+d.NativeMessage, "PermissionsViewAllFields") {
						return
					}
				}
				t.Fatalf("expected %q: %v", tc.code, result.Diagnostics)
			})
		}
	}
}
