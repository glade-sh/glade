package automation

import (
	"strconv"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// flowCollectionFilterOutputs declares what a Collection Filter gives: a collection with
// the name of the element, of the object of its current item. The input stays as it is.
func flowCollectionFilterOutputs(raw flowXML, variables map[string]flowVariableXML) {
	for _, proc := range raw.CollectionProcessors {
		item := variables[strings.ToLower(strings.TrimSpace(proc.CurrentItem))]
		name := strings.TrimSpace(proc.Name)
		if name == "" || !flowIsCollectionFilter(proc) || strings.TrimSpace(item.ObjectType) == "" {
			continue
		}
		if _, declared := variables[strings.ToLower(name)]; !declared {
			variables[strings.ToLower(name)] = flowVariableXML{Name: name, DataType: "SObject", ObjectType: item.ObjectType, IsCollection: true}
		}
	}
}

func flowIsCollectionFilter(proc flowCollectionProcessorXML) bool {
	return strings.EqualFold(strings.TrimSpace(proc.ProcessorType), "FilterCollectionProcessor")
}

// modeledFlowCollectionFilter reads a Collection Filter. Its conditions are those of a
// decision about the current item. NATIVE flow_collection_filter/org.tsv, 50.0 and 62.0.
func modeledFlowCollectionFilter(raw flowXML, proc flowCollectionProcessorXML, variables map[string]flowVariableXML) (storage.FlowCollectionProcessor, bool) {
	name := firstNonBlank(proc.Name, proc.Label)
	item, collection := strings.TrimSpace(proc.CurrentItem), strings.TrimSpace(proc.CollectionReference)
	if name == "" || item == "" || collection == "" || len(proc.Conditions) == 0 || !flowIsCollectionFilter(proc) || !storage.FlowLogicValid(proc.ConditionLogic, len(proc.Conditions)) {
		return storage.FlowCollectionProcessor{}, false
	}
	out := storage.FlowCollectionProcessor{Name: name, ProcessorType: "filter", CollectionReference: collection, TargetCollection: name, CurrentItem: item}
	if logic := strings.TrimSpace(proc.ConditionLogic); !strings.EqualFold(logic, "and") {
		out.CriteriaLogic = logic
	}
	scalars := make(map[string]bool)
	for name, variable := range variables {
		if !variable.IsCollection && !strings.EqualFold(variable.DataType, "SObject") {
			scalars[strings.ToLower(name)] = true
		}
	}
	interview := flowInterviewFormulas(raw, scalars)
	for _, condition := range proc.Conditions {
		criterion, ok := flowDecisionCondition(raw, condition, interview, variables, false)
		if !ok {
			return storage.FlowCollectionProcessor{}, false
		}
		out.Criteria = append(out.Criteria, criterion)
	}
	return out, true
}

type flowSortOptionXML struct {
	Field      string `xml:"sortField"`
	Order      string `xml:"sortOrder"`
	EmptyFirst bool   `xml:"doesPutEmptyStringAndNullFirst"`
}

// modeledFlowCollectionProcessor reads a Collection Filter or a Collection Sort. The
// mapping of recommendations is no element of these flows.
func modeledFlowCollectionProcessor(raw flowXML, proc flowCollectionProcessorXML, variables map[string]flowVariableXML) (storage.FlowCollectionProcessor, bool) {
	if flowIsCollectionFilter(proc) {
		return modeledFlowCollectionFilter(raw, proc, variables)
	}
	name, collection := firstNonBlank(proc.Name, proc.Label), strings.TrimSpace(proc.CollectionReference)
	if name == "" || collection == "" || len(proc.SortOptions) == 0 || !strings.EqualFold(strings.TrimSpace(proc.ProcessorType), "SortCollectionProcessor") {
		return storage.FlowCollectionProcessor{}, false
	}
	out := storage.FlowCollectionProcessor{Name: name, ProcessorType: "sort", CollectionReference: collection}
	if limit := strings.TrimSpace(proc.Limit); limit != "" {
		count, err := strconv.Atoi(limit)
		if err != nil || count < 0 {
			return storage.FlowCollectionProcessor{}, false
		}
		out.Limit = count
	}
	for _, option := range proc.SortOptions {
		field := strings.TrimSpace(option.Field)
		if field == "" {
			return storage.FlowCollectionProcessor{}, false // A collection of values.
		}
		out.SortOptions = append(out.SortOptions, storage.FlowSortOption{Field: field, Descending: strings.EqualFold(strings.TrimSpace(option.Order), "Desc"), EmptyFirst: option.EmptyFirst})
	}
	return out, true
}
