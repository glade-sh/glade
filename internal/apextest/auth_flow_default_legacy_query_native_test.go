package apextest

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

// F7a2 ae1a46cfb7 captures the missing FlowDefaultProfileId column at API 50.
// Saved-class scratch captures at 50/59/61 reject both fields. The retained
// auth_flow_default_query/org.tsv pins the transition from API 63 to 64.
func TestAuthFlowDefaultLegacyQueryNativeConformance(t *testing.T) {
	const class = "LegacyAuthFlowQuery"
	const source = `
@IsTest private class LegacyAuthFlowQuery {
    @IsTest static void probe() {
        Map<String, String> capture = new Map<String, String>();
        for (String field : new List<String>{'FlowDefaultAccountId', 'FlowDefaultProfileId'}) {
            try {
                Database.query('SELECT ' + field + ' FROM AuthProvider LIMIT 1');
                capture.put(field, 'ok');
            } catch (Exception e) {
                capture.put(field, e.getTypeName() + ': ' + e.getMessage());
            }
        }
        System.debug('CAPTURE|' + JSON.serialize(capture));
    }
}
`
	for _, api := range []string{"50.0", "59.0", "61.0", "63.0", "64.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
			path := filepath.Join(root, "force-app/main/default/classes", class+".cls")
			writeFile(t, path, source)
			writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")

			var debug []string
			run := Run(loadTestIndex(t, root), Options{
				SelectedClasses: []string{class},
				SelectedMethod:  "probe",
				NoDiskCache:     true,
				Parallelism:     1,
				debugSink: func(_, _ string, lines []string) {
					debug = append(debug, lines...)
				},
			})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem != nil {
				t.Fatalf("project test: %+v", run.Summary())
			}
			if len(debug) != 1 {
				t.Fatalf("debug = %q, want one observation", debug)
			}
			payload, ok := strings.CutPrefix(debug[0], "CAPTURE|")
			var observed map[string]string
			if !ok || json.Unmarshal([]byte(payload), &observed) != nil {
				t.Fatalf("invalid capture: %q", debug[0])
			}

			for _, field := range []string{"FlowDefaultProfileId", "FlowDefaultAccountId"} {
				if api == "64.0" {
					if got := observed[field]; got != "ok" {
						t.Errorf("%s = %q, want ok", field, got)
					}
					continue
				}
				want := "System.QueryException: No such column '" + field + "' on entity 'AuthProvider'. If you are attempting to use a custom field, be sure to append the '__c'"
				if got := observed[field]; !strings.HasPrefix(got, want) {
					t.Errorf("%s = %q, want prefix %q", field, got, want)
				}
			}
		})
	}
}
