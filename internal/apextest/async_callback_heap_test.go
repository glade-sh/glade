package apextest

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// heapReading finds the reading of an assertion message, the second one after T.
var heapReading = regexp.MustCompile(`(?:[HF]|T\|\d+)\|(\d+)`)

func readSourceBundle(t *testing.T, path string) map[string]string {
	t.Helper()
	sources := map[string]string{}
	for _, part := range strings.Split("\n"+readFixtureFile(t, path), "\n-- ")[1:] {
		name, source, ok := strings.Cut(part, " --\n")
		if !ok {
			t.Fatalf("%s: malformed source separator %q", path, name)
		}
		sources[name] = strings.TrimRight(source, "\n") + "\n"
	}
	return sources
}

// readHeapGaps returns Glade's answer at each API where a "capture/class.method"
// differs from native.
func readHeapGaps(t *testing.T, dir string) map[string]map[string]string {
	t.Helper()
	gaps := map[string]map[string]string{}
	for i, r := range readNativeTSV(t, filepath.Join(dir, "gaps.tsv")) {
		name := r["capture"] + "/" + r["class"] + "." + r["method"]
		apis, answers := strings.Split(r["apis"], ","), strings.Split(r["glade"], ",")
		if gaps[name] != nil || r["reason"] == "" || len(apis) != len(answers) {
			t.Fatalf("gaps.tsv:%d: repeated gap, no reason, or not one answer per API", i+2)
		}
		gaps[name] = map[string]string{}
		for j, api := range apis {
			gaps[name][api] = answers[j]
		}
	}
	return gaps
}

func checkHeapReading(t *testing.T, row, api, got, native string, gap map[string]string) {
	t.Helper()
	listed, ok := gap[api]
	switch {
	case got == native && ok:
		t.Errorf("%s matches native: remove API %s from gaps.tsv", row, api)
	case got != native && !ok:
		t.Errorf("%s = %q, native %s", row, got, native)
	case ok && got != listed:
		t.Errorf("%s = %q, native %s, gaps.tsv has %q", row, got, native, listed)
	}
}

// Each org.tsv row is one Limits.getHeapSize() reading that Salesforce gave at
// every API from first_api through last_api, in an org whose tests start with
// startup bytes. A row's class is a test class; the reading comes from the test
// method, a helper, or the batch, schedulable, queueable or future callback the
// method delivers with Test.stopTest.
//
// gaps.tsv lists the readings Glade does not match yet, with the reason, the APIs
// of this test at which they differ and Glade's answer at each. A gap whose
// answer changes fails the test.
//
// Capture 12q is one org run as captured. Its class T6Kq is never loaded, and
// Glade wrongly counts that class's static value in every reading. Capture 12 is
// the same run without T6Kq and T6KT.kqst, so that the other readings are still
// compared exactly.
//
// NATIVE heap testdata/conformance/async_callback_heap/org.tsv:2-1251 isTest 50.0-68.0
func TestAsyncCallbackHeapNativeConformance(t *testing.T) {
	checkHeapReadings(t, "testdata/conformance/async_callback_heap", nil)
}

