package vm

import "testing"

func TestLegacyTestBatchAfterFullQueueableLimit(t *testing.T) {
	for _, tc := range []struct {
		name, version string
		explicit      bool
		wantBatch     bool
	}{
		{name: "API 51 default", version: "51.0", wantBatch: true},
		{name: "API 52 default", version: "52.0", wantBatch: true},
		{name: "explicit caps", version: "52.0", explicit: true},
		{name: "uncaptured API", version: "53.0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			machine := New(nil)
			machine.SetLimitMode(LimitModeStrict)
			if tc.explicit {
				machine.SetLimitCaps(defaultLimitCaps())
			}
			machine.EnableTestContext()
			if _, err := machine.testStart(); err != nil {
				t.Fatal(err)
			}
			machine.currentMethod = Method{ClassName: "Probe", APIVersion: tc.version}
			for range machine.limitCaps.QueueableJobs {
				if err := machine.incrementLimit("queueableJobs", 1); err != nil {
					t.Fatal(err)
				}
				if err := machine.incrementLimit("asyncJobs", 1); err != nil {
					t.Fatal(err)
				}
				machine.enqueueAsyncJob(AsyncJob{Kind: "Queueable"})
			}
			const batch = "ProbeBatch"
			if err := machine.RegisterClass(Class{Name: batch, Interfaces: []string{"Database.Batchable<SObject>"}}); err != nil {
				t.Fatal(err)
			}
			args := []Value{Object(batch)}
			_, err := machine.executeBatch(args, &Result{})
			if !tc.wantBatch {
				const want = "System.LimitException: Too many asyncJobs: 51 out of 50"
				if err == nil || err.Error() != want {
					t.Fatalf("combined cap error = %v, want %s", err, want)
				}
				return
			}
			if err != nil || machine.limits.AsyncJobs != 51 || machine.limits.BatchJobs != 1 {
				t.Fatalf("first batch = %v, async jobs = %d, batch jobs = %d", err, machine.limits.AsyncJobs, machine.limits.BatchJobs)
			}
			if _, err := machine.executeBatch(args, &Result{}); err == nil || err.Error() != "System.LimitException: Too many asyncJobs: 52 out of 50" {
				t.Fatalf("second batch error = %v", err)
			}
		})
	}
}
