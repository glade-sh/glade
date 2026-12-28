package visualforce_test

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/visualforce"
	"github.com/glade-sh/glade/internal/vm"
)

// NATIVE dynamic Label testdata/dynamic_label/org.tsv:2-17 anonymous getContent 50.0, 62.0, 67.0, 68.0
func TestDynamicLabelNativeRows(t *testing.T) {
	read := func(file string) string {
		t.Helper()
		data, err := os.ReadFile("testdata/dynamic_label/" + file)
		if err != nil {
			t.Fatal(err)
		}
		return strings.TrimSpace(string(data))
	}
	rows := strings.Split(read("org.tsv"), "\n")[1:]
	if len(rows) != 16 {
		t.Fatalf("got %d label rows", len(rows))
	}
	page, probe := read("display.page"), read("observe.apex")
	for _, bound := range []bool{false, true} {
		t.Run(fmt.Sprintf("bound=%t", bound), func(t *testing.T) {
			defer vm.SetBoundTier(bound)()
			for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
				t.Run(api, func(t *testing.T) {
					var want []string
					for _, line := range rows {
						fields := strings.Split(line, "\t")
						if fields[0] != api {
							continue
						}
						key, outcome, value := fields[1], fields[2], fields[3]
						if outcome == "render" {
							want = append(want, "LABEL|"+key+"|"+value)
						} else {
							want = append(want, "ERROR|"+key+"|"+outcome+"|"+value)
						}
					}
					major := strings.TrimSuffix(api, ".0")
					path := "force-app/main/default/pages/GardenDisplay" + major + ".page"
					root := t.TempDir()
					v05WriteFiles(t, root, map[string]string{
						"sfdx-project.json": `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"` + api + `"}`,
						path:                page,
						path + "-meta.xml":  "<ApexPage><apiVersion>" + api + "</apiVersion><label>Garden</label></ApexPage>",
					})
					machine, _, _ := ispickvalMachineWith(t, root, func(org *storage.OrgState) {
						org.Metadata.Labels = []storage.LabelMetadata{{Name: "GardenNotice", Language: "en_US", Value: "Garden open"}}
					})
					defer visualforce.ClearVMRenderEnvironment(machine)
					program, err := vm.CompileAnonymousWithOptions(strings.ReplaceAll(probe, "__MAJOR__", major), vm.CompileOptions{APIVersion: api})
					if err != nil {
						t.Fatal(err)
					}
					result, err := machine.Execute(program)
					if err != nil || len(want) != 4 || !slices.Equal(result.Debug, want) {
						t.Fatalf("got %q, error %v, want %q", result.Debug, err, want)
					}
				})
			}
		})
	}
}
