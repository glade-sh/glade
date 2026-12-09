package apextest

import (
	"fmt"
	"path/filepath"
	"testing"
)

func TestG2PAssignedLeadTransferDateNativeConformance(t *testing.T) {
	for _, probe := range []struct {
		topic, class, clock string
		firstAPI, lastAPI   int
	}{
		{"g2p_lead_grant", "G2pLeadGrant", "2026-12-02T22:30:00Z", 50, 68},
		{"g2p_lead_default", "G2pLeadDefault", "2026-12-02T22:30:00Z", 50, 68},
		{"g2p_lead_clock", "G2pLeadClock", "2026-12-02T22:34:41Z", 66, 66},
		{"g2p_lead_cast", "G2pLeadCast", "2026-12-02T22:37:18Z", 66, 66},
	} {
		t.Run(probe.topic, func(t *testing.T) {
			checkG2PLeadGrant(t, probe.topic, probe.class, probe.clock, probe.firstAPI, probe.lastAPI)
		})
	}
}

func checkG2PLeadGrant(t *testing.T, topic, class, clock string, firstAPI, lastAPI int) {
	t.Helper()
	rows := g2pTopicRows(t, topic)
	if len(rows) != lastAPI-firstAPI+1 {
		t.Fatalf("want one native row per API %d–%d, got %d", firstAPI, lastAPI, len(rows))
	}
	for i, row := range rows {
		api := fmt.Sprintf("%d.0", firstAPI+i)
		t.Run(api, func(t *testing.T) {
			citation := fmt.Sprintf("NATIVE saved Lead field access with an assigned read grant testdata/conformance/%s/org.tsv:%d istest %s", topic, i+2, api)
			t.Log(citation)
			if row["api"] != api || row["class_api"] != api || row["route"] != "istest" || row["compiled"] != "true" || row["id"] != class {
				t.Fatalf("%s: invalid capture identity or compilation", citation)
			}
			root := g2pProject(t, topic, api)
			// Replay the captured UTC day and the externally assigned field grant.
			writeFile(t, filepath.Join(root, "glade.yml"), "test:\n  clock:\n    start: "+clock+"\n  user:\n    timeZone: America/Los_Angeles\n  permissionSets: [G2pLeadTransferRead]\n")
			if got := g2pIsTestObservation(t, loadTestIndex(t, root), row["id"]); got != row["outcome"] {
				t.Errorf("%s\nGlade %q\nnative %q", citation, got, row["outcome"])
			}
		})
	}
}
