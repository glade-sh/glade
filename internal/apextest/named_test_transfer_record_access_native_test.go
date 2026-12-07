package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestR3G323NamedTestTransferRecordAccessNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/external_user_case_lead_sharing/declared_public_transfer"
	const class = "DeclaredPublicTransferProbe"
	rows := readNativeTSV(t, filepath.Join(fixture, "org.tsv"))
	if len(rows) != 2 {
		t.Fatalf("expected two API observations, got %d", len(rows))
	}
	body, err := os.ReadFile(filepath.Join(fixture, "public-transfer.istest.cls"))
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		runConformanceAPIVersion(t, row["api"], func(t *testing.T) {
			api := row["api"]
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			dir := filepath.Join(root, "force-app/main/default")
			writeFile(t, filepath.Join(dir, "classes", class+".cls"), strings.Replace(string(body), "CLASS", class, 1))
			writeFile(t, filepath.Join(dir, "classes", class+".cls-meta.xml"), `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
			for _, object := range []string{"Case", "Lead"} {
				file := object + ".object-meta.xml"
				copyTree(t, filepath.Join(fixture, file), filepath.Join(dir, "objects", object, file), api)
			}
			index := loadTestIndex(t, root)
			run := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: "runProbe", NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
				t.Fatalf("expected one asserted observation: %+v", run.Summary())
			}
			message := run.Suites[0].Cases[0].Problem.Message
			_, got, _ := strings.Cut(message, "Assertion Failed: ")
			if got != row["outcome"] {
				t.Errorf("Glade=%q native=%q", message, row["outcome"])
			}
		})
	}
}
