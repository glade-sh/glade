package server

import "testing"

func TestAnonymousAnonEnumReportsOwnerNameCollision(t *testing.T) {
	const source = `enum Anon { One } System.assertEquals(Anon.One, Anon.valueOf('One'));`
	handler := newEmptyCompileResultsServer(t)
	for _, route := range []string{"tooling-rest", "tooling-soap"} {
		t.Run(route, func(t *testing.T) {
			got := toolingDeclarationResponse(t, handler, route, "67.0", []byte(source))
			if got["compiled"] != "false" || got["compileProblem"] != "Type name already in use: anon" {
				t.Fatalf("Anon enum compile result = %v", got)
			}
		})
	}
}
