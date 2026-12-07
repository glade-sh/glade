package sema

import (
	"os"
	"strings"
	"testing"
)

func TestSystemIterableInstanceofMatchesUnqualifiedType(t *testing.T) {
	fixture, err := os.ReadFile("testdata/conformance/iterable-instanceof-diagnostic/neighbor-same-named/DiagProbe.cls")
	if err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{"Iterable", "System.Iterable"} {
		t.Run(target, func(t *testing.T) {
			source := strings.ReplaceAll(string(fixture), "instanceof Iterable<", "instanceof "+target+"<")
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"DiagProbe.cls": source}, "62.0")
			for _, d := range result.Diagnostics {
				if d.Code == "GLADESEMA019" && strings.Contains(d.Message+" "+d.NativeMessage, "always true") {
					return
				}
			}
			t.Fatalf("expected always-true instanceof diagnostic: %v", result.Diagnostics)
		})
	}
}
