package apextest

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The anonymous cells execute the CLI itself; saved-test cells use Run and its
// debug-log sink or assertion failure, as recorded in the native capture.
func TestInvalidIDLiteralNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/invalid-id-literal"
	fixtures := map[string]struct{ file, assertionMethod string }{
		"original/anonymous":        {file: "probe.apex"},
		"control-anon-1/anonymous":  {file: "control.apex"},
		"control-anon-2/anonymous":  {file: "control.apex"},
		"control-test-1/istest":     {file: "IdRouteControl1Test.cls"},
		"control-test-2/istest":     {file: "IdRouteControl2Test.cls"},
		"review-iddirect/istest":    {file: "RouteTest51.cls", assertionMethod: "iddirect"},
		"review-idhelper/istest":    {file: "RouteTest51.cls", assertionMethod: "idhelper"},
		"review-idhelper/anonymous": {},
		"neighbor-hash/anonymous":   {file: "neighbor.apex"},
		"neighbor-hash/istest":      {file: "ProbeId50.cls", assertionMethod: "literal"},
	}
	raw, err := os.ReadFile(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	rows := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(rows) != 60 || rows[0] != "id\tapi\troute\tobservation" {
		t.Fatalf("incomplete native matrix: %d", len(rows)-1)
	}
	binary := conformanceCLI(t)
	for _, line := range rows[1:] {
		row := strings.SplitN(line, "\t", 4)
		if len(row) != 4 {
			t.Fatalf("bad row %q", line)
		}
		id, api, route, want := row[0], row[1], row[2], row[3]
		fixture, ok := fixtures[id+"/"+route]
		if !ok {
			t.Fatalf("unknown case %q on route %q", id, route)
		}
		runConformanceSubtestParallel(t, id+"/"+api+"/"+route, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			readSource := func(file string) string {
				body, err := os.ReadFile(filepath.Join(dir, file))
				if err != nil {
					t.Fatal(err)
				}
				return string(body)
			}
			writeClass := func(file string) {
				path := filepath.Join(root, "force-app/main/default/classes", file)
				body := readSource(file)
				if file == "ProbeId50.cls" {
					// The capture labels each saved probe with its API major.
					body = strings.Replace(body, "'ID|50|'", "'ID|"+strings.TrimSuffix(api, ".0")+"|'", 1)
				}
				writeFile(t, path, body)
				writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
			}
			// RouteTest51 also references the helper in unselected methods.
			if id == "review-idhelper" || fixture.file == "RouteTest51.cls" {
				writeClass("RouteHelper51.cls")
			}

			var observed []string
			switch route {
			case "anonymous":
				if err := os.MkdirAll(filepath.Join(root, "force-app"), 0755); err != nil {
					t.Fatal(err)
				}
				source := "System.debug('ID|'+RouteHelper51.idcheck());"
				if fixture.file != "" {
					source = readSource(fixture.file)
				}
				cmd := exec.Command(binary, "exec", "--project", root, "--json", source)
				cmd.Env = append(os.Environ(), "GLADE_HOME="+filepath.Join(root, "glade-home"))
				output, err := cmd.CombinedOutput()
				if err != nil {
					t.Fatalf("glade exec: %v: %s", err, output)
				}
				var result struct {
					Data struct {
						Debug []string `json:"debug"`
					} `json:"data"`
				}
				if err := json.Unmarshal(output, &result); err != nil {
					t.Fatalf("decode exec: %v: %s", err, output)
				}
				observed = result.Data.Debug
			case "istest":
				writeClass(fixture.file)
				name := strings.TrimSuffix(fixture.file, ".cls")
				report := Run(loadTestIndex(t, root), Options{
					NoDiskCache:     true,
					Parallelism:     1,
					SelectedClasses: []string{name},
					SelectedMethod:  fixture.assertionMethod,
					debugSink: func(_, _ string, lines []string) {
						observed = append(observed, lines...)
					},
				})
				summary := report.Summary()
				if fixture.assertionMethod == "" {
					if summary.Total != 1 || summary.Passed != 1 {
						t.Fatalf("saved-test run: %+v", report)
					}
					break
				}
				if summary.Total != 1 || summary.Failed != 1 {
					t.Fatalf("expected one assertion failure: %+v", report)
				}
				for _, suite := range report.Suites {
					for _, result := range suite.Cases {
						if result.Problem == nil || result.Problem.Type != "System.AssertException" {
							t.Fatalf("expected saved assertion observation, got %+v", result)
						}
						observed = append(observed, result.Problem.ResultMessage())
					}
				}
				if id == "neighbor-hash" {
					// The capture stores only the assertion's payload for these rows.
					want = "Assertion Failed: " + want
				}
			default:
				t.Fatalf("unexpected route %q", route)
			}
			if len(observed) != 1 || observed[0] != want {
				t.Fatalf("native=%q; Glade=%q", want, observed)
			}
		})
	}
}
