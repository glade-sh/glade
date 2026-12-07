package visualforce

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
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
			for _, diag := range diags {
				if diag.Code == "GLADESEMA_QUERY_FIELD" && diag.HistoricalQueryField && strings.Contains(diag.Message, "\nERROR at Row:1:Column:") &&
					strings.Contains(diag.Message, "No such column 'CampaignId' on entity 'MessagingSession'") {
					return
				}
			}
			t.Fatalf("missing formatted query diagnostic: %v", diags)
		})
	}
}
