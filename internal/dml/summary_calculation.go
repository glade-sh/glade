package dml

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// The field resolution and input rules are the same for a read and a save.
type summaryCalculation struct {
	child, fk, parent, operation string
	amount                       *summaryAmount
	filters                      summaryFilters
	scale                        int
	longest                      bool // The field has no decimal places, so a sum has those of its longest amount.
	plain                        bool // The lowest or highest of such sums. No row has one with places.
	token                        storage.RecordsToken
	index                        *storage.ChildIndex
	totals                       map[storage.ID]*summaryAccumulator
}

func (e *Engine) summaryCalculation(relation summaryRelation) (*summaryCalculation, bool) {
	childObject, childField := splitSummaryQualifiedField(relation.field.SummarizedField)
	fkObject, fkField := splitSummaryQualifiedField(relation.field.SummaryForeignKey)
	operation := strings.ToLower(strings.TrimSpace(relation.field.SummaryOperation))
	if childObject == "" && operation == "count" {
		childObject = fkObject
	}
	if childObject == "" || fkObject == "" || fkField == "" || !strings.EqualFold(childObject, fkObject) {
		return nil, false
	}
	canonicalChild, ok := storage.ResolveObjectName(*e.Org, childObject)
	if !ok {
		return nil, false
	}
	childState := e.Org.Objects[canonicalChild]
	childFieldName := ""
	if childField != "" {
		childFieldName, ok = storage.ResolveFieldName(childState.Definition, e.Org.Namespace, childField)
		if !ok {
			return nil, false
		}
	}
	fkFieldName, ok := storage.ResolveFieldName(childState.Definition, e.Org.Namespace, fkField)
	if !ok {
		return nil, false
	}
	if relation.fkFieldName != "" {
		fkFieldName = relation.fkFieldName
	}

	// Code saved before API 50 keeps the totals of Glade 0.5.4.
	noPlaces := !e.EarlierRefusalsOnly && hasNoPlaces(e.Org, relation.field)
	return &summaryCalculation{
		child: canonicalChild, fk: fkFieldName, parent: relation.parentObject, operation: operation,
		amount:  newSummaryAmount(e.Org, childState.Definition, childFieldName),
		filters: newSummaryFilters(e.Org, childState.Definition, relation.field.SummaryFilterItems),
		scale:   summaryScale(operation, relation.field, childState.Definition, childFieldName),
		longest: noPlaces && (operation == "" || operation == "sum"),
		plain:   noPlaces && (operation == "min" || operation == "max") && childState.Definition.Fields[childFieldName].Type == storage.FieldSummary,
	}, true
}

func (c *summaryCalculation) contribution(row storage.Record) (storage.Value, bool) {
	if !c.filters.match(row) {
		return storage.Value{}, false
	}
	if c.operation == "count" && c.amount.name == "" {
		return storage.Value{}, true
	}
	return c.amount.of(row)
}

func (c *summaryCalculation) add(acc *summaryAccumulator, row storage.Record) {
	if value, ok := c.contribution(row); ok {
		acc.add(c.operation, value)
		if c.longest {
			acc.notePlaces(value, 1)
		}
	}
}

func (c *summaryCalculation) result(acc *summaryAccumulator) (storage.Value, bool) {
	value, ok := acc.value(c.operation)
	if !ok {
		return value, false
	}
	if c.longest {
		// 10.0 + 2 + 3.00 is 15.00. NATIVE total_places/org.tsv
		return summaryValueAtScale(value, acc.longest()), true
	}
	if c.plain {
		return withoutPlaces(value), true
	}
	return summaryValueAtScale(value, c.scale), true
}

func (c *summaryCalculation) recount(e *Engine, child storage.ObjectState, index *storage.ChildIndex, id storage.ID) summaryAccumulator {
	var acc summaryAccumulator
	visited := 0
	for key := range index.IDs(id) {
		row := child.Records[key]
		visited++
		// A table imported with both ID spellings prefers an exact match.
		if row.System.IsDeleted || !c.belongs(e, &row, id) {
			continue
		}
		c.add(&acc, row)
	}
	if e.summaryScan != nil {
		e.summaryScan(c.child, visited)
	}
	return acc
}

func (c *summaryCalculation) evaluate(e *Engine, ids map[storage.ID]bool, changes []summaryRowChange) (map[storage.ID]storage.Value, bool) {
	child := e.Org.Objects[c.child]
	values := make(map[storage.ID]storage.Value, len(ids))
	// Validate membership once per save and again after any unknown write.
	if len(changes) != 0 {
		c.advance(child, changes)
	}
	if c.index == nil {
		c.index = child.LiveChildren(c.fk)
	}
	if c.index != nil {
		for id := range ids {
			acc := c.totals[id]
			if acc != nil {
				for _, change := range changes {
					if !c.change(e, child, id, acc, change) {
						acc = nil
						break
					}
				}
			}
			if acc == nil {
				total := c.recount(e, child, c.index, id)
				acc = &total
				if c.totals != nil {
					c.totals[id] = acc
				}
			}
			value, ok := c.result(acc)
			if !ok {
				return nil, false
			}
			values[id] = value
		}
		return values, true
	}

	// Tables without a clock have no reliable history. Scan once for all parents.
	acc := make(map[storage.ID]*summaryAccumulator, len(ids))
	for id := range ids {
		acc[id] = &summaryAccumulator{}
	}
	if e.summaryScan != nil {
		e.summaryScan(c.child, len(child.Records))
	}
	for _, row := range child.Records {
		if row.System.IsDeleted {
			continue
		}
		id := idFromStorageValue(row.Fields[c.fk])
		if parent, ok := e.Org.Objects[c.parent]; ok {
			if stored, _, ok := storage.LookupRecordByID(parent.Records, id); ok {
				id = stored
			}
		}
		if id != "" && ids[id] {
			c.add(acc[id], row)
		}
	}
	for id, total := range acc {
		value, ok := c.result(total)
		if !ok {
			return nil, false
		}
		values[id] = value
	}
	return values, true
}
