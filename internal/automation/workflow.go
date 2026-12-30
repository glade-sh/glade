package automation

import (
	"encoding/xml"
	"errors"
	"fmt"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
)

type Index struct {
	AutoResponseRules []storage.AutoResponseRule `json:"autoResponseRules,omitempty"`
	AssignmentRules   []storage.AssignmentRule   `json:"assignmentRules,omitempty"`
	DuplicateRules    []storage.DuplicateRule    `json:"duplicateRules,omitempty"`
	// StandardDuplicateRules is the project's duplicateRules.standard setting.
	StandardDuplicateRules bool                    `json:"standardDuplicateRules,omitempty"`
	Workflows              []Workflow              `json:"workflows,omitempty"`
	Flows                  []Flow                  `json:"flows,omitempty"`
	Diagnostics            []diagnostic.Diagnostic `json:"diagnostics,omitempty"`
	// Noted are the parts of flows that were always left out without a diagnostic. They
	// are apart from Diagnostics because a process with a diagnostic is left unrun.
	// Index.Dropped lists them with the others.
	Noted []diagnostic.Diagnostic `json:"noted,omitempty"`
	// definitions are the objects of the project that the flows were read with.
	definitions map[string]storage.ObjectDefinition
	labels      func() map[string]bool
}

// ObjectDefinitions are the objects of the project that the flows were read with, or nil
// for a project without flows or without objects.
func (idx Index) ObjectDefinitions() map[string]storage.ObjectDefinition { return idx.definitions }

// LabelNames reads the names of the custom labels of the project. It reads the files each
// time.
func (idx Index) LabelNames() map[string]bool {
	if idx.labels == nil {
		return nil
	}
	return idx.labels()
}

// FlowMetadataVersionError reports Flow components rejected by the package
// API version. A runtime or a bound database cannot use that project snapshot.
func (idx Index) FlowMetadataVersionError() error {
	var rejected []string
	for _, d := range idx.Diagnostics {
		if d.Code == flowMetadataVersionDiagnostic {
			rejected = append(rejected, flowFileName(d.File)+": "+d.Message)
		}
	}
	if len(rejected) == 0 {
		return nil
	}
	return errors.New(strings.Join(rejected, "\n"))
}

type Workflow struct {
	ObjectName string                 `json:"objectName"`
	Rules      []storage.WorkflowRule `json:"rules,omitempty"`
	File       string                 `json:"file,omitempty"`
}

type Flow struct {
	ObjectName  string             `json:"objectName"`
	Rules       []storage.FlowRule `json:"rules,omitempty"`
	Declaration *storage.FlowRule  `json:"declaration,omitempty"`
	File        string             `json:"file,omitempty"`
	// noted are the parts that were always left out without a diagnostic; see Index.Noted.
	noted []diagnostic.Diagnostic
	// subflows are the calls of other flows; see noteSubflowsWithoutOrder.
	subflows []flowSubflowXML
	// An entirely omitted flow has no executable rule. Keep its entry
	// criteria and order only for later interviews of the same save.
	omittedSave *storage.FlowRule
}

type workflowXML struct {
	Rules        []workflowRuleXML        `xml:"rules"`
	FieldUpdates []workflowFieldUpdateXML `xml:"fieldUpdates"`
	Alerts       []workflowAlertXML       `xml:"alerts"`
	Tasks        []workflowTaskXML        `xml:"tasks"`
}

type workflowRuleXML struct {
	FullName      string                    `xml:"fullName"`
	Active        bool                      `xml:"active"`
	Formula       string                    `xml:"formula"`
	BooleanFilter string                    `xml:"booleanFilter"`
	CriteriaItems []workflowCriteriaItemXML `xml:"criteriaItems"`
	Actions       []workflowActionXML       `xml:"actions"`
}

type workflowCriteriaItemXML struct {
	Field     string `xml:"field"`
	Operation string `xml:"operation"`
	Value     string `xml:"value"`
}

