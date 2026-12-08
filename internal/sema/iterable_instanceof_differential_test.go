package sema

import (
	"os"
	"strings"
	"testing"
)

// Expectations were checked against origin/main at 865c756dcca7fb60e6ba448e9a350f648b65174a.
func TestIterableInstanceofUncapturedDifferential(t *testing.T) {
	cases := []struct{ name, api, source, want string }{
		{"versionless", "", `public class Probe { public virtual class Base {} public class Sub extends Base {} public Boolean run() { List<Sub> values = new List<Sub>(); Boolean b = values instanceof Iterable<Base>; return b; } }`, ""},
		{"uncaptured-version", "69.0", `public class Probe { public virtual class Base {} public class Sub extends Base {} public Boolean run() { List<Sub> values = new List<Sub>(); Boolean b = values instanceof Iterable<Base>; return b; } }`, `method "run" has invalid expression: instanceof comparison is always true`},
		{"unrelated-shape-50", "50.0", `public class Probe { public Boolean run(List<Account> values) { return values instanceof Iterable<SObject>; } }`, ""},
		{"unrelated-shape-60", "60.0", `public class Probe { public Boolean run(List<Account> values) { return values instanceof Iterable<SObject>; } }`, ""},
		{"unrelated-shape-68", "68.0", `public class Probe { public Boolean run(List<Account> values) { return values instanceof Iterable<SObject>; } }`, ""},
		{"same-type-unmeasured-version", "63.0", `public class Probe { public virtual class Base {} public Boolean run() { List<Base> values = new List<Base>(); Boolean b = values instanceof Iterable<Base>; return b; } }`, `method "run" has invalid expression: instanceof comparison is always true`},
		{"and-unmeasured-version", "63.0", `public class Probe { public virtual class Base {} public class Sub extends Base {} public Boolean run() { List<Sub> values = new List<Sub>(); Boolean b = values instanceof Iterable<Base> && true; return b; } }`, `method "run" has invalid expression: instanceof comparison is always true`},
		{"or-unmeasured-version", "62.0", `public class Probe { public virtual class Base {} public class Sub extends Base {} public Boolean run() { List<Sub> values = new List<Sub>(); Boolean b = values instanceof Iterable<Base> || false; return b; } }`, `method "run" has invalid expression: instanceof comparison is always true`},
		{"two-different-variables", "60.0", `public class Probe { public virtual class Base {} public class Sub extends Base {} public Boolean run() { List<Sub> values = new List<Sub>(); List<Sub> other = new List<Sub>(); Boolean b = values instanceof Iterable<Base> && other instanceof Iterable<Base>; return b; } }`, `method "run" has invalid expression: instanceof comparison is always true`},
		{"return-expression", "60.0", `public class Probe { public virtual class Base {} public class Sub extends Base {} public Boolean run() { List<Sub> values = new List<Sub>(); return values instanceof Iterable<Base>; } }`, `method "run" has invalid expression: instanceof comparison is always true`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": c.source}, c.api)
			var got []string
			for _, d := range r.Diagnostics {
				if d.Code == "GLADESEMA019" {
					got = append(got, d.Message)
				}
			}
			if strings.Join(got, "\n") != c.want {
				t.Fatalf("diagnostics=%q want %q", got, c.want)
			}
		})
	}
}

func TestSavedIterableInstanceofPlatformQualification(t *testing.T) {
	const path = "testdata/conformance/iterable-instanceof-diagnostic/neighbor-same-named/DiagProbe.cls"
	source, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	const want = "Operation instanceof is always true since an instance of List<DiagProbe.BaseClass> is always an instance of System.Iterable<DiagProbe.BaseClass>"
	for _, tc := range []struct {
		name, target, shadow string
	}{
		{"bare", "Iterable", ""},
		{"qualified", "System.Iterable", ""},
		{"bare project shadow", "Iterable", "project"},
		{"qualified beside project shadow", "System.Iterable", "project"},
		{"bare inner shadow", "Iterable", "inner"},
		{"qualified beside inner shadow", "System.Iterable", "inner"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := strings.Replace(string(source), "instanceof Iterable<", "instanceof "+tc.target+"<", 1)
			files := map[string]string{}
			switch tc.shadow {
			case "project":
				files["Iterable.cls"] = "public class Iterable {}"
			case "inner":
				src = strings.Replace(src, "class DiagProbe {", "class DiagProbe { public class Iterable {}", 1)
			}
			files["DiagProbe.cls"] = src
			got := analyzeDeclarationProjectWithAPIVersion(t, files, "62.0")
			if tc.shadow != "" && tc.target == "Iterable" {
				for _, d := range got.Diagnostics {
					if strings.Contains(d.Message, "instanceof comparison is always true") || d.NativeMessage == want {
						t.Fatalf("project type triggered the platform Iterable diagnostic: %+v", d)
					}
				}
				return
			}
			if len(got.Diagnostics) != 1 {
				t.Fatalf("diagnostics = %v, want one always-true diagnostic", got.Diagnostics)
			}
			d := got.Diagnostics[0]
			if d.Code != "GLADESEMA019" || d.NativeMessage != want || d.Range == nil || d.Range.Start.Line != 6 || d.Range.Start.Column != 21 {
				t.Fatalf("unexpected diagnostic: %+v", d)
			}
		})
	}
}
