package apextest

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/vm"
)

func TestHandledErrorHeapFlagNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/handled_error_heap"
	const class = "HandledErrorReaderTest"
	native := make(map[string]map[string]string)
	for _, row := range readNativeTSV(t, filepath.Join(fixture, "org.tsv")) {
		key := row["api"] + "/" + row["route"] + "/" + row["method"]
		if native[key] != nil {
			t.Fatalf("duplicate native row %s", key)
		}
		native[key] = row
	}

	for _, api := range []string{"50.0", "51.0", "52.0", "53.0", "54.0", "55.0", "56.0", "57.0", "58.0", "59.0", "60.0", "61.0", "62.0", "63.0", "64.0", "65.0", "66.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			copyTree(t, filepath.Join(fixture, "project"), root, api)
			path := filepath.Join(root, "force-app", "main", "default", "classes", class+".cls")
			source, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			writeFile(t, path, addHeapEntryOverwriteMethod(string(source)))
			index := loadTestIndex(t, root)
			report := Run(index, Options{
				SelectedClasses: []string{class}, Parallelism: 1, NoDiskCache: true,
			})
			if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 7 {
				t.Fatalf("expected six named observations and one entry probe, got %+v", report.Summary())
			}
			for _, result := range report.Suites[0].Cases {
				t.Run("isTest/"+result.MethodName, func(t *testing.T) {
					if result.MethodName == "probeEntryHeapOverwrite" {
						if result.Status != testreport.StatusPass {
							t.Fatalf("saved entry heap sample: %+v", result.Problem)
						}
						return
					}
					if result.Problem == nil || result.Problem.Type != "System.AssertException" {
						t.Fatalf("missing observation assertion: %+v", result)
					}
					checkHandledErrorHeapRow(t, result.Problem.Message, native[api+"/isTest/"+result.MethodName])
				})
			}

			org := orgFromIndex(index)
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			for _, method := range []string{"sharedPayload", "sharedPayloadCrossing", "distinctPayloads"} {
				t.Run("anonymous/"+method, func(t *testing.T) {
					source, err := os.ReadFile(filepath.Join(fixture, method+".apex"))
					if err != nil {
						t.Fatal(err)
					}
					program, err := vm.CompileAnonymousWithOptions(string(source), vm.CompileOptions{APIVersion: api})
					if err != nil {
						t.Fatal(err)
					}
					_, err = runner.execute(program)
					var problem *vm.RuntimeError
					if !errors.As(err, &problem) || problem.Type != "System.AssertException" {
						t.Fatalf("expected observation assertion, got %v", err)
					}
					checkHandledErrorHeapRow(t, problem.Message, native[api+"/anonymous/"+method])
				})
			}
		})
	}
}

func checkHandledErrorHeapRow(t *testing.T, assertion string, row map[string]string) {
	t.Helper()
	if row == nil {
		t.Fatal("missing native row")
	}
	message, found := strings.CutPrefix(assertion, "Assertion Failed: HEAPROW|")
	fields := strings.Split(message, "|")
	if !found || len(fields) != 7 {
		t.Fatalf("unexpected observation %q", assertion)
	}
	number := func(value string) int {
		t.Helper()
		n, err := strconv.Atoi(value)
		if err != nil {
			t.Fatalf("invalid heap measurement %q", value)
		}
		return n
	}
	before, after, threshold := number(fields[1]), number(fields[2]), number(fields[5])
	if threshold-before != number(row["threshold"])-number(row["before"]) ||
		(after > before) != (number(row["after"]) > number(row["before"])) {
		t.Errorf("heap growth or configured headroom differs: got %s, native %v", message, row)
	}
	if want := number(row["after"]) - number(row["before"]); after-before != want {
		t.Errorf("%s heap grew by %d bytes, native %d", row["method"], after-before, want)
	}
	if fields[0] != row["error"] || fields[3] != row["limit"] || fields[4] != row["items"] ||
		fields[6] != row["exceeded"] || fields[6] != strconv.FormatBool(after > threshold) {
		t.Errorf("stored error or limit decision differs: got %s, native %v", message, row)
	}
}
