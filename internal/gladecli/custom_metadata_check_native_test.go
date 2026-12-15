package gladecli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/testutil"
)

func TestMissingCustomMetadataTypeNativeConformance(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"50.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	const source = "force-app/main/default"
	const recordPath = source + "/customMetadata/BatchFlag.Stray.md-meta.xml"
	writeTestFile(t, filepath.Join(root, recordPath), `<CustomMetadata xmlns="http://soap.sforce.com/2006/04/metadata"><label>Stray</label><protected>false</protected></CustomMetadata>`)

	check := func() (int, []diagnostic.Diagnostic) {
		t.Helper()
		code, report := checkCustomMetadataProject(t, root)
		var errors []diagnostic.Diagnostic
		for _, d := range report.Diagnostics {
			if d.Severity == diagnostic.Error {
				errors = append(errors, d)
			}
		}
		return code, errors
	}

	const message = "Custom metadata type BatchFlag__mdt is not available in this organization."
	if code, errors := check(); code != 1 || len(errors) != 1 || errors[0].Message != message || filepath.ToSlash(errors[0].File) != recordPath {
		t.Errorf("native deployment rejected the record with %q, Glade exit=%d diagnostics=%+v", message, code, errors)
	}

	writeTestFile(t, filepath.Join(root, source, "objects", "BatchFlag__mdt", "BatchFlag__mdt.object-meta.xml"), `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>Batch Flag</label><pluralLabel>Batch Flags</pluralLabel><visibility>Public</visibility></CustomObject>`)
	if code, errors := check(); code != 0 || len(errors) != 0 {
		t.Errorf("record with a declared type should pass, Glade exit=%d diagnostics=%+v", code, errors)
	}
}

func TestInstalledCustomMetadataTypeNativeConformance(t *testing.T) {
	for _, api := range testutil.NativeCaptureAPIs() {
		t.Run(api, func(t *testing.T) {
			native := testutil.VersionedTSV(t, "../apextest/testdata/conformance/custom_metadata_namespace/native/anonymous-versioned.tsv", api)
			deployed := map[string]bool{}
			for line := range strings.SplitSeq(native, "\n") {
				row := strings.SplitN(line, "\t", 3)
				if row[0] != "E001" && row[0] != "E002" {
					continue
				}
				var observation struct {
					Deployment struct{ Success *bool } `json:"deployment"`
				}
				if len(row) != 3 || row[1] != "deployment" || json.Unmarshal([]byte(row[2]), &observation) != nil || observation.Deployment.Success == nil {
					t.Fatalf("invalid deployment row %q", row[0])
				}
				if _, exists := deployed[row[0]]; exists {
					t.Fatalf("repeated deployment row %s", row[0])
				}
				deployed[row[0]] = *observation.Deployment.Success
			}
			if len(deployed) != 2 {
				t.Fatal("missing installed and undeclared type deployment rows")
			}
			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			writeTestFile(t, filepath.Join(root, "glade.yml"), "project:\n  externalNamespaces: [gladens001]\n")
			const source = "force-app/main/default/customMetadata"
			const metadata = `<CustomMetadata xmlns="http://soap.sforce.com/2006/04/metadata"><label>LocalSeed</label><protected>false</protected></CustomMetadata>`
			writeTestFile(t, filepath.Join(root, source, "gladens001__Ns113bFlag.LocalSeed.md-meta.xml"), metadata)

			if code, report := checkCustomMetadataProject(t, root); code != 0 || (code == 0) != deployed["E001"] {
				t.Errorf("installed package record exit=%d, native success=%t, diagnostics=%+v", code, deployed["E001"], report.Diagnostics)
			}

			const missing = source + "/absent__Ns113bFlag.LocalSeed.md-meta.xml"
			writeTestFile(t, filepath.Join(root, missing), metadata)
			code, report := checkCustomMetadataProject(t, root)
			var errors []diagnostic.Diagnostic
			for _, d := range report.Diagnostics {
				if d.Severity == diagnostic.Error {
					errors = append(errors, d)
				}
			}
			const message = "Custom metadata type absent__Ns113bFlag__mdt is not available in this organization."
			if code != 1 || (code == 0) != deployed["E002"] || len(errors) != 1 || errors[0].Code != "GLADEPROJECT002" || errors[0].Message != message || filepath.ToSlash(errors[0].File) != missing {
				t.Errorf("only the undeclared package record should fail, Glade exit=%d diagnostics=%+v", code, errors)
			}
		})
	}
}

func checkCustomMetadataProject(t *testing.T, root string) (int, diagnostic.Report) {
	t.Helper()
	var out, stderr bytes.Buffer
	code := Run(context.Background(), []string{"check", "--project", root, "--json", "--no-progress", "--no-cache"}, &out, &stderr)
	var report diagnostic.Report
	if err := json.Unmarshal(out.Bytes(), &report); err != nil {
		t.Fatalf("decode check report: %v\n%s\n%s", err, out.String(), stderr.String())
	}
	return code, report
}

// NATIVE reject unavailable type and accept records on declared types internal/apextest/testdata/conformance/metadata_parent_batch/org.tsv:2 deploy 62.0
// NATIVE reject unavailable type and accept records on declared types internal/apextest/testdata/conformance/metadata_parent_batch/org.tsv:11 deploy 67.0
func TestCheckCustomMetadataRecordWithFieldValue(t *testing.T) {
	const source = "force-app/main/default"
	const record = source + "/customMetadata/Sample.Rec.md-meta.xml"
	const object = source + "/objects/Sample__mdt"
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
			writeTestFile(t, filepath.Join(root, record), `<?xml version="1.0" encoding="UTF-8"?>
<CustomMetadata xmlns="http://soap.sforce.com/2006/04/metadata" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema">
	<label>Rec</label>
	<protected>false</protected>
	<values><field>Label__c</field><value xsi:type="xsd:string">x</value></values>
</CustomMetadata>`)

			code, report := checkCustomMetadataProject(t, root)
			if code != 1 || len(report.Diagnostics) != 1 {
				t.Fatalf("missing type: exit=%d diagnostics=%+v", code, report.Diagnostics)
			}
			got := report.Diagnostics[0]
			const wantMessage = "Custom metadata type Sample__mdt is not available in this organization."
			if got.Severity != diagnostic.Error || got.Code != "GLADEPROJECT002" || got.Message != wantMessage || filepath.ToSlash(got.File) != record {
				t.Errorf("unexpected missing-type diagnostic: %+v", got)
			}

			writeTestFile(t, filepath.Join(root, object, "Sample__mdt.object-meta.xml"), `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>Sample</label><pluralLabel>Samples</pluralLabel><visibility>Public</visibility></CustomObject>`)
			writeTestFile(t, filepath.Join(root, object, "fields", "Label__c.field-meta.xml"), `<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Label__c</fullName><fieldManageability>DeveloperControlled</fieldManageability><label>Label</label><length>80</length><type>Text</type></CustomField>`)
			if code, report := checkCustomMetadataProject(t, root); code != 0 || len(report.Diagnostics) != 0 {
				t.Errorf("declared type: exit=%d diagnostics=%+v", code, report.Diagnostics)
			}
		})
	}
}
