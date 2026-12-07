package vm

import (
	"strings"
	"testing"
)

func TestCanonicalRuntimeTypeNameLookupEquivalence(t *testing.T) {
	check := func(t *testing.T, input, want string, wantOK bool) {
		t.Helper()
		if got := canonicalRuntimeTypeName(input); got != want {
			t.Errorf("canonicalRuntimeTypeName(%q) = %q, want %q", input, got, want)
		}
		if got := isCanonicalRuntimeTypeName(input); got != wantOK {
			t.Errorf("isCanonicalRuntimeTypeName(%q) = %t, want %t", input, got, wantOK)
		}
	}
	compareToScan := func(input string) {
		t.Helper()
		trimmed := strings.TrimSpace(input)
		for _, known := range canonicalRuntimeTypeNames {
			if strings.EqualFold(trimmed, known) {
				check(t, input, known, true)
				return
			}
		}
		check(t, input, trimmed, false)
	}
	variants := strings.NewReplacer("s", "ſ", "k", "K")
	for _, known := range canonicalRuntimeTypeNames {
		for _, r := range known {
			if r >= 0x80 {
				t.Fatalf("non-ASCII catalog name %q", known)
			}
		}
		compareToScan(known)
		compareToScan(strings.ToLower(known))
		compareToScan(strings.ToUpper(known))
		compareToScan("\u00a0\t" + strings.ToLower(known) + "\u2003")
		compareToScan(variants.Replace(strings.ToLower(known)))
		compareToScan(strings.ReplaceAll(known, ".", ". "))
	}
	for _, input := range []string{
		"", "\u2003\t", "\u200bHttp", "System.Http", " Unknown.Type ", "İnstallContext",
		"\xffHttp", strings.Repeat("x", 1024),
	} {
		compareToScan(input)
	}
	t.Run("without catalog scan", func(t *testing.T) {
		// Disable the scan fallback for this sequential test. The fast paths
		// must resolve these spellings using the index built during startup.
		catalog := canonicalRuntimeTypeNames
		canonicalRuntimeTypeNames = nil
		t.Cleanup(func() { canonicalRuntimeTypeNames = catalog })
		for _, tc := range []struct{ input, want string }{
			{"Metadata.CustomMetadata", "Metadata.CustomMetadata"},
			{"messaging.renderemailtemplateerror", "Messaging.RenderEmailTemplateError"},
			{"mEsSAGing.AcTIONrESulT.BuILDer", "Messaging.ActionResult.Builder"},
			{"ViſualEditor.DynamicPicKListRows", "VisualEditor.DynamicPickListRows"},
		} {
			check(t, tc.input, tc.want, true)
		}
	})
}

func BenchmarkCanonicalRuntimeTypeNameLookup(b *testing.B) {
	for _, tc := range []struct {
		name, typeName string
	}{
		{"FirstEntry", "Http"},
		{"FirstEntryMixed", "hTTp"},
		{"KnownQualified", "Messaging.RenderEmailTemplateError"},
		{"MixedQualified", "mEsSAGing.AcTIONrESulT.BuILDer"},
		{"Lowercase", "metadata.custommetadata"},
		{"Unknown", "MyNamespace.OrderProcessor"},
		{"Whitespace", "\u00a0mEtadata.CUsTomMetaData\t"},
		{"UnicodeFold", "ViſualEditor.DynamicPicKListRows"},
	} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				canonicalRuntimeTypeName(tc.typeName)
			}
		})
	}
}
