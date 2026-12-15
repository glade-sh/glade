package apextest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"text/template"
)

func TestContactParentManualReadOrgConformance(t *testing.T) {
	const family = "testdata/conformance/contact_parent_manual_read"
	cases := readReleaseGateTSV(t, filepath.Join(family, "cases.tsv"), "contact_model,api,route")
	rows := readReleaseGateTSV(t, filepath.Join(family, "org.tsv"), "contact_model,api,state,accounts,contacts,control,user_record_access")
	if len(cases) != 6 {
		t.Fatal("incomplete Contact visibility capture")
	}
	captured := make(map[[2]string]bool)
	for _, c := range cases {
		captured[[2]string{c[0], c[1]}] = true
	}
	snapshots := make(map[[3]string]string)
	for _, row := range rows {
		pair := [2]string{row[0], row[1]}
		if !captured[pair] {
			cases = append(cases, []string{row[0], row[1], "ProbeVisibilityTest.observe"})
			captured[pair] = true
		}
		key := [3]string{row[0], row[1], row[2]}
		if _, exists := snapshots[key]; exists {
			t.Fatalf("duplicate observation %v", key)
		}
		snapshots[key] = fmt.Sprintf("accounts=%s;contacts=%s;controls=%s;access=%s", row[3], row[4], row[5], row[6])
	}

	if len(rows) != 2*len(cases) {
		t.Fatal("incomplete Contact visibility capture")
	}

	service := readTestFile(t, filepath.Join(family, "ProbeVisibility.cls"))
	probe, err := template.ParseFiles(filepath.Join(family, "ProbeVisibilityTest.cls.tmpl"))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		model, api := c[0], c[1]
		t.Run(model+"/"+api, func(t *testing.T) {
			if c[2] != "ProbeVisibilityTest.observe" {
				t.Fatalf("unexpected Apex route %s", c[2])
			}
			var source strings.Builder
			if err := probe.Execute(&source, struct{ Private bool }{model == "Private"}); err != nil {
				t.Fatal(err)
			}
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
			dir := filepath.Join(root, "force-app/main/default")
			const namespace = `xmlns="http://soap.sforce.com/2006/04/metadata"`
			for _, object := range []string{"Account", "Case", "Opportunity", "Contact"} {
				sharing := "Private"
				if object == "Contact" {
					sharing = model
				}
				writeFile(t, filepath.Join(dir, "objects", object, object+".object-meta.xml"),
					fmt.Sprintf("<CustomObject %s><sharingModel>%s</sharingModel><externalSharingModel>%s</externalSharingModel></CustomObject>", namespace, sharing, sharing))
			}
			writeFile(t, filepath.Join(dir, "roles/VisSenior.role-meta.xml"), "<Role "+namespace+"><name>VisSenior</name></Role>")
			writeFile(t, filepath.Join(dir, "roles/VisJunior.role-meta.xml"), "<Role "+namespace+"><name>VisJunior</name><parentRole>VisSenior</parentRole></Role>")
			for name, body := range map[string]string{"ProbeVisibility": service, "ProbeVisibilityTest": source.String()} {
				writeFile(t, filepath.Join(dir, "classes", name+".cls"), body)
				writeFile(t, filepath.Join(dir, "classes", name+".cls-meta.xml"),
					fmt.Sprintf("<ApexClass %s><apiVersion>%s</apiVersion><status>Active</status></ApexClass>", namespace, api))
			}
			run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"ProbeVisibilityTest"}, SelectedMethod: "observe", NoDiskCache: true, Parallelism: 1})
			before := snapshots[[3]string{model, api, "before"}]
			after := snapshots[[3]string{model, api, "after"}]
			want := "Assertion Failed: CAP|" + before + "|" + after + "|END"
			if got := firstRunProblem(run); run.Summary().Total != 1 || before == "" || after == "" || got != want {
				t.Fatalf("native  %s\nGlade   %s", want, got)
			}
		})
	}
}
