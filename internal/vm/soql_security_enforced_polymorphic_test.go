package vm

import (
	"os"
	"path/filepath"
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
		refusal, ok := securityEnforcedRefusalFor(object, relationship)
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
		refusal, _ := securityEnforcedRefusalFor(object, relationship)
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
