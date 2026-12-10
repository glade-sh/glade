package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

func TestNullableStringUnaryPlusNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/nullable_string_unary_plus"
	const class = "GladeNullableUnaryPlusTest"
	body, err := os.ReadFile(filepath.Join(dir, "probe.apex"))
	if err != nil {
		t.Fatal(err)
	}

	rows := readVMCoreNativeTSV(t, dir, "org.tsv")
	var cells []string
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		cells = append(cells, api+"/anonymous", api+"/istest")
	}
	if len(rows) != len(cells)+1 || !slices.Equal(rows[0], []string{"api", "route", "null_compound", "null_standalone", "nonnull_compound"}) {
		t.Fatal("incomplete native unary-plus observations")
	}
	for i, row := range rows[1:] {
		api, route, want := row[0], row[1], row[2:]
		cell := api + "/" + route
		if cell != cells[i] {
			t.Fatalf("native cell = %s, want %s", cell, cells[i])
		}
		t.Run(cell, func(t *testing.T) {
			if route == "istest" {
				source := "@IsTest private class " + class + " { @IsTest static void probe() {\n" + string(body) + "} }"
				runVMCoreSavedTest(t, class+".cls", []byte(source), nil, api, vmCoreNativeObservation{
					Status: testreport.StatusPass, Method: "probe", Debug: want,
				})
				return
			}
			if analysis := sema.AnalyzeAnonymous(typesys.Index{}, string(body), api); analysis.HasErrors() {
				t.Fatalf("anonymous analysis: %v", analysis.Diagnostics)
			}
			program, err := vm.CompileAnonymousWithOptions(string(body), vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			result, err := vm.Execute(program, nil)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(result.Debug, want) {
				t.Fatalf("native %q; Glade %q", want, result.Debug)
			}
		})
	}
}
