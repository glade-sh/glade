package dml

import (
	"maps"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// SaveRuns holds checks that need the submitted list before the first write.
// A nested statement has its own checks, even when it shares the journal.
type SaveRuns struct {
	productConflict  bool
	missingPricebook map[storage.ID]struct{}
	foreignPricebook bool
	deletes          *deleteContext
	indexedAt        map[deleteRelation]storage.RecordsToken
	// flowsDone has the records whose flows before the delete RunDeleteFlows
	// has run, until the delete itself.
	flowsDone map[storage.ID]bool
}

// ForgetDeleteFlows ends the attempt that RunDeleteFlows began.
func (s *SaveRuns) ForgetDeleteFlows() { s.flowsDone = nil }

func NewSaveRuns(org *storage.OrgState, op string, records []storage.Record) *SaveRuns {
	e := Engine{Org: org}
	s := &SaveRuns{}
	switch op {
	case "insert":
		s.productConflict = e.workOrderLineProductBatchConflict(records, false)
		s.missingPricebook = e.workOrdersMissingPricebook(records)
		s.foreignPricebook = e.hasForeignPricebookWorkOrderLine(records)
		if !s.foreignPricebook {
			delete(s.missingPricebook, "")
		}
	case "update":
		s.productConflict = e.workOrderLineProductBatchConflict(records, true)
	case "upsert":
		var inserting []storage.Record
		for _, record := range records {
			if record.ID == "" {
				inserting = append(inserting, record)
			}
		}
		s.missingPricebook = e.workOrdersMissingPricebook(inserting)
	}
	return s
}

// HasSeparatedKeys reports whether combining type runs could let a later
// row release an occupied key. This matters even without automation.
// NATIVE mixed_key_exchange/org.tsv:2-5 and mixed_run_checks/org.tsv:3,6.
func HasSeparatedKeys(org *storage.OrgState, records []storage.Record) bool {
	seen := make(map[string]bool)
	for i, record := range records {
		if i > 0 && strings.EqualFold(record.Object, records[i-1].Object) {
			continue
		}
		name, ok := storage.ResolveObjectName(*org, record.Object)
		if !ok {
			continue
		}
		if seen[name] {
			switch materializedDMLObject(name) {
			case bundleConfigObject, bundlePolicyObject:
				return true
			}
			for _, field := range org.Objects[name].Definition.Fields {
				if field.Unique {
					return true
				}
			}
		}
		seen[name] = true
	}
	return false
}

// Keep the initial recycle bin and reuse unchanged child tables. A trigger
// between runs can add or move a reference, even on a different object.
func (s *SaveRuns) deleteContext(e *Engine) *deleteContext {
	if s != nil && s.flowsDone != nil {
		done := s.flowsDone
		s.flowsDone = nil
		ctx := s.deleteContext(e)
		ctx.flowDone = done
		return ctx
	}
	if s == nil {
		return e.buildDeleteContext()
	}
	if s.deletes == nil {
		s.deletes = e.buildDeleteContext()
		s.indexedAt = make(map[deleteRelation]storage.RecordsToken, len(s.deletes.referenceIndex))
		for rel := range s.deletes.referenceIndex {
			s.indexedAt[rel], _ = e.Org.Objects[rel.childObject].RecordsToken()
		}
	} else {
		for rel := range s.deletes.referenceIndex {
			token, tracked := e.Org.Objects[rel.childObject].RecordsToken()
			if tracked && token == s.indexedAt[rel] {
				continue
			}
			s.indexedAt[rel] = token
			s.deletes.referenceIndex[rel] = e.refreshDeleteReferences(rel, s.deletes.deletedDetails[rel])
		}
	}
	// A before-delete Flow can replace indexes during a speculative save.
	ctx := *s.deletes
	ctx.referenceIndex = maps.Clone(ctx.referenceIndex)
	return &ctx
}

func (e *Engine) refreshDeleteReferences(rel deleteRelation, earlier map[storage.ID][]storage.ID) map[storage.ID][]storage.ID {
	live := e.referenceIndexForRelation(rel, nil)
	if earlier == nil || rel.setNull {
		return live
	}
	// Details deleted in this statement still belong to its cascade.
	for parent, ids := range e.indexReferences(rel, true) {
		for _, id := range ids {
			if _, found := slices.BinarySearch(earlier[parent], id); !found {
				live[parent] = append(live[parent], id)
			}
		}
	}
	return live
}
