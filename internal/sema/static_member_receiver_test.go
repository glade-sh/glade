package sema

import "testing"

// NATIVE internal/apextest/testdata/conformance/variable-over-type/org.tsv:246-249,258-261 saved 50,62,67,68
func TestStaticMemberThroughValue(t *testing.T) {
	for _, api := range []string{"50.0", "55.0", "62.0", "67.0", "68.0"} {
		for _, tc := range []struct{ expr, want string }{
			{"other.title", "Static field cannot be referenced from a non static context: title from the type Options"},
			{"other.make()", "Static method cannot be referenced from a non static context: Options Options.make()"},
			{"Options.title", ""}, {"Options.make()", ""}, {"other.make(2)", ""}, {"other.text", ""},
		} {
			files := map[string]string{
				"Options.cls": `public class Options {
     public static String title = 't';
     public static Options make() { return new Options(); }
     public String text;
     public Integer make(Integer n) { return n; }
    }`,
				"ReadOptions.cls": "public class ReadOptions { public static Object read(Options other) {return " + tc.expr + ";} }",
			}
			r := analyzeDeclarationProjectWithAPIVersion(t, files, api)
			if tc.want == "" && r.HasErrors() || tc.want != "" && (len(r.Diagnostics) != 1 || semaNativeDiagnosticText(r.Diagnostics[0]) != tc.want) {
				t.Errorf("%s %s: want %q, got %+v", api, tc.expr, tc.want, r.Diagnostics)
			}
		}
	}
}
