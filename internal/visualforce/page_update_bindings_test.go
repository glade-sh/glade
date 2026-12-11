package visualforce

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The unbound value uses the expression-update receipt. The sibling bindings
// and the page reference exercise the binding precedence of the same output.
func TestPageUpdateOutputBindingScope(t *testing.T) {
	for _, tc := range []struct {
		name, markup string
		rejected     bool
	}{
		{"unbound", "<apex:outputText value=\"{!NonexistentVFProperty}\"/>", true},
		{"bound", "<apex:variable var=\"localName\" value=\"text\"/><apex:outputPanel><apex:outputText value=\"{!localName}\"/></apex:outputPanel>", false},
		{"repeat index", `<apex:repeat value='{!["x"="one"]}' var="row" indexVar="ordinal"><apex:outputText value="{!ordinal}"/></apex:repeat>`, false},
		{"page", "<apex:outputText value=\"{!currentPage}\"/>", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			file := filepath.Join(t.TempDir(), "Bound.page")
			if err := os.WriteFile(file, []byte("<apex:page>"+tc.markup+"</apex:page>"), 0600); err != nil {
				t.Fatal(err)
			}
			page, err := parsePageFile(file, "65.0")
			if tc.rejected && (err == nil || !strings.Contains(err.Error(), "Unknown property 'NonexistentVFProperty' referenced in Bound")) {
				t.Fatalf("API %s: rejection = %v", page.APIVersion, err)
			}
			if !tc.rejected && err != nil {
				t.Fatal(err)
			}
		})
	}
}
