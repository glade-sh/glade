package apextest

import (
	"slices"
	"testing"
)

// NATIVE collection_after_a_cast/org.tsv:30-41,54-61 istest 50,62,67,68
// NATIVE compile_diagnostics/org.tsv:2-3,27-28,54-55,79-80 anonymous,istest 62,67
// NATIVE widened_collection_copies/org.tsv:2-17 istest 50,62,67,68
// NATIVE map_key_instanceof/org.tsv:2-17 anonymous,istest 50,65,67,68
// NATIVE collection_edits/org.tsv:106-117 istest and anonymous 50,62,67,68
func TestCollectionAllocationThroughViews(t *testing.T) {
	root := writeApexProject(t, "67.0", map[string]string{
		"StoreRelay": `public with sharing class StoreRelay {
            public static Map<String,Object> view(Map<String,Integer> source) { return source; }
            public static List<Object> items(List<Integer> source) { return source; }
        }`,
		"StoreParent": `public virtual class StoreParent {}`,
		"StoreChild":  `public class StoreChild extends StoreParent {}`,
		"StoreTest": `@IsTest private class StoreTest {
            @IsTest static void single() {
                Map<String,Integer> source = new Map<String,Integer>{'x'=>1};
                Object boxed = source;
                Map<String,Object> view = (Map<String,Object>)boxed;
                view.put('x',true);
                System.debug(view.get('x'));
                view.put('x',1);
                System.debug(source.get('x'));
                for (Map<String,Object> m : new List<Map<String,Object>>{StoreRelay.view(source)}) {
                    try { m.put('y', 2L); } catch (TypeException e) { System.debug(e.getMessage()); }
                    m.put('ok', 2);
                    m.put('blank', null);
                }
                System.debug(source.size());
                System.debug(source.get('ok'));
                try { view.clone().put('x', '2'); } catch (TypeException e) { System.debug(e.getMessage()); }
            }
            @IsTest static void bulk() {
                Map<String,Integer> source = new Map<String,Integer>{'x'=>1};
                Map<String,Object> view = StoreRelay.view(source);
                try { view.putAll(new Map<String,Object>{'x'=>2,'y'=>2L}); } catch (TypeException e) { System.debug(e.getMessage()); }
                System.debug(source.size() + ' ' + source.get('x'));
                try { view.putAll(new Map<String,Object>{'a'=>3,'b'=>null}); } catch (TypeException e) { System.debug(e.getMessage()); }
                System.debug(source.size());
                view.putAll(new Map<String,Integer>{'a'=>3,'b'=>null});
                System.debug(source.size());
                List<Integer> ints = new List<Integer>{1};
                List<Object> items = StoreRelay.items(ints);
                items.addAll(new List<Object>{2,3,4L});
                System.debug(ints);
                ints = new List<Integer>{1};
                items = StoreRelay.items(ints);
                try { items.addAll(new List<Object>{4L,2,3}); } catch (TypeException e) { System.debug(e.getMessage()); }
                try { items[0] = 5L; } catch (TypeException e) { System.debug(e.getMessage()); }
                try { items.set(0,6L); } catch (TypeException e) { System.debug(e.getMessage()); }
                try { items.add(0,7L); } catch (TypeException e) { System.debug(e.getMessage()); }
                System.debug(ints);
                items.addAll(new List<Object>{2,3});
                System.debug(ints);
            }
            @IsTest static void promotions() {
                Map<String,Integer> source = new Map<String,Integer>();
                Map<String,Long> view = source;
                Integer i = 3;
                view.put('ok', i);
                try { view.put('bad', 2L); } catch (TypeException e) { System.debug(e.getMessage()); }
                System.debug(source.size());
                List<Integer> ints = new List<Integer>{1};
                List<Long> longs = ints;
                longs.add(i);
                longs.addAll(new Set<Long>{2L});
                longs.addAll(new List<Long>());
                System.debug(ints);
                Map<String,Object> fresh = new Map<String,Object>(StoreRelay.view(source));
                fresh.put('text', true);
                System.debug(fresh.size());
            }
            @IsTest static void nested() {
                Object o = new Map<Set<Id>,String>();
                System.debug(o instanceof Map<Set<Object>,String>);
                System.debug(((Map<Set<Object>,String>)o).size());
                System.debug(((Map<Set<Id>,String>)o).size());
                o = new Map<Map<String,Integer>,String>();
                System.debug(((Map<Map<String,Object>,String>)o).size());
                o = new Map<String,List<Integer>>();
                Map<String,Object> m = (Map<String,Object>)o;
                m.put('text', new List<String>{'ok'});
                System.debug(m.get('text'));
                m.put('ok', new List<Integer>());
                System.debug(m.size());
            }
            @IsTest static void returned() {
                Map<String,Integer> source = new Map<String,Integer>{'x'=>1};
                List<Object> values = StoreRelay.view(source).values();
                try { values.add(1L); } catch (TypeException e) { System.debug(e.getMessage()); }
                System.debug(values);
                List<List<Integer>> rows = new List<List<Integer>>{ new List<Integer>{1} };
                for (List<Object> row : rows) {
                    try { row.add(1L); } catch (TypeException e) { System.debug(e.getMessage()); }
                }
                System.debug(rows[0]);
            }
            @IsTest static void objects() {
                Map<String,StoreChild> children = new Map<String,StoreChild>();
                Map<String,StoreParent> parents = children;
                parents.put('first', new StoreChild());
                StoreParent parent = new StoreParent();
                parents.put('other', parent);
                System.debug(parents.get('other') === parent);
                System.debug(children.size());
                List<SObject> rows = new List<SObject>{new Contact()};
                List<Account> accounts = (List<Account>)rows;
                List<Account> other = (List<Account>)new List<SObject>{new Contact()};
                accounts.addAll(other);
                System.debug(rows.size());
            }
        }`,
	})
	const addLong = "Collection store exception adding Long to List<Integer>"
	const bulkMap = "Collection store exception putting all Map<String,ANY> into Map<String,Integer>"
	const putLong = "Collection store exception putting Long into Map<String,Integer>"
	want := map[string][]string{
		"single":     {"true", "1", putLong, "3", "2", "Collection store exception putting String into Map<String,Integer>"},
		"bulk":       {bulkMap, "1 1", bulkMap, "1", "3", "(1, 2, 3, 4)", "Collection store exception adding all List<ANY> to List<Integer>", addLong, addLong, addLong, "(1)", "(1, 2, 3)"},
		"promotions": {putLong, "1", "(1, 3, 2)", "2"},
		// Collection-valued keys keep their established instanceof and cast results.
		"nested":   {"true", "0", "0", "0", "(ok)", "2"},
		"returned": {addLong, "(1)", addLong, "(1)"},
		"objects":  {"true", "2", "2"},
	}
	for tier, bound := range map[string]bool{"interpreter": false, "bound": true} {
		t.Run(tier, func(t *testing.T) {
			said := runProgram(t, root, bound, bound)
			for method, lines := range want {
				t.Run(method, func(t *testing.T) {
					expected := append(slices.Clone(lines), "ends pass")
					if got := said["StoreTest."+method]; !slices.Equal(got, expected) {
						t.Errorf("got %q\nwant %q", got, expected)
					}
				})
			}
		})
	}
}

// NATIVE internal/apextest/testdata/conformance/collator_uuid_versions/org.tsv:2-3 istest 58,59
func TestCollatorSortInOrdinaryClass(t *testing.T) {
	for _, api := range []string{"58.0", "59.0", "60.0", "67.0", "68.0"} {
		root := writeApexProject(t, api, map[string]string{
			"WordOrder": `public with sharing class WordOrder {
            public static List<String> sorted() {
                List<String> words = new List<String>{'b','a'};
                words.sort(Collator.getInstance());
                return words;
            }
        }`,
			"WordOrderTest": `@IsTest private class WordOrderTest {
                @IsTest static void words() { System.debug(String.join(WordOrder.sorted(), ',')); }
            }`,
		})
		for tier, bound := range map[string]bool{"interpreter": false, "bound": true} {
			t.Run(api+"/"+tier, func(t *testing.T) {
				got := runProgram(t, root, bound, bound)["WordOrderTest.words"]
				if !slices.Equal(got, []string{"a,b", "ends pass"}) {
					t.Errorf("got %q", got)
				}
			})
		}
	}
}
