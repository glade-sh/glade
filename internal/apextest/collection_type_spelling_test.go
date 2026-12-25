package apextest

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// A collection stored under a type that has a canonical spelling takes that
// spelling: System.Type is Type and Integer[] is List<Integer> inside a
// generic. A failing cast names the stored type.
func TestStoredCollectionTakesTheCanonicalTypeName(t *testing.T) {
	// The values as a run stores them; the verify mode has its own test.
	defer vm.SetTypeContextVerification(false)()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
	classes := filepath.Join(root, "force-app/main/default/classes")
	writeFile(t, filepath.Join(classes, "Spelling.cls"), `public class Spelling {
	public static String told(Object held) {
		try {
			String text = (String) held;
			return 'no error';
		} catch (TypeException e) {
			return e.getMessage();
		}
	}
	public static String takeSet(Set<System.Type> types) {
		return told(types);
	}
	public static String takeMap(Map<String, Integer[]> rows) {
		return told(rows);
	}
	public static Set<System.Type> giveSet() {
		return new Set<System.Type>();
	}
	public static Map<String, System.Type> giveMap() {
		return new Map<String, System.Type>();
	}
}`)
	writeFile(t, filepath.Join(classes, "SpellingTest.cls"), `@IsTest
private class SpellingTest {
	@IsTest static void declarations() {
		Set<System.Type> types = new Set<System.Type>();
		System.debug(Spelling.told(types));
		Map<System.Type, String> keyed = new Map<System.Type, String>();
		System.debug(Spelling.told(keyed));
		Map<String, Integer[]> rows = new Map<String, Integer[]>();
		System.debug(Spelling.told(rows));
		Set<System.Object> objects = new Set<System.Object>{ 'a' };
		System.debug(Spelling.told(objects));
		set<String> lower = new set<String>();
		System.debug(Spelling.told(lower));
	}
	@IsTest static void assignments() {
		Set<System.Type> types;
		types = new Set<System.Type>();
		System.debug(Spelling.told(types));
		Map<String, Integer[]> rows;
		rows = new Map<String, Integer[]>();
		System.debug(Spelling.told(rows));
	}
	@IsTest static void parameters() {
		System.debug(Spelling.takeSet(new Set<System.Type>()));
		System.debug(Spelling.takeMap(new Map<String, Integer[]>()));
	}
	@IsTest static void returns() {
		System.debug(Spelling.told(Spelling.giveSet()));
		System.debug(Spelling.told(Spelling.giveMap()));
	}
}`)
	said := map[string][]string{}
	run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1, debugSink: func(_, method string, lines []string) {
		said[method] = slices.Clone(lines)
	}})
	if run.Summary().Passed != 4 {
		t.Fatalf("%+v %+v", run.Summary(), run.Suites)
	}
	// As 0.5.0 said it.
	failed := func(names ...string) []string {
		for i, name := range names {
			names[i] = "Invalid conversion from runtime type " + name + " to String"
		}
		return names
	}
	for method, want := range map[string][]string{
		"declarations": failed("Set<System.Type>", "Map<System.Type,String>", "Map<String,List<Integer>>", "Set<ANY>", "Set<String>"),
		"assignments":  failed("Set<System.Type>", "Map<String,List<Integer>>"),
		"parameters":   failed("Set<System.Type>", "Map<String,List<Integer>>"),
		"returns":      failed("Set<System.Type>", "Map<String,System.Type>"),
	} {
		if !slices.Equal(said[method], want) {
			t.Errorf("%s:\n%q\nwant\n%q", method, said[method], want)
		}
	}
}
