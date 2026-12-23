package lsp

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/typesys"
)

// The query compiler stops at the first problem, so of two TYPEOF branches with
// a missing column only the branch written first is reported.
//
// NATIVE soql_query_problem/deploy.tsv SoB21 deploy 50.0, 62.0, 68.0
func TestTypeofDiagnosticsFollowBranchOrder(t *testing.T) {
	const (
		opportunity = "WHEN Opportunity THEN MissingOpportunityField"
		account     = "WHEN Account THEN MissingAccountField"
	)
	for _, test := range []struct {
		name     string
		branches []string
		want     string
	}{
		{"opportunity-first", []string{opportunity, account}, soql.MissingColumnMessage("MissingOpportunityField", "Opportunity")},
		{"account-first", []string{account, opportunity}, soql.MissingColumnMessage("MissingAccountField", "Account")},
		{"only-second-missing", []string{"WHEN Opportunity THEN Name", account}, soql.MissingColumnMessage("MissingAccountField", "Account")},
	} {
		t.Run(test.name, func(t *testing.T) {
			checkTypeofDiagnostic(t, test.branches, test.want)
		})
	}
}

func checkTypeofDiagnostic(t *testing.T, branches []string, want string) {
	source := `public class TypeofDiagnosticOrder {
	public static List<Task> load() {
		return [SELECT TYPEOF What
			` + strings.Join(branches, "\n\t\t\t") + `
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

	var first []Diagnostic
	for run := range 20 {
		handler := NewHandler(index)
		notifications := handler.DidOpen(params)
		handler.parser.Close()
		if len(notifications) != 1 || notifications[0].Method != "textDocument/publishDiagnostics" {
			t.Fatalf("run %d: diagnostics notification = %+v", run, notifications)
		}
		payload, ok := notifications[0].Params.(PublishDiagnosticsParams)
		if !ok || payload.URI != uri || len(payload.Diagnostics) != 1 {
			t.Fatalf("run %d: diagnostics payload = %+v", run, notifications[0].Params)
		}
		if item := payload.Diagnostics[0]; item.Code != "GLADESEMA_QUERY_FIELD" || item.Message != want {
			t.Fatalf("run %d: diagnostic = %+v, want %q", run, item, want)
		}
		if run == 0 {
			first = payload.Diagnostics
		} else if !slices.Equal(payload.Diagnostics, first) {
			t.Fatalf("run %d: diagnostics = %+v, want %+v", run, payload.Diagnostics, first)
		}
	}
}
