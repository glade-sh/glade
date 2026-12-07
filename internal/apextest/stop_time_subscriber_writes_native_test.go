package apextest

import (
	"encoding/json"
	"path/filepath"
	"testing"
)

// Grid chunk 01: fixture-102d3d6a4be122b3d03d, fixture-7288e6d3cad4adf35e03,
// fixture-3d1600c97ec6af8acc65 and fixture-f3699ce8bc2d49ec4455.
func TestStopTimeSubscriberWritesNativeConformance(t *testing.T) {
	const denied = "System.DmlException|Operation failed due to fields being inaccessible on Sobject Probe__c, check errors on Exception or Result! "
	for _, tc := range []struct {
		family, class, method, stage string
		updates                      bool
	}{
		{"batch_event_async", "BeProbeTest", "b_start_cdc_queue", "cdc_trigger_1", true},
		{"batch_event_async", "BeProbeTest", "b_start_cdc_schedBatch", "cdc_trigger_1", true},
		{"cdc_async_chain", "CdcProbeTest", "cdcStopEnabled", "cdc_trigger", false},
		{"batch_event_async", "BeProbeTest", "b_start_pei_schedule", "pei_trigger", true},
	} {
		for _, api := range []string{"51.0", "61.0", "65.0"} {
			t.Run(tc.method+"/"+api, func(t *testing.T) {
				root := t.TempDir()
				copyEventPrincipalProject(t, filepath.Join("testdata/conformance", tc.family, "project"), root, api)
				run := Run(loadTestIndex(t, root), Options{
					SelectedClasses: []string{tc.class}, SelectedMethod: tc.method, NoDiskCache: true, Parallelism: 1,
				})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
					t.Fatalf("expected one observation: %+v", run.Summary())
				}
				problem := run.Suites[0].Cases[0].Problem
				if problem == nil || problem.Type != "System.AssertException" {
					t.Fatalf("missing assertion observation: %+v", problem)
				}
				stages := eventEnqueuedPrincipalStages(t, problem.Message)
				var got map[string]any
				if err := json.Unmarshal(stages[tc.stage], &got); err != nil {
					t.Fatal(err)
				}
				want := denied
				if api == "65.0" {
					want = "ok"
				}
				expected := map[string]string{
					"userId": "automatedProcess", "userType": "AutomatedProcess",
					"userModeQuery": "ok", "userModeInsertAccount": "ok", "userModeInsert": want,
				}
				if tc.updates {
					expected["userModeUpdate"] = want
				}
				for key, value := range expected {
					if got[key] != value {
						t.Errorf("%s: Glade %q, native %q", key, got[key], value)
					}
				}
			})
		}
	}
}
