package server

import (
	"os"
	"strings"
	"testing"
)

func TestAnonymousBlockOverloadLexicalPrecedence(t *testing.T) {
	// The class's own pick answers, with or without methods of that name in the
	// block. When it does not fit, Salesforce refuses the call: a Set needs the
	// same element type, so Set<Caller> is no Set<Object>. Salesforce reports the
	// call at column 28 (positions.tsv), Glade the return statement at 21; the
	// column is an open gap and not compared.
	//
	// NATIVE set of a class as an argument ../apextest/testdata/conformance/set_element_classes/org.tsv anonymous 50.0, 62.0, 67.0, 68.0
	captured := func(name string) string {
		t.Helper()
		source, err := os.ReadFile("../apextest/testdata/conformance/set_element_classes/anonymous/" + name + ".apex")
		if err != nil {
			t.Fatal(err)
		}
		return string(source)
	}
	const refused = "Method does not exist or incorrect signature: void pick(Set<Caller>) from the type Caller"
	const fallback = `
String pick(Integer value) { return 'block'; }
class Caller {
    Integer pick(Date value) { return 22; }
    RETURN_TYPE read() { return pick(2); }
}
`
	s := newEmptyCompileResultsServer(t)
	for _, route := range []string{"tooling-rest", "tooling-soap"} {
		t.Run(route, func(t *testing.T) {
			successes := []string{
				captured("lexicalObject"),
				captured("helpersLexicalObject"),
				strings.Replace(fallback, "RETURN_TYPE", "String", 1) + "System.assertEquals('block', new Caller().read());",
			}
			for _, source := range successes {
				got := toolingDeclarationResponse(t, s, route, "67.0", []byte(source))
				if got["compiled"] != "true" || got["success"] != "true" {
					t.Errorf("expected successful dispatch, got %v", got)
				}
			}
			for name, line := range map[string]string{"lexicalCaller": "3", "helpersLexicalCaller": "5"} {
				got := toolingDeclarationResponse(t, s, route, "67.0", []byte(captured(name)))
				if got["compiled"] != "false" || got["compileProblem"] != refused || got["line"] != line {
					t.Errorf("%s: got %v, want %q in line %s", name, got, refused, line)
				}
			}
			source := strings.Replace(fallback, "RETURN_TYPE", "Integer", 1) + "new Caller().read();"
			got := toolingDeclarationResponse(t, s, route, "67.0", []byte(source))
			if got["compiled"] != "false" || !strings.Contains(got["compileProblem"], "String") ||
				!strings.Contains(got["compileProblem"], "Integer") {
				t.Errorf("expected incompatible block return type, got %v", got)
			}
		})
	}
}
