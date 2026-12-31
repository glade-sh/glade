package dml

import (
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/storage"
)

func roundCreate(name string) storage.FlowStep {
	return storage.FlowStep{Kind: "recordCreate", RecordCreate: storage.FlowRecordCreate{Name: name, ObjectName: "Log__c"}}
}

func TestFlowCreatesNeedRounds(t *testing.T) {
	get := storage.FlowStep{Kind: "recordLookup", RecordLookup: storage.FlowRecordLookup{Name: "Find", ObjectName: "Log__c"}}
	loop := func(steps ...storage.FlowStep) storage.FlowStep {
		return storage.FlowStep{Kind: "loop", Loop: storage.FlowLoop{Name: "Each", Steps: steps}}
	}
	choose := func(paths ...[]storage.FlowStep) storage.FlowStep {
		step := storage.FlowStep{Kind: "decision"}
		for _, path := range paths {
			step.Branches = append(step.Branches, storage.FlowBranch{Steps: path})
		}
		return step
	}
	to := storage.FlowStep{Kind: "reference", Target: "rest"}
	read := roundCreate("Make")
	read.RecordCreate.AssignRecordIDToReference = "made"
	faulted := roundCreate("Make")
	faulted.FaultBranch = []storage.FlowStep{roundCreate("Other")}
	for name, tc := range map[string]struct {
		steps []storage.FlowStep
		want  bool
	}{
		"create":           {[]storage.FlowStep{roundCreate("Make")}, false},
		"get create":       {[]storage.FlowStep{get, roundCreate("Make")}, false},
		"create get":       {[]storage.FlowStep{roundCreate("Make"), get}, true},
		"read id":          {[]storage.FlowStep{read, {Kind: "assignment", Assignment: storage.FlowAssignment{Target: "copy", SourceField: "made"}}}, true},
		"fault path":       {[]storage.FlowStep{faulted}, true},
		"loop get create":  {[]storage.FlowStep{loop(get, roundCreate("Make"))}, true},
		"loop create":      {[]storage.FlowStep{loop(roundCreate("Make"))}, false},
		"other path":       {[]storage.FlowStep{choose([]storage.FlowStep{get}, []storage.FlowStep{roundCreate("Make")})}, false},
		"shared rest":      {[]storage.FlowStep{choose([]storage.FlowStep{to}, []storage.FlowStep{roundCreate("Make"), to})}, true},
		"after a decision": {[]storage.FlowStep{choose([]storage.FlowStep{roundCreate("Make")}), get}, true},
	} {
		t.Run(name, func(t *testing.T) {
			e := &Engine{FlowDML: func(string, []storage.Record, Options) ([]Result, error) { return nil, nil }}
			rule := storage.FlowRule{Name: "Rule", RecordTriggerType: "Create", Steps: tc.steps, StepTargets: map[string][]storage.FlowStep{"rest": {get}}}
			if got := e.flowCreatesNeedRounds(rule); got != tc.want {
				t.Errorf("rounds %t, want %t", got, tc.want)
			}
			e.EarlierRefusalsOnly = true
			if e.flowCreatesNeedRounds(rule) {
				t.Error("rounds for Apex saved before API 50")
			}
		})
	}
}

// Each loop body is read once for each state, not twice for each outer body.
func TestFlowCreateRoundsReadNestedLoopsOnce(t *testing.T) {
	for _, inner := range []storage.FlowStep{{Kind: "assignment"}, roundCreate("Make")} {
		steps := []storage.FlowStep{inner}
		for i := range 25 {
			steps = []storage.FlowStep{{Kind: "loop", Loop: storage.FlowLoop{Name: fmt.Sprint("Each", i), Steps: steps}}}
		}
		e := &Engine{FlowDML: func(string, []storage.Record, Options) ([]Result, error) { return nil, nil }}
		done := make(chan bool, 1)
		go func() { done <- e.flowCreatesNeedRounds(storage.FlowRule{Name: "Rule", Steps: steps}) }()
		select {
		case rounds := <-done:
			if rounds {
				t.Errorf("%s: rounds", inner.Kind)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("%s: not done in two seconds", inner.Kind)
		}
	}
}

func TestFlowCreateBatchesKeepElementOrder(t *testing.T) {
	row := func(source storage.ID, element string, visit int) FlowCreateRow {
		return FlowCreateRow{Source: source, element: element, visit: visit}
	}
	for name, tc := range map[string]struct {
		rows []FlowCreateRow
		want [][]int
	}{
		"across interviews": {[]FlowCreateRow{row("a", "A", 1), row("a", "B", 2), row("b", "A", 3), row("b", "B", 4)}, [][]int{{0, 2}, {1, 3}}},
		"element between":   {[]FlowCreateRow{row("a", "A1", 1), row("a", "B", 2), row("a", "A2", 3), row("b", "A2", 4)}, [][]int{{0}, {1}, {2, 3}}},
		"other order":       {[]FlowCreateRow{row("a", "A", 1), row("a", "B", 2), row("b", "B", 3), row("b", "A", 4)}, [][]int{{0}, {1, 2}, {3}}},
		"loop":              {[]FlowCreateRow{row("a", "A", 1), row("a", "A", 2), row("b", "A", 3)}, [][]int{{0, 2}, {1}}},
		"optional first":    {[]FlowCreateRow{row("a", "B", 1), row("b", "A", 2), row("b", "B", 3)}, [][]int{{1}, {0, 2}}},
		"collection":        {[]FlowCreateRow{row("a", "A", 1), row("a", "A", 1), row("a", "B", 2)}, [][]int{{0, 1}, {2}}},
	} {
		if got := flowCreateBatches(tc.rows); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: %v, want %v", name, got, tc.want)
		}
	}
}
