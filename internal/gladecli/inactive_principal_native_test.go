package gladecli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInactiveRecordAccessPrincipalNative(t *testing.T) {
	const fixture = "../apextest/testdata/conformance/g2p_ura_principals"
	read := func(path string) string {
		data, err := os.ReadFile(filepath.Join(fixture, path))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	rows := readCriteriaTSV(t, filepath.Join(fixture, "org.tsv"))
	if len(rows) != 114 {
		t.Fatalf("native rows = %d, want 114", len(rows))
	}
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			db := filepath.Join(root, "state.sqlite")
			klass := "G2UraPrincipal" + strings.TrimSuffix(api, ".0")
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			dir := filepath.Join(root, "force-app/main/default")
			writeTestFile(t, filepath.Join(dir, "objects/Case/Case.object-meta.xml"), `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><sharingModel>Private</sharingModel><externalSharingModel>Private</externalSharingModel></CustomObject>`)
			writeTestFile(t, filepath.Join(dir, "classes", klass+".cls"), strings.ReplaceAll(read("controller.cls"), "G2UraPrincipal50", klass))
			writeTestFile(t, filepath.Join(dir, "classes", klass+".cls-meta.xml"), `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
			writeTestFile(t, filepath.Join(dir, "pages", klass+".page"), strings.ReplaceAll(read("controller.page"), "G2UraPrincipal50", klass))
			writeTestFile(t, filepath.Join(dir, "pages", klass+".page-meta.xml"), `<ApexPage xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><label>`+klass+`</label></ApexPage>`)
			for _, seed := range []string{"seed-user.apex", "seed-record.apex"} {
				runCriteriaExec(t, root, db, read(seed)+"\nSystem.debug('OBS|seed');")
			}
			snapshot, err := os.ReadFile(db)
			if err != nil {
				t.Fatal(err)
			}
			checked := 0
			for i, row := range rows {
				route, name := row["route"], row["case"]
				if row["api"] != api || route == "istest" {
					continue
				}
				checked++
				t.Run(route+"/"+name, func(t *testing.T) {
					// Each native request started with the same two seed records.
					isolatedDB := filepath.Join(t.TempDir(), "state.sqlite")
					if err := os.WriteFile(isolatedDB, snapshot, 0600); err != nil {
						t.Fatal(err)
					}
					var script string
					switch route {
					case "anonymous":
						src := "inactive.anonymous.apex"
						switch name {
						case "delete-user":
							src = "reject-delete.apex"
						case "delete-overloads":
							src = "delete-controls.apex"
						}
						script = strings.Replace(read(src), "System.assert(false,'G2URA '", "System.debug('OBS|'", 1)
					case "deployed":
						script = "System.debug('OBS|'+new " + klass + "().getObservation());"
					case "visualforce":
						script = "String html=new PageReference('/apex/" + klass + "').getContent().toString(); Integer start=html.indexOf('G2URASTART'); Integer stop=html.indexOf('G2URAEND'); String observed=html.substring(start+10,stop).replaceAll('<[^>]+>',''); System.debug('OBS|'+observed);"
					default:
						t.Fatalf("unexpected host %s", route)
					}
					t.Logf("NATIVE %s internal/apextest/testdata/conformance/g2p_ura_principals/org.tsv:%d %s %s", name, i+2, route, api)
					got := runCriteriaExec(t, root, isolatedDB, script)
					if got != row["observation"] {
						t.Errorf("Glade=%q native=%q", got, row["observation"])
					}
				})
			}
			if checked != 5 {
				t.Fatalf("replayed %d rows at %s, want 5", checked, api)
			}

		})
	}
}
