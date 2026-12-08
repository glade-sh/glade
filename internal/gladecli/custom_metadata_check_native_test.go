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
		var out, stderr bytes.Buffer
		code := Run(context.Background(), []string{"check", "--project", root, "--json", "--no-progress", "--no-cache"}, &out, &stderr)
		var report diagnostic.Report
		if err := json.Unmarshal(out.Bytes(), &report); err != nil {
			t.Fatalf("decode check report: %v\n%s\n%s", err, out.String(), stderr.String())
		}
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

			check := func() (int, diagnostic.Report) {
				t.Helper()
				var out, stderr bytes.Buffer
				code := Run(context.Background(), []string{"check", "--project", root, "--json", "--no-progress", "--no-cache"}, &out, &stderr)
				var report diagnostic.Report
				if err := json.Unmarshal(out.Bytes(), &report); err != nil {
					t.Fatalf("decode check report: %v\n%s\n%s", err, out.String(), stderr.String())
				}
				return code, report
			}

			if code, report := check(); code != 0 {
				t.Errorf("installed package record should pass, Glade exit=%d diagnostics=%+v", code, report.Diagnostics)
			}

			const missing = source + "/absent__Ns113bFlag.LocalSeed.md-meta.xml"
			writeTestFile(t, filepath.Join(root, missing), metadata)
			code, report := check()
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
