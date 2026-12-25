package vm

import (
	"strings"
	"testing"
)

// foldSpellings mixes ordinary names with spellings that lower case and case
// folding treat differently: U+212A lowers to k, U+0130 to i, U+017F to itself
// although it folds to s.
var foldSpellings = []string{
	"", ".", "a", "A", "Account", "ACCOUNT", "acc_Ount__C", "Thing__mdt", "Thing__MDT", "x__Share", "x__\u017Fhare", "__c", "_c",
	"System.debug", "SYSTEM.Debug", "system.", "sy\u017Ftem.debug", "Schema.SObjectType.Account", "schema.sobjecttype.", "schema.sobjecttype",
	"Outer.Inner.class.getName", "Outer.CLASS.getName", ".class.", "a.class.b.Class.c", "\u212Aelvin", "Str\u0130ng.valueOf", "\xff\xfeName", "Stra\u00DFe__c",
	strings.Repeat("LongName", 12), strings.Repeat("LongName", 13), strings.Repeat("Long\u0130", 30) + ".class.X",
}

func TestFoldHelpersAnswerAsLowerCaseText(t *testing.T) {
	var buf asciiLowerBuffer
	for _, name := range foldSpellings {
		lower := strings.ToLower(name)
		if got := string(buf.lower(name)); got != lower {
			t.Errorf("lower(%q) = %q, want %q", name, got, lower)
		}
		if got := string(appendLower([]byte("Key|"), name)); got != "Key|"+lower {
			t.Errorf("appendLower(%q) = %q", name, got)
		}
		for _, part := range []string{"system.", "schema.sobjecttype.", "a", ""} {
			if got, want := hasLowerPrefix(name, part), strings.HasPrefix(lower, part); got != want {
				t.Errorf("hasLowerPrefix(%q, %q) = %v", name, part, got)
			}
		}
		for _, part := range []string{"__b", "__c", "__e", "__mdt", "__share", ""} {
			if got, want := hasLowerSuffix(name, part), strings.HasSuffix(lower, part); got != want {
				t.Errorf("hasLowerSuffix(%q, %q) = %v", name, part, got)
			}
		}
		if got, want := lastIndexLower(name, ".class."), strings.LastIndex(lower, ".class."); got != want {
			t.Errorf("lastIndexLower(%q) = %d, want %d", name, got, want)
		}
		for _, other := range foldSpellings {
			if got, want := string(buf.lowerDotted(name, other)), lower+"."+strings.ToLower(other); got != want {
				t.Errorf("lowerDotted(%q, %q) = %q", name, other, got)
			}
			if got, want := strings.EqualFold(other, lowerForFold(name)), strings.EqualFold(other, lower); got != want {
				t.Errorf("EqualFold(%q, lowerForFold(%q)) = %v", other, name, got)
			}
		}
	}
}

func TestNameTablesAreAskedWithoutAllocation(t *testing.T) {
	machine := New(nil)
	method := Method{Name: "Billing.Send", ClassName: "Billing"}
	machine.generatedUnsupportedFamilyExplicitMethodError(method, Null, nil)
	lookupGeneratedPlatformTypeNamed("System.HttpRequest")
	key := make([]byte, 0, 256)
	for name, ask := range map[string]func(){
		"built-in static call":  func() { canonicalBuiltinStaticCall("BillingService.SendInvoice") },
		"static call casing":    func() { normalizeStaticCallCasing("BillingService.SendInvoice") },
		"custom object suffix":  func() { isCustomObjectLikeName("Invoice_Line__C") },
		"unsupported platform":  func() { machine.generatedUnsupportedFamilyExplicitMethodError(method, Null, nil) },
		"system field":          func() { isSObjectSystemField("LastModifiedDate") },
		"trigger global":        func() { machine.lookupTriggerGlobal("InvoiceService") },
		"global name":           func() { machine.lookupGlobalName("InvoiceService") },
		"namespace of a type":   func() { namespaceQualifiedTypeEquivalent("System.Invoice", "Invoice") },
		"scalar element type":   func() { scalarTypeCannotContainCollectionAlias("Decimal") },
		"class literal":         func() { machine.callClassLiteralReceiverMember("InvoiceService.Send", nil, nil) },
		"pure static call":      func() { heapPureStaticCall("InvoiceService.Send") },
		"generated type":        func() { lookupGeneratedPlatformTypeNamed("InvoiceService") },
		"generated super types": func() { machine.generatedPlatformTypeDistance("InvoiceService", "Invoice", nil) },
		"method cache key": func() {
			key = machine.appendMethodResolveCacheKey(key[:0], 's', []string{"InvoiceService"}, "SendAll", nil)
		},
	} {
		if n := testing.AllocsPerRun(100, ask); n != 0 {
			t.Errorf("%s: %v allocations for a name in mixed case", name, n)
		}
	}
}
