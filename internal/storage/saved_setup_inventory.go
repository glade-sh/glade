package storage

import (
	_ "embed"
	"encoding/json"
	"slices"
	"strings"
)

// Stock rows captured by saved Developer inventory queries. The source
// contains relative identities only. Each object lists the APIs whose
// captures show its complete inventory. A row's fields are the captured fields. "__owner"
// names who created the row, and other keys starting with "__" are local
// attributes, not queryable fields.
//
//go:embed seeddata/plain_developer_setup_query_records.json
var savedSetupRows []byte

type savedSetupEntry struct {
	Complete []int            `json:"complete"`
	Rows     []map[string]any `json:"rows"`
}

var savedSetupInventory = func() map[string]savedSetupEntry {
	var inventory map[string]savedSetupEntry
	if err := json.Unmarshal(savedSetupRows, &inventory); err != nil {
		panic(err)
	}
	return inventory
}()

// SavedSetupQuery is what one query reads from a stock inventory.
type SavedSetupQuery struct {
	API int
	// Fields lists every field the query selects, filters or orders by.
	Fields []string
}

// covers reports whether the captures show what the query reads: any
// selection of the captured fields at a captured API.
func (e savedSetupEntry) covers(q SavedSetupQuery) bool {
	if !slices.Contains(e.Complete, q.API) {
		return false
	}
	for _, field := range q.Fields {
		if strings.EqualFold(field, "Id") {
			continue
		}
		captured := false
		for _, row := range e.Rows {
			for name := range row {
				if name == "__owner" {
					name = "CreatedById"
				}
				if !strings.HasPrefix(name, "__") && strings.EqualFold(name, field) {
					captured = true
				}
			}
		}
		if !captured {
			return false
		}
	}
	return true
}

// SavedSetupQueryView projects stock rows without modifying the org's
// records, indexes, object definitions or lazy spread membership. It
// applies only to an empty, catalog-backed object. A record feed also
// requires empty FeedItem and parent tables: the stock posts belong to the
// untouched org.
func SavedSetupQueryView(org *OrgState, name string, user ID, q SavedSetupQuery) *OrgState {
	entry, ok := savedSetupInventory[name]
	if !ok || len(entry.Rows) == 0 || !entry.covers(q) {
		return org
	}
	obj, ok := org.Objects[name]
	if !ok || len(obj.Records) > 0 || obj.Definition.CompleteFieldSnapshot {
		return org
	}
	prefix := obj.Definition.KeyPrefix
	if prefix == "" {
		prefix = StandardKeyPrefix(name)
	}
	if parent, feed := StandardRecordFeedParent(name, obj.Definition.Fields["ParentId"]); feed {
		posts := org.Objects["FeedItem"]
		if len(posts.Records) > 0 || posts.Definition.CompleteFieldSnapshot || len(org.Objects[parent].Records) > 0 {
			return org
		}
		prefix = posts.Definition.KeyPrefix
		if prefix == "" {
			prefix = StandardKeyPrefix("FeedItem")
		}
	}
	if len(prefix) != 3 {
		return org
	}
	records := make(map[ID]Record, len(entry.Rows))
	for i, fields := range entry.Rows {
		if fields["__legacy"] == true && q.API >= 67 {
			continue
		}
		id := seededInventoryID(prefix, 70000+i)
		row := Record{ID: id, Object: name, Fields: make(map[string]Value, len(fields))}
		for field, value := range fields {
			switch field {
			case "__legacy":
			case "__owner":
				switch value {
				case "currentUser":
					row.System.CreatedByID = user
				case "other":
					row.System.CreatedByID = seededInventoryID(org.Objects["User"].Definition.KeyPrefix, 70000)
				}
			default:
				switch x := value.(type) {
				case bool:
					row.Fields[field] = BooleanValue(x)
				case string:
					row.Fields[field] = StringValue(x)
				case float64:
					row.Fields[field] = IntegerValue(int64(x))
				}
			}
		}
		records[id] = row
	}
	view := org.CloneObjectsShallow(0)
	obj.SetRecords(records)
	obj.Indexes = nil
	view.Objects[name] = obj
	return &view
}
