package typesys

import "testing"

// exception_report_names/org.tsv captures the canonical System.QueryException and
// System.SObjectException diagnostic types. Apex identifiers are case-insensitive.
func TestStandardExceptionCanonicalNames(t *testing.T) {
	for _, tc := range []struct {
		name string
		want string
	}{
		{"sYsTeM.qUeRyExCePtIoN", "QueryException"},
		{"sobjectexception", "SObjectException"},
		{"Schema.QueryException", ""},
	} {
		got, ok := StandardExceptionName(tc.name)
		if got != tc.want || ok != (tc.want != "") {
			t.Errorf("StandardExceptionName(%q) = (%q, %t), want (%q, %t)", tc.name, got, ok, tc.want, tc.want != "")
		}
	}
}
