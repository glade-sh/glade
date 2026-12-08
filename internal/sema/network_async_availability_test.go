package sema

import "testing"

func TestSavedNetworkCreateExternalUserVersion(t *testing.T) {
	for _, receiver := range []string{"Network", "System.Network"} {
		for _, api := range []string{"50.0", "53.0", "54.0", "68.0"} {
			t.Run(receiver+api, func(t *testing.T) {
				files := map[string]string{"Probe.cls": "public class Probe { public static String create() { return " + receiver + ".createExternalUserAsync(new User(), new Contact(), new Account()); } }"}
				result := analyzeDeclarationProjectWithAPIVersion(t, files, api)
				if api == "50.0" || api == "53.0" {
					if len(result.Diagnostics) != 1 || result.Diagnostics[0].NativeMessage != "Method not added until version 54.0: createExternalUserAsync" {
						t.Fatalf("deployment diagnostics: %+v", result.Diagnostics)
					}
				} else if result.HasErrors() {
					t.Fatalf("deployment diagnostics: %+v", result.Diagnostics)
				}
			})
		}
	}
}

func TestSavedProjectNetworkCreateExternalUserAnyReceiverCase(t *testing.T) {
	for _, receiver := range []string{"Network", "network", "NETWORK"} {
		t.Run(receiver, func(t *testing.T) {
			files := map[string]string{
				"Network.cls": "public class Network { public static Integer createExternalUserAsync(Integer a, Integer b, Integer c) { return a + b + c; } }",
				"Probe.cls":   "public class Probe { public static Integer create() { return " + receiver + ".createExternalUserAsync(1, 2, 3); } }",
			}
			if result := analyzeDeclarationProjectWithAPIVersion(t, files, "53.0"); result.HasErrors() {
				t.Fatalf("deployment diagnostics: %+v", result.Diagnostics)
			}
		})
	}
}
