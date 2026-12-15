package apextest

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

func TestBatchLimitC09NativeConformance(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "batch_limit_c09")
	t.Run("template62", func(t *testing.T) {
		runBatchLimitC09NativeRows(t, dir, "execute-template62.tsv", "62",
			map[[3]string]bool{{"68.0", "Batch.execute", "case0"}: true})
	})
	expected := make(map[[3]string]bool)
	for _, api := range batchProbeAPIs() {
		for _, phase := range []string{"Batch.start", "Batch.execute", "Batch.finish"} {
			expected[[3]string{api, phase, "case0"}] = true
		}
		if api != "62.0" { // The original 62.0 capture contains only case0.
			expected[[3]string{api, "Batch.execute", "case1"}] = true
		}
	}
	runBatchLimitC09NativeRows(t, dir, "org.tsv", "", expected)
}

func runBatchLimitC09NativeRows(t *testing.T, dir, table, template string, expected map[[3]string]bool) {
	t.Helper()
	file, err := os.Open(filepath.Join(dir, table))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	reader.LazyQuotes = true
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 1+len(expected) || !reflect.DeepEqual(rows[0], []string{"source_api", "context", "method", "observation"}) {
		t.Fatalf("invalid native rows: %v", err)
	}
	for _, row := range rows[1:] {
		key := [3]string{row[0], row[1], row[2]}
		if !expected[key] {
			t.Fatalf("unexpected or duplicate native row: %v", key)
		}
		delete(expected, key)
		row := row
		t.Run(row[0]+"/"+row[1]+"/"+row[2], func(t *testing.T) {
			api := strings.TrimSuffix(row[0], ".0")
			phase := strings.TrimPrefix(row[1], "Batch.")
			phaseCode := map[string]string{"start": "3", "execute": "4", "finish": "5"}[phase]
			if phaseCode == "" {
				t.Fatal("unknown batch phase")
			}
			root := t.TempDir()
			writeBatchLimitProject(t, dir, root, row[0], phase, phaseCode, template)
			index := loadTestIndex(t, root)
			analysis := sema.Analyze(index)
			if index.HasErrors() || analysis.HasErrors() {
				t.Fatalf("native source diagnostics: %v %v", index.Diagnostics, analysis.Diagnostics)
			}
			run := Run(index, Options{SelectedClasses: []string{"DootGT" + api + "C" + phaseCode + "C09"}, SelectedMethod: row[2], NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("expected selected method: %+v", run.Summary())
			}
			result := run.Suites[0].Cases[0]
			if result.Problem == nil || !strings.HasSuffix(result.Problem.Type, "AssertException") {
				t.Fatalf("missing capture assertion: %+v", result.Problem)
			}
			got, err := parseCaptureObservation(result.Problem.Message, "C09_"+api+"_"+phaseCode+"_"+strings.TrimPrefix(row[2], "case"))
			if err != nil {
				t.Fatal(err)
			}
			id, ok := got["org"].(string)
			if !ok || !regexp.MustCompile(`^00D[A-Za-z0-9]{12}(?:[A-Za-z0-9]{3})?$`).MatchString(id) {
				t.Fatal("invalid organization ID shape")
			}
			delete(got, "org")
			var want map[string]any
			if err := json.Unmarshal([]byte(row[3]), &want); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("native=%v; Glade=%v", want, got)
			}
		})
	}
	if len(expected) != 0 {
		t.Fatalf("missing native rows: %v", expected)
	}
}

