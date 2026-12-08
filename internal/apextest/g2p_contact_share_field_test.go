package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
)

func checkContactShareFieldDeploy(t *testing.T, family, sharing string) {
	t.Helper()
	fixture := filepath.Join("testdata", "conformance", family)
	raw, err := os.ReadFile(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	rows := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(rows) != 58 || rows[0] != "source_api\tmethod\tobservation" {
		t.Fatal("incomplete field deployment observations")
	}
	for n, row := range rows[1:] {
		col := strings.Split(row, "\t")
		if len(col) != 3 || col[0] != fmt.Sprintf("%d.0", 50+n/3) || col[1] != []string{"Control", "Assign", "Constructor"}[n%3] {
			t.Fatalf("invalid deployment row %d", n+2)
		}
		t.Run(col[0]+"/"+col[1], func(t *testing.T) {
			src, err := os.ReadFile(filepath.Join(fixture, col[1]+".cls"))
			if err != nil {
				t.Fatal(err)
			}
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, col[0]))
			meta := filepath.Join(root, "force-app/main/default")
			writeFile(t, filepath.Join(meta, "classes/ShareFieldProbe.cls"), string(src))
			writeFile(t, filepath.Join(meta, "classes/ShareFieldProbe.cls-meta.xml"), "<ApexClass><apiVersion>"+col[0]+"</apiVersion></ApexClass>")
			for name, mode := range map[string]string{"Contact": sharing, "Account": "Private"} {
				if mode == "" {
					continue
				}
				writeFile(t, filepath.Join(meta, "objects", name, name+".object-meta.xml"), "<CustomObject><sharingModel>"+mode+"</sharingModel><externalSharingModel>"+mode+"</externalSharingModel></CustomObject>")
			}
			index := loadTestIndex(t, root)
			if index.HasErrors() {
				t.Fatal(index.Diagnostics)
			}
			analysis := sema.Analyze(index)
			got := "compiled"
			if analysis.HasErrors() {
				var errors []string
				for _, d := range analysis.Diagnostics {
					if d.Severity != "error" {
						continue
					}
					msg := d.NativeMessage
					if msg == "" {
						msg = d.Message
					}
					errors = append(errors, msg)
				}
				got = strings.Join(errors, "\n")
			}
			if got != col[2] {
				t.Fatalf("native %q, Glade %q", col[2], got)
			}
		})
	}
}
