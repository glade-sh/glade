package dml

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// Product and price book entry deletions have dedicated errors for line items.
// The native ProductDelete probe observes both references staying intact after
// rejection, with the opportunity diagnostic preceding the order diagnostic.
func (e *Engine) validateProductDeleteChildren(objectName string, id storage.ID, ctx *deleteContext) error {
	product := objectName == "Product2"
	var message strings.Builder
	referenceField := "PricebookEntryId"
	if product {
		referenceField = "Product2Id"
	}
	if ctx == nil {
		ctx = &deleteContext{}
	}
	parent := e.Org.Objects[objectName]
	parentToken, _ := parent.RecordsToken()
	for _, route := range []struct {
		childObject, parentObject, parentField, parentLabel string
		entryMessage, productType                           string
	}{
		{"OpportunityLineItem", "Opportunity", "OpportunityId", "Name",
			"Products will not be deleted from opportunities. The archived record is still visible from these opportunity products: ", "opportunity"},
		{"OrderItem", "Order", "OrderId", "OrderNumber",
			"Products will not be deleted from orders. The archived record is still visible from these orders.: ", "order"},
	} {
		index := e.productLineReferenceIndex(ctx, deleteRelation{childObject: route.childObject, field: referenceField})
		children := e.Org.Objects[route.childObject].Records
		var lines []storage.Record
		list := func(childID storage.ID) {
			if line, ok := children[childID]; ok && !line.System.IsDeleted {
				lines = append(lines, line)
			}
		}
		// Storage prefers an exact match before falling back to the ID prefix.
		for _, ref := range index.byParent[deleteReferenceID(id)] {
			if _, exact := parent.Records[ref.parentID]; exact && ref.parentID != id {
				continue
			}
			list(ref.childID)
		}
		// A line reaches the record through at most one entry prefix, so the
		// spellings behind that prefix list it once.
		index.entryLines(id, &parent, parentToken, list)
		if len(lines) == 0 {
			continue
		}
		sort.Slice(lines, func(i, j int) bool {
			a, b := lines[i], lines[j]
			if !product {
				leftLookup, _ := a.GetField(route.parentField)
				rightLookup, _ := b.GetField(route.parentField)
				left, right := idFromStorageValue(leftLookup), idFromStorageValue(rightLookup)
				if left != right {
					return left < right
				}
			}
			return a.ID < b.ID
		})
		labels := make([]string, 0, len(lines))
		for _, line := range lines {
			if product && route.childObject == "OrderItem" {
				number, _ := line.GetField("OrderItemNumber")
				labels = append(labels, number.String)
				continue
			}
			parentLookup, _ := line.GetField(route.parentField)
			parent, _ := e.liveRecord(route.parentObject, idFromStorageValue(parentLookup))
			label, _ := parent.GetField(route.parentLabel)
			labels = append(labels, label.String)
		}
		if product {
			record, _ := e.liveRecord(objectName, id)
			productName, _ := record.GetField("Name")
			fmt.Fprintf(&message, "Your attempt to delete %s could not be completed because it is associated with the following %s products.: ", productName.String, route.productType)
		} else {
			message.WriteString(route.entryMessage)
		}
		message.WriteString(strings.Join(labels, ", "))
		message.WriteByte('\n')
	}
	if message.Len() > 0 {
		return dmlError{code: "DELETE_FAILED", message: message.String(), retryPartialTriggers: true}
	}
	return nil
}

type productLineReference struct {
	childID  storage.ID
	parentID storage.ID
}

// One product spelling an ambiguous price entry prefix can resolve to. The
// candidates are sorted by product key, entry prefix and spelling, so the
// spellings one prefix offers for one key form a run. The first candidate of a
// run carries what the delete operation has learned about that run.
type productCandidate struct {
	productKey, entryPrefix, spelling storage.ID
	run                               int32
	// witness is one more than the offset of a spelling last seen naming no
	// stored product exactly.
	witness int32
	// allExact is the index epoch in which every spelling named a stored product.
	allExact uint32
}

// Lines are indexed once: under the product they name, or under the price
// entry prefix whose candidate products are resolved for each deleted record.
type productLineIndex struct {
	byParent      map[storage.ID][]productLineReference
	byEntryPrefix map[storage.ID][]storage.ID
	candidates    []productCandidate
	// The epoch advances whenever the set of stored product IDs may have changed.
	products storage.RecordsToken
	epoch    uint32
}

// Calls list for every line whose price entry prefix can resolve to id. A
// spelling reaches the record when it is the record's own ID, or when it names
// no stored record exactly and storage falls back to the shared prefix.
func (x *productLineIndex) entryLines(id storage.ID, products *storage.ObjectState, token storage.RecordsToken, list func(storage.ID)) {
	if len(x.candidates) == 0 {
		return
	}
	if !token.Valid() || token != x.products {
		x.products = token
		x.epoch++
	}
	key := deleteReferenceID(id)
	start := sort.Search(len(x.candidates), func(i int) bool { return x.candidates[i].productKey >= key })
	for start < len(x.candidates) && x.candidates[start].productKey == key {
		head := &x.candidates[start]
		run := x.candidates[start : start+int(head.run)]
		start += len(run)
		named := sort.Search(len(run), func(i int) bool { return run[i].spelling >= id })
		resolves := named < len(run) && run[named].spelling == id
		if !resolves && head.witness > 0 {
			if _, exact := products.Records[run[head.witness-1].spelling]; !exact {
				resolves = true
			} else {
				head.witness = 0
			}
		}
		if !resolves && !(token.Valid() && head.allExact == x.epoch) {
			for i := range run {
				if _, exact := products.Records[run[i].spelling]; !exact {
					head.witness, resolves = int32(i+1), true
					break
				}
			}
			if !resolves && token.Valid() {
				head.allExact = x.epoch
			}
		}
		if resolves {
			for _, childID := range x.byEntryPrefix[head.entryPrefix] {
				list(childID)
			}
		}
	}
}

