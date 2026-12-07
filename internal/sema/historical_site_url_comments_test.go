package sema

import (
	"os"
	"strings"
	"testing"
)

func TestHistoricalSiteURLIgnoresComments(t *testing.T) {
	data, err := os.ReadFile("testdata/site_url_historical/source/HistProbe.cls")
	if err != nil {
		t.Fatal(err)
	}
	source := strings.Replace(string(data), "getCurrentSiteUrl();", "getCurrentSiteUrl(); /* unchanged */", 1)
	if source == string(data) {
		t.Fatal("fixture did not contain the historical Site URL call")
	}
	for _, api := range []string{"29.0", "30.0"} {
		t.Run(api, func(t *testing.T) {
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"HistProbe.cls": source}, api)
			if got, want := result.HasErrors(), api == "30.0"; got != want {
				t.Fatalf("rejected = %t, want %t: %v", got, want, result.Diagnostics)
			}
		})
	}
}
