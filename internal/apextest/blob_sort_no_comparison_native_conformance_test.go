package apextest

import (
	"fmt"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

func TestBlobSortNoComparisonNativeConformance(t *testing.T) {
	rows := readNativeTSV(t, "testdata/conformance/blob_sort_no_comparison/org.tsv")
	initializers := map[string]string{
		"singleton": "Blob.valueOf('b')",
		"blobNull":  "Blob.valueOf('b'), null",
		"nullBlob":  "null, Blob.valueOf('b')",
	}
	if len(rows) != 114 {
		t.Fatalf("native matrix has %d rows, want 114", len(rows))
	}
	for _, row := range rows {
		api, route, name := row["api"], row["route"], row["case"]
		t.Run(api+"/"+route+"/"+name, func(t *testing.T) {
			items, ok := initializers[name]
			if !ok {
				t.Fatalf("unknown native case %q", name)
			}
			source := fmt.Sprintf(`
List<Blob> values = new List<Blob>{%s};
values.sort();
List<String> rendered = new List<String>();
for (Blob value : values) {
    rendered.add(value == null ? 'null' : String.valueOf(value));
}
System.assertEquals('%s', '(' + String.join(rendered, ', ') + ')');
`, items, row["sorted"])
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
				const testClass = "BlobSortNoComparisonTest"
				body := "@IsTest private class " + testClass + " { @IsTest static void observe() {" + source + "} }"
				index := nativeBoundaryIndex(t, api, map[string]string{testClass: body}, nil)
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
