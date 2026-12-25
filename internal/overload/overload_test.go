package overload

import (
	"strings"
	"testing"
)

// world is a small set of types: a class line, an interface, records and the
// collections of all of them.
type world map[string][]string

var testTypes = world{
	"sub":     {"base"},
	"base":    {"face"},
	"loner":   {"face", "other"},
	"account": {"sobject"},
	"sobject": {"account"},
	"string":  {"id"},
	"id":      {"string"},
}

func (w world) Same(left, right string) bool {
	return strings.EqualFold(strings.TrimPrefix(left, "System."), strings.TrimPrefix(right, "System."))
}

func (w world) Assignable(from, to string) bool {
	from, to = strings.ToLower(from), strings.ToLower(to)
	if from == to || to == "object" {
		return true
	}
	fromBase, fromItem, fromList := strings.Cut(strings.TrimSuffix(from, ">"), "<")
	toBase, toItem, toList := strings.Cut(strings.TrimSuffix(to, ">"), "<")
	if fromList || toList {
		return fromList && toList && (fromBase == toBase || toBase == "iterable") && w.Assignable(fromItem, toItem)
	}
	seen := map[string]bool{from: true}
	for queue := []string{from}; len(queue) != 0; queue = queue[1:] {
		for _, next := range w[queue[0]] {
			if next == to {
				return true
			}
			// The two record conversions are one step each.
			if !seen[next] && next != "sobject" && next != "account" {
				seen[next] = true
				queue = append(queue, next)
			}
		}
	}
	return false
}

func one(params ...string) Candidate { return Candidate{Params: params} }

func at(depth int, c Candidate) Candidate { c.Depth = depth; return c }
func static(depth int, p string) Candidate {
	return Candidate{Params: []string{p}, Depth: depth, Static: true}
}
func outside(scope int, c Candidate) Candidate { c.Scope = scope; return c }

func platform(c Candidate) Candidate    { c.Platform = true; return c }
func constructor(c Candidate) Candidate { c.Constructor = true; return c }

