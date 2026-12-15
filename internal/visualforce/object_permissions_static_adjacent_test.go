package visualforce

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
)

// Native controls: case289_followups/static_vf_controller/org.tsv.
func TestObjectPermissionsStaticAdjacentControllerCompilation(t *testing.T) {
	cases := map[string]string{
		"write":     `ObjectPermissions x=new ObjectPermissions();x.PermissionsViewAllFields=true;`,
		"qualified": `Object f=Schema.SObjectType.ObjectPermissions.fields.PermissionsViewAllFields;`,
	}
	for name, body := range cases {
		for _, api := range []string{"62.0", "67.0", "68.0"} {
			t.Run(name+"/"+api, func(t *testing.T) {
				p := writeControllerPageProject(t, `public class ProbeController { public String value {get;set;} public void observe(){`+body+`} }`)
				writeFile(t, filepath.Join(p.Root, "force-app/main/default/classes/ProbeController.cls-meta.xml"), fmt.Sprintf(`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></ApexClass>`, api))
				writeStaticControllerPageVersions(t, p.Root, api)
				p, err := project.Load(p.Root)
				if err != nil {
					t.Fatal(err)
				}
				compilation := gateLikeCompilation(t, p)
				messages := strings.Join(diagnosticMessages(compilation), "\n")
				if api == "62.0" && !strings.Contains(messages, "Variable does not exist: PermissionsViewAllFields") {
					t.Fatalf("native rejection missing: %s", messages)
				}
				if api != "62.0" && messages != "" {
					t.Fatalf("native compilation accepted: %s", messages)
				}
				for pass := 0; pass < 2; pass++ {
					for _, pages := range [][]string{PageNames(p), PageNamesWithControllerCompilation(p, compilation)} {
						if api == "62.0" && !onlyPlain(pages) {
							t.Fatalf("rejected controller registered pages: %v", pages)
						}
						if api != "62.0" && len(pages) != 2 {
							t.Fatalf("accepted controller pages: %v", pages)
						}
					}
				}
			})
		}
	}
}

func TestObjectPermissionsStaticControllerNativeRows(t *testing.T) {
	path := filepath.Join("..", "apextest", "testdata", "conformance", "case289_followups", "static_vf_controller", "org.tsv")
	table, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	cases := map[string]string{
		"token":     "Schema.SObjectField f=ObjectPermissions.PermissionsViewAllFields;",
		"write":     "ObjectPermissions x=new ObjectPermissions();x.PermissionsViewAllFields=true;",
		"qualified": "Object f=Schema.SObjectType.ObjectPermissions.fields.PermissionsViewAllFields;",
	}
	header, observations, ok := strings.Cut(strings.TrimSpace(string(table)), "\n")
	rows := strings.Split(observations, "\n")
	if !ok || header != "apex_api\tvf_api\tcase\tclass_result\tpage_result" || len(rows) != 39 {
		t.Fatalf("invalid native static controller table, %d observations", len(rows))
	}
	seen := map[string]bool{}
	for _, line := range rows {
		row := strings.Split(line, "\t")
		if len(row) != 5 || cases[row[2]] == "" {
			t.Fatalf("invalid native row %q", line)
		}
		api, vfAPI, name, classResult, pageResult := row[0], row[1], row[2], row[3], row[4]
		key := name + "/" + api
		if seen[key] {
			t.Fatalf("duplicate native row %q", line)
		}
		seen[key] = true
		t.Run(key, func(t *testing.T) {
			p := writeControllerPageProject(t, "public class ProbeController { public String value {get;set;} public void observe(){"+cases[name]+"} }")
			base := filepath.Join(p.Root, "force-app/main/default")
			writeFile(t, filepath.Join(base, "classes", "ProbeController.cls-meta.xml"), fmt.Sprintf(`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></ApexClass>`, api))
			for _, name := range []string{"Probe", "Plain"} {
				writeFile(t, filepath.Join(base, "pages", name+".page-meta.xml"), fmt.Sprintf(`<ApexPage xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><label>%s</label></ApexPage>`, vfAPI, name))
			}
			p, err := project.Load(p.Root)
			if err != nil {
				t.Fatal(err)
			}
			compilation := gateLikeCompilation(t, p)
			messages := strings.Join(diagnosticMessages(compilation), "\n")
			switch classResult {
			case "accepted":
				if messages != "" {
					t.Fatalf("native controller accepted; Glade diagnostics %q", messages)
				}
			case "Variable does not exist: PermissionsViewAllFields":
				if !strings.Contains(messages, classResult) {
					t.Fatalf("native controller diagnostic %q; Glade diagnostics %q", classResult, messages)
				}
			default:
				t.Fatalf("unexpected native controller outcome %q", classResult)
			}
			for _, pages := range [][]string{PageNames(p), PageNamesWithControllerCompilation(p, compilation)} {
				switch pageResult {
				case "accepted":
					if len(pages) != 2 {
						t.Fatalf("native page accepted; Glade registered %v", pages)
					}
				case "Apex class does not exist":
					if !onlyPlain(pages) {
						t.Fatalf("native page rejected; Glade registered %v", pages)
					}
				default:
					t.Fatalf("unexpected native page outcome %q", pageResult)
				}
			}
		})
	}
}
