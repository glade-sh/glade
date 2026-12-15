package playground

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"
)

func TestRunnerAnonymousPaymentConstructorAvailability(t *testing.T) {
	for _, tc := range []struct {
		request, args, signature string
		added                    int
	}{
		{"AuthorizationReversalRequest", "amount, 'ref'", "Double, String", 51},
		{"PostAuthorizationRequest", "amount", "Double", 54},
	} {
		for api := 50; api <= tc.added; api++ {
			t.Run(fmt.Sprintf("%s/API%d", tc.request, api), func(t *testing.T) {
				ws, err := OpenWorkspace(WorkspaceOptions{DataRoot: t.TempDir(), ID: "default"})
				if err != nil {
					t.Fatal(err)
				}
				writePlaygroundTestFile(t, filepath.Join(ws.ProjectRoot, "sfdx-project.json"), fmt.Sprintf(
					`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"%d.0"}`, api))
				runner := NewRunner(ws, RunnerOptions{Version: "test"})
				source := fmt.Sprintf(`
					System.debug('started');
					Double amount = 3.5;
					try {
						Object request = new commercepayments.%s(%s);
					} catch (Exception e) {
						System.debug(e.getTypeName());
					}
				`, tc.request, tc.args)
				result, err := runner.Run(t.Context(), RunRequest{AnonymousBody: source, Mode: RunModeScratch})
				if err != nil {
					t.Fatal(err)
				}
				if api == tc.added {
					if result.Status != RunStatusPass || !slices.Equal(result.Logs, []string{"started", "System.UnsupportedOperationException"}) {
						t.Fatalf("first available API: status = %s, logs = %v, diagnostics = %v", result.Status, result.Logs, result.Diagnostics)
					}
					return
				}
				want := fmt.Sprintf("Method not added until version %d.0: void commercepayments.%s.<init>(%s)", tc.added, tc.request, tc.signature)
				if result.Status != RunStatusCompileError || len(result.Logs) != 0 || len(result.Diagnostics) != 1 || result.Diagnostics[0].Message != want {
					t.Fatalf("status = %s, logs = %v, diagnostics = %v, want %q before execution", result.Status, result.Logs, result.Diagnostics, want)
				}
			})
		}
	}
}