type workflowActionXML struct {
	Name string `xml:"name"`
	Type string `xml:"type"`
}

type workflowFieldUpdateXML struct {
	FullName     string `xml:"fullName"`
	Name         string `xml:"name"`
	Field        string `xml:"field"`
	LiteralValue string `xml:"literalValue"`
	Formula      string `xml:"formula"`
	SourceField  string `xml:"sourceField"`
}

type workflowAlertXML struct {
	FullName   string                 `xml:"fullName"`
	Name       string                 `xml:"name"`
	Template   string                 `xml:"template"`
	Recipients []workflowRecipientXML `xml:"recipients"`
	CCEmails   []string               `xml:"ccEmails"`
}

type workflowTaskXML struct {
	FullName       string `xml:"fullName"`
	AssignedToType string `xml:"assignedToType"`
	AssignedTo     string `xml:"assignedTo"`
	Description    string `xml:"description"`
	DueDateOffset  string `xml:"dueDateOffset"`
	NotifyAssignee bool   `xml:"notifyAssignee"`
	Priority       string `xml:"priority"`
	Status         string `xml:"status"`
	Subject        string `xml:"subject"`
	Protected      bool   `xml:"protected"`
}

type workflowRecipientXML struct {
	Type      string `xml:"type"`
	Field     string `xml:"field"`
	Recipient string `xml:"recipient"`
}

