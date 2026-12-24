package vm

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// The list of refused polymorphic lookups holds what the captured rows refuse,
// place by place, and nothing else. Salesforce refuses some places of a listed
// lookup with an implementation restriction of the object instead.
func TestSecurityEnforcedPolymorphicPathsMatchRows(t *testing.T) {
	places := map[string]string{
		"sel": securityEnforcedInSelect, "whr": securityEnforcedInWhere, "ord": securityEnforcedInOrder,
		"grp": securityEnforcedInGroup, "grpsel": securityEnforcedInGroup,
		"cnt": securityEnforcedInAggregate, "max": securityEnforcedInAggregate,
	}
	refused, restricted, answered := map[string]map[string]bool{}, map[string]map[string]bool{}, map[string]map[string]bool{}
	mark := func(set map[string]map[string]bool, path, place string) {
		if set[path] == nil {
			set[path] = map[string]bool{}
		}
		set[path][place] = true
	}
	for _, file := range []string{"security_enforced_lookups/sweep.tsv", "security_enforced_lookups/org.tsv", "security_enforced_paths/org.tsv"} {
		data, err := os.ReadFile(filepath.Join("..", "apextest", "testdata", "conformance", file))
		if err != nil {
			t.Fatal(err)
		}
		for _, line := range strings.Split(string(data), "\n")[1:] {
			row := strings.Split(line, "\t")
			if len(row) < 4 {
				continue
			}
			observation := row[len(row)-2]
			for _, query := range strings.Split(row[len(row)-1], ";") {
				path, form, _ := strings.Cut(query, " ")
				parts, place := strings.Split(path, "."), places[form]
				if len(parts) != 3 || place == "" {
					continue
				}
				lookup := parts[0] + "." + parts[1]
				switch {
				case strings.Contains(observation, "|Polymorphic field "+parts[1]+" is not supported"):
					mark(refused, lookup, place)
				case strings.Contains(observation, "|Implementation restriction: "):
					mark(restricted, lookup, place)
				case strings.HasPrefix(observation, "ok"):
					mark(answered, lookup, place)
				}
			}
		}
	}
	shares, listed := 0, map[string]bool{}
	for lookup, byPlace := range refused {
		for place := range restricted[lookup] {
			byPlace[place] = true
		}
		object, relationship, _ := strings.Cut(lookup, ".")
		refusal, ok := securityEnforcedRefusalFor(object, relationship, false)
		if !ok || refusal.relationship != relationship {
			t.Errorf("%s: refused by Salesforce, not listed", lookup)
			continue
		}
		if strings.HasSuffix(object, "Share") {
			shares++
			lookup = "*Share." + relationship
		}
		listed[strings.ToLower(lookup)] = true
		for _, place := range places {
			// AccountShare stands for the places of every share object.
			if has := slices.Contains(refusal.places, place); has != byPlace[place] && (object == "AccountShare" || !strings.HasSuffix(object, "Share")) {
				t.Errorf("%s in %s: listed %t, refused by Salesforce %t", lookup, place, has, byPlace[place])
			}
		}
	}
	for path := range securityEnforcedRefusals() {
		if !listed[path] {
			t.Errorf("%s: listed without a row", path)
		}
	}
	for lookup, byPlace := range answered {
		object, relationship, _ := strings.Cut(lookup, ".")
		refusal, _ := securityEnforcedRefusalFor(object, relationship, false)
		for place := range byPlace {
			if slices.Contains(refusal.places, place) {
				t.Errorf("%s in %s: listed, answered by Salesforce", lookup, place)
			}
		}
	}
	if shares != 128 || len(refused) != 393 || len(listed) != 266 {
		t.Errorf("%d share objects, %d refused lookups, %d listed", shares, len(refused), len(listed))
	}
	for _, open := range []string{"SetupEntityAccess.SetupEntity", "RecordAction.Record", "RecordActionHistory.ParentRecord", "GroupMember.UserOrGroup"} {
		if !answered[open][securityEnforcedInSelect] || !answered[open][securityEnforcedInWhere] {
			t.Errorf("%s: no answered row", open)
		}
	}
}

var childPolymorphicRow = regexp.MustCompile(`(?m)^(\w+) \| admin: (.+?) \| std: (.+?) \| noClause: `)

