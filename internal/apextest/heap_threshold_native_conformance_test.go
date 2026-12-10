package apextest

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestHeapThresholdNativeConformance(t *testing.T) {
	root := filepath.Join("testdata", "conformance", "source_boundary", "heap", "threshold")
	template := readFixtureFile(t, filepath.Join(root, "anonymous.apex.in"))
	saved := map[string]sourceBoundaryRow{}
	for _, row := range sourceBoundaryRows(t, "heap") {
		if row.ID == "HEAP5-TCROSS" {
			saved[row.API] = row
		}
	}
	rows := readNativeTSV(t, filepath.Join(root, "org.tsv"))
	if len(rows) != 12 || len(saved) != 19 {
		t.Fatal("missing heap threshold captures")
	}
	conditions := heapCaptureConditions(t)
	for _, row := range rows {
		api, name := row["api"], row["case"]
		t.Run(api+"/"+name, func(t *testing.T) {
			route, method := "anonymous", ""
			var got string
			if name == "HEAP5-TCROSS" {
				source := saved[api]
				route, method = "saved", "observe"
				message := strictSavedHeapObservation(t, api, source.ClassName, map[string]string{source.ClassName: source.Source})
				got = "System." + strings.TrimPrefix(message, "System.")
			} else {
				body := strings.NewReplacer("@CASE@", name, "@TARGET@", row["target"]).Replace(template)
				got = strictAnonymousHeapObservation(t, api, body)
			}
			pair := conditions[[4]string{api, name, route, method}]
			low, high := pair["low"], pair["high"]
			if row["outcome"] == "checkpoint" {
				reading, _, hasCPU := strings.Cut(got, "|cpu=")
				want, _, _ := strings.Cut(low, "|cpu=")
				if !hasCPU || reading != want || !strings.Contains(low, "|heap="+row["freshBytes"]+"|cpu=") ||
					!strings.Contains(high, "|heap="+row["archivedBytes"]+"|cpu=") {
					t.Errorf("checkpoint %q, low-entry native %q, high-entry native %q", got, low, high)
				}
				return
			}
			const prefix = "System.LimitException: Apex heap size too large: "
			if got != low || low != prefix+row["freshBytes"] || (high != "-" && high != prefix+row["archivedBytes"]) {
				t.Errorf("heap at throw %q, low-entry native %q, archived native %s", got, low, row["archivedBytes"])
			}
		})
	}
}
