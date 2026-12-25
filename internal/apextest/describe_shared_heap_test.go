package apextest

import (
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// The steps of describeHeapProbe as Glade read them before tests shared
// describes. They are the same at every source API version. The first test of a
// run builds the describes, the others use its results. A text that lay at one
// place and now lies at two, or the other way round, moves a step by its length.
func TestSharedDescribesReadTheSameHeap(t *testing.T) {
	defer vm.SetKeptDescribeVerification(false)()
	want := map[string]map[string]string{
		"read": {
			"":     "0 91 95 102 92 61 34 16 20 58 34 24 88 45 178 196",
			"acme": "0 97 101 114 92 73 34 16 29 58 34 30 94 45 196 196",
		},
		"around": {
			"":     "0 91 200 47 12 95 20 20",
			"acme": "0 97 206 53 12 101 20 20",
		},
	}
	// Without sharing the 36 tests build 288 describes: 13 in each test of read
	// and 3 in each of around. With it only the first test of read builds. The
	// tests of around insert a permission set, so each builds its own. That makes
	// 132, and more when a garbage collection takes a result away between tests.
	built := vm.FieldDescribeBuilds()
	for method, readings := range want {
		for namespace, steps := range readings {
			for _, api := range []string{"50.0", "62.0", "67.0"} {
				before := vm.FieldDescribeBuilds()
				got := describeHeapReadings(t, api, namespace, method)
				t.Logf("%s, API %s, namespace %q: %d describes built", method, api, namespace, vm.FieldDescribeBuilds()-before)
				for i, reading := range got {
					if reading != steps {
						t.Errorf("%s, API %s, namespace %q, test %d of the run:\n got %s\nwant %s", method, api, namespace, i+1, reading, steps)
					}
				}
			}
		}
	}
	built = vm.FieldDescribeBuilds() - built
	t.Logf("%d describes built", built)
	if built > 200 {
		t.Errorf("%d describes built: the tests do not share them", built)
	}
}
