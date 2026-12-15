package apextest

import (
	"fmt"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

func TestBlobSortCompareOnlyNativeConformance(t *testing.T) {
	rows := readNativeTSV(t, "testdata/conformance/blob_sort_compare_only/org.tsv")
	if len(rows) != 76 {
		t.Fatalf("native matrix has %d rows, want 76", len(rows))
	}
	const helperClass = "BlobSortP1CompareOnly"
	const testClass = "BlobSortP1NativeTest"
	const helper = `public class BlobSortP1CompareOnly {
		public Integer compareTo(Object other) {
			System.assert(false, 'compareTo was called');
			return 0;
		}
	}`
	for _, row := range rows {
		api, route, name := row["api"], row["route"], row["case"]
		t.Run(api+"/"+route+"/"+name, func(t *testing.T) {
			var items string
			switch name {
			case "blobFirst":
				items = "blobValue, other"
			case "classFirst":
				items = "other, blobValue"
			default:
				t.Fatalf("unknown native case %q", name)
			}
			source := fmt.Sprintf(`
Blob blobValue = Blob.valueOf('b');
BlobSortP1CompareOnly other = new BlobSortP1CompareOnly();
List<Object> values = new List<Object>{%s};
Object first = values[0];
Object second = values[1];
String caught = 'none';
String message = 'none';
Boolean finalized = false;
try {
	values.sort();
} catch (System.ListException ex) {
	caught = ex.getTypeName();
	message = ex.getMessage();
} finally {
	finalized = true;
}
System.assertEquals('%s', caught);
System.assertEquals('%s', message);
System.assertEquals(%s, finalized);
System.assertEquals(%s, first === values[0] && second === values[1]);
`, items, row["exception"], row["message"], row["finally"], row["unchanged"])
			classes := map[string]string{helperClass: helper}
			switch route {
			case "anonymous":
				index := nativeBoundaryIndex(t, api, classes, nil)
				program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				org := orgFromIndex(index)
				org.APIVersion = api
				runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
				machine := runner.newMachine()
				machine.SetToolingExecuteAnonymous(true)
				if _, err := machine.Execute(program); err != nil {
					t.Fatal(err)
				}
			case "isTest":
				classes[testClass] = "@IsTest private class " + testClass + " { @IsTest static void observe() {" + source + "} }"
				index := nativeBoundaryIndex(t, api, classes, nil)
				run := Run(index, Options{SelectedClasses: []string{testClass}, SelectedMethod: "observe", NoDiskCache: true, Parallelism: 1})
				if result := run.Summary(); result.Total != 1 || result.Passed != 1 {
					t.Fatalf("saved test: %+v; %s", result, firstRunProblem(run))
				}
			default:
				t.Fatalf("unknown native route %q", route)
			}
		})
	}
}
