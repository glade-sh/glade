package apextest

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// Counter exhaustion text, boundary values and getter aliases at API 62.0 and
// 67.0, anonymous and @IsTest, captured from a scratch org.
func TestLimitsCounterEdgesNativeConformance(t *testing.T) {
	edgeFamily{dir: "testdata/conformance/limits_counter_edges", skip: map[string]string{
		"co100/anonymous": "anonymous Apex has no local network transport; the mock route covers the counter",
		"co101/anonymous": "anonymous Apex has no local network transport; the mock route covers the counter",
		"fut50/anonymous": "anonymous Apex runs a future method inline and never charges the future counter",
		"fut51/anonymous": "anonymous Apex runs a future method inline and never charges the future counter",
	}}.replay(t)
}

// DML row boundary at 10,000 and 10,001 inserted rows. Strict mode charges heap
// per allocation, so building the lists dominates; the family runs apart.
func TestLimitsDMLRowEdgesNativeConformance(t *testing.T) {
	edgeFamily{dir: "testdata/conformance/limits_dml_row_edges"}.replay(t, nativeAPIs50Through68()...)
}

// Row counters over a 60,000-row table: query rows, locator rows and DML rows.
func TestLimitsRowEdgesNativeConformance(t *testing.T) {
	edgeFamily{dir: "testdata/conformance/limits_row_edges"}.replay(t)
}

func TestSOSLIsTestEdgesNativeConformance(t *testing.T) {
	edgeFamily{dir: "testdata/conformance/sosl_istest_edges"}.replay(t, nativeAPIs50Through68()...)
}

func TestTestBoundaryEdgesNativeConformance(t *testing.T) {
	// A depth failure unwinds every nested activation: only the DML statement in
	// the outermost trigger sees it (trm_catch, trm_partial; trigger_depth_unwind).
	edgeFamily{dir: "testdata/conformance/test_boundary_edges"}.replay(t, nativeAPIs50Through68()...)
}

func TestSOSLSearchMatrixNativeConformance(t *testing.T) {
	edgeFamily{dir: "testdata/conformance/sosl_search_matrix", skip: map[string]string{
		"of_0/anonymous": "equally relevant matches come back in index relevance order, which is not modeled",
	}, checkGap: checkSOSLUnorderedWindow}.replay(t, nativeAPIs50Through68()...)
}

// of_0 requests one Account without ORDER BY. rtd_where records all seeded
// Account names starting with the same search term. Verify a single candidate
// on both sides, retaining the exact hosted winner in the matrix.
func checkSOSLUnorderedWindow(t *testing.T, key edgeKey, got string, rows map[edgeKey]edgeRow) {
	t.Helper()
	if key.id != "of_0" || key.route != "anonymous" {
		return
	}
	candidates := rows[edgeKey{"rtd_where", key.api, key.route}]
	names, ok := strings.CutPrefix(candidates.observation, "1|")
	allowed := strings.Split(names, ",")
	for _, winner := range []string{got, rows[key].observation} {
		if !ok || !slices.Contains(allowed, winner) {
			t.Errorf("expected one Account from native org.tsv:%d, got %q", candidates.line, winner)
		}
	}
}

func TestSOSLCandidateCapsNativeConformance(t *testing.T) {
	edgeFamily{dir: "testdata/conformance/sosl_candidate_caps"}.replay(t)
}

// Governor caps and messages inside Queueable, future, Batch and finalizer
// transactions. The anonymous rows record the job status the org reported;
// the @IsTest rows run the same job at stopTest.
func TestAsyncLimitMessagesNativeConformance(t *testing.T) {
	var apis []string
	for major := 50; major <= 68; major++ {
		apis = append(apis, fmt.Sprintf("%d.0", major))
	}
	edgeFamily{
		dir:           "testdata/conformance/async_limit_messages",
		cpuExhaustion: map[string]bool{"a_cpu_q": true, "a_cpu_f": true},
	}.replay(t, apis...)
}
