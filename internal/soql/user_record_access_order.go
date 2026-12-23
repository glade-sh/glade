package soql

import (
	"cmp"
	"slices"

	"github.com/glade-sh/glade/internal/storage"
)

// accessLevelOrder lists the MaxAccessLevel values in sort order.
var accessLevelOrder = []string{"None", "Read", "Edit", "Delete", "Transfer", "All"}

// orderUserRecordAccessRows puts the rows of a direct UserRecordAccess query,
// which arrive in no useful order, in the server's order. The server computes
// the rows from the requested Ids and keeps them in a java.util.HashMap keyed
// by the 15-character RecordId:
//
//   - without OFFSET the rows arrive in the map's iteration order, and LIMIT
//     keeps the first of them. Rows that share a bucket keep the requested
//     order, or ascending RecordId order when the query names a user other
//     than the running one;
//   - with OFFSET, OFFSET 0 included, they arrive in ascending RecordId order;
//   - ORDER BY then sorts them as any other in-memory sort (serverSortIndex),
//     MaxAccessLevel by rank and not by name.
//
// The rows show this at APIs 50, 55, 62, 66, 67 and 68, inline and dynamic,
// for 2 to 200 Ids given as a list, a reversed or repeated list or a Set, of
// one or two objects, and with deleted records, whose rows report no access.
// NATIVE user-record-access-order user_record_access_order/org.tsv:2 istest 50.0
// NATIVE user-record-access-order user_record_access_order/org.tsv:44 istest 50.0
// NATIVE user-record-access-order user_record_access_order/org.tsv:56 istest 50.0
func orderUserRecordAccessRows(org storage.OrgState, definition storage.ObjectDefinition, records []storage.Record, query Query, actor storage.ID) {
	if len(records) < 2 {
		return
	}
	keys := make([]string, len(records))
	hashes := make([]uint32, len(records))
	for i := range records {
		value, _ := records[i].GetField("RecordId")
		keys[i] = recordIDMapKey(value)
		hashes[i] = javaStringHash(keys[i])
	}
	requested := map[string]int{}
	requestedRecordIDs(query.Where, requested)
	var read []int
	if query.HasOffset {
		read = make([]int, len(keys))
		for i := range read {
			read[i] = i
		}
		slices.SortStableFunc(read, func(a, b int) int { return cmp.Compare(keys[a], keys[b]) })
	} else {
		userID, _ := records[0].GetField("UserId")
		named := actor != "" && !storage.IDsEqual(actor, idFromValue(userID))
		read = javaHashMapOrder(hashes, func(a, b int) int {
			if named {
				return cmp.Compare(keys[a], keys[b])
			}
			return cmp.Compare(requested[keys[a]], requested[keys[b]])
		})
	}
	permuteRecords(records, read)
	if len(query.Order) == 0 {
		return
	}
	order := collateOrder(query.Order, query.textComparator)
	values := make([][]storage.Value, len(records))
	for i := range records {
		values[i] = make([]storage.Value, len(order))
		for j := range order {
			value, ok := recordValue(org, definition, records[i], order[j].Field, actor)
			if !ok {
				value = storage.NullValue()
			}
			if userRecordAccessDirectField(order[j].Field) == "maxaccesslevel" {
				value = storage.IntegerValue(int64(slices.Index(accessLevelOrder, value.String)))
			}
			values[i][j] = value
		}
	}
	permuteRecords(records, serverSortIndex(len(records), query, func(a, b int) int {
		for j := range order {
			if c := orderCompareRef(&values[a][j], &values[b][j], &order[j]); c != 0 {
				return c
			}
		}
		return 0
	}))
}

// requestedRecordIDs numbers each RecordId operand by its first position.
func requestedRecordIDs(where *Condition, positions map[string]int) {
	if where == nil {
		return
	}
	for i := range where.And {
		requestedRecordIDs(&where.And[i], positions)
	}
	for i := range where.Or {
		requestedRecordIDs(&where.Or[i], positions)
	}
	if userRecordAccessDirectField(where.Field) != "recordid" {
		return
	}
	for _, value := range where.Values {
		key := recordIDMapKey(value)
		if _, seen := positions[key]; !seen {
			positions[key] = len(positions)
		}
	}
}

func recordIDMapKey(value storage.Value) string {
	text := string(idFromValue(value))
	return text[:min(len(text), 15)]
}

// javaStringHash is java.lang.String.hashCode of an ASCII string.
func javaStringHash(text string) uint32 {
	var hash uint32
	for i := range len(text) {
		hash = 31*hash + uint32(text[i])
	}
	return hash
}

// javaHashMapOrder returns the positions of distinct keys, given their
// hashCode values, in the iteration order of a java.util.HashMap: 16 buckets,
// doubled whenever more than three quarters are used, and insertion order
// within a bucket.
func javaHashMapOrder(hashes []uint32, inserted func(a, b int) int) []int {
	buckets := uint32(16)
	for uint32(len(hashes)) > buckets/4*3 {
		buckets *= 2
	}
	index := make([]int, len(hashes))
	for i := range index {
		index[i] = i
	}
	bucket := func(i int) uint32 { return (hashes[i] ^ hashes[i]>>16) & (buckets - 1) }
	slices.SortStableFunc(index, func(a, b int) int {
		if c := cmp.Compare(bucket(a), bucket(b)); c != 0 {
			return c
		}
		return inserted(a, b)
	})
	return index
}

func permuteRecords(records []storage.Record, index []int) {
	ordered := make([]storage.Record, len(index))
	for i, from := range index {
		ordered[i] = records[from]
	}
	copy(records, ordered)
}
