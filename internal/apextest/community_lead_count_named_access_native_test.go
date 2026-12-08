package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCommunityLeadCountAndNamedAccessNative(t *testing.T) {
	const base = "testdata/conformance/g2p_access"
	const path = base + "/org.tsv"
	rows := readNativeTSV(t, path)
	source, err := os.ReadFile(filepath.Join(base, "G2AccessProbe.cls.tmpl"))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 190 {
		t.Fatalf("expected 5 test methods at 19 API versions on 2 Case models, got %d rows", len(rows))
	}
	for _, phase := range []string{"transfer", "case-read-write"} {
		caseModel := "ReadWriteTransfer"
		if phase == "case-read-write" {
			caseModel = "ReadWrite"
		}
		for version := 50; version <= 68; version++ {
			api := fmt.Sprintf("%d.0", version)
			t.Run(phase+"/"+api, func(t *testing.T) {
				root := t.TempDir()
				writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
				copyTreePlain(t, filepath.Join(base, "project-scratch-def.json"), filepath.Join(root, "config/project-scratch-def.json"))
				meta := filepath.Join(root, "force-app/main/default")
				grant := "G2AccessGrant.permissionset-meta.xml"
				copyTreePlain(t, filepath.Join(base, grant), filepath.Join(meta, "permissionsets", grant))
				const namespace = "http://soap.sforce.com/2006/04/metadata"
				for object, model := range map[string]string{"Case": caseModel, "Lead": "ReadWriteTransfer"} {
					writeFile(t, filepath.Join(meta, "objects", object, object+".object-meta.xml"), fmt.Sprintf(`<CustomObject xmlns=%q><sharingModel>%s</sharingModel></CustomObject>`, namespace, model))
				}
				class := fmt.Sprintf("G2AccessProbe%d", version)
				writeFile(t, filepath.Join(meta, "classes", class+".cls"), strings.Replace(string(source), "class G2AccessProbe {", "class "+class+" {", 1))
				writeFile(t, filepath.Join(meta, "classes", class+".cls-meta.xml"), fmt.Sprintf(`<ApexClass xmlns=%q><apiVersion>%s</apiVersion><status>Active</status></ApexClass>`, namespace, api))
				run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{class}, NoDiskCache: true, Parallelism: 1})
				if len(run.Suites) != 1 {
					t.Fatalf("expected test class %s, got %+v", class, run.Summary())
				}
				native := map[string]string{}
				rejected := false
				for i, row := range rows {
					if row["api"] != api || row["model"] != phase {
						continue
					}
					method := row["method"]
					citation := fmt.Sprintf("NATIVE %s internal/apextest/%s:%d istest %s", row["outcome"], path, i+2, api)
					t.Log(citation)
					if _, duplicate := native[method]; duplicate {
						t.Fatal("duplicate method", citation)
					}
					native[method] = citation
					if row["compiled"] == "false" {
						rejected = true
						matched := false
						for _, c := range run.Suites[0].Cases {
							if c.Problem != nil && c.Problem.Type == "CompileError" && strings.Contains(c.Problem.Message, row["outcome"]) {
								matched = true
							}
						}
						if !matched {
							t.Errorf("%s: Glade did not return the native compile diagnostic", citation)
						}
						continue
					}
					matched := false
					for _, c := range run.Suites[0].Cases {
						if c.MethodName != method {
							continue
						}
						matched = true
						want := "Assertion Failed: G2ACCESS|" + row["outcome"]
						if c.Problem == nil || c.Problem.Message != want {
							t.Errorf("%s %s: Glade=%+v, want %q", method, citation, c.Problem, want)
						}
					}
					if !matched {
						t.Errorf("%s: Glade did not execute %s", citation, method)
					}
				}
				if len(native) != 5 || (!rejected && len(run.Suites[0].Cases) != 5) {
					t.Errorf("native method count=%d Glade method count=%d", len(native), len(run.Suites[0].Cases))
				}
			})
		}
	}
}