// LoadProject loads workflow, flow, assignment, duplicate and matching rule metadata.
// The optional reader supplies assignment, duplicate and matching XML from a captured generation.
// A file that cannot be read or parsed is skipped with a GLADEAUTO003 warning naming it;
// the remaining files still load, so one bad file never disables the rest of
// the project's automation.
func LoadProject(p project.Project, metadataReaders ...func(string) ([]byte, error)) (Index, error) {
	readMetadata := p.ReadFile
	if len(metadataReaders) > 0 && metadataReaders[0] != nil {
		readMetadata = metadataReaders[0]
	}
	rules, diagnostics := loadDuplicateRules(p, readMetadata)
	idx := Index{DuplicateRules: rules, Diagnostics: diagnostics, StandardDuplicateRules: p.StandardDuplicateRules}
	idx.AutoResponseRules, diagnostics = loadAutoResponseRules(p, readMetadata)
	idx.Diagnostics = append(idx.Diagnostics, diagnostics...)
	idx.AssignmentRules, diagnostics = loadAssignmentRules(p, readMetadata)
	idx.Diagnostics = append(idx.Diagnostics, diagnostics...)
	workflowUpdates := loadProjectWorkflowFieldUpdates(p.ReadFile, p.WorkflowFiles)
	for _, path := range p.WorkflowFiles {
		workflow, diagnostics, err := loadWorkflowWithUpdates(p.ReadFile, path, workflowUpdates[objectNameFromWorkflowPath(path)])
		if err != nil {
			idx.Diagnostics = append(idx.Diagnostics, loadFailure(path, "workflow", objectNameFromWorkflowPath(path), err))
			continue
		}
		idx.Workflows = append(idx.Workflows, workflow)
		idx.Diagnostics = append(idx.Diagnostics, diagnostics...)
	}
	schemaLoader := newProjectSchemaLoader(p)
	flowDefinitions := flowProjectRelationshipDefinitions(p, schemaLoader)
	idx.definitions = flowDefinitions
	quickActions := loadFlowQuickActions(p, readMetadata)
	flowPaths := make([]string, 0, len(p.FlowFiles))
	for _, path := range p.FlowFiles {
		flow, diagnostics, err := loadFlowWith(p.ReadFile, path, p.SourceAPIVersion, quickActions, flowDefinitions)
		if err != nil {
			idx.Diagnostics = append(idx.Diagnostics, flowLoadFailure(path, err))
			continue
		}
		idx.Flows = append(idx.Flows, flow)
		flowPaths = append(flowPaths, path)
		idx.Diagnostics = append(idx.Diagnostics, diagnostics...)
		idx.Noted = append(idx.Noted, flow.noted...)
	}
	flowValidateProjectTransformTargets(p, &idx)
	if err := leaveUncoveredProcessesUnrun(p.ReadFile, &idx, flowPaths, flowDefinitions, project.EffectiveOrgShapeFeatures(p)); err != nil {
		return Index{}, err
	}
	if err := flowRefsValidateProjectDecisions(p, &idx, schemaLoader); err != nil {
		return Index{}, err
	}
	if err := flowCoreValidateProjectEntries(p, &idx, schemaLoader); err != nil {
		return Index{}, err
	}
	if err := flowCoreValidateProjectConditions(p, &idx, schemaLoader); err != nil {
		return Index{}, err
	}
	if err := flowCoreValidateProjectAssignments(p, &idx); err != nil {
		return Index{}, err
	}
	if err := flowCoreValidateProjectDeleteFilters(p, &idx); err != nil {
		return Index{}, err
	}

	markFlowCallers(idx.Flows)
	noteSubflowsWithoutOrder(&idx)
	idx.labels = func() map[string]bool { return customLabelNames(p, readMetadata) }

	if order := p.ProcessBuilderPackageOrder(); len(order) != 0 {
		packageOrder := make(map[string]int, len(order))
		for i, path := range order {
			packageOrder[path] = i + 1
		}
		processes := make(map[string][]*storage.FlowRule)
		for i := range idx.Flows {
			flow := &idx.Flows[i]
			for j := range flow.Rules {
				rule := &flow.Rules[j]
				if rule.Active && strings.EqualFold(strings.TrimSpace(rule.ProcessType), "Workflow") {
					object := strings.ToLower(flow.ObjectName)
					processes[object] = append(processes[object], rule)
				}
			}
		}
		// Apply registration order to a tied pair in distinct manifest packages.
		for _, pair := range processes {
			if len(pair) != 2 || pair[0].TriggerOrder != pair[1].TriggerOrder {
				continue
			}
			first := packageOrder[p.PackagePathForFile(pair[0].File)]
			second := packageOrder[p.PackagePathForFile(pair[1].File)]
			if first == 0 || second == 0 || first == second {
				continue
			}
			if first > second {
				pair[0], pair[1] = pair[1], pair[0]
			}
			pair[0].ProcessRegistrationOrder, pair[1].ProcessRegistrationOrder = 1, 2
		}
	}
	sort.Slice(idx.Workflows, func(i, j int) bool { return idx.Workflows[i].ObjectName < idx.Workflows[j].ObjectName })
	sort.Slice(idx.Flows, func(i, j int) bool { return idx.Flows[i].ObjectName < idx.Flows[j].ObjectName })
	return idx, nil
}

func ApplyToOrg(org *storage.OrgState, idx Index) {
	if org == nil {
		return
	}
	applyDuplicateRules(org, idx.DuplicateRules)
	org.StandardDuplicateRules = idx.StandardDuplicateRules
	applyAssignmentRules(org, idx.AssignmentRules)
	applyAutoResponseRules(org, idx.AutoResponseRules)
	for _, workflow := range idx.Workflows {
		objectName, ok := storage.ResolveObjectName(*org, workflow.ObjectName)
		if !ok {
			continue
		}
		object := org.Objects[objectName]
		object.Definition.WorkflowRules = append([]storage.WorkflowRule(nil), workflow.Rules...)
		org.Objects[objectName] = object
	}
	flowObjects := make(map[string]bool)
	for _, flow := range idx.Flows {
		if flow.Declaration != nil {
			org.Metadata.FlowDeclarations = append(org.Metadata.FlowDeclarations, *flow.Declaration)
		}
		if strings.TrimSpace(flow.ObjectName) == "" {
			org.Metadata.Flows = append(org.Metadata.Flows, flow.Rules...)
			continue
		}
		objectName, ok := storage.ResolveObjectName(*org, flow.ObjectName)
		if !ok {
			continue
		}
		object := org.Objects[objectName]
		if !flowObjects[objectName] {
			object.Definition.FlowRules = nil
			flowObjects[objectName] = true
		}
		object.Definition.FlowRules = append(object.Definition.FlowRules, flow.Rules...)
		if flow.omittedSave != nil {
			object.Definition.FlowRules = append(object.Definition.FlowRules, *flow.omittedSave)
		}
		org.Objects[objectName] = object
	}
}

