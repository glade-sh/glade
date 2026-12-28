package compile

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// TestTemplateExpressionErrorsNativeConformance replays captured single-bundle
// deploys of template expression kinds at APIs 50 to 68. The dQGen, dQInv and
// dQParse rows quote the compiler's own wording inside the expression.
func TestTemplateExpressionErrorsNativeConformance(t *testing.T) {
	requireLWCCompilerToolchain(t)
	body, err := os.ReadFile(filepath.Join("testdata", "conformance", "template_expression_errors", "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimRight(string(body), "\n"), "\n")
	if lines[0] != "bundle\tapi\ttemplate\tstatus\tproblem" || len(lines) != 314 {
		t.Fatalf("invalid native table: %d rows", len(lines))
	}
	rows := make([][5]string, len(lines)-1)
	for i, line := range lines[1:] {
		fields := strings.Split(line, "\t")
		if len(fields) != 5 {
			t.Fatalf("invalid native row %q", line)
		}
		var template, problem string
		if err := json.Unmarshal([]byte(fields[2]), &template); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal([]byte(fields[4]), &problem); err != nil {
			t.Fatal(err)
		}
		rows[i] = [5]string{fields[0], fields[1], template, fields[3], problem}
	}
	write := func(root string, row [5]string) {
		name := row[0]
		target := filepath.Join(root, "force-app", "main", "default", "lwc", name, name)
		class := strings.ToUpper(name[:1]) + name[1:]
		writeCompileFixtureFile(t, target+".js", "import { LightningElement } from 'lwc';\nexport default class "+class+" extends LightningElement {\n    a = 'a';\n    b = 'b';\n    flag = true;\n    fmt(s) { return s; }\n}\n")
		writeCompileFixtureFile(t, target+".html", row[2]+"\n")
		writeCompileFixtureFile(t, target+".js-meta.xml", `<?xml version="1.0" encoding="UTF-8"?><LightningComponentBundle xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+row[1]+`</apiVersion><isExposed>false</isExposed></LightningComponentBundle>`)
	}
	results := compileConformanceBatch(t, "68.0", len(rows), func(root string, index int) { write(root, rows[index]) })
	// Salesforce deployed each row alone. One row of each version and
	// diagnostic code is compiled alone too and answers as it did in the batch.
	compiled := map[string]bool{}
	code := regexp.MustCompile(`LWC[0-9]+: [^.{]*`)
	for index, row := range rows {
		key := row[1] + " " + row[3] + " " + code.FindString(row[4])
		if compiled[key] {
			continue
		}
		compiled[key] = true
		alone := compileConformanceBatch(t, "68.0", 1, func(root string, _ int) { write(root, row) })[0]
		batch := results[index]
		if (alone.Err == nil) != (batch.Err == nil) || !slices.Equal(alone.DeploymentDiagnostics, batch.DeploymentDiagnostics) {
			t.Errorf("%s/%s alone %q; in the batch %q", row[0], row[1], alone.DeploymentDiagnostics, batch.DeploymentDiagnostics)
		}
	}
	for index, row := range rows {
		result := results[index]
		t.Run(fmt.Sprintf("%s/%s", row[0], row[1]), func(t *testing.T) {
			text := errText(result.Err, result.Diagnostics) + "\n" + strings.Join(result.ReportedDiagnostics, "\n")
			switch {
			case row[3] == "Succeeded":
				if result.Err != nil || len(result.Diagnostics) != 0 {
					t.Fatalf("native deploys; local %s", text)
				}
			case result.Err == nil || len(result.DeploymentDiagnostics) == 0 || result.DeploymentDiagnostics[0] != row[4]:
				t.Fatalf("native %q; local %q (%s)", row[4], result.DeploymentDiagnostics, text)
			}
		})
	}
}
