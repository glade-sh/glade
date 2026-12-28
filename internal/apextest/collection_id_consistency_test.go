package apextest

import (
	"slices"
	"testing"
)

// Check the same operations through fields and parameters between captured APIs.
// The exact lengths and return values are checked by the native replay.
func TestCollectionIdConsistency(t *testing.T) {
	const source = `@IsTest private with sharing class IdOperations {
    static String s = String.valueOf(UserInfo.getUserId()).substring(0,15);
    static Id k = s;
    static Set<Id> keys = new Set<Id>{k};
    static List<Object> items = new List<Id>();
    static void drop(Set<Id> ids, String key) {
        System.assert(ids.contains(key));
        System.assert(ids.remove(key));
    }
    @IsTest static void typedSet() {
        drop(keys,s);
        System.assertEquals(0,keys.size());
    }
    @IsTest static void repeatedText() {
        items.addAll(new List<Object>{s,s});
        System.assertEquals(2,items.size());
        System.assertEquals(String.valueOf(items[0]), String.valueOf(items[1]));
    }
    static List<Id> copied() {
        List<Id> ids = new List<Id>();
        ids.addAll(new List<String>{s});
        return ids;
    }
    @IsTest static void findCopy() {
        List<Id> ids = copied();
        System.assert(ids.contains(ids[0]));
        System.assertEquals(0,ids.indexOf(k));
        List<Object> raw = ids;
        System.assertEquals(15,String.valueOf(raw[0]).length());
    }
    @IsTest static void keepCopy() {
        List<Id> ids = copied();
        Map<Id,Integer> m = new Map<Id,Integer>{ids[0]=>1};
        m.keySet().retainAll(ids);
        System.assertEquals(1,m.size());
        System.assertEquals(1,m.get(k));
    }
    @IsTest static void dropCopy() {
        List<Id> ids = copied();
        Set<Id> held = new Set<Id>{k};
        System.assert(held.removeAll(ids));
        System.assertEquals(0,held.size());
    }
    @IsTest static void containsCopy() {
        System.assert(keys.containsAll(copied()));
    }
    static void checkKey(Set<Object> a, Set<Object> b) {
        Map<Set<Object>,Integer> m = new Map<Set<Object>,Integer>{a=>1};
        System.assertEquals(1,m.get(a));
        System.assertEquals(null,m.get(b));
        System.assert(!m.containsKey(b));
        System.assert(a == b);
    }
    @IsTest static void setKey() {
        checkKey(new Set<Object>{k},new Set<Object>{String.valueOf(k)});
        checkKey(new Set<Object>{String.valueOf(k),1},new Set<Object>{1,k});
    }
    @IsTest static void listKey() {
        List<Object> a = new List<Object>{k};
        List<Object> b = new List<Object>{String.valueOf(k)};
        Map<List<Object>,Integer> m = new Map<List<Object>,Integer>{a=>1};
        Integer found = m.get(b);
        System.assertEquals(found,m.remove(b));
        System.assertEquals(found == null ? 1 : 0,m.size());
    }
}`
	for _, api := range []string{"51.0", "66.0"} {
		root := writeApexProject(t, api, map[string]string{"IdOperations": source})
		for tier, bound := range map[string]bool{"interpreter": false, "bound": true} {
			t.Run(api+"/"+tier, func(t *testing.T) {
				said := runProgram(t, root, bound, bound)
				for _, method := range []string{"typedSet", "repeatedText", "listKey", "findCopy", "keepCopy", "dropCopy", "containsCopy", "setKey"} {
					t.Run(method, func(t *testing.T) {
						if got := said["IdOperations."+method]; !slices.Equal(got, []string{"ends pass"}) {
							t.Errorf("got %q", got)
						}
					})
				}
			})
		}
	}
}
