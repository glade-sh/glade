package vm_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

func TestGate2CommerceInventoryNativeRows(t *testing.T) {
	for _, fixture := range []struct {
		directory string
		probe     string
	}{
		{"g2p_attribute_picklist", "17"},
		{"g2p_inventory_targets", "18"},
		{"g2p_product_coverage", "20"},
	} {
		dir := filepath.Join("..", "apextest", "testdata", "conformance", fixture.directory)
		path := filepath.Join(dir, "org.tsv")
		table, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(strings.TrimSuffix(string(table), "\n"), "\n")
		if len(lines) < 2 || lines[0] != "id\tapi\troute\tcompiled\tsuccess\toutcome\tclass_api\ttrigger_api\tresidue" {
			t.Fatalf("missing native rows or invalid header in %s", path)
		}
		for i, line := range lines[1:] {
			row := strings.Split(line, "\t")
			if len(row) != 9 || row[2] != "anonymous" {
				t.Fatalf("unexpected row in %s:%d", path, i+2)
			}
			id, api, compiled, success, want := row[0], row[1], row[3], row[4], row[5]
			var name string
			switch id {
			case "R5G2-" + fixture.probe:
				name = fixture.probe + ".apex"
			case "R5G2-" + fixture.probe + "-controls":
				name = fixture.probe + "-controls.apex"
			case "R5G2-18-inventory-controls":
				name = "18-inventory-controls.apex"
			default:
				t.Fatalf("%s:%d: unknown probe %s", path, i+2, id)
			}
			source, err := os.ReadFile(filepath.Join(dir, name))
			if err != nil {
				t.Fatal(err)
			}
			citation := fmt.Sprintf("NATIVE %s %s:%d %s %s", id, path, i+2, row[2], api)
			t.Run(fmt.Sprintf("%s/%s/%s", id, api, name), func(t *testing.T) {
				t.Log(citation)
				analysis := sema.AnalyzeAnonymous(typesys.Index{}, string(source), api)
				if analysis.HasErrors() {
					for _, d := range analysis.Diagnostics {
						if d.Severity == diagnostic.Error {
							if compiled != "false" || success != "false" || d.NativeMessage != want {
								t.Fatalf("%s: Glade diagnostic %q (%s), native %q", citation, d.NativeMessage, d.Message, want)
							}
							return
						}
					}
					t.Fatalf("%s: analysis failed without an error diagnostic", citation)
				}
				if compiled != "true" {
					t.Fatalf("%s: Glade compiled, native compiler reported %q", citation, want)
				}
				program, err := vm.CompileAnonymousWithOptions(string(source), vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatalf("%s: %v", citation, err)
				}
				org := storage.NewOrgState()
				org.APIVersion = api
				org.EnableLazyStandardSpread()
				machine := vm.New(nil)
				machine.SetOrg(&org)
				machine.SetToolingExecuteAnonymous(true)
				result, err := machine.Execute(program)
				if err != nil || success != "true" {
					t.Fatalf("%s: runtime error %v, native success %s", citation, err, success)
				}
				prefix := "R5G2|" + fixture.probe + "|"
				var outcomes []string
				for _, message := range result.Debug {
					value, found := strings.CutPrefix(message, prefix)
					if !found {
						t.Fatalf("%s: unexpected debug message %q", citation, message)
					}
					outcomes = append(outcomes, value)
				}
				if got := strings.Join(outcomes, "; "); got != want {
					t.Fatalf("%s\nGlade: %s\nnative: %s", citation, got, want)
				}
			})
		}
	}
}
