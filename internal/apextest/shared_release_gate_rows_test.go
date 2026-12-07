package apextest

import (
	"path/filepath"
	"testing"
)

func TestSharedReleaseGateRows(t *testing.T) {
	for _, group := range []struct {
		dir  string
		apis []string
		ids  []string
	}{
		{"api50_51_gates", []string{"50.0", "51.0"}, []string{"fmt_quotes", "id_hash", "fn_callback"}},
		{"api53_54_changes", []string{"53.0", "54.0"}, []string{"date_valueof", "id_assign", "describe_access"}},
	} {
		t.Run(group.dir, func(t *testing.T) {
			rows := readReleaseGateTSV(t, filepath.Join("testdata", "conformance", group.dir, "org.tsv"), "id,api,route,compiled,success,outcome,class_api,trigger_api,residue")
			counts := make(map[[2]string]int)
			for _, row := range rows {
				counts[[2]string{row[0], row[1]}]++
			}
			for _, id := range group.ids {
				for _, api := range group.apis {
					if got := counts[[2]string{id, api}]; got != 1 {
						t.Errorf("found %d rows for %s at %s, want one", got, id, api)
					}
				}
			}
		})
	}
}
