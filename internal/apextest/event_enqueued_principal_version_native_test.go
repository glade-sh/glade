package apextest

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

func TestEventEnqueuedPrincipalVersionNativeConformance(t *testing.T) {
	const conformance = "testdata/conformance"
	rows := readNativeTSV(t, filepath.Join(conformance, "batch_event_async/event-enqueued-principal-version/org.tsv"))
	probes := map[string]struct {
		family string
		stages []string
	}{
		"BeProbeTest.b_start_cdc_schedule": {"batch_event_async", []string{"cdc_trigger_1"}},
		"BeProbeTest.d_pe_batch":           {"batch_event_async", []string{"pe_trigger", "pe_batch"}},
		"CdcProbeTest.cdcDeliverEnabled":   {"cdc_async_chain", []string{"cdc_trigger", "cdc_queueable", "cdc_future"}},
		"BeProbeTest.d_pe_future":          {"batch_event_async", []string{"pe_trigger", "pe_future"}},
		"BeProbeTest.d_pe_queue":           {"batch_event_async", []string{"pe_trigger", "pe_queue"}},
		"CdcProbeTest.eventChainDeliver":   {"cdc_async_chain", []string{"event_trigger", "event_queueable", "event_future"}},
	}
	if len(rows) != 49 {
		t.Fatalf("want 49 native rows including boundary controls, got %d", len(rows))
	}

	projects := t.TempDir()
	indexes := make(map[string]typesys.Index)
	for _, row := range rows {
		t.Run(row["api"]+"/"+row["entry"], func(t *testing.T) {
			probe, ok := probes[row["entry"]]
			if !ok {
				t.Fatalf("unexpected native entry %q", row["entry"])
			}
			api := row["api"]
			key := probe.family + "/" + api
			index, ok := indexes[key]
			if !ok {
				root := filepath.Join(projects, key)
				project := filepath.Join(conformance, probe.family, "project")
				copyEventPrincipalProject(t, project, root, api)
				index = loadTestIndex(t, root)
				indexes[key] = index
			}

			class, method, _ := strings.Cut(row["entry"], ".")
			run := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("want one observation, got %+v", run.Summary())
			}
			got := run.Suites[0].Cases[0]
			if got.Status != testreport.StatusFail || got.Problem == nil || got.Problem.Type != "System.AssertException" {
				t.Fatalf("missing principal observation: %+v / %s", got, firstRunProblem(run))
			}
			var native []struct {
				Message string `json:"message"`
			}
			if err := json.Unmarshal([]byte(row["observation_json"]), &native); err != nil || len(native) != 1 {
				t.Fatalf("invalid native observation: %s", row["observation_json"])
			}

			gotStages := eventEnqueuedPrincipalStages(t, got.Problem.Message)
			wantStages := eventEnqueuedPrincipalStages(t, native[0].Message)
			// The saved Apex normalizes User IDs by comparing them with the
			// Automated Process user and a record the test runner inserted.
			for _, stage := range probe.stages {
				type observation struct {
					UserType              string `json:"userType"`
					UserID                string `json:"userId"`
					UserModeInsert        string `json:"userModeInsert"`
					UserModeUpdate        string `json:"userModeUpdate"`
					UserModeInsertAccount string `json:"userModeInsertAccount"`
				}
				var actual, expected observation
				if err := json.Unmarshal(gotStages[stage], &actual); err != nil {
					t.Fatalf("%s Glade observation: %v", stage, err)
				}
				if err := json.Unmarshal(wantStages[stage], &expected); err != nil {
					t.Fatalf("%s native observation: %v", stage, err)
				}
				if actual != expected {
					t.Errorf("%s Glade %+v, native %+v", stage, actual, expected)
				}
			}
		})
	}
}

func eventEnqueuedPrincipalStages(t *testing.T, message string) map[string]json.RawMessage {
	t.Helper()
	value, ok := strings.CutPrefix(message, "Assertion Failed: OBS|")
	var stages map[string]json.RawMessage
	if !ok || json.Unmarshal([]byte(value), &stages) != nil {
		t.Fatalf("invalid principal observation: %s", message)
	}
	return stages
}

