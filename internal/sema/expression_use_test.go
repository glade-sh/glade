package sema

import (
	"testing"
)

// NATIVE trigger-methods/compile.tsv:118-121,206-209,750-753
func TestCallResultInExpression(t *testing.T) {
	for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
		for _, test := range []struct{ stmt, want string }{
			{"String s='x'+write();", "Arithmetic expressions are not allowed on void types"},
			{"Boolean b=write() instanceof String;", "Operation instanceof is not allowed on type: void"},
			{"read()+1;", "Expression cannot be a statement."},
			{"write(); read(); Integer i=read()+1; String s='x'+read();", ""},
		} {
			src := "public class UseValue { static void write(){} static Integer read(){return 1;} static void test(){" + test.stmt + "} }"
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"UseValue.cls": src}, api)
			if test.want == "" && result.HasErrors() || test.want != "" && (!result.HasErrors() || len(result.Diagnostics) != 1 || result.Diagnostics[0].Message != test.want) {
				t.Errorf("%s %s: want %q, got %+v", api, test.stmt, test.want, result.Diagnostics)
			}
		}
	}
}
