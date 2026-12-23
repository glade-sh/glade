package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
)

// x22_payment_properties/org.tsv: the seven methods of one saved test class at
// API 50.0 each received the same three errors, from two orgs. At 51.0 and
// later the class compiles.
func TestPaymentPropertyVersions(t *testing.T) {
	read := func(name string) string {
		data, err := os.ReadFile(filepath.Join("testdata", "conformance", "x22_payment_properties", name))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	var native []string
	for _, line := range strings.Split(strings.TrimSpace(read("org.tsv")), "\n")[1:] {
		cell := strings.Split(line, "\t")
		if row := strings.Join(cell[2:], ":"); !slices.Contains(native, row) {
			native = append(native, row)
		}
	}
	if len(native) != 3 {
		t.Fatalf("native rows: %q", native)
	}
	problems := func(t *testing.T, api, name, source string) []string {
		t.Helper()
		var got []string
		diagnostics := sema.Analyze(nativeBoundaryIndex(t, api, map[string]string{name: source}, nil)).Diagnostics
		for _, problem := range compileGateProblems(diagnostics) {
			got = append(got, fmt.Sprintf("%d:%d:%s", problem.Line, problem.Column, problem.Message))
		}
		return got
	}
	fixture := read("PaymentIdentityTest.cls.sample")
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		var want []string
		if major == 50 {
			want = native
		}
		if got := problems(t, api, "PaymentIdentityTest", fixture); !slices.Equal(got, want) {
			t.Errorf("API %s: got %q, want %q", api, got, want)
		}
	}
	const constructor = "Method not added until version 51.0: void commercepayments.AuthorizationReversalRequest.<init>(Double, String)"
	body := func(statements string) string {
		return "@IsTest private class Probe {\n@IsTest static void run() {\nDouble a = 1; String s = 'x';\n" +
			"commercepayments.AuthorizationReversalRequest r = new commercepayments.AuthorizationReversalRequest(a, s);\n" + statements + "\n}\n}"
	}
	created := "4:51:" + constructor
	amount := func(column int) string {
		return fmt.Sprintf("5:%d:Property not added until version 51.0: amount", column)
	}
	for name, test := range map[string]struct {
		source string
		want   []string
	}{
		// Each read has its own native token.
		"two reads": {body("Double sum = r.amount + r.amount;"), []string{created, amount(16), amount(27)}},
		// No capture covers these, so they keep the constructor's error only.
		"write":     {body("r.amount = 1.0;"), []string{created}},
		"compound":  {body("r.amount += 1.0;"), []string{created}},
		"nested":    {body("Double b = (r.amount += 1.0);"), []string{created}},
		"increment": {body("r.amount++;"), []string{created}},
		"postfix":   {body("Double b = r.amount++;"), []string{created}},
		"prefix":    {body("Double b = ++r.amount;"), []string{created}},
		// Nor these receivers, so they keep compiling.
		"class":     {"public class Probe { static Object read(commercepayments.AuthorizationReversalRequest r) { return r.amount; } }", nil},
		"parameter": {"@IsTest private class Probe { static Object read(commercepayments.AuthorizationReversalRequest r) { return r.amount; } }", nil},
		"local":     {"@IsTest private class Probe { static Object read() { commercepayments.AuthorizationReversalRequest r; return r.amount; } }", nil},
	} {
		if got := problems(t, "50.0", "Probe", test.source); !slices.Equal(got, test.want) {
			t.Errorf("%s: got %q, want %q", name, got, test.want)
		}
	}
}