func loadWorkflowWithUpdates(read func(string) ([]byte, error), path string, externalUpdates map[string]storage.WorkflowFieldUpdate) (Workflow, []diagnostic.Diagnostic, error) {
	data, err := read(path)
	if err != nil {
		return Workflow{}, nil, err
	}
	var raw workflowXML
	if err := xml.Unmarshal(data, &raw); err != nil {
		return Workflow{}, nil, err
	}
	updates := make(map[string]storage.WorkflowFieldUpdate, len(externalUpdates)+len(raw.FieldUpdates))
	for name, update := range externalUpdates {
		updates[name] = update
	}
	mergeWorkflowFieldUpdates(updates, raw.FieldUpdates)
	alerts := make(map[string]storage.WorkflowEmailAlert, len(raw.Alerts))
	for _, rawAlert := range raw.Alerts {
		alert := storage.WorkflowEmailAlert{
			Name:     firstNonBlank(rawAlert.FullName, rawAlert.Name),
			Template: strings.TrimSpace(rawAlert.Template),
		}
		for _, rawRecipient := range rawAlert.Recipients {
			recipient := storage.WorkflowEmailRecipient{
				Type:      strings.TrimSpace(rawRecipient.Type),
				Field:     trimObjectPrefix(strings.TrimSpace(rawRecipient.Field)),
				Recipient: strings.TrimSpace(rawRecipient.Recipient),
			}
			if recipient.Type != "" || recipient.Field != "" || recipient.Recipient != "" {
				alert.Recipients = append(alert.Recipients, recipient)
			}
		}
		if alert.Name == "" {
			continue
		}
		alerts[strings.ToLower(alert.Name)] = alert
	}
	workflow := Workflow{ObjectName: objectNameFromWorkflowPath(path), File: path}
	diagnostics := make([]diagnostic.Diagnostic, 0)
	tasks := make(map[string]storage.WorkflowTask, len(raw.Tasks))
	for _, rawTask := range raw.Tasks {
		task := storage.WorkflowTask{
			Name:           firstNonBlank(rawTask.FullName, ""),
			AssignedToType: strings.TrimSpace(rawTask.AssignedToType),
			AssignedTo:     strings.TrimSpace(rawTask.AssignedTo),
			Description:    strings.TrimSpace(rawTask.Description),
			NotifyAssignee: rawTask.NotifyAssignee,
			Priority:       strings.TrimSpace(rawTask.Priority),
			Status:         strings.TrimSpace(rawTask.Status),
			Subject:        strings.TrimSpace(rawTask.Subject),
			Protected:      rawTask.Protected,
		}
		if rawOffset := strings.TrimSpace(rawTask.DueDateOffset); rawOffset != "" {
			offset, err := strconv.Atoi(rawOffset)
			if err != nil {
				diagnostics = append(diagnostics, unsupported(path, task.Name, fmt.Sprintf("workflow task %q has invalid dueDateOffset %q", task.Name, rawOffset)))
				continue
			}
			task.DueDateOffset = offset
			task.HasDueDateOffset = true
		}
		if task.Name == "" {
			continue
		}
		tasks[strings.ToLower(task.Name)] = task
	}
	for _, rawRule := range raw.Rules {
		rule := storage.WorkflowRule{
			Name:          firstNonBlank(rawRule.FullName, filepath.Base(path)),
			Active:        rawRule.Active,
			Formula:       strings.TrimSpace(rawRule.Formula),
			BooleanFilter: strings.TrimSpace(rawRule.BooleanFilter),
			Criteria:      ruleCriteriaItems(objectNameFromWorkflowPath(path), rawRule.CriteriaItems),
		}
		ruleCanRunActions := rawRule.Active && len(rawRule.Actions) > 0
		if ruleCanRunActions && !workflowBooleanFilterSupported(rawRule.BooleanFilter, len(rawRule.CriteriaItems)) {
			diagnostics = append(diagnostics, unsupported(path, rule.Name, "workflow booleanFilter is not supported; only AND, OR and brackets are"))
			continue
		}
		for _, action := range rawRule.Actions {
			actionType := strings.TrimSpace(action.Type)
			if strings.EqualFold(actionType, "FieldUpdate") {
				update, ok := updates[strings.ToLower(strings.TrimSpace(action.Name))]
				if !ok {
					if ruleCanRunActions {
						diagnostics = append(diagnostics, unsupported(path, rule.Name, fmt.Sprintf("workflow field update %q was not found", action.Name)))
					}
					continue
				}
				rule.FieldUpdates = append(rule.FieldUpdates, update)
				continue
			}
			if strings.EqualFold(actionType, "Alert") || strings.EqualFold(actionType, "EmailAlert") {
				alert, ok := alerts[strings.ToLower(strings.TrimSpace(action.Name))]
				if !ok {
					if ruleCanRunActions {
						diagnostics = append(diagnostics, unsupported(path, rule.Name, fmt.Sprintf("workflow email alert %q was not found", action.Name)))
					}
					continue
				}
				rule.EmailAlerts = append(rule.EmailAlerts, alert)
				continue
			}
			if strings.EqualFold(actionType, "Task") {
				task, ok := tasks[strings.ToLower(strings.TrimSpace(action.Name))]
				if !ok {
					if ruleCanRunActions {
						diagnostics = append(diagnostics, unsupported(path, rule.Name, fmt.Sprintf("workflow task %q was not found", action.Name)))
					}
					continue
				}
				rule.Tasks = append(rule.Tasks, task)
				continue
			}
			{
				if ruleCanRunActions {
					diagnostics = append(diagnostics, unsupported(path, rule.Name, fmt.Sprintf("workflow action type %q is not supported", action.Type)))
				}
				continue
			}
		}
		if len(rule.FieldUpdates) > 0 || len(rule.EmailAlerts) > 0 || len(rule.Tasks) > 0 {
			workflow.Rules = append(workflow.Rules, rule)
		}
	}
	sort.Slice(workflow.Rules, func(i, j int) bool { return workflow.Rules[i].Name < workflow.Rules[j].Name })
	return workflow, diagnostics, nil
}