func copyEventPrincipalProject(t *testing.T, project, root, api string) {
	t.Helper()
	err := filepath.WalkDir(project, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		// The priority sources deploy a platform event and omit the
		// pre-existing fixture's CDC channel member.
		if strings.HasSuffix(path, ".platformEventChannelMember-meta.xml") {
			return nil
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(project, path)
		if err != nil {
			return err
		}
		version := api
		if rel == "sfdx-project.json" {
			version = nativeRuntimeReplayManifestAPI(api)
		}
		writeFile(t, filepath.Join(root, rel), strings.ReplaceAll(string(body), "62.0", version))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestPlatformEventSubscriberWritesAPI65NativeConformance(t *testing.T) {
	const api = "65.0"
	fixture := filepath.Join("testdata/conformance/automated_process_user_mode")
	capture := filepath.Join(fixture, "api65-subscriber-writes")
	rows := readNativeTSV(t, filepath.Join(capture, "org.tsv"))
	if len(rows) != 2 {
		t.Fatalf("expected named test and live subscriber observations, got %d", len(rows))
	}

	root := t.TempDir()
	copyEventPrincipalProject(t, filepath.Join(fixture, "project"), root, api)
	for _, file := range []string{"PublishLive.cls", "PublishLive.cls-meta.xml"} {
		body, err := os.ReadFile(filepath.Join(capture, file))
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, filepath.Join(root, "force-app/main/default/classes", file), string(body))
	}
	index := loadTestIndex(t, root)
	for _, row := range rows {
		t.Run(row["route"], func(t *testing.T) {
			if row["source_api"] != api {
				t.Fatalf("unexpected source API %q", row["source_api"])
			}
			var got map[string]map[string]string
			switch row["route"] {
			case "isTest":
				run := Run(index, Options{SelectedClasses: []string{"APProbeTest"}, SelectedMethod: "observe", NoDiskCache: true, Parallelism: 1})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
					t.Fatalf("expected one observation, got %+v", run.Summary())
				}
				problem := run.Suites[0].Cases[0].Problem
				if problem == nil || problem.Type != "System.AssertException" {
					t.Fatalf("missing assertion observation: %+v", problem)
				}
				if _, data, ok := strings.Cut(problem.Message, "OBS|"); !ok || json.Unmarshal([]byte(data), &got) != nil {
					t.Fatalf("invalid named-test observation: %q", problem.Message)
				}
			case "anonymous":
				org := orgFromIndex(index)
				org.APIVersion = api
				runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
				triggers, failures := compileProjectTriggers(index)
				if len(failures) != 0 {
					t.Fatal(failures)
				}
				for _, trigger := range triggers {
					if err := runner.base.RegisterTrigger(trigger); err != nil {
						t.Fatal(err)
					}
				}
				machine := runner.newMachine()
				execute := func(source string) vm.Result {
					t.Helper()
					program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
					if err != nil {
						t.Fatal(err)
					}
					result, err := machine.Execute(program)
					if err != nil {
						t.Fatal(err)
					}
					return result
				}
				publish := execute("PublishLive.run();")
				if err := machine.DrainAsync(&publish); err != nil {
					t.Fatal(err)
				}
				result := execute("System.debug('OBS|' + PublishLive.observations());")
				for _, line := range result.Debug {
					if _, data, ok := strings.Cut(line, "OBS|"); ok {
						if err := json.Unmarshal([]byte(data), &got); err != nil {
							t.Fatalf("invalid anonymous observation: %v", err)
						}
					}
				}
			default:
				t.Fatalf("unexpected subscriber route %q", row["route"])
			}

			var want map[string]map[string]string
			if err := json.Unmarshal([]byte(row["observation"]), &want); err != nil {
				t.Fatal(err)
			}
			for stage, fields := range want {
				for field, expected := range fields {
					if actual := got[stage][field]; actual != expected {
						t.Errorf("%s.%s: Glade %q, native %q", stage, field, actual, expected)
					}
				}
			}
		})
	}
}
