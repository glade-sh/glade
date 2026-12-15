package sema

import (
	"strconv"
	"strings"
	"testing"
)

// Native rows: soql_currency_literal/org.tsv ccy62_static_inline and
// soql_currency_literal_versions/org.tsv ccy_static_inline (istest, saved
// class APIs 50.0–68.0): the inline form of an ISO-code currency literal
// is a compile rejection across the captured API range
// ("Unexpected token 'USD'."). Glade rejects the class at the Apex parse
// level with a generic syntax error, so the captured native text stays in
// each fixture's RUN-FACTS.txt rather than being asserted here. The dynamic
// Database.query form stays accepted at compile time; its runtime rows are
// the soql consumer's.
func TestInlineCurrencyLiteralIsRejectedAtCompile(t *testing.T) {
	inline := `public class Probe { public void run() { List<Account> rows = [SELECT Id FROM Account WHERE AnnualRevenue < USD-500]; } }`
	for version := 50; version <= 68; version++ {
		api := strconv.Itoa(version) + ".0"
		result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": inline}, api)
		if !result.HasErrors() {
			t.Fatalf("inline ISO currency literal accepted at API %s: %#v", api, result.Diagnostics)
		}
	}
}

func TestInlinePlainNegativeNumberStaysAccepted(t *testing.T) {
	source := `public class Probe { public void run() { List<Account> rows = [SELECT Id FROM Account WHERE AnnualRevenue < -500]; } }`
	result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": source}, "62.0")
	if result.HasErrors() {
		t.Fatalf("plain negative number control was rejected: %#v", result.Diagnostics)
	}
}

func TestDynamicCurrencyQueryStringStaysAccepted(t *testing.T) {
	source := `public class Probe { public void run() { List<Account> rows = Database.query('SELECT Id FROM Account WHERE AnnualRevenue < USD-500'); } }`
	result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": source}, "62.0")
	for _, diag := range result.Diagnostics {
		if diag.Code == "GLADESEMA_QUERY_CONTRACT" && strings.Contains(diag.Message, "Unexpected token") {
			t.Fatalf("dynamic query string wrongly rejected at compile: %#v", result.Diagnostics)
		}
	}
	if result.HasErrors() {
		t.Fatalf("dynamic query string was rejected: %#v", result.Diagnostics)
	}
}
