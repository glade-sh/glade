package dml

import (
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// applyFlowCollectionSort orders the collection that the element reads, and cuts it to the
// limit. There is no output of its own, and a copy of the collection stays as it was.
//
// Text is ordered without letter case; of two that differ only there the capital is the
// smaller one. A picklist is ordered by its value. Records without a value come first or
// last as the option says, in both orders, and equal ones keep their places.
//
// NATIVE flow_sort_related/org.tsv sort rows, istest 62.0.
func (e *Engine) applyFlowCollectionSort(proc storage.FlowCollectionProcessor, records []storage.Record, frame *flowFrame) {
	sorted := slices.Clone(records)
	slices.SortStableFunc(sorted, func(a, b storage.Record) int {
		for _, option := range proc.SortOptions {
			left, right := e.flowSortKey(a, option.Field), e.flowSortKey(b, option.Field)
			if noLeft, noRight := left.kind == formulaNull, right.kind == formulaNull; noLeft || noRight {
				if noLeft == noRight {
					continue
				}
				if noLeft == option.EmptyFirst {
					return -1
				}
				return 1
			}
			order := flowSortCompare(left, right)
			if option.Descending {
				order = -order
			}
			if order != 0 {
				return order
			}
		}
		return 0
	})
	if proc.Limit > 0 && len(sorted) > proc.Limit {
		sorted = sorted[:proc.Limit]
	}
	key := flowFrameKey(proc.CollectionReference)
	if collection, held := frame.lookupCollections[key]; held {
		collection.records = sorted
		frame.lookupCollections[key] = collection
		if _, copied := frame.collections[key]; !copied {
			return
		}
	}
	frame.setCollection(proc.CollectionReference, sorted)
}

func (e *Engine) flowSortKey(record storage.Record, field string) formulaValue {
	none := formulaValue{kind: formulaNull}
	object, ok := storage.ResolveObjectName(*e.Org, record.Object)
	if !ok {
		return none
	}
	definition := e.Org.Objects[object].Definition
	name, ok := storage.ResolveFieldName(definition, e.Org.Namespace, field)
	if !ok {
		return none
	}
	value, known := e.flowQueriedFieldValue(record, definition, name)
	if !known || value.Kind == storage.ValueNull || value.Kind == "" || value.Kind == storage.ValueString && value.String == "" {
		return none
	}
	return flowFormulaValue(value)
}

func flowSortCompare(left, right formulaValue) int {
	switch {
	case left.kind == formulaNumber && right.kind == formulaNumber:
		if compareFormulaValues(left, right, "<") {
			return -1
		}
		if compareFormulaValues(left, right, ">") {
			return 1
		}
		return 0
	case left.kind == formulaBool && right.kind == formulaBool:
		switch {
		case left.bool == right.bool:
			return 0
		case right.bool:
			return -1
		}
		return 1
	}
	a, b := left.asString(), right.asString()
	if order := strings.Compare(strings.ToLower(a), strings.ToLower(b)); order != 0 {
		return order
	}
	return strings.Compare(a, b)
}
