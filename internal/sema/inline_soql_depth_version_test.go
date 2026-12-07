package sema

import "testing"

func TestInlineSOQLDepthFollowsSavedSourceVersion(t *testing.T) {
	const source = `@IsTest private class DepthThree {
    @IsTest static void probe() {
        List<Account> rows = [SELECT Name, (SELECT LastName, (SELECT AssetLevel FROM Assets) FROM Contacts) FROM Account];
    }
}`
	const message = "SOQL statements cannot query aggregate relationships more than 1 level away from the root entity object."
	for _, api := range []string{"50.0", "60.0", "61.0"} {
		t.Run(api, func(t *testing.T) {
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"DepthThree.cls": source}, api)
			if api == "61.0" {
				if result.HasErrors() {
					t.Fatalf("API %s rejected the nested query: %v", api, result.Diagnostics)
				}
				return
			}
			if len(result.Diagnostics) != 1 {
				t.Fatalf("expected one depth diagnostic, got %v", result.Diagnostics)
			}
			assertDiagnosticAt(t, result, "GLADESEMA_QUERY_CONTRACT", message, 3, 30)
			if !result.Diagnostics[0].HasNativeTokenRange {
				t.Fatal("saved-class compile reports must carry the opening bracket column")
			}
		})
	}
}
