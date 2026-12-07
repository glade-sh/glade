package vm

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestG7VMCoreNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/g7-vmcore"
	raw, err := os.ReadFile(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	reader := csv.NewReader(strings.NewReader(string(raw)))
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) < 2 {
		t.Fatal("missing native rows")
	}
	for _, row := range rows[1:] {
		api, name, want, source := row[0], row[1], row[2], row[3]
		t.Run(name+"/"+api, func(t *testing.T) {
			body, err := os.ReadFile(filepath.Join(dir, name+".apex"))
			if err != nil {
				t.Fatal(err)
			}
			org := testDataOrg()
			org.APIVersion = api
			storage.EnsureDeterministicPlatformData(&org)
			for _, object := range []string{"Address", "Location"} {
				storage.EnsureStandardObject(&org, object)
			}
			machine := New(nil)
			machine.SetOrg(&org)
			machine.EnableTestContext()
			program, err := CompileAnonymousWithOptions(string(body), CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			result, err := machine.Execute(program)
			if err != nil {
				t.Fatal(err)
			}
			if got := result.Vars["observation"]; got.Kind != ValueString || got.Text != want {
				t.Fatalf("got %v, native projection %q from %s", got, want, source)
			}
		})
	}
}
