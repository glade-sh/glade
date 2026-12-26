package vm

import (
	"slices"
	"strings"
	"testing"
)

// A Map that a cast shows as a wider type keeps the type it was made with. That
// decides later casts and puts. What the Map prints, serializes, equals and
// weighs is that of a Map made as the wider type; only getSObjectType differs.
// No captured row speaks about these outputs, they are what they were before.
func TestWidenedMapPrintsLikeOneMadeWide(t *testing.T) {
	const looks = `
System.debug('text ' + m);
System.debug(m);
System.debug('valueOf ' + String.valueOf(m));
System.debug('format ' + String.format('{0}', new List<Object>{ m }));
System.debug('json ' + JSON.serialize(m));
System.debug('pretty ' + JSON.serializePretty(m));
System.debug('nested ' + JSON.serialize(new Map<String, Object>{ 'in' => new List<Object>{ m } }));
System.debug('keys ' + m.keySet() + ' values ' + m.values() + ' size ' + m.size() + ' get ' + m.get('a') + ' has ' + m.containsKey('b'));
System.debug('same ' + (m == other) + (other == m) + m.equals(other) + (m.hashCode() == other.hashCode()));
System.debug('copy ' + new Map<String, WIDE>(m) + m.clone());
Map<String, WIDE> all = new Map<String, WIDE>(); all.putAll(m);
System.debug('all ' + all + (all == m));
System.debug('heap ' + Limits.getHeapSize());
String kind = 'none'; try { kind = '' + m.getSObjectType(); } catch (Exception e) { kind = e.getTypeName(); }
System.debug('kind ' + kind);
`
	const other = `Map<String, WIDE> other = new Map<String, WIDE>{ ENTRIES }; `
	for _, kinds := range []struct{ name, made, wide, entries, json, kind string }{
		{"records", "Account", "SObject", "'a' => new Account(Name = 'x'), 'c' => new Account(Phone = '1')", `json {"c":{"attributes":{"type":"Account"},"Phone":"1"},"a":`, "kind Account"},
		{"numbers", "Integer", "Object", "'a' => 1, 'c' => 3", `json {"c":3,"a":1}`, "kind System.TypeException"},
		{"lists", "List<Integer>", "Object", "'a' => new List<Integer>{ 1 }, 'c' => new List<Integer>()", `json {"c":[],"a":[1]}`, "kind System.TypeException"},
	} {
		for _, way := range []struct{ name, source string }{
			{"assigned", "Map<String, MADE> narrow = new Map<String, MADE>{ ENTRIES }; Map<String, WIDE> m = narrow; "},
			{"cast from Object", "Object narrow = new Map<String, MADE>{ ENTRIES }; Map<String, WIDE> m = (Map<String, WIDE>) narrow; "},
			{"list element", "List<Map<String, WIDE>> held = new List<Map<String, WIDE>>(); Map<String, MADE> narrow = new Map<String, MADE>{ ENTRIES }; held.add(narrow); Map<String, WIDE> m = held[0]; "},
		} {
			t.Run(kinds.name+" "+way.name, func(t *testing.T) {
				run := func(made string) []string {
					source := strings.NewReplacer("MADE", made, "WIDE", kinds.wide, "ENTRIES", kinds.entries).Replace(other + way.source + looks)
					program, err := CompileAnonymous(source)
					if err != nil {
						t.Fatal(err)
					}
					machine := New(nil)
					org := testDataOrg()
					machine.SetOrg(&org)
					machine.SetLimitMode(LimitModeStrict)
					result, err := machine.Execute(program)
					if err != nil {
						t.Fatal(err)
					}
					return result.Debug
				}
				widened, wide := run(kinds.made), run(kinds.wide)
				if len(widened) != 13 || !slices.ContainsFunc(widened, func(line string) bool { return strings.Contains(line, kinds.json) }) {
					t.Fatalf("13 lines and %q expected, got %q", kinds.json, widened)
				}
				// Only getSObjectType tells the two apart, by the type of the records.
				last := len(widened) - 1
				if widened[last] != kinds.kind {
					t.Errorf("got %q, want %q", widened[last], kinds.kind)
				}
				for i := range widened[:last] {
					if i >= len(wide) || widened[i] != wide[i] {
						t.Errorf("widened map: %s\nmade as Map<String,%s>: %s", widened[i], kinds.wide, slices.Concat(wide, []string{"nothing"})[min(i, len(wide))])
					}
				}
			})
		}
	}
}
