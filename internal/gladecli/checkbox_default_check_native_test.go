package gladecli

import (
	"bytes"
	"context"
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
)

func TestCustomCheckboxDefaultNativeConformance(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"53.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	const fieldPath = "force-app/main/default/objects/Account/fields/SetupDefault__c.field-meta.xml"
	const message = "defaultValue for a Checkbox custom field can only been 'true' or 'false'"
	for _, tc := range []struct {
		value     string
		fieldType string
		reject    bool
	}{
		{value: "$Setup.Prefs__c.Flag__c", fieldType: "Checkbox", reject: true},
		{value: "true", fieldType: "Checkbox"},
		{value: "false", fieldType: "Checkbox"},
		{value: "$Setup.Prefs__c.Tone__c", fieldType: "Text"},
	} {
		t.Run(tc.fieldType+"/"+tc.value, func(t *testing.T) {
			writeTestFile(t, filepath.Join(root, fieldPath), `<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>SetupDefault__c</fullName><label>Setup Default</label><defaultValue>`+tc.value+`</defaultValue><type>`+tc.fieldType+`</type></CustomField>`)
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
			if tc.reject {
				if code != 1 || len(errors) != 1 || errors[0].Message != message || filepath.ToSlash(errors[0].File) != fieldPath {
					t.Fatalf("native deployment rejected the default with %q, Glade exit=%d diagnostics=%+v", message, code, errors)
				}
			} else if code != 0 || len(errors) != 0 {
				t.Fatalf("accepted default produced Glade exit=%d diagnostics=%+v", code, errors)
			}
		})
	}
}
