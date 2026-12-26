package apextest

import (
	"path/filepath"
	"slices"
	"testing"
)

// A Map is no instance of a Map type that a cast of it refuses, so code that
// asks first and casts then takes the branch that fits.
//
// NATIVE internal/apextest/testdata/conformance/collection_after_a_cast/org.tsv CstTypesT.run istest 50.0, 62.0, 67.0, 68.0
func TestMapIsNoInstanceOfAMapWithOtherKeys(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"65.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	path := filepath.Join(root, "force-app/main/default/classes/MapKeyTest.cls")
	writeFile(t, path, `@IsTest private class MapKeyTest {
	static String read(Object value) {
		if (value instanceof Map<Object, Object>) {
			Map<Object, Object> m = (Map<Object, Object>) value;
			return 'objects ' + m.get('a');
		} else if (value instanceof Map<String, Object>) {
			Map<String, Object> m = (Map<String, Object>) value;
			return 'texts ' + m.get('a');
		}
		return 'none';
	}
	@IsTest static void run() {
		System.debug(read(new Map<String, Object>{ 'a' => 1 }));
		System.debug(read(new Map<String, Integer>{ 'a' => 1 }));
		System.debug(read(new Map<Object, Object>{ 'a' => 1 }));
		System.debug(read(JSON.deserializeUntyped('{"a":1}')));
	}
}`)
	writeFile(t, path+"-meta.xml", `<?xml version="1.0" encoding="UTF-8"?><ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>65.0</apiVersion><status>Active</status></ApexClass>`)
	want := []string{"texts 1", "texts 1", "objects 1", "texts 1", "ends pass"}
	for tier, bound := range map[string]bool{"interpreter": false, "bound": true} {
		t.Run(tier, func(t *testing.T) {
			if got := runProgram(t, root, bound, bound)["MapKeyTest.run"]; !slices.Equal(got, want) {
				t.Errorf("got  %q\nwant %q", got, want)
			}
		})
	}
}
