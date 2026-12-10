package apextest

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// The Lead observations come from G2P-040 capture commit 9f9a37e454.
// Each anonymous body and the before-insert trigger have identical source
// across the captured APIs. Run each row at its recorded API for both sources.
func TestG2PLeadDefaultsNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/g2p_lead_defaults"
	rows := readReleaseGateTSV(t, filepath.Join(fixture, "org.tsv"), "id,api,route,compiled,success,outcome,class_api,trigger_api,residue")
	if len(rows) != 301 {
		t.Fatalf("expected 301 Lead observations, got %d", len(rows))
	}
	const triggerMeta = "main/default/triggers/GpLeadTrg.trigger-meta.xml"
	const source = fixture + "/project/orig/force-app"
	meta, err := os.ReadFile(filepath.Join(source, triggerMeta))
	if err != nil {
		t.Fatal(err)
	}
	var versions []string
	linesByAPI := make(map[string][]int)
	for line, row := range rows {
		api := row[1]
		if _, seen := linesByAPI[api]; !seen {
			versions = append(versions, api)
		}
		linesByAPI[api] = append(linesByAPI[api], line)
	}
	for _, api := range versions {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			// Deploy the capture metadata without assigning its permission set.
			copyTreePlain(t, source, filepath.Join(root, "force-app"))
			copyTreePlain(t, filepath.Join(fixture, "project/project-scratch-def.json"), filepath.Join(root, "config/project-scratch-def.json"))
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			writeFile(t, filepath.Join(root, "force-app", triggerMeta), strings.ReplaceAll(string(meta), "__API__", api))

			index := loadTestIndex(t, root)
			org := projectConformanceOrg(t, index, api)
			runtime, err := CompileProjectRuntimeForRequestWithSourceDigests(index, nil)
			if err != nil {
				t.Fatal(err)
			}
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{RequestRuntime: &runtime, Org: &org})
			for _, line := range linesByAPI[api] {
				row := rows[line]
				id := row[0]
				t.Run(fmt.Sprintf("%s/row-%d", id, line+2), func(t *testing.T) {
					if row[2] != "anonymous" || !strings.EqualFold(row[3], "true") ||
						!strings.EqualFold(row[4], "true") || row[7] != api {
						t.Fatalf("unexpected native route, compilation, execution or trigger API at row %d", line+2)
					}
					apex, err := os.ReadFile(filepath.Join(fixture, "project/anon", strings.ReplaceAll(id, "-", "_")+".apex"))
					if err != nil {
						t.Fatal(err)
					}
					program, err := vm.CompileAnonymousWithOptions(routeProbeBody(string(apex)), vm.CompileOptions{APIVersion: api})
					if err != nil {
						t.Fatal(err)
					}
					_, err = runner.execute(program)
					var observation *vm.RuntimeError
					if !errors.As(err, &observation) || flowRefsExceptionType(observation.Type) != "System.AssertException" {
						t.Fatalf("anonymous probe did not report its observation: %v", err)
					}
					got := strings.TrimPrefix(observation.ExceptionMessage(), "Assertion Failed: ")
					got = accountCaptureRecordTypeID.ReplaceAllString(got, "[ID]")
					want := accountCaptureRecordTypeID.ReplaceAllString(nativeOutcome(row[5]), "[ID]")
					if got != want {
						t.Fatalf("NATIVE %s %s %s\ngot  %s\nwant %s", id, row[2], api, got, want)
					}
				})
			}
		})
	}
}