func TestChoose(t *testing.T) {
	for _, test := range []struct {
		name       string
		candidates []Candidate
		args       []string
		outcome    Outcome
		index      int
	}{
		{"no candidate", nil, nil, None, -1},
		{"wrong count", []Candidate{one("String")}, nil, None, -1},
		{"no fit", []Candidate{one("String")}, []string{"Integer"}, None, -1},
		{"exact before object", []Candidate{one("Object"), one("String")}, []string{"String"}, Chosen, 1},
		{"declared object", []Candidate{one("String"), one("Object")}, []string{"Object"}, Chosen, 1},
		{"class before its base", []Candidate{one("Base"), one("Sub")}, []string{"Sub"}, Chosen, 1},
		{"base view of a sub", []Candidate{one("Base"), one("Sub")}, []string{"Base"}, Chosen, 0},
		{"class before interface", []Candidate{one("Face"), one("Base"), one("Object")}, []string{"Sub"}, Chosen, 1},
		{"two interfaces", []Candidate{one("Face"), one("Other")}, []string{"Loner"}, Ambiguous, -1},
		{"record", []Candidate{one("SObject"), one("Account")}, []string{"Account"}, Chosen, 1},
		{"base record", []Candidate{one("Account"), one("SObject")}, []string{"SObject"}, Chosen, 1},
		{"base record does not narrow", []Candidate{one("Account"), one("Object")}, []string{"SObject"}, Chosen, 1},
		{"base records do", []Candidate{one("List<Account>"), one("Object")}, []string{"List<SObject>"}, Chosen, 0},
		{"base records as another record before Object", []Candidate{one("List<Object>"), one("List<Account>")}, []string{"List<SObject>"}, Chosen, 1},
		{"records", []Candidate{one("List<Account>"), one("List<SObject>")}, []string{"List<SObject>"}, Chosen, 1},
		{"list before iterable", []Candidate{one("Iterable<Account>"), one("List<SObject>")}, []string{"List<Account>"}, Chosen, 1},
		{"integer to long", []Candidate{one("Decimal"), one("Double"), one("Long")}, []string{"Integer"}, Chosen, 2},
		{"long does not narrow", []Candidate{one("Integer"), one("Object")}, []string{"Long"}, Chosen, 1},
		{"decimal is no double", []Candidate{one("Double"), one("Object")}, []string{"Decimal"}, Chosen, 1},
		{"double to decimal", []Candidate{one("Decimal"), one("Object")}, []string{"Double"}, Chosen, 0},
		{"text to id", []Candidate{one("Object"), one("Id")}, []string{"String"}, Chosen, 1},
		{"qualified spelling", []Candidate{one("System.String"), one("Object")}, []string{"String"}, Chosen, 0},

		{"null ties", []Candidate{one("String"), one("Object")}, []string{Null}, Ambiguous, -1},
		{"null and one method", []Candidate{one("String")}, []string{Null}, Chosen, 0},
		{"null for the platform", []Candidate{platform(one("Object")), platform(one("String"))}, []string{Null}, Chosen, 1},
		{"null for a constructor", []Candidate{constructor(one("Object")), constructor(one("String"))}, []string{Null}, Chosen, 1},
		{"typed null", []Candidate{one("String"), one("Object")}, []string{"String"}, Chosen, 0},
		{"null beside a typed argument", []Candidate{one("String", "Object"), one("Object", "String")}, []string{"String", Null}, Chosen, 0},
		{"null decides what is left", []Candidate{one("String", "Object"), one("String", "Id")}, []string{"String", Null}, Chosen, 1},
		{"arguments against each other", []Candidate{one("String", "Object"), one("Object", "String")}, []string{"String", "String"}, Ambiguous, -1},

		{"inherited is closer", []Candidate{one("Object"), at(1, one("String"))}, []string{"String"}, Chosen, 1},
		{"override hides", []Candidate{one("Object"), at(1, one("Object"))}, []string{"String"}, Chosen, 0},
		{"tie with inherited", []Candidate{one("Face"), at(1, one("Other"))}, []string{"Loner"}, Ambiguous, -1},

		{"nearest static", []Candidate{static(0, "Object"), static(1, "String")}, []string{"String"}, Chosen, 0},
		{"inherited static", []Candidate{static(0, "Sub"), static(1, "Object")}, []string{"Object"}, Chosen, 1},
		{"nearest static for null", []Candidate{static(0, "Object"), static(1, "String")}, []string{Null}, Chosen, 0},

		{"instance hides an inherited static", []Candidate{one("Object"), static(1, "String")}, []string{"String"}, Chosen, 0},
		{"static does not hide an inherited instance", []Candidate{static(0, "Object"), at(1, one("String"))}, []string{"String"}, Chosen, 1},

		{"own before enclosing", []Candidate{one("Object"), outside(1, static(0, "String"))}, []string{"String"}, Chosen, 0},
		{"enclosing when own does not fit", []Candidate{one("Sub"), outside(1, static(0, "Object"))}, []string{"Object"}, Chosen, 1},

		{"unknown and one method", []Candidate{one("String"), one("String", "String")}, []string{""}, Chosen, 0},
		{"unknown decides", []Candidate{one("String"), one("Object")}, []string{""}, Unknown, -1},
		{"unknown decides about the enclosing class", []Candidate{one("Sub"), outside(1, static(0, "Object"))}, []string{""}, Unknown, -1},
		{"unknown decides about the nearest static", []Candidate{static(0, "Sub"), static(1, "Object")}, []string{""}, Unknown, -1},
		{"unknown decides nothing", []Candidate{one("Object", "String"), one("Object", "Object")}, []string{"", "String"}, Chosen, 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := Choose(test.candidates, test.args, testTypes)
			if got.Outcome != test.outcome || got.Outcome != None && got.Index != test.index {
				t.Fatalf("%s %d %v, want %s %d", got.Outcome, got.Index, got.Tied, test.outcome, test.index)
			}
			// Apart from what a nearer class hides, order has no say.
			flat := true
			for _, c := range test.candidates {
				flat = flat && c.Depth == 0 && c.Scope == 0
			}
			if !flat || len(test.candidates) < 2 {
				return
			}
			turned := make([]Candidate, 0, len(test.candidates))
			for i := len(test.candidates) - 1; i >= 0; i-- {
				turned = append(turned, test.candidates[i])
			}
			back := Choose(turned, test.args, testTypes)
			if back.Outcome != got.Outcome || got.Index >= 0 && back.Index != len(turned)-1-got.Index {
				t.Fatalf("other order: %s %d", back.Outcome, back.Index)
			}
		})
	}
}
