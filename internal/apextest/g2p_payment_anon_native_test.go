package apextest

import (
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

func TestPaymentComputedAnonymousNative(t *testing.T) {
	const path = "testdata/conformance/g2p_payment_anon/org.tsv"
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 1+28*19 {
		t.Fatalf("expected 28 native payment probes per API, got %d lines: %v", len(rows), err)
	}
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			index := nativeBoundaryIndexWithClassAPIs(t, api, nil, nil, nil, nativeBoundaryMetadata{
				scratchDefinition: `{"edition":"Developer","features":["OrderManagement","PaymentPlatform"]}`,
			})
			org := orgFromIndexLazy(index)
			org.APIVersion = api
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org})
			seen := map[string]bool{}
			for i, row := range rows[1:] {
				if row[1] != api {
					continue
				}
				if seen[row[0]] || row[2] != "anonymous" {
					t.Fatalf("unexpected row %d: %v", i+2, row)
				}
				seen[row[0]] = true
				t.Run(row[0], func(t *testing.T) {
					t.Logf("NATIVE %s %s internal/apextest/%s:%d %s %s", row[0], row[5], path, i+2, row[2], api)
					compiled, success, outcome, src := row[3] == "true", row[4] == "true", row[5], row[6]
					prepared := innerShapePrepareAnonymous(t, api, index, src)
					if !checkPaymentFlowCompilation(t, compiled, outcome, prepared.diagnostics) {
						return
					}
					program, err := vm.CompileAnonymousWithOptions(prepared.body, vm.CompileOptions{
						APIVersion: api, ApprovedPrefixStatements: sema.ApprovedAnonymousPrefixStatements(prepared.merged, prepared.body, api),
					})
					if err != nil {
						t.Fatal(err)
					}
					_, err = runner.execute(program)
					if success {
						if err != nil || outcome != "Pass" {
							t.Fatalf("native %s; Glade %v", outcome, err)
						}
						return
					}
					var exception *vm.RuntimeError
					if !errors.As(err, &exception) || exception.Type+": "+exception.ExceptionMessage() != outcome {
						t.Fatalf("native %s; Glade %v", outcome, err)
					}
				})
			}
			if len(seen) != 28 {
				t.Fatalf("expected 28 distinct native payment cases, got %d", len(seen))
			}
		})
	}
}
