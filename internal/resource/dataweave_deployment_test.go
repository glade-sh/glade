package resource

import (
	"os"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

// NATIVE standard/deploy.tsv:2-17 and resource_references/org.tsv.
// Deploy and build the generated symbols without executing any transformation.
func TestDataWeaveResourceDeployment(t *testing.T) {
	const base = "../dataweave/dwgo/testdata/"
	for _, file := range []string{"standard/deploy.tsv", "resource_references/org.tsv"} {
		rows, err := os.ReadFile(base + file)
		if err != nil {
			t.Fatal(err)
		}
		dir, _, _ := strings.Cut(file, "/")
		for _, line := range strings.Split(strings.TrimSpace(string(rows)), "\n")[1:] {
			f := strings.Split(line, "\t")
			if len(f) != 4 || f[2] != "deploy" {
				t.Fatal(line)
			}
			f[3] = strings.ReplaceAll(f[3], `\n`, "\n")
			t.Run(f[0]+"/"+f[1], func(t *testing.T) {
				source, err := os.ReadFile(base + dir + "/" + f[0] + ".txt")
				if err != nil {
					t.Fatal(err)
				}
				p := dataWeaveProject(t, "", "68.0", f[1], string(source))
				org := storage.NewOrgState()
				err = ApplyProject(&org, p)
				idx := typesys.Build(p, schema.Schema{})
				if f[3] == "ok" {
					if err != nil || idx.HasErrors() || len(org.Metadata.DataWeaveResources) != 1 {
						t.Fatalf("valid resource rejected: %v %v", err, idx.Diagnostics)
					}
					return
				}
				if err == nil || !strings.Contains(err.Error(), f[3]) || len(org.Metadata.DataWeaveResources) != 0 {
					t.Errorf("metadata deploy got %v, want %s", err, f[3])
				}
				for _, d := range idx.Diagnostics {
					if d.Severity == diagnostic.Error && d.File == p.DataWeaveFiles[0] && strings.Contains(d.Message, f[3]) {
						return
					}
				}
				t.Errorf("resource check got %v, want %s", idx.Diagnostics, f[3])
			})
		}
	}
}
