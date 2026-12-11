package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNamedInternalUserTransferAccessNative(t *testing.T) {
	const fixture = "testdata/conformance/g2p_ura_transfer"
	file := filepath.Join(fixture, "org.tsv")
	methods, err := os.ReadFile(filepath.Join(fixture, "methods.cls"))
	if err != nil {
		t.Fatal(err)
	}
	legacy, err := os.ReadFile("testdata/conformance/external_user_case_lead_sharing/declared_public_transfer/public-transfer.istest.cls")
	if err != nil {
		t.Fatal(err)
	}
	rows := readNativeTSV(t, file)
	if len(rows) != 19*2*5+4 {
		t.Fatalf("named transfer-access observations = %d, want %d", len(rows), 19*2*5+4)
	}
	for i, row := range rows {
		api, method, edition := row["api"], row["case"], row["edition"]
		t.Run(strings.Join([]string{edition, row["account_model"], row["case_model"], api, method}, "/"), func(t *testing.T) {
			n := "G2UraTests" + strings.TrimSuffix(api, ".0")
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), fmt.Sprintf(`{"edition":%q,"features":["Communities"]}`, edition))
			dir := filepath.Join(root, "force-app/main/default")
			source := strings.ReplaceAll(string(methods), "G2UraTests50", n)
			if method == "runProbe" {
				n = "G2UraOld" + strings.TrimSuffix(api, ".0")
				source = strings.Replace(string(legacy), "class CLASS", "class "+n, 1)
				source = strings.Replace(source, "'ORACLE rows='", "'G2URA rows='", 1)
			}
			writeFile(t, filepath.Join(dir, "classes", n+".cls"), source)
			writeFile(t, filepath.Join(dir, "classes", n+".cls-meta.xml"), `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
			for obj, model := range map[string]string{"Account": row["account_model"], "Case": row["case_model"], "Lead": "ReadWriteTransfer"} {
				writeFile(t, filepath.Join(dir, "objects", obj, obj+".object-meta.xml"), `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><sharingModel>`+model+`</sharingModel><externalSharingModel>Private</externalSharingModel></CustomObject>`)
			}
			idx := loadTestIndex(t, root)
			report := Run(idx, Options{SelectedClasses: []string{n}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
			if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 1 || report.Suites[0].Cases[0].Problem == nil {
				t.Fatalf("missing asserted observation: %+v", report.Summary())
			}
			message := report.Suites[0].Cases[0].Problem.Message
			_, got, ok := strings.Cut(message, "Assertion Failed: G2URA ")
			if !ok || got != row["observation"] {
				t.Errorf("NATIVE %s %s:%d istest %s: Glade=%q native=%q", method, file, i+2, api, message, row["observation"])
			}
		})
	}
}
