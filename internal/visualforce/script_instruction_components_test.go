package visualforce

import (
	"strings"
	"testing"
)

// docs/native-evidence/visualforce-api-floor/org.tsv has the text/plain script
// control at APIs 59 and 67. The facet disappears, HTML remains literal, and
// outputText is evaluated. Exercise both XML spellings of the empty component.
func TestScriptProcessingInstructionComponentBoundaries(t *testing.T) {
	const prefix = "BEFORE <?probe > <apex:facet name=\"fake\"/> ?> BETWEEN <?simple > <b>plain</b> "
	const suffix = " ?> AFTER"
	const want = "<script type=\"text/plain\">BEFORE <?probe > ?> BETWEEN <?simple > <b>plain</b>INSIDE ?> AFTER</script>"
	for _, tc := range []struct{ name, component string }{
		{"self closing", "<apex:outputText value=\"INSIDE\"/>"},
		{"paired", "<apex:outputText value=\"INSIDE\"></apex:outputText>"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := "<apex:page><script type=\"text/plain\">" + prefix + tc.component + suffix +
				"</script><apex:outputText value=\"MARK\"/></apex:page>"
			tree, err := ParseMarkupTree(source)
			if err != nil {
				t.Fatal(err)
			}
			html, err := RenderMarkupTree(tree, &RenderContext{})
			if err != nil {
				t.Fatal(err)
			}
			_, tail, found := strings.Cut(html, want)
			if !found || !strings.Contains(tail, "MARK") {
				t.Fatalf("rendered page = %q, want %q followed by MARK", html, want)
			}
		})
	}
}
