package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var nativeCaseRecordID = regexp.MustCompile(`\b500[0-9A-Za-z]{12}(?:[0-9A-Za-z]{3})?\b`)

func TestG2CaseUpdateAccess(t *testing.T) {
	const base = "testdata/conformance/g2p_case_update"
	rows := readNativeTSV(t, filepath.Join(base, "org.tsv"))
	if len(rows) != 19*3 {
		t.Fatalf("native rows = %d, want 57", len(rows))
	}
	source, err := os.ReadFile(filepath.Join(base, "CaseUpdateCheck.cls"))
	if err != nil {
		t.Fatal(err)
	}
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			defaults := filepath.Join(root, "force-app/main/default")
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			copyTree(t, filepath.Join(base, "objects"), filepath.Join(defaults, "objects"), api)
			copyTree(t, "testdata/conformance/community_case_dml/project-scratch-def.json", filepath.Join(root, "config/project-scratch-def.json"), api)
			name := fmt.Sprintf("G2CaseUpdate%d", version)
			classPath := filepath.Join(defaults, "classes", name+".cls")
			writeFile(t, classPath, strings.Replace(string(source), "class CaseUpdateCheck", "class "+name, 1))
			writeFile(t, classPath+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
			index := loadTestIndex(t, root)
			observations := map[string]string{}
			run := Run(index, Options{SelectedClasses: []string{name}, NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 {
				t.Fatalf("unexpected test run %+v", run.Summary())
			}
			for _, c := range run.Suites[0].Cases {
				if c.Problem == nil {
					t.Fatalf("%s passed without the observation", c.Name)
				}
				observations[c.MethodName] = strings.TrimPrefix(c.Problem.Message, "Assertion Failed: GATE407 ")
			}
			count := 0
			for i, row := range rows {
				if row["api"] != api {
					continue
				}
				count++
				if row["route"] != "istest" {
					t.Fatalf("unhandled route %q", row["route"])
				}
				got, ok := observations[row["case"]]
				got = nativeCaseRecordID.ReplaceAllString(got, "<case>")
				if !ok || got != row["outcome"] {
					t.Errorf("NATIVE explicit user-mode Case update %s/org.tsv:%d %s %s: Glade=%q, native=%q", base, i+2, row["route"], api, got, row["outcome"])
				}
			}
			if count != 3 {
				t.Fatalf("expected three native user profiles; got %d", count)
			}
		})
	}
}