// Records, describe results, locals of finished blocks, map keys and operands of
// a pending call, in the test method's own readings. The files are read as above.
//
// NATIVE heap_sample testdata/conformance/heap_sample_values/org.tsv:2-714 isTest 50.0-68.0
// NATIVE heap_across_start_test testdata/conformance/heap_sample_values/org.tsv:715-744 isTest 50.0,62.0,66.0-68.0
// NATIVE heap_caller_frames testdata/conformance/heap_sample_values/org.tsv:745-776 isTest 50.0,62.0,66.0-68.0
// NATIVE heap_query_kinds testdata/conformance/heap_sample_values/org.tsv:777-810 isTest 50.0,62.0,66.0-68.0
func TestHeapSampleValuesNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/heap_sample_values"
	files := map[string]string{}
	for _, path := range []string{
		"objects/T6Thing__c/T6Thing__c.object-meta.xml",
		"permissionsets/T6Grant.permissionset-meta.xml",
		"permissionsetgroups/T6Group.permissionsetgroup-meta.xml",
	} {
		files["force-app/main/default/"+path] = readFixtureFile(t, filepath.Join(dir, filepath.Base(path)))
	}
	for _, path := range []string{
		"objects/T6Par__mdt/T6Par__mdt.object-meta.xml",
		"objects/T6Kid__mdt/T6Kid__mdt.object-meta.xml",
		"objects/T6Kid__mdt/fields/Par__c.field-meta.xml",
		"customMetadata/T6Par.parentname.md-meta.xml",
		"customMetadata/T6Kid.kidname.md-meta.xml",
	} {
		files["force-app/main/default/"+path] = readFixtureFile(t, filepath.Join(dir, "metadata", filepath.Base(path)))
	}
	// The field map of Account in T6Rc has the fields of a plain Developer org.
	files["config/project-scratch-def.json"] = `{"edition":"Developer"}`
	checkHeapReadings(t, dir, files)
}

// The constant of AccessType and Security.stripInaccessible, thrown away and kept.
//
// NATIVE heap5 testdata/conformance/heap_strip_access/org.tsv:2-25 isTest 50.0,62.0,66.0-68.0
// NATIVE heap6 testdata/conformance/heap_strip_access/org.tsv:26-53 isTest 50.0,62.0,66.0-68.0
func TestHeapStripAccessNativeConformance(t *testing.T) {
	checkHeapReadings(t, "testdata/conformance/heap_strip_access", nil)
}

func checkHeapReadings(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	type suite struct{ capture, class, startup string }
	type reading struct {
		line, first, last int
		method, heap      string
	}
	var order []suite
	rows := map[suite][]reading{}
	for i, r := range readNativeTSV(t, filepath.Join(dir, "org.tsv")) {
		key := suite{r["capture"], r["class"], r["startup"]}
		if rows[key] == nil {
			order = append(order, key)
		}
		first, err1 := strconv.Atoi(r["first_api"])
		last, err2 := strconv.Atoi(r["last_api"])
		if err1 != nil || err2 != nil {
			t.Fatalf("org.tsv:%d: bad API range", i+2)
		}
		rows[key] = append(rows[key], reading{i + 2, first, last, r["method"], r["heap"]})
	}
	gaps := readHeapGaps(t, dir)
	sources := map[string]map[string]string{}
	for _, key := range order {
		if sources[key.capture] == nil {
			sources[key.capture] = readSourceBundle(t, filepath.Join(dir, "sources-"+key.capture+".txt"))
		}
	}
	for _, major := range []int{50, 62, 66, 67, 68} {
		t.Run(fmt.Sprintf("%d.0", major), func(t *testing.T) {
			t.Parallel()
			compared, api := 0, strconv.Itoa(major)
			for _, key := range order {
				startup, err := strconv.Atoi(key.startup)
				if err != nil {
					t.Fatal(err)
				}
				index := flowRefsIndex(t, fmt.Sprintf("%d.0", major), sources[key.capture], files)
				writeFile(t, filepath.Join(index.Project.Root, "glade.yml"), fmt.Sprintf("test:\n  heapBaselineBytes: %d\n", startup))
				report := Run(index, Options{SelectedClasses: []string{key.class}, NoDiskCache: true, Parallelism: 1})
				got := map[string]string{}
				for _, s := range report.Suites {
					for _, c := range s.Cases {
						if c.Problem == nil {
							continue
						}
						got[c.MethodName] = c.Problem.Message
						if m := heapReading.FindStringSubmatch(c.Problem.Message); m != nil {
							got[c.MethodName] = m[1]
						}
					}
				}
				for _, r := range rows[key] {
					if major < r.first || major > r.last {
						continue
					}
					compared++
					name := key.capture + "/" + key.class + "." + r.method
					checkHeapReading(t, fmt.Sprintf("org.tsv:%d %s", r.line, name), api, got[r.method], r.heap, gaps[name])
				}
			}
			if compared == 0 {
				t.Fatal("no readings compared")
			}
		})
	}
}

