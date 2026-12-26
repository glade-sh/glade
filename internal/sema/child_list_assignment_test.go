package sema

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

// NATIVE child_list_changes/org.tsv ChgAssignedT
func TestChildListAssignmentUsesResolvedOwner(t *testing.T) {
	for _, test := range []struct{ statement, want string }{
		{"record.Contacts = new List<Contact>();", "Account.Contacts"},
		{"this.record.Contacts = new List<Contact>();", "Account.Contacts"},
		{"other.Opportunities = new List<Opportunity>();", "Account.Opportunities"},
		{"this.Contacts = new List<Contact>();", ""},
		{"record.Contacts.add(new Contact());", ""},
	} {
		t.Run(test.statement, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, "Directory.cls")
			writeSemaFile(t, path, `public class Directory {
				public Account record;
				public List<Contact> Contacts;
				public void updateList(Account other) { `+test.statement+` }
			}`)
			index := typesys.Build(project.Project{Root: root, ApexFiles: []string{path}}, schema.Schema{})
			result := Analyze(index)
			if test.want == "" {
				if result.HasErrors() {
					t.Errorf("valid assignment: %v", result.Diagnostics)
				}
				return
			}
			for _, d := range result.Diagnostics {
				if strings.Contains(d.NativeMessage, "Field is not writeable: "+test.want) {
					return
				}
			}
			t.Errorf("missing read-only diagnostic on %s: %v", test.want, result.Diagnostics)
		})
	}
}
