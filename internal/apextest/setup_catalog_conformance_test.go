package apextest

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

func TestSetupCatalogOrgConformance(t *testing.T) {
	root := filepath.Join("testdata", "conformance", "setup_catalog")
	file, err := os.Open(filepath.Join(root, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	reader.LazyQuotes = true
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1+19*2*5 {
		t.Fatalf("native rows = %d, want %d", len(rows)-1, 19*2*5)
	}
	project := t.TempDir()
	copyDiskRuntimeScopeProject(t, root, project)
	validAPIs := map[string]bool{}
	var proofs []string
	for _, api := range nativeAPIs50Through68() {
		validAPIs[api] = true
		proofs = append(proofs, "SetupCatalog"+strings.TrimSuffix(api, ".0")+"Proof")
		if api != "62.0" && api != "67.0" {
			for _, suffix := range []string{"", "Proof"} {
				writeAPIVariantClass(t, filepath.Join(project, "force-app", "main", "default", "classes"), "SetupCatalog62"+suffix, "SetupCatalog"+strings.TrimSuffix(api, ".0")+suffix, api)
			}
		}
	}
	index := loadTestIndex(t, project)
	if analysis := sema.Analyze(index); index.HasErrors() || analysis.HasErrors() {
		t.Fatalf("diagnostics: %v %v", index.Diagnostics, analysis.Diagnostics)
	}
	methods := map[string]string{"PERMISSION": "permission", "EMPTY": "emptyCatalog", "POPULATED": "populatedCatalog", "ORDINARY": "ordinary", "SCAN": "scan"}
	calls := map[string]string{"PERMISSION": "permissionObservation()", "EMPTY": "catalogObservation(false)", "POPULATED": "catalogObservation(true)", "ORDINARY": "ordinaryObservation()", "SCAN": "scanObservation()"}
	run := Run(index, Options{SelectedClasses: proofs, NoDiskCache: true, Parallelism: 1})
	if run.Summary().Total != len(proofs)*len(methods) {
		t.Fatalf("selected observation count: %+v", run.Summary())
	}
	messages := map[string]string{}
	for _, suite := range run.Suites {
		for _, c := range suite.Cases {
			key := c.ClassName + "." + c.MethodName
			if _, ok := messages[key]; ok {
				t.Fatalf("duplicate test result: %s", key)
			}
			if c.Status != "fail" || c.Problem == nil || c.Problem.Type != "System.AssertException" {
				t.Fatalf("%s: expected native observation assertion, got %s %+v", key, c.Status, c.Problem)
			}
			messages[key] = c.Problem.Message
		}
	}
	org := orgFromIndex(index)
	runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
	seen := map[string]bool{}
	for _, row := range rows[1:] {
		if len(row) != 4 || !validAPIs[row[0]] || (row[1] != "anonymous" && row[1] != "isTest") || methods[row[2]] == "" {
			t.Fatalf("invalid native row: %v", row)
		}
		key := strings.Join(row[:3], "/")
		if seen[key] {
			t.Fatalf("duplicate native row %s", key)
		}
		seen[key] = true
		t.Run(key, func(t *testing.T) {
			className := "SetupCatalog" + strings.TrimSuffix(row[0], ".0")
			observation := ""
			marker := "NATIVE_RESULT|" + row[2] + "|"
			if row[1] == "isTest" {
				message := messages[className+"Proof."+methods[row[2]]]
				_, observation, _ = strings.Cut(message, marker)
			} else {
				source := "System.debug('" + marker + "'+JSON.serialize(" + className + "." + calls[row[2]] + "));"
				if analysis := sema.AnalyzeAnonymous(index, source, row[0]); analysis.HasErrors() {
					t.Fatal(analysis.Diagnostics)
				}
				program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: row[0]})
				if err != nil {
					t.Fatal(err)
				}
				result, err := runner.execute(program)
				if err != nil {
					t.Fatal(err)
				}
				for _, line := range result.Debug {
					if strings.HasPrefix(line, marker) {
						observation = strings.TrimPrefix(line, marker)
					}
				}
			}
			var want, got map[string]any
			if json.Unmarshal([]byte(row[3]), &want) != nil || observation == "" || json.Unmarshal([]byte(observation), &got) != nil {
				t.Fatalf("missing native/local JSON: native=%s local=%s", row[3], observation)
			}
			if !reflect.DeepEqual(want, got) {
				t.Fatalf("native=%s local=%s", row[3], observation)
			}
		})
	}
}
