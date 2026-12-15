package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAccessorHostRoutesNative(t *testing.T) {
	const fixture = "testdata/conformance/accessor_host_routes"
	rows := readPlatformVersionTSV(t, fixture, "org.tsv")
	if strings.Join(rows[0], "\t") != "api\tcase\troute\toutcome" {
		t.Fatal("unexpected native accessor header")
	}
	want := make(map[[3]string]string)
	for _, row := range rows[1:] {
		key := [3]string{row[0], row[1], row[2]}
		if _, exists := want[key]; exists {
			t.Fatalf("duplicate native accessor row %v", key)
		}
		want[key] = row[3]
	}
	methods := []string{"formulaDirect", "formulaFinite", "formulaRecursive", "formulaReject", "jsonDirect", "jsonFinite", "jsonRecursive"}
	for _, mode := range []struct{ project, route string }{
		{"project-observe", "IsTest-observe"},
		{"project", "IsTest-assert"},
	} {
		t.Run(mode.route, func(t *testing.T) {
			root := t.TempDir()
			copyDiskRuntimeScopeProject(t, filepath.Join(fixture, mode.project), root)
			versions := make(map[string]string)
			for _, api := range nativeAPIs50Through68() {
				major := strings.TrimSuffix(api, ".0")
				versions["AccessorHost"+major] = api
				if major != "62" && major != "67" {
					for _, class := range []string{"AccessorHost", "HostDirect", "HostFinite", "HostRecursive"} {
						for _, suffix := range []string{".cls", ".cls-meta.xml"} {
							dir := filepath.Join(root, "classes")
							source, err := os.ReadFile(filepath.Join(dir, class+"62"+suffix))
							if err != nil {
								t.Fatal(err)
							}
							writeFile(t, filepath.Join(dir, class+major+suffix), strings.ReplaceAll(string(source), "62", major))
						}
					}
				}
				for _, method := range methods {
					if want[[3]string{api, method, mode.route}] == "" {
						t.Fatalf("missing native row for API %s %s", api, method)
					}
				}
			}
			run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1})
			for _, suite := range run.Suites {
				for _, result := range suite.Cases {
					key := [3]string{versions[result.ClassName], result.MethodName, mode.route}
					got := string(result.Status)
					if result.Status == "pass" {
						got = "Pass"
					} else if result.Status == "fail" && result.Problem != nil {
						got = "Fail; " + result.Problem.Type + ": " + result.Problem.NativeResultMessage()
					}
					if got != want[key] {
						t.Errorf("%v: native %q, Glade %q", key, want[key], got)
					}
					delete(want, key)
				}
			}
		})
	}
	if len(want) != 0 {
		t.Fatalf("%d native accessor rows did not run", len(want))
	}
}