func writeBatchLimitProject(t *testing.T, fixture, root, api, phase, phaseCode, template string) {
	t.Helper()
	major := strings.TrimSuffix(api, ".0")
	if template == "" {
		template = "62"
		if api >= "67.0" {
			template = "67"
		}
	}
	source := filepath.Join(fixture, template+"-"+phase)
	entries, err := os.ReadDir(source)
	if err != nil {
		t.Fatal(err)
	}
	oldName := template + "C" + phaseCode + "C09"
	newName := major + "C" + phaseCode + "C09"
	replace := strings.NewReplacer(oldName, newName, "C09_"+template+"_", "C09_"+major+"_", template+".0", api)
	for _, entry := range entries {
		body, err := os.ReadFile(filepath.Join(source, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, filepath.Join(root, "force-app", "main", "default", "classes", replace.Replace(entry.Name())), replace.Replace(string(body)))
	}
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"namespace":"","sourceApiVersion":"`+api+`"}`)
}

// Native scratch controls at source APIs 50.0 and 68.0 observed the callout
// cap in each phase, restoration of the parent's cap, and strict mock behavior.
func TestBatchCalloutWindowNativeConformance(t *testing.T) {
	for _, api := range []string{"50.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"namespace":"","sourceApiVersion":"`+api+`"}`)
			classDir := filepath.Join(root, "force-app", "main", "default", "classes")
			writeClass := func(name, body string) {
				writeFile(t, filepath.Join(classDir, name+".cls"), body)
				writeFile(t, filepath.Join(classDir, name+".cls-meta.xml"), `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
			}
			const batch = `public class %[1]s implements Database.Batchable<Integer>%[2]s {
				Boolean sendRequest;
				public %[1]s(Boolean sendRequest) { this.sendRequest = sendRequest; }
				public Iterable<Integer> start(Database.BatchableContext bc) {
					System.assertEquals(%[3]d, Limits.getLimitCallouts(), 'start callout cap');
					return new List<Integer>{1};
				}
				public void execute(Database.BatchableContext bc, List<Integer> rows) {
					System.assertEquals(%[3]d, Limits.getLimitCallouts(), 'execute callout cap');
					if (sendRequest) {
						HttpRequest req = new HttpRequest();
						req.setEndpoint('https://example.invalid/diagnostic');
						req.setMethod('GET');
						System.assertEquals(200, new Http().send(req).getStatusCode());
					}
				}
				public void finish(Database.BatchableContext bc) {
					System.assertEquals(%[3]d, Limits.getLimitCallouts(), 'finish callout cap');
				}
			}`
			writeClass("PlainBatch", fmt.Sprintf(batch, "PlainBatch", "", 0))
			writeClass("CalloutBatch", fmt.Sprintf(batch, "CalloutBatch", ", Database.AllowsCallouts", 100))
			writeClass("BatchCalloutWindowTest", `@IsTest private class BatchCalloutWindowTest {
				private class Mock implements HttpCalloutMock {
					public HttpResponse respond(HttpRequest req) {
						HttpResponse result = new HttpResponse();
						result.setStatusCode(200);
						return result;
					}
				}
				@IsTest static void plain() {
					Test.startTest();
					Database.executeBatch(new PlainBatch(false));
					Test.stopTest();
					System.assertEquals(100, Limits.getLimitCallouts());
				}
				@IsTest static void disallowed() {
					Test.setMock(HttpCalloutMock.class, new Mock());
					Test.startTest();
					Database.executeBatch(new PlainBatch(true));
					Test.stopTest();
				}
				@IsTest static void allowed() {
					Test.setMock(HttpCalloutMock.class, new Mock());
					Test.startTest();
					Database.executeBatch(new CalloutBatch(true));
					Test.stopTest();
					System.assertEquals(100, Limits.getLimitCallouts());
				}
			}`)
			run := Run(loadTestIndex(t, root), Options{
				SelectedClasses: []string{"BatchCalloutWindowTest"}, NoDiskCache: true, Parallelism: 1, LimitMode: vm.LimitModeStrict,
			})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 3 {
				t.Fatalf("expected three batch callout cases: %+v", run.Summary())
			}
			if run.Summary().Passed != 2 {
				t.Errorf("expected both allowed cases to pass: %+v", run.Summary())
			}
			for _, result := range run.Suites[0].Cases {
				if result.MethodName == "disallowed" {
					if result.Problem == nil || result.Problem.Type != "System.LimitException" ||
						result.Problem.Message != "Too many callouts: 1" {
						t.Errorf("%s: expected native callout limit exception, got %+v", result.MethodName, result.Problem)
					}
				} else if result.Problem != nil {
					t.Errorf("%s: %+v", result.MethodName, result.Problem)
				}
			}
		})
	}
}
