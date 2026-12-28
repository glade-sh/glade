package apextest

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// A callback asks a static helper of another class, which asks UserInfo for
// the time zone and reads the heap. The rows of async_callback_heap ask in
// the callback itself, where the same call costs 6 bytes less.
func TestCallbackHelperHeapNativeConformance(t *testing.T) {
	type probe struct{ class, method, heap, limit string }
	probes := map[string][]probe{} // by the heap of an empty test
	count := 0
	files := map[string]string{}
	for _, fixture := range []string{"batch_limit_c09", "scheduled_limit_c09"} {
		dir := filepath.Join("testdata", "conformance", fixture)
		for _, row := range readNativeTSV(t, filepath.Join(dir, "heap.tsv")) {
			if row["first_api"] != "50" || row["last_api"] != "68" {
				t.Fatalf("not one answer for all API versions: %v", row)
			}
			code := map[string]string{"start": "3", "execute": "4", "finish": "5", "schedulable": "6"}[row["context"]]
			source := filepath.Join(dir, row["template"]+"-"+row["context"])
			if code == "6" {
				source = filepath.Join(dir, "api"+row["template"])
			}
			entries, err := os.ReadDir(source)
			if err != nil {
				t.Fatal(err)
			}
			for _, entry := range entries {
				body, err := os.ReadFile(filepath.Join(source, entry.Name()))
				if err != nil {
					t.Fatal(err)
				}
				files[entry.Name()] = string(body)
			}
			count++
			probes[row["startup"]] = append(probes[row["startup"]], probe{"DootGT" + row["template"] + "C" + code + "C09", row["method"], row["heap"], row["limit"]})
		}
	}
	if count != 8 || len(probes["174"])+len(probes["990"]) != count {
		t.Fatalf("%d probes, want 8 with a startup of 174 or 990: %v", count, probes)
	}
	version := regexp.MustCompile(`<apiVersion>[^<]*</apiVersion>`)
	reading := regexp.MustCompile(`"HeapSize":\[(\d+),(\d+)\]`)
	inBothTiers(t, func(t *testing.T) {
		for _, api := range nativeAPIs50Through68() {
			root := t.TempDir()
			for name, body := range files {
				if strings.HasSuffix(name, "-meta.xml") {
					body = version.ReplaceAllString(body, "<apiVersion>"+api+"</apiVersion>")
				}
				writeFile(t, filepath.Join(root, "force-app/main/default/classes", name), body)
			}
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
			for startup, group := range probes {
				writeFile(t, filepath.Join(root, "glade.yml"), "test:\n  heapBaselineBytes: "+startup+"\n")
				index := loadTestIndex(t, root)
				for _, probe := range group {
					run := Run(index, Options{SelectedClasses: []string{probe.class}, SelectedMethod: probe.method, NoDiskCache: true, Parallelism: 1})
					got := reading.FindStringSubmatch(firstRunProblem(run))
					if got == nil || got[1] != probe.heap || got[2] != probe.limit {
						t.Errorf("%s %s.%s: %v, want heap %s of %s", api, probe.class, probe.method, got, probe.heap, probe.limit)
					}
				}
			}
		}
	})
}
