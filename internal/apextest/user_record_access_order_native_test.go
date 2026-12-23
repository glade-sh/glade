package apextest

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

var (
	accessOrderPart   = regexp.MustCompile(`^(\S*) in=(\S+) out=(\S*)(?: levels=(\S+))?$`)
	accessOrderTail   = regexp.MustCompile(`^(?:_?ORDER_BY_(\S+?))?(?:_?LIMIT_(\d+))?(?:_?OFFSET_(\d+))?$`)
	accessOrderSize   = regexp.MustCompile(`_n\d+$`)
	accessOrderRanks  = []string{"None", "Read", "Edit", "Delete", "Transfer", "All"}
	accessOrderLevels = []string{"All", "None", "Delete", "Edit", "Transfer", "Read"} // N1UraRank, by requested position
	// The clauses behind the labels that do not spell them out.
	accessOrderClauses = map[string]string{
		"offsetOnly": "OFFSET_3", "offset0": "OFFSET_0", "limitOffset0": "LIMIT_5_OFFSET_0", "limitOffset": "LIMIT_5_OFFSET_4",
		"limitAll": "LIMIT_50", "limitOffsetPastEnd": "LIMIT_50_OFFSET_4", "idDesc": "ORDER_BY_RecordId_DESC",
		"idLimit": "ORDER_BY_RecordId_LIMIT_5", "idOffset": "ORDER_BY_RecordId_LIMIT_5_OFFSET_2", "goneOffset": "LIMIT_6_OFFSET_2",
		"goneReadAsc": "ORDER_BY_HasReadAccess", "goneReadDesc": "ORDER_BY_HasReadAccess_DESC", "goneReadLimit": "ORDER_BY_HasReadAccess_LIMIT_7",
		"goneReadOffset": "ORDER_BY_HasReadAccess_LIMIT_7_OFFSET_2", "goneTrueOffset": "LIMIT_4_OFFSET_2", "goneTrueLimit": "LIMIT_4",
		"byId": "ORDER_BY_RecordId", "byRead": "ORDER_BY_HasReadAccess", "byLevel": "ORDER_BY_MaxAccessLevel_DESC", "offset": "LIMIT_4_OFFSET_3", "limit3": "LIMIT_3",
	}
)

// accessOrderNamed reports an observation of another user's access. Its Ids
// enter the server's map in ascending order, and Glade does not return a row
// for every object yet.
func accessOrderNamed(label string) bool {
	return strings.HasPrefix(label, "other") || strings.HasPrefix(label, "admin")
}

