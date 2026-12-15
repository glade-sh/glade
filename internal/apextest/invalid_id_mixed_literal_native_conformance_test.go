package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/typesys"
)

const neighborProbeNativeHeader = "id,api,route,compiled,success,outcome,class_api,trigger_api,residue"

func TestInvalidIDMixedLiteralNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/invalid-id-literal/G3-16"
	const class = "G3NettleProbeTest"
	rows := readReleaseGateTSV(t, filepath.Join(dir, "org.tsv"), neighborProbeNativeHeader)
	if want := len(nativeAPIs50Through68()) * 2; len(rows) != want {
		t.Fatalf("expected %d native rows, got %d", want, len(rows))
	}
	anonymous, err := os.ReadFile(filepath.Join(dir, "run.apex"))
	if err != nil {
		t.Fatal(err)
	}
	savedTest, err := os.ReadFile(filepath.Join(dir, class+".cls"))
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		api, route, want := row[1], row[2], "G3OUT="+row[5]
		t.Run(route+"/"+api, func(t *testing.T) {
			switch route {
			case "anonymous":
				index := typesys.Index{}
				runner := newConformanceRunner(t, index, conformanceRunnerOptions{})
				result, err := runAnonymousObservation(t, runner, index, string(anonymous), api)
				if err != nil || len(result.Debug) != 1 || result.Debug[0] != want {
					t.Fatalf("native=%q; Glade=%q, error=%v", want, result.Debug, err)
				}
			case "saved test":
				root := t.TempDir()
				writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
				path := filepath.Join(root, "force-app/main/default/classes", class+".cls")
				writeFile(t, path, string(savedTest))
				writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
				got := runIsTestRouteProbe(t, loadTestIndex(t, root), class, "capture")
				if !strings.HasSuffix(got, "Assertion Failed: "+want) {
					t.Fatalf("native=%q; Glade=%q", want, got)
				}
			default:
				t.Fatalf("unexpected native route %q", route)
			}
		})
	}
}
