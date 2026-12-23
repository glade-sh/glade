package soql

import (
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// Native tie order of a single text ORDER BY key.
//
// NATIVE testdata/conformance/soql_order_text_ties (apextest): text values
// that are equal ignoring case, and exact duplicates, come back in the order
// of the server's in-memory sort. Its input arrives in ascending Id order and
// the sort compares only the ORDER BY key, so ties are not stable:
//
//   - without OFFSET it is the Bentley-McIlroy quicksort (insertion sort
//     below seven rows, a presorted check, a median-of-three or ninther
//     pivot and a three-way partition);
//   - with LIMIT L and more than 2L rows, and no OFFSET, it keeps the first
//     L rows in a bounded heap, also when the rows arrive in key order;
//   - with OFFSET, with or without LIMIT, ties follow Id in the direction
//     of the key.
//
// The rows show this at APIs 50, 51, 55, 59, 60, 62, 65, 66, 67 and 68, in
// anonymous Apex and in tests, typed and dynamic, with and without sharing,
// under runAs (en_US and en_GB users) and from a trigger, @future, Queueable
// and a Batch QueryLocator, with USER_MODE, SECURITY_ENFORCED and
// queryWithBinds, for 2 to 250 rows, with LIMIT around 2L and OFFSET 0, on
// Name, LastName, BillingCity, BillingStreet, Email and a custom text field,
// with and without nulls, and with accented and punctuated values. Every
// other shape keeps the stable sort.
//
// Phone and URL fields are excluded: the rows show Salesforce sorting them
// case-sensitively (every uppercase value first), which is a separate
// behavior this sort does not model, so they keep the stable sort.
// NATIVE soql-order-text-ties-phone-url soql_order_text_ties/widening/org.tsv:2 istest 68.0

// textTieOrderApplies reports whether query is the captured shape: one
// explicit ORDER BY key naming a stored text field of the queried object
// whose display type is not phone or url, an English or unset collation, no
// WHERE or one Id IN list, and no clause that changes how rows are read.
func textTieOrderApplies(org storage.OrgState, definition storage.ObjectDefinition, query Query) bool {
	if len(query.Order) != 1 || query.Order[0].RewrittenAggregate || queryHasAggregates(query) {
		return false
	}
	if query.ForUpdate || query.ForView || query.ForReference || query.AllRows || query.UsingScope != "" ||
		query.DataCategoryGroup != "" || len(query.ChildQueries) != 0 || len(query.Typeofs) != 0 || query.HasFromRelationships() {
		return false
	}
	if query.textComparator != nil && !query.textComparator.english {
		return false
	}
	if query.textComparator == nil && query.textLocale != "" {
		return false
	}
	if !textTieWhereShape(query.Where) {
		return false
	}
	canonical, ok := plainStoredStringOrderField(org, definition, query.Order[0].Field)
	if !ok {
		return false
	}
	display := definition.Fields[canonical].DisplayType
	return !strings.EqualFold(display, "PHONE") && !strings.EqualFold(display, "URL")
}

// textTieWhereShape accepts no WHERE clause or a single Id IN list.
func textTieWhereShape(where *Condition) bool {
	if where == nil {
		return true
	}
	if where.Not || len(where.And) != 0 || len(where.Or) != 0 || where.Subquery != nil || where.Formula != nil {
		return false
	}
	if !strings.EqualFold(where.Op, "IN") {
		return false
	}
	field := where.Field
	if _, unqualified, ok := strings.Cut(field, "."); ok {
		field = unqualified
	}
	return strings.EqualFold(field, "Id")
}

// sortTextTiesNative sorts records, which arrive in ascending Id order, as
// the captured server sort does. It returns false, leaving records unchanged,
// when a value of the key is neither text nor null.
func sortTextTiesNative(org storage.OrgState, definition storage.ObjectDefinition, records []storage.Record, spec OrderSpec, query Query, userIDs ...storage.ID) bool {
	values := make([]storage.Value, len(records))
	for i := range records {
		value, ok := recordValue(org, definition, records[i], spec.Field, userIDs...)
		if !ok {
			value = storage.NullValue()
		}
		if value.Kind != storage.ValueString && value.Kind != storage.ValueNull {
			return false
		}
		values[i] = value
	}
	compare := func(a, b int) int {
		return orderCompareRef(&values[a], &values[b], &spec)
	}
	permuteRecords(records, serverSortIndex(len(records), query, compare))
	return true
}

// serverSortIndex returns the positions of rows after the server's in-memory
// sort of an explicit ORDER BY. The rows arrive in the order the server read
// them, which is ascending Id order for OFFSET.
func serverSortIndex(rows int, query Query, compare func(a, b int) int) []int {
	index := make([]int, rows)
	for i := range index {
		index[i] = i
	}
	switch {
	case query.HasOffset:
		// OFFSET, with or without LIMIT: Id breaks ties in the direction of
		// the key.
		desc := query.Order[0].Desc
		slices.SortFunc(index, func(a, b int) int {
			if cmp := compare(a, b); cmp != 0 {
				return cmp
			}
			if desc {
				return b - a
			}
			return a - b
		})
	case query.HasLimit && query.Limit > 0 && rows > 2*query.Limit:
		index = boundedTextTieTop(index, query.Limit, compare)
	default:
		quicksortTextTies(index, compare)
	}
	return index
}

// quicksortTextTies is the Bentley-McIlroy quicksort the captured rows
// show, on a slice of row positions.
func quicksortTextTies(a []int, compare func(a, b int) int) {
	for {
		n := len(a)
		if n < 7 {
			for m := 1; m < n; m++ {
				for l := m; l > 0 && compare(a[l-1], a[l]) > 0; l-- {
					a[l], a[l-1] = a[l-1], a[l]
				}
			}
			return
		}
		presorted := true
		for m := 1; m < n; m++ {
			if compare(a[m-1], a[m]) > 0 {
				presorted = false
				break
			}
		}
		if presorted {
			return
		}
		med3 := func(i, j, k int) int {
			if compare(a[i], a[j]) < 0 {
				if compare(a[j], a[k]) < 0 {
					return j
				}
				if compare(a[i], a[k]) < 0 {
					return k
				}
				return i
			}
			if compare(a[j], a[k]) > 0 {
				return j
			}
			if compare(a[i], a[k]) < 0 {
				return i
			}
			return k
		}
		m := n / 2
		if n > 7 {
			l, r := 0, n-1
			if n > 40 {
				d := n / 8
				l = med3(l, l+d, l+2*d)
				m = med3(m-d, m, m+d)
				r = med3(r-2*d, r-d, r)
			}
			m = med3(l, m, r)
		}
		a[0], a[m] = a[m], a[0]
		pa, pb := 1, 1
		pc, pd := n-1, n-1
		for {
			for pb <= pc {
				cmp := compare(a[pb], a[0])
				if cmp > 0 {
					break
				}
				if cmp == 0 {
					a[pa], a[pb] = a[pb], a[pa]
					pa++
				}
				pb++
			}
			for pb <= pc {
				cmp := compare(a[pc], a[0])
				if cmp < 0 {
					break
				}
				if cmp == 0 {
					a[pc], a[pd] = a[pd], a[pc]
					pd--
				}
				pc--
			}
			if pb > pc {
				break
			}
			a[pb], a[pc] = a[pc], a[pb]
			pb++
			pc--
		}
		swapRun := func(i, j, count int) {
			for t := 0; t < count; t++ {
				a[i+t], a[j+t] = a[j+t], a[i+t]
			}
		}
		d1 := min(pa, pb-pa)
		swapRun(0, pb-d1, d1)
		d1 = min(pd-pc, n-pd-1)
		swapRun(pb, n-d1, d1)
		left, right := pb-pa, pd-pc
		if left <= right {
			if left > 1 {
				quicksortTextTies(a[:left], compare)
			}
			if right <= 1 {
				return
			}
			a = a[n-right:]
			continue
		}
		if right > 1 {
			quicksortTextTies(a[n-right:], compare)
		}
		if left <= 1 {
			return
		}
		a = a[:left]
	}
}

// boundedTextTieTop returns the first bound positions in order, then the
// rest, as the captured bounded heap does for LIMIT bound over more than
// 2*bound rows. The heap is ordered worst-first.
func boundedTextTieTop(positions []int, bound int, compare func(a, b int) int) []int {
	worse := func(a, b int) int { return -compare(a, b) }
	heap := make([]int, 0, bound)
	var dropped []int
	replaceTop := func(item, size int) {
		i := 0
		for {
			j := 2*i + 1
			if j >= size {
				break
			}
			if j+1 < size && worse(heap[j], heap[j+1]) > 0 {
				j++
			}
			if worse(item, heap[j]) <= 0 {
				break
			}
			heap[i] = heap[j]
			i = j
		}
		heap[i] = item
	}
	for _, item := range positions {
		if len(heap) < bound {
			heap = append(heap, item)
			j := len(heap) - 1
			for j > 0 {
				parent := (j - 1) / 2
				if worse(item, heap[parent]) >= 0 {
					break
				}
				heap[j] = heap[parent]
				j = parent
			}
			heap[j] = item
			continue
		}
		if worse(item, heap[0]) <= 0 {
			dropped = append(dropped, item)
			continue
		}
		dropped = append(dropped, heap[0])
		replaceTop(item, len(heap))
	}
	for size := len(heap); size > 1; {
		top := heap[0]
		size--
		replaceTop(heap[size], size)
		heap[size] = top
	}
	return append(heap, dropped...)
}
