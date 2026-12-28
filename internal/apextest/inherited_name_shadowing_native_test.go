package apextest

import (
	"encoding/json"
	"html"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// openInheritedNameRows lists the cases Glade answers otherwise than Salesforce.
// No class that compiles on Salesforce is refused here.
var openInheritedNameRows = map[string]string{
	// Salesforce refuses the class and Glade runs it, or words the error otherwise.
	"inStatStatic":       "static code reads its own instance variable: other words",
	"inStatStaticParent": "static code reads its own instance variable: other words",
	"noneStatic":         "static code reads an inherited instance variable: other words",
	"sPriSStatic":        "static code reads an inherited variable: other words",
	"sPriIStatic":        "static code reads an inherited variable: other words",
	"rOnlyInstClass":     "an instance variable behind a type: other words",
	"noneStat":           "static code reads an inherited static variable by its bare name",
	"sPubSStatic":        "static code reads an inherited static variable by its bare name",
	"sStIStatic":         "static code reads an inherited instance variable by its bare name",
	"dOwnInstStatic":     "static code reads its own instance variable",
	"nOuterInherits":     "an inner class reads a static variable its outer class inherits",
	"inStatSuper":        "an instance variable in a super(...) argument",
	"noneSuper":          "an instance variable in a super(...) argument",
	"dArgCall":           "an instance variable in a super(...) argument",
	"callList":           "the receiver of a call has the type of the inherited instance variable",
	"dInstPriCall":       "the receiver of a call is the hidden inherited instance variable",
	// Both run and give other values.
	"sPubS":        "an inherited static variable before a farther instance variable",
	"sPubSArg":     "an inherited static variable before a farther instance variable",
	"dMidStatCall": "an inherited static variable before a farther instance variable",
	// In an inner class; v0.5.1 had none of these right either.
	"rPrivate":         "the receiver of a call is the hidden inherited instance variable",
	"rStaticBetween":   "the static of the outer class before an inherited static variable",
	"rInheritedStatic": "the static of the outer class before an inherited static variable",
}

// TestInheritedNameShadowingMatchesNative saves a class that declares a
// variable, property or constant with the name of an inherited one and reads
// the name in every place code can: static and instance code, initializers,
// this(...) and super(...) arguments, and behind values and types.
func TestInheritedNameShadowingMatchesNative(t *testing.T) { inheritedNameRows(t) }

// Without bound bodies the same.
func TestInheritedNameShadowingInTheInterpreter(t *testing.T) {
	defer vm.SetBoundTier(false)()
	inheritedNameRows(t)
}

func inheritedNameRows(t *testing.T) {
	const dir = "testdata/conformance/inherited_name_shadowing"
	raw, err := os.ReadFile(filepath.Join(dir, "cases.json"))
	if err != nil {
		t.Fatal(err)
	}
	var cases map[string]struct{ Name, Class string }
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	base := make(map[string]string)
	files, err := filepath.Glob(filepath.Join(dir, "classes", "*.cls"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no classes: %v", err)
	}
	for _, file := range files {
		source, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		base[strings.TrimSuffix(filepath.Base(file), ".cls")] = string(source)
	}
	// ShwTvTest is the istest route: the class itself asserts what it reads.
	testClass := base["ShwTvTest"]
	delete(base, "ShwTvTest")

	rows := readReleaseGateTSV(t, filepath.Join(dir, "org.tsv"), "id,api,route,compiled,success,outcome,class_api,trigger_api,residue")
	if want := 4 * (len(cases) + 1); len(rows) != want {
		t.Fatalf("got %d native rows, want %d", len(rows), want)
	}
	for _, row := range rows {
		id, api, outcome := row[0], row[1], html.UnescapeString(row[5])
		t.Run(id+"/"+api, func(t *testing.T) {
			classes := make(map[string]string, len(base)+2)
			for name, source := range base {
				classes[name] = source
			}
			name, probe := cases[id].Name, "ShwProbe"
			switch {
			case id == "tvTest":
				if outcome != "reads=Pass" {
					t.Fatalf("unexpected row %q", row)
				}
				name, probe = "ShwTvTest", "ShwTvTest"
				classes[probe] = testClass
			case name == "":
				t.Fatalf("no class for %q", row)
			default:
				classes[name] = cases[id].Class
				if strings.EqualFold(row[3], "true") {
					classes[probe] = "@IsTest private class ShwProbe { @IsTest static void run() { System.assertEquals('" + outcome + "', " + name + ".out()); } }"
				}
			}
			want := outcome
			if !strings.EqualFold(row[3], "true") {
				want = strings.TrimPrefix(outcome, name+": ")
			}
			got := shadowingAnswer(nativeBoundaryIndexWithClassAPIs(t, api, classes, nil, nil), probe)
			if got == "" {
				got = outcome
			}
			if gap, open := openInheritedNameRows[id]; open {
				if got == want {
					t.Errorf("Glade answers as Salesforce now: remove %s (%s) from openInheritedNameRows", id, gap)
				}
				return
			}
			if got != want {
				t.Errorf("Glade %q, native %q", got, want)
			}
		})
	}
}

// shadowingAnswer gives the first compile error, the problem of the probe, or
// nothing when the probe reads what it expects.
func shadowingAnswer(index typesys.Index, probe string) string {
	for _, d := range sema.Analyze(index).Diagnostics {
		if d.Severity != diagnostic.Error {
			continue
		}
		if d.NativeMessage != "" {
			return d.NativeMessage
		}
		return d.Message
	}
	run := Run(index, Options{SelectedClasses: []string{probe}, NoDiskCache: true, Parallelism: 1})
	if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
		return "no single result"
	}
	if problem := run.Suites[0].Cases[0].Problem; problem != nil {
		return problem.Type + ": " + problem.Message
	}
	return ""
}

// TestInheritedNameRuntimeKeptFromV043 holds the values v0.4.3 gives for forms
// that have no native row: keep them until a capture says otherwise.
func TestInheritedNameRuntimeKeptFromV043(t *testing.T) {
	for name, probe := range map[string]struct {
		classes map[string]string
		body    string
	}{
		"parent static beside a child instance variable": {
			classes: map[string]string{
				"Log": "public class Log { String name; public Log(String n) { name = n; } public String info(String m) { return name + ':' + m; } }",
				"P":   "public abstract class P { private static final Log LOGGER = new Log('P'); public String run() { return LOGGER.info('go'); } }",
				"X":   "public class X extends P { public Log logger = new Log('X'); }",
			},
			body: "System.assertEquals('P:go', new X().run());",
		},
		"inner class writes the static it inherits beside an outer static": {
			classes: map[string]string{
				"P": "public virtual class P { public static Integer n = 1; }",
				"X": "public class X { public static Integer n = 100; public class N extends P { public String m() { n = 5; n += 1; n++; return '' + n; } } }",
			},
			body: "String r = new X.N().m(); System.assertEquals('7|100|7', r + '|' + X.n + '|' + P.n);",
		},
	} {
		t.Run(name, func(t *testing.T) {
			probe.classes["KeptProbe"] = "@IsTest private class KeptProbe { @IsTest static void run() { " + probe.body + " } }"
			if got := shadowingAnswer(nativeBoundaryIndexWithClassAPIs(t, "67.0", probe.classes, nil, nil), "KeptProbe"); got != "" {
				t.Error(got)
			}
		})
	}
}

// NATIVE explicit_static_receiver/org.tsv:2-37 saved 50.0, 62.0, 67.0, 68.0.
func TestExplicitReceiverStaticAccess(t *testing.T) {
	const dir = "testdata/conformance/explicit_static_receiver/"
	base := readFixtureFile(t, dir+"ReceiverBase.cls")
	var cases map[string]struct{ Name, Class string }
	if err := json.Unmarshal([]byte(readFixtureFile(t, dir+"cases.json")), &cases); err != nil {
		t.Fatal(err)
	}
	rows := readReleaseGateTSV(t, dir+"org.tsv", "id,api,route,compiled,success,outcome,class_api,trigger_api,residue")
	if len(rows) != 36 || len(cases) != 9 {
		t.Fatalf("%d rows, %d cases", len(rows), len(cases))
	}
	for _, row := range rows {
		id, api := row[0], row[1]
		t.Run(id+"/"+api, func(t *testing.T) {
			probe, ok := cases[id]
			if !ok {
				t.Fatalf("missing source for %s", id)
			}
			classes := map[string]string{"ReceiverBase": base, probe.Name: probe.Class}
			index := nativeBoundaryIndexWithClassAPIs(t, api, classes, nil, nil)
			if index.HasErrors() {
				t.Fatal(index.Diagnostics)
			}
			got, want := "", ""
			if row[3] == "false" {
				want = strings.TrimPrefix(row[5], probe.Name+": ")
			}
			for _, d := range sema.Analyze(index).Diagnostics {
				if d.Severity == diagnostic.Error {
					got = d.NativeMessage
					if got == "" {
						got = d.Message
					}
					break
				}
			}
			if got != want {
				t.Fatalf("Glade %q, native %q", got, want)
			}
		})
	}
}
