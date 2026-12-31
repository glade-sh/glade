package server

import (
	"net/http"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// A data API insert reaches the update trigger that the record's workflow starts,
// although the object has no insert trigger. NATIVE
// apextest/testdata/conformance/workflow_process_flow_turns/org.tsv refire rows
// have the refusal through Apex.
func TestInsertReachesTheTriggerOfItsWorkflow(t *testing.T) {
	host := newAsyncDrainHostWithFiles(t, "62.0", apexSource("BlockAccount", "trigger", `trigger BlockAccount on Account (before update) {
			for (Account a : Trigger.new) if (a.Description == 'blocked') a.addError('blocked');
		}`))
	account := host.org.Objects["Account"]
	account.Definition.WorkflowRules = []storage.WorkflowRule{{
		Name: "Block", Active: true, Formula: `Name = "stop"`,
		FieldUpdates: []storage.WorkflowFieldUpdate{{Name: "Block", Field: "Description", LiteralValue: "blocked"}},
	}}
	host.org.Objects["Account"] = account
	before := len(host.org.Objects["Account"].Records)
	if got := sendJSON(t, host.handler, http.MethodPost, "/services/data/v62.0/sobjects/Account/", `{"Name":"stop"}`); !strings.Contains(got, "blocked") || !strings.Contains(got, "FIELD_CUSTOM_VALIDATION_EXCEPTION") {
		t.Errorf("refused insert: %.300s", got)
	}
	if n := len(host.org.Objects["Account"].Records); n != before {
		t.Errorf("%d accounts, want %d", n, before)
	}
	saveRecord(t, host.handler, "Account", `{"Name":"go"}`)
}
