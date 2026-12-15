package apextest

import (
	"strings"
	"testing"
)

// neighborProbes replays cases of the g2p_neighbor_probes capture. A trailing *
// selects every case with that prefix. Below API 54, only the compiled API 50
// GpIdsT follow-up used the checked-in probe source (see RUN-FACTS.txt).
func neighborProbes(t *testing.T, cases ...string) {
	t.Helper()
	access := g2p077Access{Sets: []string{"PsGp"}, Groups: []string{"PgGp"}}
	g2p077Check(t, "g2p_neighbor_probes", access, func(row g2p077Row) bool {
		if row.ID == "GpIdsT" && row.API < "54.0" && (row.API != "50.0" || row.Compiled != "true") {
			return false
		}
		for _, id := range cases {
			prefix, wildcard := strings.CutSuffix(id, "*")
			if row.ID == id || wildcard && strings.HasPrefix(row.ID, prefix) {
				return true
			}
		}
		return false
	})
}

func TestAdminRunAsOptionalFieldReads(t *testing.T) {
	neighborProbes(t, "GpRead")
}

func TestAdminRunAsOptionalFieldWrites(t *testing.T) {
	neighborProbes(t, "GpSame", "GpDiff", "GpAsUser", "GpUpsert")
}

func TestAdminCaseInsertGrantSources(t *testing.T) {
	neighborProbes(t, "GpCase")
}

func TestConsumedIntegerListIncrementRoutes(t *testing.T) {
	neighborProbes(t, "GpPost", "post_*", "savedpost_*")
}

func TestNullFeatureParameterNameRoutes(t *testing.T) {
	neighborProbes(t, "GpNull", "null_integer", "savednull_integer")
}

func TestResultIDTextLength(t *testing.T) {
	neighborProbes(t, "GpIdsT")
}

func TestGetCharsEscapeRoutes(t *testing.T) {
	neighborProbes(t, "GpChars", "chars_*", "savedchars_*", "trig_*")
}
