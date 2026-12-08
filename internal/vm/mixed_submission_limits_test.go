package vm

import "testing"

// Check that allowing the captured mixed submission preserves the combined
// budget on other routes, job mixes, later submissions and explicit profiles.
func TestMixedSubmissionCombinedBudget(t *testing.T) {
	for _, tc := range []struct {
		name                   string
		queues, futures, total int
		explicit, async        bool
		wantError              string
	}{
		{name: "mixed default", queues: 26, futures: 25, total: 50},
		{name: "later submission", queues: 26, futures: 26, total: 51, wantError: "System.LimitException: Too many asyncJobs: 52 out of 50"},
		{name: "only batches", total: 50, wantError: "System.LimitException: Too many asyncJobs: 51 out of 50"},
		{name: "includes scheduled job", queues: 25, futures: 25, total: 50, wantError: "System.LimitException: Too many asyncJobs: 51 out of 50"},
		{name: "explicit profile", queues: 26, futures: 25, total: 50, explicit: true, wantError: "System.LimitException: Too many asyncJobs: 51 out of 50"},
		{name: "async callback", queues: 26, futures: 25, total: 50, async: true, wantError: "System.LimitException: Too many asyncJobs: 51 out of 50"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := New(nil)
			m.SetLimitMode(LimitModeStrict)
			m.testExecutionEntry = &testExecutionEntry{className: "Budget"}
			m.currentMethod = Method{ClassName: "Budget", APIVersion: "68.0"}
			if tc.explicit {
				m.SetLimitCaps(defaultLimitCaps())
			}
			if tc.async {
				m.currentAsyncKind = "BatchApex"
			}
			m.limits = Limits{AsyncJobs: tc.total, QueueableJobs: tc.queues, FutureCalls: tc.futures}
			err := m.incrementLimit("asyncJobs", 1)
			got := ""
			if err != nil {
				got = err.Error()
			}
			if got != tc.wantError || m.limits.AsyncJobs != tc.total+1 {
				t.Errorf("asyncJobs = %d, error = %q; want %d, %q", m.limits.AsyncJobs, got, tc.total+1, tc.wantError)
			}
		})
	}
}
