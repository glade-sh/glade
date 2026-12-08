package visualforce

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestHistoricalSOQLFieldVisualforceControllerGate(t *testing.T) {
	for _, tt := range []struct {
		field  string
		reject bool
	}{
		{field: "CampaignId", reject: true},
		{field: "Id"},
	} {
		t.Run(tt.field, func(t *testing.T) {
			p := writeControllerPageProject(t, `public class ProbeController {
	public String value { get; set; }
	public void run() { List<MessagingSession> rows = [SELECT `+tt.field+` FROM MessagingSession LIMIT 1]; }
}`)
			writeFile(t, filepath.Join(p.Root, "force-app/main/default/classes/ProbeController.cls-meta.xml"),
				`<ApexClass><apiVersion>60.0</apiVersion><status>Active</status></ApexClass>`)
			p, err := project.Load(p.Root)
			if err != nil {
				t.Fatal(err)
			}
			_, err = LoadProject(p)
			if !tt.reject {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), "Apex class 'ProbeController' does not exist") {
				t.Fatalf("page with rejected controller: got %v", err)
			}
			diags, err := ControllerCompileDiagnostics(p)
			if err != nil {
				t.Fatal(err)
			}
			// The saved-source gate must retain the same field error that
			// Visualforce presents as a formatted query diagnostic.
			objects, err := schema.LoadProject(p)
			if err != nil {
				t.Fatal(err)
			}
			index, artifacts := typesys.BuildWithArtifacts(p, objects)
			saved := sema.HistoricalFieldDiagnostics(index, &artifacts)
			if len(saved) != 1 || saved[0].Code != "GLADESEMA_QUERY_FIELD" || saved[0].Range == nil {
				t.Fatalf("expected one historical saved-source query error, got %v", saved)
			}
			for _, diag := range diags {
				if diag.Code == "GLADESEMA_QUERY_FIELD" && diag.HistoricalQueryField && strings.Contains(diag.Message, "\nERROR at Row:1:Column:") &&
					strings.Contains(diag.Message, "No such column 'CampaignId' on entity 'MessagingSession'") {
					if diag.File != saved[0].File || diag.Range == nil || *diag.Range != *saved[0].Range {
						t.Fatalf("controller and saved-source diagnostics locate different fields: %v and %v", diag, saved[0])
					}
					return
				}
			}
			t.Fatalf("missing formatted query diagnostic: %v", diags)
		})
	}
}
