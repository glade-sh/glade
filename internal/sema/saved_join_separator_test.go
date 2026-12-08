package sema

import (
	"strings"
	"testing"
)

func TestSavedJoinSeparatorLineBreak(t *testing.T) {
	for _, api := range []string{"50.0", "68.0"} {
		for _, sep := range []string{"'\n'", `'\n'`, "'''\nnewline\n'''"} {
			source := "public class Probe { static void run() { List<String> rows = new List<String>(); System.debug(String.join(rows, " + sep + ")); } }"
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": source}, api)
			if sep == "'\n'" {
				const want = "Illegal string literal: Line breaks are not allowed in string literals"
				if len(result.Diagnostics) != 1 || result.Diagnostics[0].NativeMessage != want || result.Diagnostics[0].Range == nil || result.Diagnostics[0].Range.Start.Column != strings.Index(source, sep)+1 {
					t.Fatalf("saved separator at %s: %+v", api, result.Diagnostics)
				}
			} else if result.HasErrors() {
				t.Fatalf("valid separator %q at %s: %+v", sep, api, result.Diagnostics)
			}
		}
	}
}

func TestSavedJoinSeparatorAfterComment(t *testing.T) {
	const prefix = "@IsTest private class Probe { @IsTest static void verify() {\n" +
		"List<String> rows = new List<String>{'a', 'b'};\n" +
		"System.assertEquals('a\\nb', String.join /* (ignored, '\n') */ (rows, "
	for _, api := range []string{"50.0", "68.0"} {
		escaped := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{
			"Probe.cls": prefix + "'\\n')); } }",
		}, api)
		if escaped.HasErrors() {
			t.Errorf("API %s rejected the escaped separator after a comment: %+v", api, escaped.Diagnostics)
		}

		physical := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{
			"Probe.cls": prefix + "'\n')); } }",
		}, api)
		const want = "Illegal string literal: Line breaks are not allowed in string literals"
		if ds := physical.Diagnostics; len(ds) != 1 || ds[0].NativeMessage != want || ds[0].Range == nil ||
			ds[0].Range.Start.Line != 4 || ds[0].Range.Start.Column != 14 {
			t.Errorf("API %s physical separator after a comment: %+v", api, ds)
		}
	}
}
