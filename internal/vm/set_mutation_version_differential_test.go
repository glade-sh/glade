package vm

import (
	"strings"
	"testing"
)

// Uncaptured shapes retain the base runtime's mutation guard.
func TestSetMutationVersionDifferential(t *testing.T) {
	cases := []struct {
		name, api, body string
		testContext     bool
	}{
		{"below-floor", "49.0", `Set<String> s=new Set<String>{'a','b'};for(String x:s){s.remove(x);}`, true},
		{"anonymous", "61.0", `Set<String> s=new Set<String>{'a','b'};for(String x:s){s.remove(x);}`, false},
		{"boundary", "62.0", `Set<String> s=new Set<String>{'a','b'};for(String x:s){s.remove(x);}`, true},
		{"add", "61.0", `Set<String> s=new Set<String>{'a','b'};for(String x:s){s.add('c');}`, true},
		{"other-element", "61.0", `Set<String> s=new Set<String>{'a','b'};for(String x:s){s.remove('a');}`, true},
		{"integer", "61.0", `Set<Integer> s=new Set<Integer>{1,2};for(Integer x:s){s.remove(x);}`, true},
		{"one-element", "61.0", `Set<String> s=new Set<String>{'a'};for(String x:s){s.remove(x);}`, true},
		{"list", "61.0", `List<String> s=new List<String>{'a','b'};for(String x:s){s.remove(0);}`, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			program, err := CompileAnonymousWithOptions(tc.body, CompileOptions{APIVersion: tc.api})
			if err != nil {
				t.Fatal(err)
			}
			machine := New(nil)
			if tc.testContext {
				machine.EnableTestContext()
			}
			_, err = machine.Execute(program)
			if err == nil || !strings.Contains(err.Error(), "Cannot modify a collection while it is being iterated") {
				t.Fatalf("base guard changed: %v", err)
			}
		})
	}
}
