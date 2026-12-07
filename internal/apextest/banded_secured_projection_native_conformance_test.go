package apextest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func TestBandedSecuredProjectionNativeConformance(t *testing.T) {
	// The API 50.0 grid example (27249689ea) clips this diagnostic.
	// Native scratch captures at 50.0, 59.0, and 61.0 retain the full value.
	const want = "System.QueryException:Invalid field: 'Hidden__c'"
	const class = "SecuredProjectionDebugTest"
	const method = "probe"

	family := filepath.Join("testdata", "conformance", "secured_projection_boundary")
	body, err := os.ReadFile(filepath.Join(family, "anonymous.apex"))
	if err != nil {
		t.Fatal(err)
	}
	for _, api := range []string{"50.0", "59.0", "61.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			copyTreePlain(t, filepath.Join(family, "project"), root)
			classes := filepath.Join(root, "force-app/main/default/classes")
			writeFile(t, filepath.Join(classes, class+".cls"), "@IsTest private class "+class+" { @IsTest static void "+method+"() {\n"+string(body)+"\n} }")
			metadata := "<ApexClass><apiVersion>" + api + "</apiVersion><status>Active</status></ApexClass>"
			writeFile(t, filepath.Join(classes, class+".cls-meta.xml"), metadata)
			writeFile(t, filepath.Join(classes, "SecuredProjectionProbe.cls-meta.xml"), metadata)

			var debug []string
			run := Run(loadTestIndex(t, root), Options{
				SelectedClasses: []string{class},
				SelectedMethod:  method,
				NoDiskCache:     true,
				Parallelism:     1,
				debugSink:       func(_, _ string, lines []string) { debug = append(debug, lines...) },
			})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Status != testreport.StatusPass {
				t.Fatalf("expected one passing test, got %+v", run)
			}
			if len(debug) != 1 {
				t.Fatalf("expected one debug observation, got %q", debug)
			}
			payload, ok := strings.CutPrefix(debug[0], "OBS|")
			var observation struct {
				HiddenQueryError string `json:"hiddenQueryError"`
			}
			if !ok || json.Unmarshal([]byte(payload), &observation) != nil {
				t.Fatalf("invalid debug observation %q", debug[0])
			}
			if observation.HiddenQueryError != want {
				t.Fatalf("native hidden query exception %q, Glade %q", want, observation.HiddenQueryError)
			}
		})
	}
}
