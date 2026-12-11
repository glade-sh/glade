package sema

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

// The g2p-044 Developer capture in g2p_developer_objects/org.tsv records the direct and describe-result
// PrivacyRTBFRequest field token spellings in saved Developer test classes.
func TestPrivacyDescribeTokenSpellings(t *testing.T) {
	for _, form := range []string{
		"PrivacyRTBFRequest.%s.getDescribe()",
		"Schema.SObjectType.PrivacyRTBFRequest.fields.%s",
		"SObjectType.PrivacyRTBFRequest.fields.%s",
		"Schema.PrivacyRTBFRequest.%s",
		"schema.PrivacyRTBFRequest.%s",
	} {
		t.Run(form, func(t *testing.T) {
			root := t.TempDir()
			for _, dir := range []string{"config", "force-app/main/default/classes"} {
				if err := os.MkdirAll(filepath.Join(root, dir), 0755); err != nil {
					t.Fatal(err)
				}
			}
			writeSemaFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
			writeSemaFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer","features":[]}`)
			writeSemaFile(t, filepath.Join(root, "force-app/main/default/classes/PrivacyProbe.cls"),
				"@IsTest private class PrivacyProbe { @IsTest static void probe() {\nObject present = "+
					fmt.Sprintf(form, "PolicyNameId")+";\nObject absent = "+fmt.Sprintf(form, "RecordTypeId")+";\n} }")
			writeSemaFile(t, filepath.Join(root, "force-app/main/default/classes/PrivacyProbe.cls-meta.xml"),
				`<ApexClass><apiVersion>67.0</apiVersion><status>Active</status></ApexClass>`)
			wantErrors := 1
			if strings.HasPrefix(form, "schema.") {
				writeSemaFile(t, filepath.Join(root, "force-app/main/default/classes/Schema.cls"),
					"public class Schema { public static OwnedRequest PrivacyRTBFRequest; public class OwnedRequest { public Id PolicyNameId; public Id RecordTypeId; } }")
				wantErrors = 0
			}
			p, err := project.Load(root)
			if err != nil {
				t.Fatal(err)
			}
			result := Analyze(typesys.Build(p, schema.Schema{}))
			var errors []diagnostic.Diagnostic
			for _, d := range result.Diagnostics {
				if d.Severity == diagnostic.Error {
					errors = append(errors, d)
				}
			}
			if len(errors) != wantErrors {
				t.Fatalf("expected %d errors, got %v", wantErrors, errors)
			}
			if wantErrors == 1 && (errors[0].NativeMessage != "Variable does not exist: RecordTypeId" ||
				errors[0].Range == nil || errors[0].Range.Start.Line != 3) {
				t.Fatalf("expected one missing-field diagnostic on line 3, got %v", errors)
			}
		})
	}
}
