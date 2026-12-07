package apextest

import (
	"fmt"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

func TestBlobSortPairNativeConformance(t *testing.T) {
	rows := readNativeTSV(t, "testdata/conformance/blob_sort_pair/recapture/org.tsv")
	if len(rows) != 38 {
		t.Fatalf("native matrix has %d rows, want 38", len(rows))
	}

	for _, row := range rows {
		api, route := row["api"], row["route"]
		t.Run(api+"/"+route, func(t *testing.T) {
			if row["catchable"] != "true" {
				t.Fatalf("unexpected native outcome: %v", row)
			}
			source := fmt.Sprintf(`
List<Blob> values = new List<Blob>{Blob.valueOf('b'), Blob.valueOf('a')};
Boolean caught = false;
try {
    values.sort();
} catch (Exception ex) {
    System.assertEquals('%s', ex.getTypeName());
    System.assertEquals('%s', ex.getMessage());
    caught = true;
}
System.assert(caught, 'Blob sort returned without throwing');
`, row["exception"], row["message"])
			switch route {
			case "anonymous":
				program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				machine := vm.New(nil)
				machine.SetToolingExecuteAnonymous(true)
				if _, err := machine.Execute(program); err != nil {
					t.Fatal(err)
				}
			case "isTest":
				const testClass = "BlobSortPairTest"
				body := "@IsTest private class " + testClass + " { @IsTest static void observe() {" + source + "} }"
				index := nativeBoundaryIndex(t, api, map[string]string{testClass: body}, nil)
				run := Run(index, Options{SelectedClasses: []string{testClass}, SelectedMethod: "observe", NoDiskCache: true, Parallelism: 1})
				if summary := run.Summary(); summary.Total != 1 || summary.Passed != 1 {
					t.Fatalf("saved test: %+v; %s", summary, firstRunProblem(run))
				}
			default:
				t.Fatalf("unknown native route %q", route)
			}
		})
	}
}
