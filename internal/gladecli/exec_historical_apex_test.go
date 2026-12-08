package gladecli

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

func TestRunExecPreservesHistoricalApexSourceVersion(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"53.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	writeTestFile(t, filepath.Join(root, "force-app/main/default/classes/HistoricalExec53.cls"), `public class HistoricalExec53 {
 public static void createRecord() { insert new Contact(LastName='Historical exec'); }
 }`)
	writeTestFile(t, filepath.Join(root, "force-app/main/default/classes/HistoricalExec53.cls-meta.xml"), `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>53.0</apiVersion><status>Active</status></ApexClass>`)
	const source = `HistoricalExec53.createRecord(); List<Contact> rows = [SELECT Id,LastName FROM Contact WITH SECURITY_ENFORCED]; System.assertEquals(1,rows.size()); System.assertEquals('Historical exec',rows[0].LastName);`
	project, index, err := loadProjectIndex(root)
	if err != nil {
		t.Fatal(err)
	}
	prepared, err := apextest.PrepareAnonymousSource(source, typesys.Index{}, project.SourceAPIVersion)
	if err != nil {
		t.Fatal(err)
	}
	defer prepared.Close()
	if prepared.APIVersion != "53.0" {
		t.Fatalf("anonymous version changed to %q", prepared.APIVersion)
	}
	if analysis := sema.AnalyzeAnonymous(index, prepared.Body, prepared.APIVersion); analysis.HasErrors() {
		t.Fatalf("historical anonymous diagnostics: %#v", analysis.Diagnostics)
	}
	program, err := vm.CompileAnonymousWithOptions(prepared.Body, vm.CompileOptions{APIVersion: prepared.APIVersion})
	if err != nil {
		t.Fatal(err)
	}
	if program.APIVersion != "53.0" {
		t.Fatalf("compiled version changed to %q", program.APIVersion)
	}
	// This query form is unavailable at67; a silent source-version upgrade cannot pass.
	var stdout, stderr bytes.Buffer
	if code := Run(context.Background(), []string{"exec", "--project", root, "--json", source}, &stdout, &stderr); code != 0 {
		t.Fatalf("exec code=%d stdout=%s stderr=%s", code, stdout.String(), stderr.String())
	}
	// ResolveSource remains the strict registry used by the LWC compiler.
	if _, err := apexversion.ResolveSource("53.0"); err == nil {
		t.Fatal("checked/LWC version registry was broadened")
	}
}

func TestRunExecPreservesFractionalTriggerAPIVersion(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	triggerPath := filepath.Join(root, "force-app/main/default/triggers/FractionalAPI.trigger")
	writeTestFile(t, triggerPath, `trigger FractionalAPI on Account (before insert) {
		List<Account> rows = [SELECT Id FROM Account WITH SECURITY_ENFORCED];
		Trigger.new[0].Description = 'before insert ran';
	}`)
	writeTestFile(t, triggerPath+"-meta.xml", `<ApexTrigger xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>66.1</apiVersion><status>Active</status></ApexTrigger>`)

	const source = `Account row = new Account(Name='Fractional API');
		insert row;
		Account saved = [SELECT Description FROM Account WHERE Id = :row.Id];
		System.assertEquals('before insert ran', saved.Description);`
	var stdout, stderr bytes.Buffer
	if code := Run(context.Background(), []string{"exec", "--project", root, "--json", source}, &stdout, &stderr); code != 0 {
		t.Fatalf("exec code=%d stdout=%s stderr=%s", code, stdout.String(), stderr.String())
	}
}

// Replay the qualified and FieldControl anonymous rows from string-join-set/org.tsv.
func TestRunExecStringJoinSetNativeConformance(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"57.0","packageDirectories":[{"path":"force-app","default":true}]}`)

	for _, tc := range []struct {
		name   string
		source string
		column int
	}{
		{"System.String", "System.debug(System.String.join(new Set<String>{'b', 'a'}, '-'));", 28},
		{"String", "String joined = String.join(new Set<String>{'b', 'a'}, '-'); System.debug(joined);", 24},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const message = "Method does not exist or incorrect signature: void join(Set<String>, String) from the type String"
			var stdout, stderr bytes.Buffer
			code := Run(context.Background(), []string{"exec", "--project", root, tc.source}, &stdout, &stderr)
			want := fmt.Sprintf("glade: GLADESEMA023: line 1, column %d: %s\n", tc.column, message)
			if code == 0 || stderr.String() != want {
				t.Fatalf("exec exit=%d stderr=%q, want rejection %q", code, stderr.String(), want)
			}
		})
	}
}

func TestRunExecShowsEntityDefinitionNativeSOQLExcerpt(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"62.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	source, err := os.ReadFile("../apextest/testdata/conformance/g2p_entity_models/static-unknown-field.apex")
	if err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(), []string{"exec", "--project", root, string(source)}, &stdout, &stderr)
	// API 62 Developer/omitted static unknown-field observation in org.tsv.
	const want = "glade: 1:35\nSELECT NoSuchSharingControl__c FROM EntityDefinition\n       ^\nERROR at Row:1:Column:8\n" +
		"No such column 'NoSuchSharingControl__c' on entity 'EntityDefinition'. If you are attempting to use a custom field, " +
		"be sure to append the '__c' after the custom field name. Please reference your WSDL or the describe call for the appropriate names.\n"
	if code != 1 || stderr.String() != want {
		t.Fatalf("exec code=%d stdout=%q stderr=%q, want exit 1 and stderr=%q", code, stdout.String(), stderr.String(), want)
	}
}

func TestRunExecRejectsInvalidHistoricalApexVersions(t *testing.T) {
	for _, version := range []string{"69.0", "53.5", "0.0"} {
		t.Run(version, func(t *testing.T) {
			root := t.TempDir()
			t.Chdir(root)
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+version+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			var stdout, stderr bytes.Buffer
			code := Run(context.Background(), []string{"exec", "--project", root, "--json", "System.assert(false,'must not execute');"}, &stdout, &stderr)
			if code == 0 || !strings.Contains(stderr.String(), "unsupported source API version") {
				t.Fatalf("code=%d stdout=%s stderr=%s", code, stdout.String(), stderr.String())
			}
		})
	}
}

func TestRunExecLocatesEntityDefinitionProjection(t *testing.T) {
	const source = "List<EntityDefinition> entities = [SELECT /* MissingColumn__c */ MissingColumn__c FROM EntityDefinition];"
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"62.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(), []string{"exec", "--project", root, source}, &stdout, &stderr)
	want := "glade: 1:66\nSELECT /* MissingColumn__c */ MissingColumn__c FROM EntityDefinition\n" +
		strings.Repeat(" ", 30) + "^\nERROR at Row:1:Column:31\nNo such column 'MissingColumn__c'"
	if code != 1 || !strings.HasPrefix(stderr.String(), want) {
		t.Fatalf("exit=%d stdout=%q stderr=%q, want Apex column 66 and query column 31", code, stdout.String(), stderr.String())
	}
}
