package automation

import (
	"encoding/xml"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/storage"
)

// backgroundOrchestrationXML reads the parts of an orchestration that decide
// whether Apex can start it (rule O1 in docs/api68/api68-query-proj-orchestration.md).
type backgroundOrchestrationXML struct {
	APIVersion string `xml:"apiVersion"`
	Label      string `xml:"label"`
	Status     string `xml:"status"`
	Start      struct {
		Connector struct {
			TargetReference string `xml:"targetReference"`
		} `xml:"connector"`
		TriggerType   string     `xml:"triggerType"`
		Object        string     `xml:"object"`
		FilterLogic   string     `xml:"filterLogic"`
		FilterFormula string     `xml:"filterFormula"`
		Filters       []struct{} `xml:"filters"`
		Schedule      []struct{} `xml:"schedule"`
	} `xml:"start"`
	Stages []struct {
		Name  string `xml:"name"`
		Steps []struct {
			Name            string     `xml:"name"`
			ActionName      string     `xml:"actionName"`
			ActionType      string     `xml:"actionType"`
			EntryConditions []struct{} `xml:"entryConditions"`
		} `xml:"stageSteps"`
	} `xml:"orchestratedStages"`
}

// backgroundOrchestration registers an active autolaunched orchestration at
// metadata API 62.0 whose start connects directly to its one stage, holding
// one background step. Native saved-test and anonymous starts of such graphs
// return normally whatever their other decisions, labels, inputs or child
// flow status. Start filters, formulas, record or scheduled triggers, a start
// that reaches the stage through another element, step entry conditions,
// interactive steps, further stages or steps and other metadata versions are
// not captured; those graphs keep the unsupported-orchestration diagnostic.
func backgroundOrchestration(raw flowXML, path string, data []byte) (storage.FlowRule, bool) {
	if raw.ProcessType != "Orchestrator" || !strings.EqualFold(strings.TrimSpace(raw.RunInMode), "SystemModeWithoutSharing") {
		return storage.FlowRule{}, false
	}
	// The captured input starts do not establish a parent output contract.
	for _, variable := range raw.Variables {
		if variable.IsOutput {
			return storage.FlowRule{}, false
		}
	}
	var graph backgroundOrchestrationXML
	if xml.Unmarshal(data, &graph) != nil || !strings.EqualFold(strings.TrimSpace(graph.Status), "Active") ||
		strings.TrimSpace(graph.Start.TriggerType) != "" || strings.TrimSpace(graph.Start.Object) != "" ||
		strings.TrimSpace(graph.Start.FilterLogic) != "" || strings.TrimSpace(graph.Start.FilterFormula) != "" ||
		len(graph.Start.Filters) != 0 || len(graph.Start.Schedule) != 0 || len(graph.Stages) != 1 || len(graph.Stages[0].Steps) != 1 ||
		strings.TrimSpace(graph.Start.Connector.TargetReference) == "" ||
		strings.TrimSpace(graph.Start.Connector.TargetReference) != strings.TrimSpace(graph.Stages[0].Name) ||
		!capturedOrchestrationMetadataAPI(graph.APIVersion) {
		return storage.FlowRule{}, false
	}
	rule := storage.FlowRule{
		Name: flowFileName(path), File: path, Label: graph.Label, Active: true, SourceStatus: strings.TrimSpace(graph.Status),
		APIVersion: raw.APIVersion, ProcessType: raw.ProcessType, RunInMode: raw.RunInMode,
	}
	for _, stage := range graph.Stages {
		for _, step := range stage.Steps {
			if !strings.EqualFold(strings.TrimSpace(step.ActionType), "stepBackground") || len(step.EntryConditions) != 0 {
				return storage.FlowRule{}, false
			}
			rule.Steps = append(rule.Steps, storage.FlowStep{Kind: "backgroundOrchestration", Target: stage.Name,
				Subflow: storage.FlowSubflow{Name: step.Name, FlowName: step.ActionName}})
		}
	}
	return rule, true
}

// capturedOrchestrationMetadataAPI is the one metadata version the native
// orchestration graphs were deployed at (docs/api68/api68-query-proj-orchestration.md).
func capturedOrchestrationMetadataAPI(raw string) bool {
	return (apexversion.Range{Since: 62, Until: 63}).Allows(raw)
}
