package apextest

import (
	"slices"
	"testing"
)

// The members of a Set and the keys of a Map keep their type in a cast, also
// deeper in a collection and for classes of the project. The message names an
// inner type in full, wherever the collection was made.
//
// NATIVE internal/apextest/testdata/conformance/collection_conversions/org.tsv castObjectSetSub, castObjectNestedSet, castObjectNestedObject anonymous 50.0, 62.0, 67.0, 68.0
// NATIVE internal/apextest/testdata/conformance/map_key_instanceof/org.tsv MkiSetT istest 50.0, 65.0, 67.0, 68.0
func TestCastKeepsNestedKeysAndMembers(t *testing.T) {
	root := writeApexProject(t, "67.0", map[string]string{
		"CastBase":  `public virtual class CastBase {}`,
		"CastSub":   `public class CastSub extends CastBase {}`,
		"CastMaker": `public class CastMaker { public enum Color { RED } public static Object colors() { return new Set<Color>{ Color.RED }; } }`,
		"CastKeyTest": `@IsTest private class CastKeyTest {
	@IsTest static void refused() {
		Object o = new Set<CastSub>();
		try { Set<CastBase> s = (Set<CastBase>) o; System.debug('cast'); } catch (System.TypeException e) { System.debug(e.getMessage()); }
		o = new List<Set<Id>>();
		try { List<Set<String>> s = (List<Set<String>>) o; System.debug('cast'); } catch (System.TypeException e) { System.debug(e.getMessage()); }
		o = new Map<String, Map<Integer, String>>();
		try { Map<String, Map<Long, String>> s = (Map<String, Map<Long, String>>) o; System.debug('cast'); } catch (System.TypeException e) { System.debug(e.getMessage()); }
		o = CastMaker.colors();
		try { Set<Object> s = (Set<Object>) o; System.debug('cast'); } catch (System.TypeException e) { System.debug(e.getMessage()); }
	}
	@IsTest static void same() {
		Object o = new Set<CastSub>{ new CastSub() };
		System.debug(((Set<CastSub>) o).size());
		o = CastMaker.colors();
		System.debug(((Set<CastMaker.Color>) o).contains(CastMaker.Color.RED));
		o = new List<Set<Id>>{ new Set<Id>() };
		System.debug(((List<Set<Id>>) o).size());
		o = new Map<String, List<CastSub>>{ 'x' => new List<CastSub>() };
		System.debug(((Map<String, List<CastBase>>) o).size());
	}
}`})
	want := map[string][]string{
		"refused": {
			"Invalid conversion from runtime type Set<CastSub> to Set<CastBase>",
			"Invalid conversion from runtime type List<Set<Id>> to List<Set<String>>",
			"Invalid conversion from runtime type Map<String,Map<Integer,String>> to Map<String,Map<Long,String>>",
			"Invalid conversion from runtime type Set<CastMaker.Color> to Set<ANY>",
			"ends pass",
		},
		"same": {"1", "true", "1", "1", "ends pass"},
	}
	for tier, bound := range map[string]bool{"interpreter": false, "bound": true} {
		t.Run(tier, func(t *testing.T) {
			said := runProgram(t, root, bound, bound)
			for method, want := range want {
				if got := said["CastKeyTest."+method]; !slices.Equal(got, want) {
					t.Errorf("%s\ngot  %q\nwant %q", method, got, want)
				}
			}
		})
	}
}
