package sema

import "testing"

// Versions without a captured Collator sort retain the existing source gate.
func TestCollatorSortKeepsBaselineAcrossVersions(t *testing.T) {
	for _, api := range []string{"57.0", "60.0", "67.0"} {
		result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{
			"Probe.cls": `@IsTest private class Probe { @IsTest static void run() { List<String> values = new List<String>{'b', 'a'}; values.sort(Collator.getInstance()); } }`,
		}, api)
		if !result.HasErrors() {
			t.Fatalf("API %s unexpectedly accepted Collator", api)
		}
	}
}

func TestCollatorSortUncapturedSavedCallsKeepBaseline(t *testing.T) {
	for _, source := range []string{
		`public class Probe { public static void run() { List<String> values = new List<String>{'b', 'a'}; values.sort(Collator.getInstance()); } }`,
		`@IsTest private class Probe { @IsTest static void run() { List<Object> values = new List<Object>{'b', 'a'}; values.sort(Collator.getInstance()); } }`,
	} {
		result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": source}, "58.0")
		if !hasDiagnosticCode(result.Diagnostics, "GLADESEMA023") {
			t.Fatalf("uncaptured call lost its source gate: %v", result.Diagnostics)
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