// The refused lookups of a child query are those of the captured rows, place by
// place. *Share stands for the two captured share objects.
func TestSecurityEnforcedChildPathsMatchRows(t *testing.T) {
	queries := map[string]string{}
	base := filepath.Join("..", "apextest", "testdata", "conformance", "security_enforced_child_polymorphic")
	for _, class := range []string{"SePoly", "NxSe"} {
		source, err := os.ReadFile(filepath.Join(base, "force-app", "main", "default", "classes", class+".cls"))
		if err != nil {
			t.Fatal(err)
		}
		for _, call := range regexp.MustCompile(`all\(new List<String>\{(.*?)\},new List<String>\{(.*)\}\)\); \}`).FindAllStringSubmatch(string(source), -1) {
			names, texts := strings.Split(strings.Trim(call[1], "'"), "','"), strings.Split(strings.Trim(call[2], "'"), "','")
			if len(names) != len(texts) {
				t.Fatalf("%d names, %d queries", len(names), len(texts))
			}
			for i, name := range names {
				queries[name] = texts[i]
			}
		}
	}
	data, err := os.ReadFile(filepath.Join(base, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	childObjects := map[string]string{
		"Tasks": "Task", "Events": "Event", "Shares": "AccountShare", "StepsAndWorkitems": "ProcessInstanceHistory",
		"OpenActivities": "OpenActivity", "ActivityHistories": "ActivityHistory", "Notes": "Note", "Attachments": "Attachment",
		"Feeds": "AccountFeed", "TopicAssignments": "TopicAssignment", "Steps": "ProcessInstanceStep",
		"Workitems": "ProcessInstanceWorkitem", "ProcessInstances": "ProcessInstance", "Cases": "Case",
	}
	childQuery := regexp.MustCompile(`\(SELECT (.*?) FROM (\w+)(?: WHERE ([\w.]+) != null)?(?: ORDER BY ([\w.]+))?\)`)
	refused := map[string]map[string]bool{}
	cases := 0
	for _, row := range childPolymorphicRow.FindAllStringSubmatch(strings.ReplaceAll(string(data), `\n`, "\n"), -1) {
		query := childQuery.FindStringSubmatch(queries[row[1]])
		if query == nil || strings.Contains(row[2], "Didn't understand relationship") {
			continue
		}
		cases++
		object := childObjects[query[2]]
		if object == "" {
			t.Fatalf("%s: unknown child relationship %s", row[1], query[2])
		}
		if row[3] != "same" {
			t.Errorf("%s: a Standard User gets another answer", row[1])
		}
		_, field, polymorphic := strings.Cut(row[2], "Polymorphic field ")
		field, _, _ = strings.Cut(field, " ")
		first := true
		for place, paths := range map[string]string{securityEnforcedInSelect: query[1], securityEnforcedInWhere: query[3], securityEnforcedInOrder: query[4]} {
			for _, path := range strings.Split(paths, ", ") {
				relationship, _, dotted := strings.Cut(path, ".")
				if !dotted {
					continue
				}
				if !polymorphic {
					if _, listed := securityEnforcedRefusalFor(object, relationship, true); listed {
						t.Errorf("%s.%s: listed, answered by Salesforce", object, relationship)
					}
					continue
				}
				if relationship != field {
					continue // The row names the first refused lookup only.
				}
				first = false
				if refused[object+"."+relationship] == nil {
					refused[object+"."+relationship] = map[string]bool{}
				}
				refused[object+"."+relationship][place] = true
			}
		}
		if polymorphic && first {
			t.Errorf("%s: refused lookup %s is not in the query", row[1], field)
		}
	}
	if cases != 4*(9+38) {
		t.Errorf("%d answers of child queries", cases)
	}
	for lookup, places := range refused {
		object, relationship, _ := strings.Cut(lookup, ".")
		refusal, ok := securityEnforcedRefusalFor(object, relationship, true)
		if !ok || len(refusal.places) != len(places) {
			t.Errorf("%s: refused in %v, listed %v", lookup, places, refusal.places)
		}
		for _, place := range refusal.places {
			if !places[place] {
				t.Errorf("%s in %s: listed without a row", lookup, place)
			}
		}
	}
	if len(refused) != len(securityEnforcedChildRefusals()) {
		t.Errorf("%d refused lookups, %d listed", len(refused), len(securityEnforcedChildRefusals()))
	}
}