// A soft delete keeps every stored product ID, so what the indexes learned
// about exact spellings before the write still holds after it.
func (ctx *deleteContext) carryProductWrite(before, after storage.RecordsToken) {
	if ctx == nil || !after.FollowsOne(before) {
		return
	}
	for _, snapshot := range ctx.productLineReferences {
		if snapshot.index.products == before {
			snapshot.index.products = after
		}
	}
}

type productLineReferenceSnapshot struct {
	children storage.RecordsToken
	entries  storage.RecordsToken
	index    *productLineIndex
}

// Product lookups can depend on both the line items and their price entries.
// Flow, rollback and direct saves invalidate those tokens through record writes.
func (e *Engine) productLineReferenceIndex(ctx *deleteContext, relation deleteRelation) *productLineIndex {
	children := e.Org.Objects[relation.childObject]
	childToken, cacheable := children.RecordsToken()
	entries := e.Org.Objects["PricebookEntry"]
	var entryToken storage.RecordsToken
	if relation.field == "Product2Id" && len(entries.Records) > 0 {
		var tracked bool
		entryToken, tracked = entries.RecordsToken()
		cacheable = cacheable && tracked
	}
	if snapshot, ok := ctx.productLineReferences[relation]; cacheable && ok && snapshot.children == childToken && snapshot.entries == entryToken {
		return snapshot.index
	}
	index := &productLineIndex{byParent: make(map[storage.ID][]productLineReference)}
	add := func(childID, parentID storage.ID) {
		key := deleteReferenceID(parentID)
		index.byParent[key] = append(index.byParent[key], productLineReference{childID: childID, parentID: parentID})
	}
	for childID, child := range children.Records {
		if child.System.IsDeleted {
			continue
		}
		lookup, _ := child.GetField(relation.field)
		if parentID := idFromStorageValue(lookup); parentID != "" {
			add(childID, parentID)
			continue
		}
		if relation.field != "Product2Id" {
			continue
		}
		entryLookup, _ := child.GetField("PricebookEntryId")
		entryID := idFromStorageValue(entryLookup)
		if entryID == "" {
			continue
		}
		// Mirror storage.LookupRecordByID: an exact ID wins, otherwise any
		// stored entry sharing the 15-character prefix can be the one resolved.
		if entry, ok := entries.Records[entryID]; ok {
			productLookup, _ := entry.GetField("Product2Id")
			if parentID := idFromStorageValue(productLookup); parentID != "" {
				add(childID, parentID)
			}
			continue
		}
		if len(entryID) < 15 {
			continue
		}
		// Storage picks an arbitrary entry among same-prefix candidates, so the
		// line is kept once under the prefix and every product those entries
		// name is a candidate.
		if index.byEntryPrefix == nil {
			index.byEntryPrefix = make(map[storage.ID][]storage.ID)
		}
		index.byEntryPrefix[entryID[:15]] = append(index.byEntryPrefix[entryID[:15]], childID)
	}
	if len(index.byEntryPrefix) > 0 {
		index.candidates = entryProductCandidates(&entries, index.byEntryPrefix)
	}
	if cacheable {
		if ctx.productLineReferences == nil {
			ctx.productLineReferences = make(map[deleteRelation]productLineReferenceSnapshot)
		}
		ctx.productLineReferences[relation] = productLineReferenceSnapshot{children: childToken, entries: entryToken, index: index}
	}
	return index
}

// Collects the distinct product spellings named by entries under the prefixes
// lines refer to, sorted so each prefix's spellings for one product key form a run.
func entryProductCandidates(entries *storage.ObjectState, prefixes map[storage.ID][]storage.ID) []productCandidate {
	spelling := func(id storage.ID, entry storage.Record) storage.ID {
		if len(id) < 15 {
			return ""
		}
		if _, used := prefixes[id[:15]]; !used {
			return ""
		}
		productLookup, _ := entry.GetField("Product2Id")
		return idFromStorageValue(productLookup)
	}
	count := 0
	for id, entry := range entries.Records {
		if spelling(id, entry) != "" {
			count++
		}
	}
	candidates := make([]productCandidate, 0, count)
	for id, entry := range entries.Records {
		if product := spelling(id, entry); product != "" {
			candidates = append(candidates, productCandidate{productKey: deleteReferenceID(product), entryPrefix: id[:15], spelling: product})
		}
	}
	slices.SortFunc(candidates, func(a, b productCandidate) int {
		if order := strings.Compare(string(a.productKey), string(b.productKey)); order != 0 {
			return order
		}
		if order := strings.Compare(string(a.entryPrefix), string(b.entryPrefix)); order != 0 {
			return order
		}
		return strings.Compare(string(a.spelling), string(b.spelling))
	})
	candidates = slices.Compact(candidates)
	for start := 0; start < len(candidates); {
		end := start + 1
		for end < len(candidates) && candidates[end].productKey == candidates[start].productKey && candidates[end].entryPrefix == candidates[start].entryPrefix {
			end++
		}
		candidates[start].run = int32(end - start)
		start = end
	}
	return candidates
}
