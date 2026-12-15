package server

import (
	"strings"
	"testing"
)

func TestAnonymousBlockOverloadLexicalPrecedence(t *testing.T) {
	const lexical = `
class Caller {
    String pick(Set<Object> values) { return 'lexical'; }
    String read() { return pick(new Set<Caller>()); }
}
System.assertEquals('lexical', new Caller().read());
`
	const helpers = `
String pick(Set<String> values) { return 'block String'; }
String pick(Set<Id> values) { return 'block Id'; }
`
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
				lexical,
				helpers + lexical,
				strings.Replace(fallback, "RETURN_TYPE", "String", 1) + "System.assertEquals('block', new Caller().read());",
			}
			for _, source := range successes {
				got := toolingDeclarationResponse(t, s, route, "67.0", []byte(source))
				if got["compiled"] != "true" || got["success"] != "true" {
					t.Errorf("expected successful dispatch, got %v", got)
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
