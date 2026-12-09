package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Native setter and getter observations: setter_getter_source_routes/org.tsv:2-25.
func TestSetterGetterSourceRoutesNative(t *testing.T) {
	const fixture = "testdata/conformance/setter_getter_source_routes"
	rows, err := os.ReadFile(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(rows), "\n") != 1+19*12 {
		t.Fatal("expected 12 native observations at each API 50.0 through 68.0")
	}

	root := t.TempDir()
	copyDiskRuntimeScopeProject(t, filepath.Join(fixture, "project"), root)
	index := loadTestIndex(t, root)
	restore := EnableDiskCacheForTesting()
	defer restore()
	InvalidateRuntimeCaches()
	defer InvalidateRuntimeCaches()

	for pass, route := range []string{"cold", "memory", "disk"} {
		t.Run(route, func(t *testing.T) {
			if pass == 2 {
				InvalidateRuntimeCaches()
			}
			ResetPerfCounters()
			run := Run(index, Options{Parallelism: 1, PerfCounters: true})
			counts := make(map[string]int)
			for _, suite := range run.Suites {
				for _, result := range suite.Cases {
					if result.ClassName != "SetterRead62" && result.ClassName != "SetterRead67" {
						t.Errorf("unexpected class %s", result.ClassName)
					}
					counts[result.ClassName+"."+result.MethodName]++
					switch result.MethodName {
					case "nullReject", "qualifiedSame", "sameMember":
						if result.Problem == nil || result.Problem.Type != "System.NullPointerException" || result.Problem.ResultMessage() != "Attempt to de-reference a null object" {
							t.Errorf("%s.%s: native null pointer, local result: %+v", result.ClassName, result.MethodName, result)
						}
					case "directBacking", "otherGetter", "sameHelper", "sameSafeObserve":
						if result.Status != "pass" {
							t.Errorf("%s.%s: native pass, local result: %+v", result.ClassName, result.MethodName, result.Problem)
						}
					default:
						t.Errorf("unexpected test %s.%s", result.ClassName, result.MethodName)
					}
				}
			}
			for _, class := range []string{"SetterRead62", "SetterRead67"} {
				for _, method := range []string{"nullReject", "qualifiedSame", "sameMember", "directBacking", "otherGetter", "sameHelper", "sameSafeObserve"} {
					if counts[class+"."+method] != 1 {
						t.Errorf("selected %d %s.%s cases, want 1", counts[class+"."+method], class, method)
					}
				}
			}
			phases := SnapshotPerfCounters().Phases
			if pass == 1 && phases.MemoryCacheHits != 1 {
				t.Error("warm runner missed memory cache")
			}
			if pass == 2 && phases.DiskCacheHits != 1 {
				t.Error("restored runner missed disk cache")
			}
		})
	}
}

func TestSetterGetterSourceRoutesAllAPIs(t *testing.T) {
	const fixture = "testdata/conformance/setter_getter_source_routes"
	rows, err := os.ReadFile(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{}
	for number, line := range strings.Split(strings.TrimSpace(string(rows)), "\n")[1:] {
		row := strings.Split(line, "\t")
		if len(row) != 4 {
			t.Fatalf("org.tsv:%d: expected four columns", number+2)
		}
		key := strings.Join(row[:3], "/")
		if _, ok := want[key]; ok {
			t.Fatalf("org.tsv:%d: duplicate %s", number+2, key)
		}
		want[key] = row[3]
	}
	for _, mode := range []struct {
		dir, route string
		methods    []string
	}{
		{"project-observe", "IsTest-observe", []string{"sameMember", "directBacking", "otherGetter", "sameSafeObserve", "nullReject"}},
		{"project", "IsTest-assert", []string{"qualifiedSame", "sameHelper", "sameMember", "directBacking", "otherGetter", "sameSafeObserve", "nullReject"}},
	} {
		t.Run(mode.route, func(t *testing.T) {
			root := t.TempDir()
			copyDiskRuntimeScopeProject(t, filepath.Join(fixture, mode.dir), root)
			versions := map[string]string{}
			for _, api := range nativeAPIs50Through68() {
				class := "SetterRead" + strings.TrimSuffix(api, ".0")
				versions[class] = api
				if api != "62.0" && api != "67.0" {
					writeAPIVariantClass(t, filepath.Join(root, "classes"), "SetterRead62", class, api)
				}
				for _, method := range mode.methods {
					if want[strings.Join([]string{api, method, mode.route}, "/")] == "" {
						t.Fatalf("missing native row for %s.%s", class, method)
					}
				}
			}
			run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1})
			seen := map[string]bool{}
			for _, suite := range run.Suites {
				for _, result := range suite.Cases {
					key := strings.Join([]string{versions[result.ClassName], result.MethodName, mode.route}, "/")
					got := string(result.Status)
					switch result.Status {
					case "pass":
						got = "Pass"
					case "fail":
						if result.Problem != nil {
							got = "Fail; " + result.Problem.Type + ": " + result.Problem.ResultMessage()
						}
					}
					if seen[key] || want[key] != got {
						t.Errorf("org.tsv %s: native=%q local=%q", key, want[key], got)
					}
					seen[key] = true
				}
			}
			if len(seen) != 19*len(mode.methods) {
				t.Fatalf("selected %d results, want %d", len(seen), 19*len(mode.methods))
			}
		})
	}
}

// The recorded capture changed only the class name and its deployed API.
func writeAPIVariantClass(t *testing.T, dir, source, target, api string) {
	t.Helper()
	for _, suffix := range []string{".cls", ".cls-meta.xml"} {
		body, err := os.ReadFile(filepath.Join(dir, source+suffix))
		if err != nil {
			t.Fatal(err)
		}
		text := strings.ReplaceAll(string(body), strings.TrimSuffix(source, "Proof"), strings.TrimSuffix(target, "Proof"))
		if suffix == ".cls-meta.xml" {
			if !strings.Contains(text, "<apiVersion>62.0</apiVersion>") {
				t.Fatalf("%s: missing source class API", source)
			}
			text = strings.ReplaceAll(text, "<apiVersion>62.0</apiVersion>", "<apiVersion>"+api+"</apiVersion>")
		}
		writeFile(t, filepath.Join(dir, target+suffix), text)
	}
}
