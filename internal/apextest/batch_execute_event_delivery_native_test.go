package apextest

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
)

// Replay delivery and compile controls at each API and publish behavior,
// and compare subscriber effects with the captured batch_event_async rows.
func TestBatchExecuteEventDeliveryNativeConformance(t *testing.T) {
	t.Run("SubscriberEffects", func(t *testing.T) {
		const family, class, methods = "batch_event_async", "BeProbeTest", 80
		// Explicit CDC delivery during execute changes the Queueable principal at 59.0.
		runObservationClassFamilyWithOptions(t, family, class, methods,
			Options{SelectedMethod: "b_execute_cdc_queue_dlv"}, "58.0", "59.0")
		// At 61.0 the PublishAfterCommit subscriber denies ungranted USER_MODE writes.
		runObservationClassFamilyWithOptions(t, family, class, methods,
			Options{SelectedMethod: "b_execute_pe_none"}, "61.0")
	})
	dir := filepath.Join("testdata", "conformance", "batch_execute_event_delivery")
	raw, err := os.ReadFile(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if lines[0] != "api\tpublishBehavior\tcase\troute\ttestUserType\timmediate\tbeforeStop\tafterStop\tafterDeliver\tdto\tfirstVisible\tcompileDiagnostic" {
		t.Fatal("invalid native delivery table header")
	}
	apis := batchProbeAPIs()
	if len(lines) != 1+len(apis)*2*6 {
		t.Fatalf("incomplete native matrix: %d rows", len(lines)-1)
	}
	rows := map[string]map[string][]string{}
	for _, line := range lines[1:] {
		cells := strings.Split(line, "\t")
		if len(cells) != 12 {
			t.Fatal("invalid native delivery row")
		}
		api, behavior, method := cells[0], cells[1], cells[2]
		if behavior != "PublishImmediately" && behavior != "PublishAfterCommit" {
			t.Fatalf("invalid publish behavior %q", behavior)
		}
		if !slices.Contains(apis, api) {
			t.Fatalf("invalid source API %q", api)
		}
		key := api + "/" + behavior
		if rows[key] == nil {
			rows[key] = map[string][]string{}
		}
		if rows[key][method] != nil {
			t.Fatalf("%s duplicate row for %s", key, method)
		}
		rows[key][method] = cells
	}
	modes := map[string]string{
		"batchExecute":     "batch",
		"directDelivery":   "directEarly",
		"directPublish":    "direct",
		"directSubscriber": "handler",
		"noPublication":    "none",
	}
	for _, api := range apis {
		for _, behavior := range []string{"PublishImmediately", "PublishAfterCommit"} {
			t.Run(api+"/"+behavior, func(t *testing.T) {
				expected := rows[api+"/"+behavior]
				if len(expected) != 6 || expected["accountQueryLocator"] == nil {
					t.Fatal("incomplete native delivery cases")
				}
				root := t.TempDir()
				if err := os.CopyFS(root, os.DirFS(filepath.Join(dir, "project"))); err != nil {
					t.Fatal(err)
				}
				components := filepath.Join(root, "force-app", "main", "default")
				metadata, err := filepath.Glob(filepath.Join(components, "*", "*-meta.xml"))
				if err != nil || len(metadata) != 4 {
					t.Fatalf("expected three class headers and a trigger header, got %v: %v", metadata, err)
				}
				for _, path := range append(metadata, filepath.Join(root, "sfdx-project.json")) {
					replaceDeliveryFixtureText(t, path, "68.0", api)
				}
				replaceDeliveryFixtureText(t, filepath.Join(components, "objects", "ProbeEvent__e", "ProbeEvent__e.object-meta.xml"), "PublishAfterCommit", behavior)

				// Deploying the locator with Batchable<Account> is the rejected arm.
				rejected := expected["accountQueryLocator"]
				batch := filepath.Join(root, "force-app/main/default/classes/ProbePublishBatch.cls")
				source, err := os.ReadFile(batch)
				if err != nil {
					t.Fatal(err)
				}
				replaceDeliveryFixtureText(t, batch, "Database.Batchable<SObject>", "Database.Batchable<Account>")
				index := loadTestIndex(t, root)
				if index.HasErrors() {
					t.Fatalf("could not parse rejected declaration: %v", index.Diagnostics)
				}
				analysis := sema.Analyze(index)
				var diagnostics []string
				for _, item := range analysis.Diagnostics {
					if item.Severity == diagnostic.Error {
						message := item.NativeMessage
						if message == "" {
							message = item.Message
						}
						diagnostics = append(diagnostics, message)
					}
				}
				if rejected[3] != "metadata deployment" || !slices.Equal(diagnostics, []string{rejected[11]}) {
					t.Errorf("accountQueryLocator native=%q; Glade=%v", rejected[11], diagnostics)
				}

				writeFile(t, batch, string(source))
				result := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"ProbeDeliveryTest"}, NoDiskCache: true, Parallelism: 1})
				if len(result.Suites) != 1 || len(result.Suites[0].Cases) != 5 {
					t.Fatalf("expected five named test results: %+v", result.Summary())
				}
				for _, observed := range result.Suites[0].Cases {
					t.Run(observed.MethodName, func(t *testing.T) {
						want := expected[observed.MethodName]
						mode, known := modes[observed.MethodName]
						delete(expected, observed.MethodName)
						if !known || want == nil || want[3] != "named @IsTest" || observed.Problem == nil || observed.Problem.Type != "System.AssertException" {
							t.Fatalf("missing native row or assertion: %+v", observed.Problem)
						}
						raw, ok := strings.CutPrefix(observed.Problem.Message, "Assertion Failed: PROBEROW|")
						actual := strings.Split(raw, "|")
						if !ok || len(actual) != 7 || actual[0] != mode {
							t.Fatalf("invalid observation %q", observed.Problem.Message)
						}
						first := "never"
						for i, phase := range []string{"immediate", "earlyDeliver", "stopTest", "finalDeliver"} {
							if actual[i+2] != "absent" {
								first = phase
								break
							}
						}
						if !slices.Equal(append(actual[1:], first), want[4:11]) {
							t.Fatalf("native=%v; Glade=%v", want[4:11], append(actual[1:], first))
						}
					})
				}
			})
		}
	}
}

func replaceDeliveryFixtureText(t *testing.T, path, old, replacement string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(data), old) != 1 {
		t.Fatalf("%s: expected one %q", filepath.Base(path), old)
	}
	writeFile(t, path, strings.Replace(string(data), old, replacement, 1))
}
