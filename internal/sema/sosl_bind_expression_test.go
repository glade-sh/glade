package sema

import (
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/typesys"
)

// NATIVE s_soslexp s_soslplus s_soslcall internal/apextest/testdata/conformance/soql_bind_operands/org.tsv saved 50.0, 62.0, 68.0
// NATIVE inline_paren_name internal/apextest/testdata/conformance/soql_quoted_numeric_binds/org.tsv anonymous 50.0-68.0
func TestSOSLBindExpression(t *testing.T) {
	for _, test := range []struct {
		bind string
		want []string
	}{
		{":s", nil}, {":s.trim()", nil}, {":s + 'x'", nil}, {":('x' + s)", nil}, {":s.trim() + s", nil},
		{":nope + 'x'", []string{"Variable does not exist: nope"}},
		{":s + nope", []string{"Variable does not exist: nope"}},
		{":('x' + nope)", []string{"Variable does not exist: nope"}},
		{":n + 1", []string{"Specified search expression cannot be converted to string"}},
		{":(n * 2)", []string{"Specified search expression cannot be converted to string"}},
		{":(s)", []string{"Unexpected token '<'."}},
	} {
		source := "public class Probe { void m(String s, Integer n) { List<List<SObject>> r = [FIND " + test.bind + " IN ALL FIELDS RETURNING Contact(Id)]; } }"
		var got []string
		for _, d := range newQuerySemanticsChecker(typesys.Index{}).checkFile("Probe.cls", source) {
			if d.Code == "GLADESEMA_QUERY_BIND" || d.Code == "GLADESEMA_SOSL_PARSE" {
				got = append(got, d.Message)
			}
		}
		if !slices.Equal(got, test.want) {
			t.Errorf("%s: %q, want %q", test.bind, got, test.want)
		}
	}
}