// accessOrderID ranks the Id at a requested position. The objects follow
// their key prefixes, Account 001 and Contact 003 before the custom object, and
// Opportunity 006, Lead 00Q, Case 500, Campaign 701 and Contract 800; a list
// requested back to front holds its newest Id first.
func accessOrderID(class, label string, position int) int {
	switch class {
	case "N1UraRank":
		return []int{4, 1, 5, 3, 0, 2}[position] // Contract, the parent object, its child
	case "N1UraOff", "N1UraSort":
		return -position
	}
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

// accessOrderWant computes the returned positions of one observation from the
// hashes of its own Ids, so it holds for native and Glade Ids alike. ok is
// false where ties go through the server's unstable sort, which
// internal/soql checks against the same rows.
func accessOrderWant(t *testing.T, class, label string, hashes []string, returned []int, levels []string) (want []int, ok bool) {
	t.Helper()
	label = accessOrderSize.ReplaceAllString(label, "")
	observed := label
	if class == "N1UraRank" {
		label = strings.TrimPrefix(strings.TrimPrefix(label, "admin"), "self")
	}
	level := func(i int) int {
		switch {
		case class == "N1UraRank":
			return slices.Index(accessOrderRanks, levels[slices.Index(returned, i)])
		case class == "N1UraGone" && label != "left" && i%2 == 0,
			(class == "N1UraSort" || strings.HasPrefix(label, "gone")) && i%3 == 0:
			return 0
		}
		return 5
	}
	clause, named := accessOrderClauses[label]
	if !named && strings.Contains(label, "_") {
		clause = label
	}
	m := accessOrderTail.FindStringSubmatch(clause)
	if m == nil {
		t.Fatalf("%s: unknown label %q", class, label)
	}
	for i := range hashes {
		// The repeated list holds its Ids twice. Distinct Ids can share a hash.
		if returned != nil && !slices.Contains(returned, i) {
			continue
		}
		if (label != "duplicate" || i < len(hashes)/2) && (!strings.Contains(label, "True") || level(i) > 0) {
			want = append(want, i)
		}
	}
	id := func(i int) int { return accessOrderID(class, observed, i) }
	if m[3] != "" {
		slices.SortFunc(want, func(a, b int) int { return id(a) - id(b) })
	} else {
		buckets := 16
		for 4*len(want) > 3*buckets {
			buckets *= 2
		}
		bucket := func(i int) int {
			n, err := strconv.Atoi(hashes[i])
			if err != nil {
				t.Fatal(err)
			}
			hash := uint32(n)
			return int(hash^hash>>16) % buckets
		}
		slices.SortStableFunc(want, func(a, b int) int {
			if c := bucket(a) - bucket(b); c != 0 {
				return c
			}
			if accessOrderNamed(observed) {
				return id(a) - id(b)
			}
			return a - b
		})
	}
	limit, _ := strconv.Atoi(m[2])
	if m[1] != "" {
		keys := strings.Split(m[1], "+_")
		compare := func(a, b int) int {
			for _, key := range keys {
				field, direction, _ := strings.Cut(key, "_")
				value := func(i int) int { return level(i) }
				switch field {
				case "RecordId":
					value = id
				case "HasReadAccess":
					value = func(i int) int { return min(level(i), 1) }
				case "HasEditAccess":
					value = func(i int) int { return min(level(i)/2, 1) }
				}
				c := value(a) - value(b)
				if strings.HasPrefix(direction, "DESC") {
					c = -c
				}
				if c != 0 {
					return c
				}
			}
			return 0
		}
		ties := slices.ContainsFunc(want, func(a int) bool {
			return slices.ContainsFunc(want, func(b int) bool { return a != b && compare(a, b) == 0 })
		})
		flat := !slices.ContainsFunc(want, func(a int) bool { return compare(a, want[0]) != 0 })
		if ties && m[3] == "" && !flat && (len(want) > 6 || limit > 0 && len(want) > 2*limit) {
			return nil, false
		}
		if m[3] != "" && strings.Contains(keys[0], "DESC") {
			slices.Reverse(want)
		}
		slices.SortStableFunc(want, compare)
	}
	offset, _ := strconv.Atoi(m[3])
	want = want[min(offset, len(want)):]
	if m[2] != "" {
		want = want[:min(limit, len(want))]
	}
	return want, true
}

// readAccessOrderGaps returns the positions Glade gives for each
// "api class observation" of gaps.tsv, the rows that Glade orders differently.
func readAccessOrderGaps(t *testing.T, root string) map[string]string {
	t.Helper()
	gaps := map[string]string{}
	for i, row := range readNativeTSV(t, filepath.Join(root, "gaps.tsv")) {
		for _, api := range strings.Split(row["apis"], ",") {
			key := api + " " + row["class"] + " " + row["observation"]
			if gaps[key] != "" || row["glade"] == "" || row["reason"] == "" {
				t.Fatalf("gaps.tsv:%d: repeated gap, no answer or no reason", i+2)
			}
			gaps[key] = row["glade"]
		}
	}
	return gaps
}

// checkAccessOrder checks one outcome and returns its labels. gaps holds the
// declared differences of the class by label; a gap that no longer differs is
// an error.
func checkAccessOrder(t *testing.T, who, class, outcome string, gaps map[string]string) map[string]bool {
	t.Helper()
	_, observed, found := strings.Cut(outcome, "OBS|")
	if !found {
		t.Errorf("%s %s: no observation: %s", who, class, outcome)
		return nil
	}
	seen := map[string]bool{}
	for _, part := range strings.Split(observed, " ; ") {
		m := accessOrderPart.FindStringSubmatch(part)
		if m == nil {
			continue // a flag list, or the observation the platform cut
		}
		seen[m[1]] = true
		var returned []int
		levels := strings.Split(m[4], ",")
		if class == "N1UraRank" || who == "Glade" && accessOrderNamed(m[1]) {
			returned = []int{}
			for _, text := range strings.FieldsFunc(m[3], func(r rune) bool { return r == ',' }) {
				i, err := strconv.Atoi(text)
				if err != nil {
					t.Fatal(err)
				}
				returned = append(returned, i)
				if class == "N1UraRank" && who == "native" && levels[len(returned)-1] != accessOrderLevels[i] {
					t.Errorf("native %s: level %s at position %d, want %s", m[1], levels[len(returned)-1], i, accessOrderLevels[i])
				}
			}
			if class == "N1UraRank" && who == "native" && len(returned) != len(accessOrderLevels) {
				t.Errorf("native %s: %d rows", m[1], len(returned))
			}
		}
		want, ok := accessOrderWant(t, class, m[1], strings.Split(m[2], ","), returned, levels)
		if !ok {
			continue
		}
		var positions []string
		for _, i := range want {
			positions = append(positions, strconv.Itoa(i))
		}
		if listed, declared := gaps[m[1]]; declared {
			delete(gaps, m[1])
			switch m[3] {
			case strings.Join(positions, ","):
				t.Errorf("%s %s %s matches: remove it from gaps.tsv and docs/KNOWN-ISSUES.md", who, class, m[1])
				continue
			case listed:
				continue
			}
		}
		if m[3] != strings.Join(positions, ",") {
			t.Errorf("%s %s %s\n got  %s %s\n want %s", who, class, m[1], m[3], m[4], strings.Join(positions, ","))
		}
	}
	return seen
}

// TestUserRecordAccessOrderMatchesNative runs the captured classes and checks
// every observation, native and Glade, against the order of its own Ids:
// lists, reversed and repeated lists and Sets of 2 to 200 Ids, two objects in
// one query, deleted records, another user's access, LIMIT, OFFSET and ORDER BY.
// gaps.tsv lists the observations Glade orders differently; it must stay exact.
//
// NATIVE user-record-access-order user_record_access_order/org.tsv:2 istest 50.0
// NATIVE user-record-access-order user_record_access_order/org.tsv:67 istest 68.0
func TestUserRecordAccessOrderMatchesNative(t *testing.T) {
	root := filepath.Join("testdata", "conformance", "user_record_access_order")
	native := map[string]map[string]string{}
	for _, row := range readProfileOrderTSV(t, filepath.Join(root, "org.tsv"))[1:] {
		if native[row[1]] == nil {
			native[row[1]] = map[string]string{}
		}
		native[row[1]][row[0]] = row[5]
	}
	gaps := readAccessOrderGaps(t, root)
	for key := range gaps {
		if part := strings.Fields(key); native[part[0]][part[1]] == "" {
			t.Fatalf("gaps.tsv lists %s without a native row", key)
		}
	}
	for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			project := t.TempDir()
			writeFile(t, filepath.Join(project, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
			writeFile(t, filepath.Join(project, "config", "project-scratch-def.json"), `{"edition":"Developer"}`)
			source := filepath.Join(project, "force-app", "main", "default")
			for _, dir := range []string{"classes", "meta"} {
				from := filepath.Join(root, dir)
				to := source
				if dir == "classes" {
					to = filepath.Join(source, "classes")
				}
				if err := filepath.WalkDir(from, func(path string, entry fs.DirEntry, err error) error {
					if err != nil || entry.IsDir() {
						return err
					}
					content, err := os.ReadFile(path)
					if err != nil {
						return err
					}
					name, err := filepath.Rel(from, path)
					if err != nil {
						return err
					}
					writeFile(t, filepath.Join(to, name), string(content))
					if dir == "classes" {
						writeFile(t, filepath.Join(to, name+"-meta.xml"), `<?xml version="1.0" encoding="UTF-8"?><ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
					}
					return nil
				}); err != nil {
					t.Fatal(err)
				}
			}
			var selected []string
			for class := range native[api] {
				selected = append(selected, class)
			}
			slices.Sort(selected)
			if len(selected) != 16 {
				t.Fatalf("captured classes = %d, want 16", len(selected))
			}
			run := Run(loadTestIndex(t, project), Options{SelectedClasses: selected, NoDiskCache: true, Parallelism: 1})
			glade := map[string]string{}
			for _, suite := range run.Suites {
				for _, test := range suite.Cases {
					if test.Problem != nil {
						glade[suite.Name] = test.Problem.Message
					}
				}
			}
			for _, class := range selected {
				declared := map[string]string{}
				for key, positions := range gaps {
					if label, ok := strings.CutPrefix(key, api+" "+class+" "); ok {
						declared[label] = positions
						delete(gaps, key)
					}
				}
				captured := checkAccessOrder(t, "native", class, native[api][class], nil)
				ran := checkAccessOrder(t, "Glade", class, glade[class], declared)
				for label := range declared {
					t.Errorf("gaps.tsv lists %s %s, which was not compared", class, label)
				}
				for label := range captured {
					if !ran[label] {
						t.Errorf("Glade %s has no observation %s", class, label)
					}
				}
			}
		})
	}
}
