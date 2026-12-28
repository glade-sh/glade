package overload

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const collectionFixture = "../apextest/testdata/conformance/collection_conversions"

// collectionTestTypes knows the element types of the captured cases.
type collectionTestTypes struct{}

func (collectionTestTypes) Same(left, right string) bool { return strings.EqualFold(left, right) }

func (collectionTestTypes) Assignable(from, to string) bool {
	switch strings.ToLower(from + " " + to) {
	case "id string", "string id", "integer long", "integer decimal", "cnvsub cnvbase", "account sobject":
		return true
	}
	return strings.EqualFold(from, to) || strings.EqualFold(to, "Object")
}

// TestRefusedCollectionCaptures reads every captured case that gives one
// collection for another and compares the rule with what Salesforce did.
func TestRefusedCollectionCaptures(t *testing.T) {
	declared := regexp.MustCompile(`(?m)^(\S.*>|Object) given = new (.*)\(\);$`)
	taken := regexp.MustCompile(`(?m)^(\S.*>) taken(?:;\ntaken)? = (?:true \? )?(?:\((.*>)\) )?given(?: : null)?;$`)
	argument := regexp.MustCompile(`take\((\S.*>) given\)(?s:.*)\.take\(new (.*)\(\)\)`)
	table, err := os.ReadFile(filepath.Join(collectionFixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	compared := map[Position]int{}
	for _, line := range strings.Split(strings.TrimSpace(string(table)), "\n")[1:] {
		cells := strings.Split(line, "\t")
		id, api, compiled, outcome := cells[0], cells[1], strings.EqualFold(cells[3], "true"), cells[5]
		body, err := os.ReadFile(filepath.Join(collectionFixture, "anonymous", id+".apex"))
		if err != nil {
			t.Fatal(err)
		}
		var from, to string
		position := Assignment
		if give, take := declared.FindSubmatch(body), taken.FindSubmatch(body); give != nil && take != nil {
			from, to = string(give[2]), string(take[1])
			switch {
			case string(give[1]) == "Object":
				position = RuntimeCast
			case len(take[2]) != 0:
				position = CompileCast
			}
		} else if match := argument.FindSubmatch(body); match != nil {
			from, to, position = string(match[2]), string(match[1]), Argument
		} else {
			continue // Another way to use the collection.
		}
		if api == "50.0" && strings.Contains(to, "Iterable") {
			continue // At 50.0 an Iterable needs the same element type.
		}
		check := func(position Position, refused bool) {
			compared[position]++
			if got := RefusedCollection(from, to, position, collectionTestTypes{}); got != refused {
				t.Errorf("%s %s: %s to %s at %d: refused %v, native %v (%s)", id, api, from, to, position, got, refused, outcome)
			}
		}
		if strings.HasPrefix(id, "choice") {
			check(Argument, strings.HasPrefix(outcome, "got object"))
			continue
		}
		failed := strings.Contains(outcome, "Invalid conversion from runtime type")
		if position != RuntimeCast {
			check(position, !compiled)
		}
		if position == RuntimeCast || position == CompileCast && compiled {
			check(RuntimeCast, failed)
		}
	}
	for position, least := range map[Position]int{Argument: 12, Assignment: 200, CompileCast: 150, RuntimeCast: 100} {
		if compared[position] < least {
			t.Errorf("position %d: compared only %d rows", position, compared[position])
		}
	}
}

// The casts from Object of the captures collection_after_a_cast (W19) and
// one_collection_many_holders (W18).
func TestRefusedCollectionCasts(t *testing.T) {
	for _, test := range []struct {
		from, to string
		refused  bool
	}{
		{"Map<Id,Account>", "Map<Id,SObject>", false},
		{"Map<Id,Account>", "Map<String,Account>", true},
		{"Map<Id,Account>", "Map<String,SObject>", true},
		{"Map<Id,SObject>", "Map<Id,Account>", true},
		{"Map<Id,String>", "Map<String,String>", true},
		{"Map<String,Integer>", "Map<String,Long>", false},
		{"Map<String,Integer>", "Map<String,Object>", false},
		{"Map<Integer,String>", "Map<Long,String>", true},
		{"Map<Integer,String>", "Map<Object,Object>", true},
		{"List<Id>", "List<String>", false},
		{"List<String>", "List<Id>", false},
		{"List<Integer>", "List<Decimal>", false},
		{"List<Integer>", "List<Long>", false},
		{"List<Object>", "List<String>", true},
		{"List<List<String>>", "List<List<Object>>", false},
		{"List<List<String>>", "List<Object>", false},
		{"List<SObject>", "List<Account>", false},
		{"Map<String,List<String>>", "Map<String,List<Object>>", false},
		{"Map<String,List<String>>", "Map<String,Object>", false},
		{"Map<String,Object>", "Map<String,Integer>", true},
		{"Map<String,Object>", "Map<String,String>", true},
		{"Map<String,Object>", "Map<String,Object>", false},
		{"Set<Id>", "Set<Id>", false},
		{"Set<Id>", "Set<String>", true},
		{"Set<String>", "Set<Id>", true},
		{"Set<Integer>", "Set<Long>", true},
		{"Set<Integer>", "Set<Object>", true},
		{"Map<String,String>", "Map<Object,String>", true},
		{"Map<String,SObject>", "Map<Id,SObject>", true},
		{"Map<String,String>", "Map<Id,String>", true},
	} {
		if got := RefusedCollection(test.from, test.to, RuntimeCast, collectionTestTypes{}); got != test.refused {
			t.Errorf("%s to %s: refused %v, native %v", test.from, test.to, got, test.refused)
		}
	}
}

func TestRefusedCollectionLeavesOtherPairs(t *testing.T) {
	for _, pair := range [][2]string{{"Set<Id>", "Object"}, {"Set<Id>", "List<String>"}, {"Id[]", "List<String>"}, {"List", "List<String>"}, {"Set<Id>", "set< ID >"}} {
		for position := Argument; position <= RuntimeCast; position++ {
			if RefusedCollection(pair[0], pair[1], position, collectionTestTypes{}) {
				t.Errorf("%s to %s at %d is refused", pair[0], pair[1], position)
			}
		}
	}
}

// An element type can be unknown to the caller until its arguments are read.
type genericTypes struct{ collectionTestTypes }

func (genericTypes) Same(from, to string) bool {
	return strings.Contains(from, "<") || strings.Contains(to, "<") || strings.EqualFold(from, to)
}

// Collection-valued keys have no refusal row. Keep their previous casts.
func TestNestedCollectionPositions(t *testing.T) {
	for _, tc := range []struct {
		from, to string
		refused  bool
	}{
		{"Map<Set<Id>,String>", "Map<Set<Object>,String>", false},
		{"Map<List<Integer>,String>", "Map<List<Long>,String>", false},
		{"Map<Map<String,Integer>,String>", "Map<Map<String,Object>,String>", false},
		{"Set<List<Integer>>", "Set<List<Object>>", false},
		{"Map<Integer,List<Set<Id>>>", "Map<Integer,List<Set<String>>>", true},
		{"Map<List<Id>,Integer>", "Map<Id[],Long>", false},
		{"Map<String,List<Integer>>", "Map<String,List<Object>>", false},
		{"Map<String,List<Object>>", "Map<String,List<Integer>>", true},
	} {
		if got := RefusedCollection(tc.from, tc.to, RuntimeCast, genericTypes{}); got != tc.refused {
			t.Errorf("%s to %s refused %t, want %t", tc.from, tc.to, got, tc.refused)
		}
	}
}
