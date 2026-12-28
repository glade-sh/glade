package sema

import "testing"

// The documented comparator also sorts strings in a helper. Keep the earlier
// source diagnostic and reject an Object list even when it contains strings.
// NATIVE internal/apextest/testdata/conformance/collator_uuid_versions/org.tsv:2-3 istest 58,59
func TestCollatorSortAcrossVersions(t *testing.T) {
	const test = `@IsTest private class Probe { @IsTest static void run() { List<String> values = new List<String>{'b', 'a'}; values.sort(Collator.getInstance()); } }`
	const ordinary = `public class Probe { public static void run() { List<String> values = new List<String>{'b', 'a'}; values.sort(Collator.getInstance()); } }`
	const objects = `@IsTest private class Probe { @IsTest static void run() { List<Object> values = new List<Object>{'b', 'a'}; values.sort(Collator.getInstance()); } }`
	for _, api := range []string{"57.0", "58.0", "59.0", "60.0", "67.0", "68.0"} {
		for _, source := range []string{test, ordinary, objects} {
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": source}, api)
			if api == "57.0" || source == objects {
				if !result.HasErrors() || !hasDiagnosticCode(result.Diagnostics, "GLADESEMA023") {
					t.Errorf("API %s: missing sort diagnostic for %s: %v", api, source, result.Diagnostics)
				}
			} else if result.HasErrors() {
				t.Errorf("API %s: string sort rejected for %s: %v", api, source, result.Diagnostics)
			}
		}
	}
}

func TestCollatorSortInSavedTestHelper(t *testing.T) {
	const source = `@IsTest private class CollatorProbe {
    static void helper() {
        List<String> a = new List<String>{'b','a'};
        a.sort(Collator.getInstance());
        System.assert(false, 'COLLATOR_OBS|' + String.join(a, ','));
    }
    @IsTest static void probe() { helper(); }
}`
	result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"CollatorProbe.cls": source}, "59.0")
	if result.HasErrors() {
		t.Fatalf("saved test helper rejected: %v", result.Diagnostics)
	}
}

func TestCollatorSortInSavedHelper(t *testing.T) {
	const source = `@IsTest private class Probe { @IsTest static void run() { helper(); } static void helper() { List<String> a=new List<String>{'b','a'}; a.sort(Collator.getInstance()); System.assert(false,'COLLATOR_OBS|'+String.join(a,',')); } }`
	r := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": source}, "59.0")
	if r.HasErrors() {
		t.Fatal(r.Diagnostics)
	}
}