// Static, instance and constructor calls from a test at every API, one row per API.
// stnt and stot are the static controls.
//
// NATIVE heap testdata/conformance/async_callback_heap/instance/org.tsv:2-115 isTest 50.0-68.0
func TestInstanceCallHeapNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/async_callback_heap"
	sources := readSourceBundle(t, filepath.Join(dir, "sources-6.txt"))
	rows := map[string][]map[string]string{}
	for _, r := range readNativeTSV(t, filepath.Join(dir, "instance", "org.tsv")) {
		rows[r["api"]] = append(rows[r["api"]], r)
	}
	if len(rows) != 19 {
		t.Fatalf("instance/org.tsv has %d API versions, want 19", len(rows))
	}
	for api, want := range rows {
		t.Run(api, func(t *testing.T) {
			t.Parallel()
			index := flowRefsIndex(t, api, sources, nil)
			writeFile(t, filepath.Join(index.Project.Root, "glade.yml"), fmt.Sprintf("test:\n  heapBaselineBytes: %s\n", want[0]["startup"]))
			got := map[string]string{}
			for _, s := range Run(index, Options{SelectedClasses: []string{want[0]["class"]}, NoDiskCache: true, Parallelism: 1}).Suites {
				for _, c := range s.Cases {
					if c.Problem == nil {
						continue
					}
					if m := heapReading.FindStringSubmatch(c.Problem.Message); m != nil {
						got[c.MethodName] = m[1]
					}
				}
			}
			for _, r := range want {
				if got[r["method"]] != r["heap"] {
					t.Errorf("%s = %q, native %s", r["method"], got[r["method"]], r["heap"])
				}
			}
		})
	}
}

// Each anonymous.tsv row is the reading one anonymous Apex body gave at every API
// from first_api through last_api, with the same saved classes. Its gaps are in
// gaps.tsv under the class name "anonymous".
//
// NATIVE heap testdata/conformance/async_callback_heap/anonymous.tsv:2-59 anonymous 50.0-68.0
func TestAnonymousCallHeapNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/async_callback_heap"
	rows := readNativeTSV(t, filepath.Join(dir, "anonymous.tsv"))
	gaps := readHeapGaps(t, dir)
	for _, major := range []int{50, 62, 66, 67, 68} {
		t.Run(fmt.Sprintf("%d.0", major), func(t *testing.T) {
			t.Parallel()
			api, compared := strconv.Itoa(major), 0
			indexes := map[string]typesys.Index{}
			for i, r := range rows {
				first, err1 := strconv.Atoi(r["first_api"])
				last, err2 := strconv.Atoi(r["last_api"])
				if err1 != nil || err2 != nil {
					t.Fatalf("anonymous.tsv:%d: bad API range", i+2)
				}
				if major < first || major > last {
					continue
				}
				compared++
				index, ok := indexes[r["capture"]]
				if !ok {
					index = flowRefsIndex(t, api+".0", readSourceBundle(t, filepath.Join(dir, "sources-"+r["capture"]+".txt")), nil)
					indexes[r["capture"]] = index
				}
				machine := vm.New(nil)
				if err := RegisterProjectRuntimeForRequest(machine, index); err != nil {
					t.Fatal(err)
				}
				_, err := runAnonymousObservationOnMachine(t, machine, index, r["body"], api+".0")
				got := fmt.Sprint(err)
				if m := heapReading.FindStringSubmatch(got); m != nil {
					got = m[1]
				}
				name := r["capture"] + "/anonymous." + r["case"]
				checkHeapReading(t, fmt.Sprintf("anonymous.tsv:%d %s", i+2, name), api, got, r["heap"], gaps[name])
			}
			if compared != 29 {
				t.Fatalf("compared %d readings, want 29", compared)
			}
		})
	}
}