// loadProjectWorkflowFieldUpdates skips files it cannot read or parse;
// LoadProject reports each of them when it loads that file.
func loadProjectWorkflowFieldUpdates(read func(string) ([]byte, error), paths []string) map[string]map[string]storage.WorkflowFieldUpdate {
	out := make(map[string]map[string]storage.WorkflowFieldUpdate)
	for _, path := range paths {
		data, err := read(path)
		if err != nil {
			continue
		}
		var raw workflowXML
		if err := xml.Unmarshal(data, &raw); err != nil {
			continue
		}
		objectName := objectNameFromWorkflowPath(path)
		if out[objectName] == nil {
			out[objectName] = make(map[string]storage.WorkflowFieldUpdate)
		}
		mergeWorkflowFieldUpdates(out[objectName], raw.FieldUpdates)
	}
	return out
}

func mergeWorkflowFieldUpdates(updates map[string]storage.WorkflowFieldUpdate, rawUpdates []workflowFieldUpdateXML) {
	for _, rawUpdate := range rawUpdates {
		update := storage.WorkflowFieldUpdate{
			Name:         firstNonBlank(rawUpdate.FullName, rawUpdate.Name),
			Field:        trimObjectPrefix(strings.TrimSpace(rawUpdate.Field)),
			LiteralValue: strings.TrimSpace(rawUpdate.LiteralValue),
			Formula:      strings.TrimSpace(rawUpdate.Formula),
			SourceField:  trimObjectPrefix(strings.TrimSpace(rawUpdate.SourceField)),
		}
		if update.Name == "" || update.Field == "" {
			continue
		}
		updates[strings.ToLower(update.Name)] = update
	}
}

