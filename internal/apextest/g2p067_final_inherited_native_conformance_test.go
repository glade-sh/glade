package apextest

import (
	"encoding/csv"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

// readG2POrgTSV returns the native rows of a g2p capture directory.
func readG2POrgTSV(t *testing.T, dir string) [][]string {
	t.Helper()
	f, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	reader.LazyQuotes = true
	records, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	return records
}

// g2pCheckAgainstRow compares local execution to a particular native observation.
func g2pCheckAgainstRow(t *testing.T, dir string, row []string, line int, bases *conformanceSchemaCache, savedClasses ...string) {
	t.Helper()
	route := row[2]
	citation := fmt.Sprintf("%s/org.tsv:%d (%s, native API %s)", dir, line, row[0], row[1])
	classes := make(map[string]string)
	testClass := "G67T_" + strings.TrimSuffix(row[0], "_T")
	if route == "istest" {
		savedClasses = append(savedClasses, testClass)
	}
	for _, name := range savedClasses {
		data, err := os.ReadFile(filepath.Join(dir, name+".cls"))
		if err != nil {
			t.Fatal(err)
		}
		classes[name] = string(data)
	}
	g2pReplayRow(t, dir, row, citation, bases, classes)
}

func g2pReplayRow(t *testing.T, dir string, row []string, citation string, bases *conformanceSchemaCache, classes map[string]string) {
	t.Helper()
	api, route, outcome := row[1], row[2], row[5]
	testClass := "G67T_" + strings.TrimSuffix(row[0], "_T")
	index := nativeBoundaryIndex(t, api, classes, nil)
	diagnostics := append(index.Diagnostics, sema.Analyze(index).Diagnostics...)
	var source string
	switch route {
	case "anonymous":
		if nativeObservationHasErrors(diagnostics) {
			t.Fatalf("%s: saved class diagnostics: %v", citation, diagnostics)
		}
		data, err := os.ReadFile(filepath.Join(dir, strings.TrimSuffix(row[0], "_A")+".apex"))
		if err != nil {
			t.Fatal(err)
		}
		source = string(data)
		diagnostics = sema.AnalyzeAnonymous(index, source, api).Diagnostics
	case "istest":
	default:
		t.Fatalf("%s: unknown route %q", citation, route)
	}
	if strings.EqualFold(row[3], "false") {
		var classFile string
		if route == "istest" {
			className, message, ok := strings.Cut(outcome, ": ")
			if !ok || className == "" || message == "" {
				t.Fatalf("%s: native saved compile error lacks class or message: %q", citation, outcome)
			}
			classFile, outcome = className+".cls", message
		}
		for _, d := range diagnostics {
			if d.Severity == diagnostic.Error && (classFile == "" || filepath.Base(d.File) == classFile) {
				if got := anonymousNativeMessage(d); got != outcome {
					t.Fatalf("%s: native compile error %q; Glade %q", citation, outcome, got)
				}
				return
			}
		}
		t.Fatalf("%s: native compile error %q; Glade diagnostics: %v", citation, outcome, diagnostics)
		return
	}
	if !strings.EqualFold(row[3], "true") || nativeObservationHasErrors(diagnostics) {
		t.Fatalf("%s: native compiled=%s; Glade diagnostics=%v", citation, row[3], diagnostics)
	}
	base := bases.get(t, api, "", nil, func(t *testing.T) *conformanceRunner {
		return conformanceSchemaBase(t, nativeBoundaryIndex(t, api, nil, nil), api)
	})
	runner := newConformanceRunner(t, index, conformanceRunnerOptions{Base: base, LinkProject: true, Org: base.orgSource})
	var err error
	var prefix string
	if route == "anonymous" {
		program, compileErr := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
		if compileErr != nil {
			t.Fatalf("%s: anonymous compile: %v", citation, compileErr)
		}
		_, err = runner.execute(program)
	} else {
		prefix = "run=Fail "
		cases := Discover(index, Options{SelectedClasses: []string{testClass}, SelectedMethod: "run"})
		if len(cases) != 1 {
			t.Fatalf("test discovery: %v", cases)
		}
		methods, methodErrors := compileTestMethods(cases)
		programs, programErrors := compileTestInvokePrograms(cases)
		key := testCaseKey(cases[0])
		if methodErrors[key] != nil || programErrors[key] != nil {
			t.Fatalf("test compilation: %v %v", methodErrors[key], programErrors[key])
		}
		machine := runner.newMachine()
		if err := machine.RegisterMethod(methods[key]); err != nil {
			t.Fatal(err)
		}
		machine.EnableTestContext()
		_, err = machine.ExecuteInClass(programs[key], cases[0].ClassName)
	}
	var runtimeErr *vm.RuntimeError
	if !errors.As(err, &runtimeErr) {
		t.Fatalf("%s: expected %q; Glade execution error: %v", citation, outcome, err)
	}
	qualified := *runtimeErr
	qualified.Type = flowRefsExceptionType(qualified.Type)
	got := prefix + qualified.Type + ": " + qualified.ExceptionMessage()
	if got != outcome {
		t.Fatalf("%s: native %q; Glade %q", citation, outcome, got)
	}
}

// g2pCheckAPIs guards against a missing capture silently removing a replay.
func g2pCheckAPIs(t *testing.T, records [][]string, ids []string) {
	t.Helper()
	counts := make(map[[2]string]int)
	for _, row := range records[1:] {
		counts[[2]string{row[0], row[1]}]++
	}
	for _, id := range ids {
		for version := 50; version <= 68; version++ {
			api := fmt.Sprintf("%d.0", version)
			if n := counts[[2]string{id, api}]; n != 1 {
				t.Errorf("%s/%s: expected one native row, found %d", id, api, n)
			}
		}
	}
}

// Share the immutable schema within each API while running every row on its own VM.
func g2pRunNativeRows(t *testing.T, dir string, required []string, savedClassPrefix string) {
	t.Helper()
	records := readG2POrgTSV(t, dir)
	g2pCheckAPIs(t, records, required)
	byAPI := make(map[string][]int)
	for i, row := range records[1:] {
		byAPI[row[1]] = append(byAPI[row[1]], i+1)
	}
	for _, api := range slices.Sorted(maps.Keys(byAPI)) {
		bases := newConformanceSchemaCache(t)
		for _, i := range byAPI[api] {
			row := records[i]
			t.Run(row[0]+"/"+api, func(t *testing.T) {
				var saved []string
				if savedClassPrefix != "" {
					id := strings.TrimSuffix(strings.TrimSuffix(row[0], "_T"), "_A")
					saved = []string{savedClassPrefix + id}
				}
				g2pCheckAgainstRow(t, dir, row, i+1, bases, saved...)
			})
		}
	}
}

func TestG2P067FinalInheritedNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/g2p_final_inherited"
	g2pRunNativeRows(t, dir, []string{"ANONSAVED_A"}, "G67S_")
}

func TestG2P067InheritedFinalPrefixWithComment(t *testing.T) {
	const dir = "testdata/conformance/g2p_final_inherited"
	rows := readG2POrgTSV(t, dir)
	for _, row := range rows[1:] {
		if row[0] != "PREINC_T" || row[1] != "50.0" {
			continue
		}
		classes := make(map[string]string)
		for _, name := range []string{"G67S_PREINC", "G67T_PREINC"} {
			source, err := os.ReadFile(filepath.Join(dir, name+".cls"))
			if err != nil {
				t.Fatal(err)
			}
			classes[name] = string(source)
		}
		original := classes["G67S_PREINC"]
		withComment := strings.Replace(original, "++value;", "++ /* note; still a comment */ value;", 1)
		if withComment == original {
			t.Fatal("PREINC fixture no longer contains the prefix statement")
		}
		classes["G67S_PREINC"] = withComment
		g2pReplayRow(t, dir, row, "PREINC_T with comment (native API 50.0)", newConformanceSchemaCache(t), classes)
		return
	}
	t.Fatal("missing PREINC_T capture at API 50.0")
}
