package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

// NATIVE start-anonymous query_projection_orchestration/org.tsv:250 anonymous
// 68.0 starts a background orchestration through Execute Anonymous.
// NATIVE AnonStageRead apextest/testdata/conformance/orchestration_links/org.tsv:11 anonymous 62.0
// NATIVE AnonStageRead apextest/testdata/conformance/orchestration_links/org.tsv:12 anonymous 67.0
// NATIVE AnonStageRead apextest/testdata/conformance/orchestration_links/org.tsv:13 anonymous 68.0
// NATIVE AnonCommittedRows apextest/testdata/conformance/orchestration_committed_rows/org.tsv:5 anonymous 62.0
// NATIVE AnonCommittedRows apextest/testdata/conformance/orchestration_committed_rows/org.tsv:6 anonymous 67.0
// NATIVE AnonCommittedRows apextest/testdata/conformance/orchestration_committed_rows/org.tsv:7 anonymous 68.0
// Successful requests at 62, 67 and 68, in that order, leave 2, 4 and 6
// rows of each kind: instances, stages and steps. No row reads a failed
// request's rows or a start at another API, so those keep no row.
func TestOrchestrationStartToolingExecuteAnonymousCommitsRows(t *testing.T) {
	root := filepath.Join("..", "apextest", "testdata", "conformance", "nulls_order_orchestration_workitem_parent", "project")
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	sch, err := schema.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	source, err := NewSourceMetadataFromProject(p)
	if err != nil {
		t.Fatal(err)
	}
	index := typesys.Build(p, sch)
	org := apextest.OrgFromIndex(index)
	handler := NewWithSource(&org, source)
	t.Cleanup(func() { handler.Close() })
	handler.SetProjectIndex(index)
	run := func(api, body string) (bool, string) {
		t.Helper()
		rec := httptest.NewRecorder()
		query := url.Values{"anonymousBody": {body}}
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/data/v"+api+"/tooling/executeAnonymous?"+query.Encode(), nil))
		var outcome struct{ Compiled, Success bool }
		if err := json.Unmarshal(rec.Body.Bytes(), &outcome); err != nil || rec.Code != http.StatusOK {
			t.Fatalf("executeAnonymous: status=%d err=%v response=%s", rec.Code, err, rec.Body.String())
		}
		return outcome.Compiled && outcome.Success, rec.Body.String()
	}
	const starts = "for(Integer i=0;i<2;i++){Flow.Interview.createInterview('SyntheticOrchestration',new Map<String,Object>()).start();}"
	// NATIVE anonymous-instance-read query_projection_orchestration/org.tsv:234 anonymous 52.0
	if ok, response := run("52.0", starts+
		`try { Integer n = [SELECT COUNT() FROM FlowOrchestrationInstance]; System.assert(false); }
		catch (QueryException e) { System.assertEquals('sObject type \'FlowOrchestrationInstance\' is not supported.',e.getMessage()); }`); !ok {
		t.Errorf("early instance read: %s", response)
	}
	// NATIVE step_delta orchestration_start_observations/org.tsv:2 anonymous 62.0
	// NATIVE step_delta orchestration_start_observations/org.tsv:3 anonymous 67.0
	// NATIVE step_delta orchestration_start_observations/org.tsv:4 anonymous 68.0
	// NATIVE StageDelta orchestration_runtime/org.tsv:17 anonymous 62.0
	// NATIVE StageDelta orchestration_runtime/org.tsv:18 anonymous 67.0
	// NATIVE StageDelta orchestration_runtime/org.tsv:19 anonymous 68.0
	later := func(api string, rows int) {
		t.Helper()
		for object, want := range map[string]int{"FlowOrchestrationInstance": rows, "FlowOrchestrationStageInstance": rows, "FlowOrchestrationStepInstance": rows} {
			if ok, response := run(api, fmt.Sprintf("System.assertEquals(%d,Database.countQuery('SELECT COUNT() FROM %s'));", want, object)); !ok {
				t.Errorf("later %s read at %s: %s, want %d", object, api, response, want)
			}
		}
	}
	// No stage is written below 62, so nothing is kept.
	if ok, response := run("66.0", starts); !ok {
		t.Fatalf("start at 66.0: %s", response)
	}
	later("66.0", 0)
	committed := 0
	for _, api := range []string{"62.0", "67.0", "68.0"} {
		if ok, response := run(api, starts+
			fmt.Sprintf("System.assertEquals(%d,[SELECT COUNT() FROM FlowOrchestrationInstance]);", committed+2)+
			fmt.Sprintf("System.assertEquals(%d,[SELECT COUNT() FROM FlowOrchestrationStageInstance]);", committed+2)+
			fmt.Sprintf("System.assertEquals(%d,[SELECT COUNT() FROM FlowOrchestrationStepInstance]);", committed+2)+
			"Set<Id> live = new Map<Id, FlowOrchestrationInstance>([SELECT Id FROM FlowOrchestrationInstance]).keySet();"+
			fmt.Sprintf("System.assertEquals(%d,[SELECT COUNT() FROM FlowOrchestrationStageInstance WHERE OrchestrationInstanceId IN :live]);", committed+2)); !ok {
			t.Errorf("start at %s: %s", api, response)
		}
		committed += 2
		later(api, committed)
	}
	// Adjacent APIs read the committed rows too.
	// NATIVE CommittedReadAdjacentApi orchestration_committed_reads/org.tsv:5 anonymous 63.0
	// NATIVE CommittedReadAdjacentApi orchestration_committed_reads/org.tsv:6 anonymous 66.0
	later("63.0", committed)
	later("66.0", committed)
	// A request that fails after its starts commits nothing.
	if ok, _ := run("68.0", starts+"System.assert(false);"); ok {
		t.Fatal("failing request succeeded")
	}
	later("68.0", committed)
}
