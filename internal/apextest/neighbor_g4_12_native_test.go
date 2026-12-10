package apextest

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestG4NamedUserTransferAccessNativeConformance(t *testing.T) {
	const base = "testdata/conformance/external_user_case_lead_sharing/neighbor-g4-12"
	for _, row := range readNativeTSV(t, filepath.Join(base, "org.tsv")) {
		t.Run(row["api"], func(t *testing.T) {
			root := stageG4SharingProject(t, base, row["api"])
			index := loadTestIndex(t, root)
			class := "G4RoleAccess" + strings.TrimSuffix(row["api"], ".0")
			run := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: "observe", NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
				t.Fatalf("expected asserted observation: %+v", run.Summary())
			}
			_, got, _ := strings.Cut(run.Suites[0].Cases[0].Problem.Message, "G4:")
			if got != row["outcome"] {
				t.Errorf("Glade=%q native=%q", got, row["outcome"])
			}
		})
	}
}

func stageG4SharingProject(t *testing.T, base, api string) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
	// The capture deployed object metadata without a local scratch definition.
	copyTree(t, filepath.Join(base, "force-app"), filepath.Join(root, "force-app"), "67.0")
	if api != "62.0" && api != "67.0" {
		name := "G4RoleAccess" + strings.TrimSuffix(api, ".0")
		classes := filepath.Join("force-app", "main", "default", "classes")
		source := readTestFile(t, filepath.Join(base, classes, "G4RoleAccess62.cls"))
		dst := filepath.Join(root, classes, name+".cls")
		writeFile(t, dst, strings.ReplaceAll(source, "G4RoleAccess62", name))
		writeFile(t, dst+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
	}
	return root
}
