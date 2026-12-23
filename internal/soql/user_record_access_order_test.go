package soql

import (
	"encoding/csv"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

var accessOrderObservation = regexp.MustCompile(`^(\S*) in=(\S+) out=(\S*)$`)

func accessOrderInts(t *testing.T, list string) []int {
	t.Helper()
	var out []int
	for _, text := range strings.Split(list, ",") {
		n, err := strconv.Atoi(text)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, n)
	}
	return out
}

// accessOrderID ranks the Id at a requested position. The objects follow
// their key prefixes, Account 001 and Contact 003 before the custom object, and
// Opportunity 006, Lead 00Q, Case 500, Campaign 701 and Contract 800; a list
// requested back to front holds its newest Id first.
func accessOrderID(class, label string, position int) int {
	order := position
	if strings.HasSuffix(label, "Back") {
		order = -position
	}
	switch {
	case strings.HasPrefix(class, "N1UraTie") && strings.HasSuffix(label, "Grouped"):
		return 100*(2-position/8) + order
	case strings.HasPrefix(class, "N1UraTie") && strings.HasSuffix(label, "Back"):
		return 100*(position%3) + order
	case strings.HasPrefix(class, "N1UraTie"):
		return 100*(2-position%3) + order
	case strings.HasPrefix(class, "N1UraKind") && strings.HasSuffix(label, "Back"):
		return 100*[]int{2, 0, 4, 1, 3}[position%5] + order
	case strings.HasPrefix(class, "N1UraKind"):
		return 100*[]int{3, 1, 4, 0, 2}[position%5] + order
	}
	return order
}

// TestUserRecordAccessOrderNativeRows replays the captured Id hashes through
// the map order and the sort. Every observation without OFFSET is checked;
// the end to end test covers OFFSET, which reads the Ids themselves.
//
// NATIVE user-record-access-order user_record_access_order/org.tsv:2 istest 50.0
// NATIVE user-record-access-order user_record_access_order/org.tsv:40 istest 50.0
func TestUserRecordAccessOrderNativeRows(t *testing.T) {
	file, err := os.Open("../apextest/testdata/conformance/user_record_access_order/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma, reader.LazyQuotes = '\t', true
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	size := regexp.MustCompile(`_n\d+$`)
	limitClause := regexp.MustCompile(`LIMIT_(\d+)`)
	limits := map[string]int{"limit3": 3, "goneReadLimit": 7, "goneTrueLimit": 4}
	checked, sorted := 0, 0
	for _, row := range rows[1:] {
		if row[0] == "N1UraRank" {
			continue // checked end to end
		}
		_, observed, _ := strings.Cut(row[5], "OBS|")
		for _, part := range strings.Split(observed, " ; ") {
			match := accessOrderObservation.FindStringSubmatch(part)
			if match == nil {
				continue // a flag list, or the observation the platform cut
			}
			label := match[1]
			if strings.Contains(strings.ToLower(label), "offset") || strings.HasPrefix(label, "id") || label == "byId" || strings.Contains(label, "RecordId") {
				continue // ordered by Id
			}
			input, want := accessOrderInts(t, match[2]), accessOrderInts(t, match[3])
			gone := func(int) bool { return false }
			switch {
			case row[0] == "N1UraGone" && label != "left":
				gone = func(i int) bool { return i%2 == 0 }
			case row[0] == "N1UraSort", strings.HasPrefix(label, "gone"):
				gone = func(i int) bool { return i%3 == 0 }
			}
			var at []int
			var hashes []uint32
			for i, hash := range input {
				// The repeated list holds its Ids twice. Distinct Ids can share a hash.
				if label == "duplicate" && i >= len(input)/2 || strings.Contains(label, "True") && gone(i) {
					continue
				}
				at, hashes = append(at, i), append(hashes, uint32(hash))
			}
			index := javaHashMapOrder(hashes, func(a, b int) int {
				if strings.HasPrefix(label, "other") { // another user's access
					return accessOrderID(row[0], label, at[a]) - accessOrderID(row[0], label, at[b])
				}
				return a - b
			})
			query := Query{Limit: limits[label]}
			if m := limitClause.FindStringSubmatch(label); m != nil {
				query.Limit, _ = strconv.Atoi(m[1])
			}
			query.HasLimit = query.Limit > 0
			if strings.HasPrefix(label, "goneRead") || strings.HasPrefix(label, "ORDER_BY") {
				sign := 1
				if first, _, _ := strings.Cut(size.ReplaceAllString(label, ""), "+"); strings.Contains(first, "Desc") || strings.Contains(first, "DESC") {
					sign = -1
				}
				rank := func(position int) int {
					if gone(at[index[position]]) {
						return 0
					}
					return 1
				}
				order := serverSortIndex(len(index), query, func(a, b int) int { return sign * (rank(a) - rank(b)) })
				for i, from := range order {
					order[i] = index[from]
				}
				index = order
				sorted++
			}
			if query.HasLimit {
				index = index[:min(len(index), query.Limit)]
			}
			got := make([]int, len(index))
			for i, position := range index {
				got[i] = at[position]
			}
			if !slices.Equal(got, want) {
				t.Errorf("%s %s %s\n Glade  %v\n native %v", row[0], row[1], label, got, want)
			}
			checked++
		}
	}
	if checked != 324 || sorted != 90 {
		t.Errorf("checked %d observations, %d of them sorts", checked, sorted)
	}
}

func TestJavaStringHash(t *testing.T) {
	// "Aa" and "BB" share a hash code in Java.
	if javaStringHash("Aa") != 2112 || javaStringHash("BB") != 2112 {
		t.Fatalf("hash codes %d %d, want 2112", javaStringHash("Aa"), javaStringHash("BB"))
	}
}
