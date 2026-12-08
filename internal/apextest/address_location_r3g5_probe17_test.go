package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
)

func TestAddressLocationR3G5Probe17NativeConformance(t *testing.T) {
	fixture := "testdata/conformance/address_location_review/r3g5-17"
	for _, row := range readAddressLocationR3G5Rows(t, fixture) {
		t.Run(row[1]+"/"+row[0], func(t *testing.T) {
			name := strings.TrimSuffix(strings.TrimPrefix(row[0], "R3G5-"), "-"+row[2])
			raw, err := os.ReadFile(filepath.Join(fixture, name+".apex"))
			if err != nil {
				t.Fatal(err)
			}
			body := string(raw)
			root := newAddressLocationR3G5Project(t, row[1])
			var result sema.Result
			if row[2] == "saved" {
				writeAddressLocationR3G5Class(t, root, row[1], body)
				result = sema.Analyze(loadTestIndex(t, root))
			} else {
				body = strings.Replace(body, "return String.valueOf(", "String observation = String.valueOf(", 1)
				result = sema.AnalyzeAnonymous(loadTestIndex(t, root), body, row[1])
			}
			want := strings.TrimPrefix(row[5], "compile: ")
			for _, item := range result.Diagnostics {
				if item.NativeMessage == want || item.Message == want {
					return
				}
			}
			t.Fatalf("expected %q, got %+v", want, result.Diagnostics)
		})
	}
}
