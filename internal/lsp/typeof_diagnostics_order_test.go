package lsp

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestTypeofDiagnosticsFollowBranchOrder(t *testing.T) {
	const source = `public class TypeofDiagnosticOrder {
	public static List<Task> load() {
		return [SELECT TYPEOF What
			WHEN Opportunity THEN MissingOpportunityField
			WHEN Account THEN MissingAccountField
			END FROM Task];
	}
}
`
	root := t.TempDir()
	path := filepath.Join(root, "TypeofDiagnosticOrder.cls")
	if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	p := project.Project{Root: root, SourceAPIVersion: "67.0", ApexFiles: []string{path}}
	s, err := schema.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	index := typesys.Build(p, s)
	uri := uriFromPath(path)
	params := DidOpenTextDocumentParams{TextDocument: TextDocumentItem{URI: uri, Version: 1, Text: source}}
	want := []string{
		soql.MissingColumnMessage("MissingOpportunityField", "Opportunity"),
		soql.MissingColumnMessage("MissingAccountField", "Account"),
	}

	var first []Diagnostic
	for run := range 20 {
		handler := NewHandler(index)
		notifications := handler.DidOpen(params)
		handler.parser.Close()
		if len(notifications) != 1 || notifications[0].Method != "textDocument/publishDiagnostics" {
			t.Fatalf("run %d: diagnostics notification = %+v", run, notifications)
		}
		payload, ok := notifications[0].Params.(PublishDiagnosticsParams)
		if !ok || payload.URI != uri || len(payload.Diagnostics) != len(want) {
			t.Fatalf("run %d: diagnostics payload = %+v", run, notifications[0].Params)
		}
		for i, item := range payload.Diagnostics {
			if item.Code != "GLADESEMA_QUERY_FIELD" || item.Message != want[i] {
				t.Fatalf("run %d: diagnostic %d = %+v, want %q", run, i, item, want[i])
			}
		}
		if run == 0 {
			first = payload.Diagnostics
		} else if !slices.Equal(payload.Diagnostics, first) {
			t.Fatalf("run %d: diagnostics = %+v, want %+v", run, payload.Diagnostics, first)
		}
	}
}