func unsupported(path, rule, message string) diagnostic.Diagnostic {
	if rule != "" {
		message = rule + ": " + message
	}
	return diagnostic.Diagnostic{Severity: diagnostic.Warning, Code: "GLADEAUTO001", Message: message, File: path}
}

// FileNotLoadedCode is the code of an automation file that could not be loaded.
const FileNotLoadedCode = "GLADEAUTO003"

// loadFailure reports an automation file that could not be read or parsed.
// Nothing in the file runs; every other automation file still loads.
func loadFailure(path, kind, name string, err error) diagnostic.Diagnostic {
	message := fmt.Sprintf("%s file could not be loaded and will not run: %v", kind, err)
	if name != "" {
		message = name + ": " + message
	}
	return diagnostic.Diagnostic{Severity: diagnostic.Warning, Code: FileNotLoadedCode, Message: message, File: path}
}

func objectNameFromWorkflowPath(path string) string {
	base := filepath.Base(path)
	base = strings.TrimSuffix(base, ".workflow-meta.xml")
	base = strings.TrimSuffix(base, ".workflow")
	return base
}

func workflowBooleanFilterSupported(filter string, criteriaItems int) bool {
	filter = strings.TrimSpace(filter)
	if filter == "" {
		return true
	}
	if strings.Count(filter, "(") != strings.Count(filter, ")") {
		return false
	}
	filter = strings.ReplaceAll(filter, "(", " ")
	filter = strings.ReplaceAll(filter, ")", " ")
	tokens := strings.Fields(filter)
	if len(tokens) == 0 {
		return true
	}
	expectCriterion := true
	for _, token := range tokens {
		if expectCriterion {
			index, ok := parseWorkflowBooleanCriterion(token)
			if !ok || index < 1 || index > criteriaItems {
				return false
			}
			expectCriterion = false
			continue
		}
		if !strings.EqualFold(token, "AND") && !strings.EqualFold(token, "OR") {
			return false
		}
		expectCriterion = true
	}
	return !expectCriterion
}

func parseWorkflowBooleanCriterion(token string) (int, bool) {
	if token == "" {
		return 0, false
	}
	out := 0
	for _, r := range token {
		if r < '0' || r > '9' {
			return 0, false
		}
		out = out*10 + int(r-'0')
	}
	return out, true
}

func trimObjectPrefix(field string) string {
	if dot := strings.LastIndex(field, "."); dot >= 0 && dot < len(field)-1 {
		return field[dot+1:]
	}
	return field
}

func firstNonBlank(values ...string) string {
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

// loadProjectSchema is the schema loader the automation index uses; tests
// replace it to observe how often a project load reads its schema.
var loadProjectSchema = schema.LoadProject

// projectSchemaLoader hands the same project schema to every Flow validation
// pass of one LoadProject call. The passes each used to load the schema from
// disk, which re-read every object and field file and re-scanned the project
// tree for org shape evidence.
type projectSchemaLoader struct {
	project project.Project
	once    sync.Once
	schema  schema.Schema
	err     error
}

func newProjectSchemaLoader(p project.Project) *projectSchemaLoader {
	return &projectSchemaLoader{project: p}
}

func (l *projectSchemaLoader) load() (schema.Schema, error) {
	l.once.Do(func() {
		l.schema, l.err = loadProjectSchema(l.project)
	})
	return l.schema, l.err
}
