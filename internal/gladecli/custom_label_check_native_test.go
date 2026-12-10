package gladecli

import (
	"bytes"
	"context"
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
)

// NATIVE one "Required field is missing: shortDescription" error per master label without it
// custom_label_missing_short_description/org.tsv:2-13 deploy 54.0 59.0 62.0 68.0.
func TestMissingCustomLabelDescriptionNativeConformance(t *testing.T) {
	for _, api := range []string{"50.0", "51.0", "52.0", "53.0", "54.0", "55.0", "56.0", "57.0", "58.0", "59.0", "60.0", "61.0", "62.0", "63.0", "64.0", "65.0", "66.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) { testMissingCustomLabelDescriptionNativeConformance(t, api) })
	}
}

func testMissingCustomLabelDescriptionNativeConformance(t *testing.T, api string) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
	const labelPath = "force-app/main/default/labels/CustomLabels.labels-meta.xml"
	const message = "Required field is missing: shortDescription"
	const beginning = `<CustomLabels xmlns="http://soap.sforce.com/2006/04/metadata">
<labels><fullName>FirstLabel</fullName><language>fr</language><protected>false</protected><value>Premier</value><shortDescription>First label</shortDescription></labels>
<labels><fullName>SecondLabel</fullName><language>fr</language><protected>false</protected><value>Deuxième</value>`
	const thirdPresent = `<shortDescription>Second label</shortDescription></labels>
<labels><fullName>ThirdLabel</fullName><language>fr</language><protected>false</protected><value>Troisième</value><shortDescription>Third label</shortDescription>`
	const thirdMissing = `</labels>
<labels><fullName>ThirdLabel</fullName><language>fr</language><protected>false</protected><value>Troisième</value>`
	const ending = `</labels></CustomLabels>`
	for _, tc := range []struct {
		name        string
		description string
		reject      int
	}{
		{name: "missing", description: "</labels>\n<labels><fullName>ThirdLabel</fullName><language>fr</language><protected>false</protected><value>Troisième</value><shortDescription>Third label</shortDescription>", reject: 1},
		{name: "two missing", description: thirdMissing, reject: 2},
		{name: "present", description: thirdPresent},
	} {
		t.Run(tc.name, func(t *testing.T) {
			writeTestFile(t, filepath.Join(root, labelPath), beginning+tc.description+ending)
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
			if tc.reject > 0 {
				bad := len(errors) != tc.reject
				for _, e := range errors {
					bad = bad || e.Message != message || filepath.ToSlash(e.File) != labelPath
				}
				if code != 1 || bad {
					t.Fatalf("native deployment rejected the label with %q, Glade exit=%d diagnostics=%+v", message, code, errors)
				}
			} else if code != 0 || len(errors) != 0 {
				t.Fatalf("label with a description produced Glade exit=%d diagnostics=%+v", code, errors)
			}
		})
	}
}
