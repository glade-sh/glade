package namespaceremap

import (
	"strings"
	"testing"
)

func TestApplyNamespace(t *testing.T) {
	rules := []Rule{{From: "VENDNS", To: "vendnsc"}}
	if got := ApplyNamespace(rules, "VENDNS"); got != "vendnsc" {
		t.Fatalf("ApplyNamespace VENDNS = %q, want vendnsc", got)
	}
	if got := ApplyNamespace(rules, "vendns"); got != "vendnsc" {
		t.Fatalf("ApplyNamespace vendns = %q, want vendnsc", got)
	}
	if got := ApplyNamespace(rules, "other"); got != "other" {
		t.Fatalf("ApplyNamespace other = %q, want other", got)
	}
}

func TestApplyMetadataName(t *testing.T) {
	rules := []Rule{{From: "VENDNS", To: "vendnsc"}}
	cases := map[string]string{
		"VENDNS__Billing__c": "vendnsc__Billing__c",
		"VENDNS.Helper":      "vendnsc.Helper",
		"NUBilling__c":   "NUBilling__c",
		"Other__c":       "Other__c",
	}
	for input, want := range cases {
		if got := ApplyMetadataName(rules, input); got != want {
			t.Fatalf("ApplyMetadataName(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestApplySourceRewritesCodeAndStringTokensOnly(t *testing.T) {
	rules := []Rule{{From: "VENDNS", To: "vendnsc"}}
	src := strings.Join([]string{
		"public class Consumer {",
		"  VENDNS.Helper helper;",
		"  String soql = 'SELECT Id FROM VENDNS__Billing__c WHERE Type = \\'VENDNS.Helper\\'';",
		"  String words = 'VENDNS.Helper VENDNS__Billing__c ANU NUx';",
		"  // VENDNS.Helper VENDNS__Billing__c",
		"  /* VENDNS.Helper VENDNS__Billing__c */",
		"  public void run() { VENDNS.Helper.call(); Integer NUT = 1; }",
		"}",
	}, "\n")

	got := ApplySource(rules, src)
	for _, want := range []string{
		"vendnsc.Helper helper",
		"FROM vendnsc__Billing__c",
		"\\'vendnsc.Helper\\'",
		"'vendnsc.Helper vendnsc__Billing__c ANU NUx'",
		"vendnsc.Helper.call()",
		"Integer NUT = 1",
		"// VENDNS.Helper VENDNS__Billing__c",
		"/* VENDNS.Helper VENDNS__Billing__c */",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("rewritten source missing %q:\n%s", want, got)
		}
	}
}

func TestFingerprintDependsOnRules(t *testing.T) {
	first := Fingerprint([]Rule{{From: "VENDNS", To: "vendnsc"}})
	second := Fingerprint([]Rule{{From: "VENDNS", To: "other"}})
	if first == "" {
		t.Fatal("expected non-empty fingerprint")
	}
	if first == second {
		t.Fatalf("fingerprints should differ: %q", first)
	}
}
