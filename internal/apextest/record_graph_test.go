package apextest

import (
	"slices"
	"testing"
)

// NATIVE save_of_a_record_ring/org.tsv:262-265,286-289,298-301,314-317,370-373.
func TestRecordCyclesAndRepeatedParents(t *testing.T) {
	interpreted, bound := bothTiers(t, map[string]string{
		"GraphTest": `@IsTest private class GraphTest {
	static Account ring() {
		Account first = new Account(Name='first'), second = new Account(Name='second');
		insert new List<Account>{first,second};
		first.Parent = second;
		second.Parent = first;
		return first;
	}
	@IsTest static void compare() {
		Account a = ring(), b = a.clone(true, true);
		System.debug((a == a.Parent.Parent) + ',' + (a == b) + ',' + (a.hashCode() == b.hashCode()));
		a.Parent.Parent = null;
		System.debug(a == a.clone(true, true));
	}
	@IsTest static void write() {
		Account a = ring();
		System.debug(JSON.serialize(a));
	}
	@IsTest static void repeated() {
		Account a = new Account(Name='first');
		System.debug(JSON.serialize(new List<Account>{a,a}) != null);
	}
}`,
	})
	for tier, got := range map[string]map[string][]string{"interpreted": interpreted, "bound": bound} {
		for method, want := range map[string][]string{
			"compare":  {"true,false,false", "true"},
			"write":    {"Salesforce System Error"},
			"repeated": {"true"},
		} {
			if !slices.Equal(got[method], want) {
				t.Errorf("%s %s: got %q, want %q", tier, method, got[method], want)
			}
		}
	}
}
