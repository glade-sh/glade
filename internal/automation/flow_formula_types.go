package automation

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// flowGiveFormulaTypes tells every write of a rule the declared type of the formula that
// it stores: a text field shows "51.000000" for a formula with six decimal places. Two
// formulas with one expression and different types leave it open.
func flowGiveFormulaTypes(raw flowXML, rule *storage.FlowRule, maps ...map[string]string) {
	types := map[string]string{}
	for _, formula := range raw.Formulas {
		declared := flowValueType(raw, flowValueXML{ElementReference: formula.Name})
		for _, expressions := range maps {
			expression := expressions[strings.ToLower(strings.TrimSpace(formula.Name))]
			if known, found := types[expression]; found && known != declared {
				declared = ""
			}
			types[expression] = declared
		}
	}
	delete(types, "")
	if len(types) == 0 {
		return
	}
	give := func(updates []storage.WorkflowFieldUpdate) {
		for i := range updates {
			if updates[i].Formula != "" {
				updates[i].FormulaType = types[updates[i].Formula]
			}
		}
	}
	creates := func(list []storage.FlowRecordCreate) {
		for i := range list {
			give(list[i].InputAssignments)
		}
	}
	var branches func([]storage.FlowBranch)
	var steps func([]storage.FlowStep)
	steps = func(list []storage.FlowStep) {
		for i := range list {
			step := &list[i]
			give(step.FieldUpdates)
			give(step.Action.Inputs)
			give(step.RecordCreate.InputAssignments)
			give(step.RecordUpdate.InputAssignments)
			steps(step.FaultBranch)
			steps(step.Loop.Steps)
			branches(step.Branches)
		}
	}
	branches = func(list []storage.FlowBranch) {
		for i := range list {
			give(list[i].FieldUpdates)
			creates(list[i].RecordCreates)
			steps(list[i].Steps)
		}
	}
	give(rule.FieldUpdates)
	creates(rule.RecordCreates)
	steps(rule.Steps)
	branches(rule.Branches)
	for _, target := range rule.StepTargets {
		steps(target)
	}
	for i := range rule.Paths {
		steps(rule.Paths[i].Steps)
		for _, target := range rule.Paths[i].StepTargets {
			steps(target)
		}
	}
}
