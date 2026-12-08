package gladecli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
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

// The custom_metadata_namespace R022 captures at API 62.0 and 67.0
// include a subscriber record on a type supplied by the installed package.
func TestInstalledCustomMetadataTypeNativeConformance(t *testing.T) {
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			writeTestFile(t, filepath.Join(root, "glade.yml"), "project:\n  externalNamespaces: [gladens001]\n")
			const source = "force-app/main/default/customMetadata"
			const metadata = `<CustomMetadata xmlns="http://soap.sforce.com/2006/04/metadata"><label>LocalSeed</label><protected>false</protected></CustomMetadata>`
			writeTestFile(t, filepath.Join(root, source, "gladens001__Ns113bFlag.LocalSeed.md-meta.xml"), metadata)

			if code, report := checkCustomMetadataProject(t, root); code != 0 {
				t.Errorf("installed package record should pass, Glade exit=%d diagnostics=%+v", code, report.Diagnostics)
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
			if code != 1 || len(errors) != 1 || errors[0].Code != "GLADEPROJECT002" || errors[0].Message != message || filepath.ToSlash(errors[0].File) != missing {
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
