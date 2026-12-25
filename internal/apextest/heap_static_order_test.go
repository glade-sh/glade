package apextest

import "testing"

// Two classes have a static of one name. One holds a record, the other a list with
// the record's text, which is free in the record if the list was counted before.
// The reading must not depend on the order of the class map.
func TestHeapReadingDoesNotDependOnTheOrderOfClasses(t *testing.T) {
	sources := map[string]string{
		"HeapHoldsRecord": `public class HeapHoldsRecord { public static Object cache; }`,
		"HeapHoldsText":   `public class HeapHoldsText { public static Object cache; }`,
		"HeapOrderTest": `@isTest private class HeapOrderTest {
 @isTest static void reads() {
  String text = 'x'.repeat(30);
  HeapHoldsRecord.cache = new Account(Name = text);
  HeapHoldsText.cache = new List<String>{ text };
  text = null;
  System.assert(false, 'H|' + Limits.getHeapSize());
 }
}`,
	}
	seen := map[string]int{}
	for range 14 {
		index := flowRefsIndex(t, "67.0", sources, nil) // A project of its own has a class map of its own.
		for _, suite := range Run(index, Options{SelectedClasses: []string{"HeapOrderTest"}, NoDiskCache: true, Parallelism: 1}).Suites {
			for _, c := range suite.Cases {
				if c.Problem != nil {
					seen[c.Problem.Message]++
				}
			}
		}
	}
	if len(seen) != 1 {
		t.Fatalf("readings of 14 projects: %v, want one", seen)
	}
}
