package vm

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// NATIVE testdata/conformance/matcher_assertion_replacement/org.tsv:2-2205 anonymous 50.0 through 68.0.
func TestMatcherAssertionReplacementNative(t *testing.T) {
	const dir = "testdata/conformance/matcher_assertion_replacement"
	read := func(name string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return strings.TrimSuffix(string(data), "\n")
	}
	body := read("observe.apex")
	cases := strings.Split(read("cases.tsv"), "\n")
	rows := strings.Split(read("org.tsv"), "\n")
	apis := make([]string, 0, 19)
	for version := 50; version <= 68; version++ {
		apis = append(apis, fmt.Sprintf("%d.0", version))
	}
	const perAPI = 116
	if len(cases) != 1+perAPI || cases[0] != "id\troute\tfile\tapi" {
		t.Fatal("incomplete Matcher probe case table")
	}
	if len(rows) != 1+perAPI*len(apis) || rows[0] != "case\tapi\troute\tobservation" {
		t.Fatal("incomplete Matcher native capture")
	}
	for batch, api := range apis {
		t.Run(api, func(t *testing.T) {
			program, err := CompileAnonymousWithOptions(body, CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			vm := New(nil)
			if _, err := vm.Execute(program); err != nil {
				t.Fatal(err)
			}
			values := vm.Globals["observations"].Coll.GetList()
			if len(values) != perAPI {
				t.Fatalf("got %d observations, want %d", len(values), perAPI)
			}
			for i, value := range values {
				id, _, _ := strings.Cut(cases[i+1], "\t")
				outcome, ok := strings.CutPrefix(value.Text, id+"=")
				if !ok {
					t.Fatalf("cases.tsv:%d expected %q, got %q", i+2, id, value.Text)
				}
				line := 1 + batch*perAPI + i
				if got := id + "\t" + api + "\tanonymous\t" + outcome; got != rows[line] {
					t.Errorf("org.tsv:%d got %q, want %q", line+1, got, rows[line])
				}
			}
		})
	}
}

// The guard expressions retain the integration base's code-point restart.
// The positive control splits the pair in the native rows.
func TestMatcherAssertionReplacementRejectsUncapturedRestarts(t *testing.T) {
	const body = `
System.assertEquals(new List<Integer>{33, 55357, 33, 56832},
    Pattern.compile('(?=.)|x').matcher('😀').replaceAll('!').getChars());
String input = '😀aa';
System.assertEquals('!😀!aa', Pattern.compile('(?=..)').matcher(input).replaceAll('!'));
System.assertEquals('!😀!a!a!', Pattern.compile('z?').matcher(input).replaceAll('!'));
`
	for _, api := range []string{"60.0", "64.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			program, err := CompileAnonymousWithOptions(body, CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := New(nil).Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// The anonymous native controls split the pair.
// The other cases check the integration base at the API and route boundaries.
func TestMatcherAssertionReplacementCaptureScope(t *testing.T) {
	const assertions = `
System.assertEquals(expected, Pattern.compile('(?=.)|x').matcher('😀').replaceAll('!').getChars());
System.assertEquals(expected, Pattern.compile('^|(?=.)').matcher('😀').replaceAll('!').getChars());
`
	for _, tc := range []struct {
		name        string
		api         string
		testContext bool
		wantUnits   string
	}{
		{"anonymous/68.0", "68.0", false, "33, 55357, 33, 56832"},
		{"anonymous/67.0", "67.0", false, "33, 55357, 33, 56832"},
		{"testContext/68.0", "68.0", true, "33, 55357, 56832"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := "List<Integer> expected = new List<Integer>{" + tc.wantUnits + "};" + assertions
			program, err := CompileAnonymousWithOptions(body, CompileOptions{APIVersion: tc.api})
			if err != nil {
				t.Fatal(err)
			}
			machine := New(nil)
			if tc.testContext {
				machine.EnableTestContext()
			}
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}
